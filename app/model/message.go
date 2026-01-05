package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
)

type Message struct {
	ID        uuid.UUID     `json:"id"          db:"id"          description:"消息ID"`
	FromUser  uuid.UUID     `json:"from_user"   db:"from_user"   description:"发送者ID"`
	ToUser    uuid.UUID     `json:"to_user"     db:"to_user"     description:"接收者ID"`
	ToChannel *uuid.UUID    `json:"to_channel"  db:"to_channel"  description:"频道ID（可选）"`
	Type      MessageType   `json:"type"        db:"type"        description:"消息类型"`
	Content   string        `json:"content"     db:"content"     description:"消息内容"`
	MediaType MediaType     `json:"media_type"  db:"media_type"  description:"媒体类型"`
	MediaURL  string        `json:"media_url"   db:"media_url"   description:"媒体URL"`
	Status    MessageStatus `json:"status"      db:"status"      description:"消息状态"`
	ReadAt    *gtime.Time   `json:"read_at"     db:"read_at"     description:"已读时间"`
	CreatedAt *gtime.Time   `json:"created_at"  db:"created_at"  description:"创建时间"`
}

type MessageType int

const (
	MessageTypeText MessageType = iota
	MessageTypeImage
	MessageTypeVoice
	MessageTypeVideo
	MessageTypeFile
	MessageTypeLocation
	MessageTypeSystem
)

type MediaType int

const (
	MediaTypeNone MediaType = iota
	MediaTypeImage
	MediaTypeVoice
	MediaTypeVideo
	MediaTypeFile
)

type MessageStatus int

const (
	MessageStatusSending MessageStatus = iota
	MessageStatusSent
	MessageStatusDelivered
	MessageStatusRead
	MessageStatusFailed
)

type SendMessageReq struct {
	ToUser    *uuid.UUID  `json:"to_user"`
	ToChannel *uuid.UUID  `json:"to_channel"`
	Type      MessageType `json:"type"        binding:"required"`
	Content   string      `json:"content"     binding:"required"`
	MediaType MediaType   `json:"media_type"`
	MediaURL  string      `json:"media_url"`
}

type MessageHistoryReq struct {
	WithUser  uuid.UUID `json:"with_user"`
	ChannelID uuid.UUID `json:"channel_id"`
	BeforeID  uuid.UUID `json:"before_id"`
	Limit     int       `json:"limit" binding:"omitempty,min=1,max=100"`
}

type MessageHistoryRes struct {
	Messages []Message `json:"messages"`
	HasMore  bool      `json:"has_more"`
}

// String 实现MessageType的String方法
func (m MessageType) String() string {
	switch m {
	case MessageTypeText:
		return "text"
	case MessageTypeImage:
		return "image"
	case MessageTypeVoice:
		return "voice"
	case MessageTypeVideo:
		return "video"
	case MessageTypeFile:
		return "file"
	case MessageTypeLocation:
		return "location"
	case MessageTypeSystem:
		return "system"
	default:
		return "unknown"
	}
}

// String 实现MediaType的String方法
func (m MediaType) String() string {
	switch m {
	case MediaTypeNone:
		return "none"
	case MediaTypeImage:
		return "image"
	case MediaTypeVoice:
		return "voice"
	case MediaTypeVideo:
		return "video"
	case MediaTypeFile:
		return "file"
	default:
		return "none"
	}
}
