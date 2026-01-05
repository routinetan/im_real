package websocket

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"im-system/app/internal/auth"
	"im-system/protocol"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/google/uuid"
)

// Handler 定义WebSocket处理器接口
type Handler interface {
	HandleConnection(ws *ghttp.WebSocket, r *ghttp.Request)
}

// WebSocketHandler WebSocket处理器实现
type WebSocketHandler struct {
	manager      *ConnectionManager
	logger       *glog.Logger
	messageQueue chan *protocol.WSMessage
	jwtManager   *auth.JWTManager
}

// 确保WebSocketHandler实现WebSocketServiceInterface
var _ protocol.WebSocketServiceInterface = (*WebSocketHandler)(nil)

// NewWebSocketHandler 创建新的WebSocket处理器
func NewWebSocketHandler(logger *glog.Logger) *WebSocketHandler {
	handler := &WebSocketHandler{
		manager:      NewConnectionManager(logger),
		logger:       logger,
		messageQueue: make(chan *protocol.WSMessage, 1000),
	}

	// 启动消息处理协程
	go handler.processMessageQueue()

	return handler
}

// SetJWTManager 设置JWT管理器
func (h *WebSocketHandler) SetJWTManager(jwtManager *auth.JWTManager) {
	h.jwtManager = jwtManager
}

// HandleConnection 处理WebSocket连接
func (h *WebSocketHandler) HandleConnection(r *ghttp.Request) {
	ws, err := r.WebSocket()
	if err != nil {
		h.logger.Errorf(context.Background(), "Failed to upgrade to WebSocket: %v", err)
		r.Response.WriteStatus(400)
		return
	}

	ctx := context.Background()
	h.logger.Info(ctx, "New WebSocket connection established")

	// 获取用户信息 - 从Authorization header或查询参数中获取
	var userID uuid.UUID
	var username string

	// 首先尝试从Authorization header获取token
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && parts[0] == "Bearer" {
			claims, err := h.jwtManager.ValidateToken(parts[1])
			if err != nil {
				h.logger.Errorf(ctx, "JWT token validation failed: %v", err)
				ws.Close()
				return
			}
			userID = claims.UserID
			username = claims.Username
			h.logger.Infof(ctx, "JWT token validated successfully for user %s", username)
		}
	}

	// 如果没有token，尝试从查询参数获取（仅用于开发测试）
	if userID == uuid.Nil {
		userIDParam := r.Get("user_id")
		if !userIDParam.IsEmpty() {
			h.logger.Warning(ctx, "Using query parameter for user_id (insecure, only for development)")
			// 简化实现，实际中应该避免这种方式
			userID = uuid.Must(uuid.Parse(userIDParam.String()))
		}
	}

	if userID == uuid.Nil {
		h.logger.Error(ctx, "No valid user authentication found")
		ws.Close()
		return
	}

	// 验证用户身份
	if !h.validateUser(ws, userID) {
		h.logger.Error(ctx, "User validation failed")
		ws.Close()
		return
	}

	// 创建连接
	connectionID := uuid.New().String()
	connection := NewConnection(ws, userID.String(), connectionID, h.logger)

	// 注册连接
	h.manager.Register(connection)

	// 处理连接
	h.handleConnection(ws, connection)
}

// validateUser 验证用户身份
func (h *WebSocketHandler) validateUser(ws *ghttp.WebSocket, userID uuid.UUID) bool {
	ctx := context.Background()

	// 这里应该调用用户服务验证用户是否存在且有效
	// 简化实现，实际中需要验证用户状态
	h.logger.Infof(ctx, "Validating user %s", userID.String())

	// TODO: 实现真正的用户验证逻辑
	// 例如：检查用户是否存在、是否被禁用、是否在线等
	return true
}

// handleConnection 处理WebSocket连接生命周期
func (h *WebSocketHandler) handleConnection(ws *ghttp.WebSocket, connection *Connection) {
	defer func() {
		// 清理资源
		h.manager.Unregister(connection)
		ws.Close()
	}()

	// 处理消息
	for {
		var msg protocol.WSMessage

		// 读取消息
		err := ws.ReadJSON(&msg)
		if err != nil {
			h.logger.Errorf(context.Background(), "Failed to read message: %v", err)
			break
		}

		// 处理消息
		h.processMessage(connection, &msg)
	}
}

// processMessage 处理WebSocket消息
func (h *WebSocketHandler) processMessage(connection *Connection, msg *protocol.WSMessage) {
	ctx := context.Background()

	h.logger.Infof(ctx, "Processing message from user %s: type=%s", connection.UserID, msg.Type)

	switch msg.Type {
	case protocol.MsgTypePing:
		h.sendPong(connection)
	case protocol.MsgTypeMessage:
		h.handleSendMessage(connection, msg)
	case "mark_read":
		h.handleMarkRead(connection, msg)
	default:
		h.logger.Warningf(ctx, "Unknown message type: %s", msg.Type)
	}
}

// processMessageQueue 处理消息队列
func (h *WebSocketHandler) processMessageQueue() {
	for {
		select {
		case msg := <-h.messageQueue:
			h.deliverMessage(msg)
		}
	}
}

// deliverMessage 投递消息到目标用户或频道
func (h *WebSocketHandler) deliverMessage(msg *protocol.WSMessage) {
	ctx := context.Background()

	// 根据目标类型投递消息
	switch msg.TargetType {
	case "user":
		h.deliverToUser(msg)
	case "channel":
		h.deliverToChannel(msg)
	case "group": // 保留以向后兼容
		h.deliverToChannel(msg)
	default:
		h.logger.Errorf(ctx, "Invalid target type: %s", msg.TargetType)
	}
}

// deliverToUser 投递消息给指定用户
func (h *WebSocketHandler) deliverToUser(msg *protocol.WSMessage) {
	ctx := context.Background()

	connections := h.manager.GetUserConnections(msg.ToUserID)
	for _, conn := range connections {
		data, err := json.Marshal(msg)
		if err != nil {
			h.logger.Errorf(ctx, "Failed to marshal message: %v", err)
			continue
		}
		if err := conn.SendMessage(data); err != nil {
			h.logger.Errorf(ctx, "Failed to send message to user %s: %v", msg.ToUserID, err)
		}
	}
}

// deliverToChannel 投递消息给频道
func (h *WebSocketHandler) deliverToChannel(msg *protocol.WSMessage) {
	ctx := context.Background()

	// 这里需要从频道服务获取频道成员
	// 简化实现，假设所有在线用户都是频道成员
	connections := h.manager.GetAllConnections()
	for _, conn := range connections {
		if conn.UserID != msg.FromUserID { // 不发送给发送者
			data, err := json.Marshal(msg)
			if err != nil {
				h.logger.Errorf(ctx, "Failed to marshal message: %v", err)
				continue
			}
			if err := conn.SendMessage(data); err != nil {
				h.logger.Errorf(ctx, "Failed to send channel message to user %s: %v", conn.UserID, err)
			}
		}
	}
}

// deliverToGroup 投递消息给群组（保留以向后兼容）
func (h *WebSocketHandler) deliverToGroup(msg *protocol.WSMessage) {
	// 直接调用deliverToChannel，频道概念已取代群组概念
	h.deliverToChannel(msg)
}

// sendPong 发送Pong响应
func (h *WebSocketHandler) sendPong(connection *Connection) {
	pongMsg := &protocol.WSMessage{
		Type: protocol.MsgTypePong,
		Data: map[string]interface{}{
			"timestamp": time.Now().Unix(),
		},
	}

	data, err := json.Marshal(pongMsg)
	if err != nil {
		h.logger.Errorf(context.Background(), "Failed to marshal pong message: %v", err)
		return
	}

	if err := connection.SendMessage(data); err != nil {
		h.logger.Errorf(context.Background(), "Failed to send pong: %v", err)
	}
}

// handleSendMessage 处理发送消息请求
func (h *WebSocketHandler) handleSendMessage(connection *Connection, msg *protocol.WSMessage) {
	ctx := context.Background()

	var data map[string]interface{}
	if dataBytes, ok := msg.Data.([]byte); ok {
		if err := json.Unmarshal(dataBytes, &data); err != nil {
			h.logger.Errorf(ctx, "Failed to unmarshal send message data: %v", err)
			return
		}
	} else {
		h.logger.Errorf(ctx, "Invalid message data type")
		return
	}

	// 验证消息数据
	if data["to_user_id"] == nil && data["group_id"] == nil {
		h.logger.Error(ctx, "No target specified for message")
		return
	}

	// 创建消息
	message := &protocol.WSMessage{
		Type:       protocol.MsgTypeMessage,
		FromUserID: connection.UserID,
		Data:       msg.Data,
		Timestamp:  time.Now().Unix(),
	}

	// 设置目标
	if toUserID, ok := data["to_user_id"]; ok {
		message.ToUserID = toUserID.(string)
		message.TargetType = "user"
	} else if groupID, ok := data["group_id"]; ok {
		message.ToChannelID = groupID.(string)
		message.TargetType = "channel"
	}

	// 添加到消息队列
	h.messageQueue <- message
}

// handleMarkRead 处理已读标记
func (h *WebSocketHandler) handleMarkRead(connection *Connection, msg *protocol.WSMessage) {
	ctx := context.Background()

	var data map[string]interface{}
	if dataBytes, ok := msg.Data.([]byte); ok {
		if err := json.Unmarshal(dataBytes, &data); err != nil {
			h.logger.Errorf(ctx, "Failed to unmarshal mark read data: %v", err)
			return
		}
	} else {
		h.logger.Errorf(ctx, "Invalid message data type")
		return
	}

	messageID := data["message_id"]
	if messageID == nil {
		h.logger.Error(ctx, "No message_id provided for mark read")
		return
	}

	// 发送已读确认
	readConfirm := &protocol.WSMessage{
		Type:       "message_read_confirm",
		FromUserID: connection.UserID,
		Data:       map[string]interface{}{"message_id": messageID},
		Timestamp:  time.Now().Unix(),
	}

	// 通知发送者
	h.messageQueue <- readConfirm
}

// SendMessageToUser 发送消息给指定用户（实现WebSocketServiceInterface）
func (h *WebSocketHandler) SendMessageToUser(ctx context.Context, userID uuid.UUID, message *protocol.WSMessage) error {
	message.ToUserID = userID.String()
	message.TargetType = "user"

	h.messageQueue <- message
	return nil
}

// BroadcastToGroup 广播消息给群组（实现WebSocketServiceInterface）
func (h *WebSocketHandler) BroadcastToGroup(ctx context.Context, groupID uuid.UUID, message *protocol.WSMessage) error {
	message.ToChannelID = groupID.String()
	message.TargetType = "channel"

	h.messageQueue <- message
	return nil
}

// HandleConnectionUpgrade 处理连接升级（实现WebSocketServiceInterface）
func (h *WebSocketHandler) HandleConnectionUpgrade(ws *ghttp.WebSocket, userID uuid.UUID) error {
	// 这个方法通常在HandleConnection中已经处理了
	// 这里是接口实现，实际中可能不需要额外的逻辑
	return nil
}
