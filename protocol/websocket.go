package protocol

import (
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"
)

type WSMessage struct {
	ID          uuid.UUID     `json:"id"`
	Type        WSMessageType `json:"type"`
	RequestID   string        `json:"request_id,omitempty"`
	Data        interface{}   `json:"data"`
	FromUserID  string        `json:"from_user_id,omitempty"`
	ToUserID    string        `json:"to_user_id,omitempty"`
	ToChannelID string        `json:"to_channel_id,omitempty"`
	TargetType  string        `json:"target_type,omitempty"`
	Timestamp   int64         `json:"timestamp,omitempty"`
}

type WSMessageType string

const (
	MsgTypeAuth    WSMessageType = "auth"
	MsgTypeMessage WSMessageType = "message"
	MsgTypeStatus  WSMessageType = "status"
	MsgTypeHistory WSMessageType = "history"
	MsgTypeAck     WSMessageType = "ack"
	MsgTypeError   WSMessageType = "error"
	MsgTypePing    WSMessageType = "ping"
	MsgTypePong    WSMessageType = "pong"
)

type AuthMessage struct {
	Token string `json:"token"`
}

type StatusMessage struct {
	UserID uuid.UUID `json:"user_id"`
	Status string    `json:"status"` // online, offline, away, busy
}

type MessageData struct {
	MessageID uuid.UUID  `json:"message_id"`
	FromUser  uuid.UUID  `json:"from_user"`
	ToUser    uuid.UUID  `json:"to_user"`
	ToChannel *uuid.UUID `json:"to_channel,omitempty"`
	Type      string     `json:"type"`
	Content   string     `json:"content"`
	MediaType string     `json:"media_type"`
	MediaURL  string     `json:"media_url"`
	CreatedAt string     `json:"created_at"`
}

type HistoryMessage struct {
	WithUser uuid.UUID     `json:"with_user"`
	GroupID  *uuid.UUID    `json:"group_id,omitempty"`
	Messages []MessageData `json:"messages"`
}

type ErrorMessage struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (msg *WSMessage) ToJSON() string {
	data, _ := json.Marshal(msg)
	return string(data)
}

func (msg *WSMessage) FromJSON(data string) error {
	return json.Unmarshal([]byte(data), msg)
}

// WebSocketServiceInterface 定义WebSocket服务接口
type WebSocketServiceInterface interface {
	SendMessageToUser(ctx context.Context, userID uuid.UUID, message *WSMessage) error
	BroadcastToGroup(ctx context.Context, groupID uuid.UUID, message *WSMessage) error
	HandleConnectionUpgrade(ws *ghttp.WebSocket, userID uuid.UUID) error
}

// MessageServiceInterface 定义消息服务接口
type MessageServiceInterface interface {
	SendMessage(ctx context.Context, fromUserID uuid.UUID, toUserID uuid.UUID, messageType string, content string, mediaURLs []string) error
	SendGroupMessage(ctx context.Context, fromUserID uuid.UUID, groupID uuid.UUID, messageType string, content string, mediaURLs []string) error
	GetMessageHistory(ctx context.Context, userID uuid.UUID, targetID uuid.UUID, limit int, beforeID uuid.UUID) error
	MarkAsRead(ctx context.Context, messageID uuid.UUID, userID uuid.UUID) error
	GetUnreadCount(ctx context.Context, userID uuid.UUID) (int, error)
}

// UserServiceInterface 定义用户服务接口
type UserServiceInterface interface {
	Register(ctx context.Context, username, email, password string) error
	Login(ctx context.Context, username, password string) (string, error)
	GetUserByID(ctx context.Context, userID uuid.UUID) error
}

// GroupServiceInterface 定义群组服务接口
type GroupServiceInterface interface {
	CreateGroup(ctx context.Context, creatorID uuid.UUID, name, description string) error
	AddMember(ctx context.Context, groupID uuid.UUID, userID uuid.UUID, role string) error
	RemoveMember(ctx context.Context, groupID uuid.UUID, userID uuid.UUID) error
	GetGroupMembers(ctx context.Context, groupID uuid.UUID) error
}
