package rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"im-system/app/model"
	protocol "im-system/protocol"

	"github.com/google/uuid"
)

// RPCClient RPC客户端
type RPCClient struct {
	websocketURL string
	businessURL  string
}

// NewRPCClient 创建RPC客户端
func NewRPCClient(websocketURL, businessURL string) *RPCClient {
	return &RPCClient{
		websocketURL: websocketURL,
		businessURL:  businessURL,
	}
}

// getHTTPClient 获取HTTP客户端
func (c *RPCClient) getHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:    100,
			IdleConnTimeout: 90 * time.Second,
		},
	}
}

// makeHTTPRequest 发送HTTP请求
func (c *RPCClient) makeHTTPRequest(ctx context.Context, method, url string, data interface{}) ([]byte, error) {
	client := c.getHTTPClient()

	var body io.Reader
	if data != nil {
		jsonData, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		body = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}

	// 设置请求头
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应
	responseData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 检查HTTP状态码
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP error: %d, response: %s", resp.StatusCode, string(responseData))
	}

	return responseData, nil
}

// SendMessageToWebSocket 向WebSocket服务发送消息
func (c *RPCClient) SendMessageToWebSocket(ctx context.Context, message *protocol.WSMessage) error {
	// 构建请求URL
	url := fmt.Sprintf("%s/ws/broadcast", c.websocketURL)

	// 发送HTTP POST请求
	_, err := c.makeHTTPRequest(ctx, http.MethodPost, url, message)
	if err != nil {
		return fmt.Errorf("发送消息到WebSocket服务失败: %w", err)
	}

	fmt.Printf("消息已发送到WebSocket服务: %s\n", message.ID.String())
	return nil
}

// NotifyUserStatusToBusiness 通知业务服务用户状态变化
func (c *RPCClient) NotifyUserStatusToBusiness(ctx context.Context, userID uuid.UUID, status model.UserStatus) error {
	notification := map[string]interface{}{
		"user_id": userID.String(),
		"status":  status,
		"type":    "user_status_change",
	}

	// 构建请求URL
	url := fmt.Sprintf("%s/api/v1/internal/user-status", c.businessURL)

	// 发送HTTP POST请求
	_, err := c.makeHTTPRequest(ctx, http.MethodPost, url, notification)
	if err != nil {
		return fmt.Errorf("通知业务服务用户状态失败: %w", err)
	}

	fmt.Printf("用户状态已通知到业务服务: %s, 状态: %s\n", userID.String(), status)
	return nil
}

// RequestUserChannels 从业务服务获取用户频道
func (c *RPCClient) RequestUserChannels(ctx context.Context, userID uuid.UUID) ([]*model.Channel, error) {
	// 构建请求URL
	url := fmt.Sprintf("%s/api/v1/internal/user-channels?user_id=%s", c.businessURL, userID.String())

	// 发送HTTP GET请求
	responseData, err := c.makeHTTPRequest(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("获取用户频道失败: %w", err)
	}

	// 解析响应数据
	var channels []*model.Channel
	if err := json.Unmarshal(responseData, &channels); err != nil {
		return nil, fmt.Errorf("解析频道数据失败: %w", err)
	}

	fmt.Printf("已获取用户频道: %s, 共 %d 个频道\n", userID.String(), len(channels))
	return channels, nil
}

// RPCHandler RPC处理器
type RPCHandler struct {
	messageService MessageService
	userService    UserService
}

// MessageService 消息服务接口
type MessageService interface {
	SendMessage(ctx context.Context, message *protocol.WSMessage) error
}

// UserService 用户服务接口
type UserService interface {
	UpdateUserStatus(ctx context.Context, userID uuid.UUID, status model.UserStatus) error
	GetUserChannels(ctx context.Context, userID uuid.UUID) ([]*model.Channel, error)
}

// NewRPCHandler 创建RPC处理器
func NewRPCHandler(messageService MessageService, userService UserService) *RPCHandler {
	return &RPCHandler{
		messageService: messageService,
		userService:    userService,
	}
}

// BroadcastMessage 广播消息
func (h *RPCHandler) BroadcastMessage(ctx context.Context, message *protocol.WSMessage) error {
	if h.messageService != nil {
		return h.messageService.SendMessage(ctx, message)
	}
	return fmt.Errorf("message service not available")
}

// UpdateUserStatus 更新用户状态
func (h *RPCHandler) UpdateUserStatus(ctx context.Context, userID uuid.UUID, status model.UserStatus) error {
	if h.userService != nil {
		return h.userService.UpdateUserStatus(ctx, userID, status)
	}
	return fmt.Errorf("user service not available")
}

// GetUserChannels 获取用户频道
func (h *RPCHandler) GetUserChannels(ctx context.Context, userID uuid.UUID) ([]*model.Channel, error) {
	if h.userService != nil {
		return h.userService.GetUserChannels(ctx, userID)
	}
	return nil, fmt.Errorf("user service not available")
}
