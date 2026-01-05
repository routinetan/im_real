package service

import (
	"context"
	"fmt"
	"time"

	"im-system/app/dao"
	"im-system/app/model"
	"im-system/protocol"

	"github.com/google/uuid"
)

type MessageService struct {
	messageDao *dao.MessageDao
	userDao    *dao.UserDao
	wsHandler  protocol.WebSocketServiceInterface
	channelDao *dao.ChannelDao
}

var MessageServiceInstance = &MessageService{
	messageDao: dao.MessageDaoInstance,
	userDao:    dao.UserDaoIntance,
}

func (s *MessageService) Init(wsHandler protocol.WebSocketServiceInterface, channelDao *dao.ChannelDao) {
	s.wsHandler = wsHandler
	s.channelDao = channelDao
}

func (s *MessageService) SendMessage(ctx context.Context, fromUserID uuid.UUID, req model.SendMessageReq) (*model.Message, error) {
	if err := s.validateMessage(ctx, fromUserID, req); err != nil {
		return nil, err
	}

	// 初始化消息结构体
	message := &model.Message{
		ID:        uuid.New(),
		FromUser:  fromUserID,
		ToChannel: req.ToChannel,
		Type:      req.Type,
		Content:   req.Content,
		MediaType: req.MediaType,
		MediaURL:  req.MediaURL,
		Status:    model.MessageStatusSending,
	}

	// 设置目标用户（如果存在）
	if req.ToUser != nil {
		message.ToUser = *req.ToUser
	}

	if err := s.messageDao.CreateMessage(ctx, message); err != nil {
		return nil, err
	}

	if err := s.processMessageDelivery(ctx, message); err != nil {
		s.messageDao.UpdateMessageStatus(ctx, message.ID, model.MessageStatusFailed)
		return nil, err
	}

	s.messageDao.UpdateMessageStatus(ctx, message.ID, model.MessageStatusSent)

	return message, nil
}

// SendWSMessage 从WebSocket消息发送消息
func (s *MessageService) SendWSMessage(ctx context.Context, wsMessage *protocol.WSMessage) error {
	// 解析目标用户
	var toUserID *uuid.UUID
	var toChannelID *uuid.UUID

	if wsMessage.ToUserID != "" {
		if parsedUserID, err := uuid.Parse(wsMessage.ToUserID); err == nil {
			toUserID = &parsedUserID
		}
	}

	if wsMessage.ToChannelID != "" {
		if parsedChannelID, err := uuid.Parse(wsMessage.ToChannelID); err == nil {
			toChannelID = &parsedChannelID
		}
	}

	// 解析发送者
	var fromUserID uuid.UUID
	if wsMessage.FromUserID != "" {
		if parsedUserID, err := uuid.Parse(wsMessage.FromUserID); err == nil {
			fromUserID = parsedUserID
		} else {
			return fmt.Errorf("无效的发送者ID")
		}
	}

	// 构建消息请求
	req := model.SendMessageReq{
		ToUser:    toUserID,
		ToChannel: toChannelID,
		Type:      model.MessageTypeText,
		Content:   "",
	}

	// 从 data 字段解析内容
	if messageData, ok := wsMessage.Data.(map[string]interface{}); ok {
		if content, ok := messageData["content"].(string); ok {
			req.Content = content
		}
		if msgType, ok := messageData["type"].(string); ok {
			switch msgType {
			case "text":
				req.Type = model.MessageTypeText
			case "image":
				req.Type = model.MessageTypeImage
			case "voice":
				req.Type = model.MessageTypeVoice
			case "video":
				req.Type = model.MessageTypeVideo
			case "file":
				req.Type = model.MessageTypeFile
			case "location":
				req.Type = model.MessageTypeLocation
			default:
				req.Type = model.MessageTypeText
			}
		}
	}

	_, err := s.SendMessage(ctx, fromUserID, req)
	return err
}

func (s *MessageService) processMessageDelivery(ctx context.Context, message *model.Message) error {
	var targetUsers []uuid.UUID

	if message.ToChannel != nil {
		channelMembers, err := s.channelDao.GetChannelMembers(ctx, *message.ToChannel)
		if err != nil {
			return err
		}

		for _, member := range channelMembers {
			if member.UserID != message.FromUser {
				targetUsers = append(targetUsers, member.UserID)
			}
		}
	} else {
		targetUsers = append(targetUsers, message.ToUser)
	}

	for _, targetUserID := range targetUsers {
		if err := s.sendToUser(targetUserID, message); err != nil {
			return err
		}
	}

	return nil
}

func (s *MessageService) sendToUser(targetUserID uuid.UUID, message *model.Message) error {
	if s.wsHandler != nil {
		messageData := protocol.MessageData{
			MessageID: message.ID,
			FromUser:  message.FromUser,
			ToUser:    message.ToUser,
			ToChannel: message.ToChannel,
			Type:      message.Type.String(),
			Content:   message.Content,
			MediaType: message.MediaType.String(),
			MediaURL:  message.MediaURL,
			CreatedAt: message.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		wsMessage := &protocol.WSMessage{
			Type: protocol.MsgTypeMessage,
			Data: messageData,
		}

		return s.wsHandler.SendMessageToUser(context.Background(), targetUserID, wsMessage)
	}

	return nil
}

func (s *MessageService) GetMessageHistory(ctx context.Context, userID uuid.UUID, req model.MessageHistoryReq) (*model.MessageHistoryRes, error) {
	var messages []model.Message
	var err error

	if req.WithUser != uuid.Nil {
		messages, err = s.messageDao.GetUserMessages(ctx, userID, req.WithUser, req.Limit, req.BeforeID)
		if err != nil {
			return nil, err
		}
	} else if req.ChannelID != uuid.Nil {
		messages, err = s.messageDao.GetChannelMessages(ctx, req.ChannelID, req.Limit, req.BeforeID)
		if err != nil {
			return nil, err
		}
	}

	hasMore := len(messages) == req.Limit
	if hasMore && len(messages) > 0 {
		messages = messages[:len(messages)-1]
	}

	return &model.MessageHistoryRes{
		Messages: messages,
		HasMore:  hasMore,
	}, nil
}

func (s *MessageService) MarkAsRead(ctx context.Context, userID uuid.UUID, messageID uuid.UUID) error {
	message, err := s.messageDao.GetMessageByID(ctx, messageID)
	if err != nil {
		return err
	}

	if message.ToUser != userID {
		return model.ErrNotAuthorized
	}

	if err := s.messageDao.UpdateMessageStatus(ctx, messageID, model.MessageStatusRead); err != nil {
		return err
	}

	s.sendReadReceipt(message)
	return nil
}

func (s *MessageService) sendReadReceipt(message *model.Message) {
	if s.wsHandler != nil {
		readReceipt := &protocol.WSMessage{
			Type: protocol.MsgTypeAck,
			Data: map[string]interface{}{
				"message_id": message.ID,
				"status":     "read",
				"read_at":    time.Now().Format("2006-01-02 15:04:05"),
			},
		}

		s.wsHandler.SendMessageToUser(context.Background(), message.FromUser, readReceipt)
	}
}

func (s *MessageService) GetUnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	return s.messageDao.GetUnreadMessageCount(ctx, userID)
}

func (s *MessageService) GetConversationList(ctx context.Context, userID uuid.UUID) ([]map[string]interface{}, error) {
	return s.messageDao.GetConversationList(ctx, userID)
}

func (s *MessageService) validateMessage(ctx context.Context, fromUserID uuid.UUID, req model.SendMessageReq) error {
	if req.ToChannel != nil {
		if err := s.channelDao.CheckUserInChannel(ctx, fromUserID, *req.ToChannel); err != nil {
			return model.ErrNotChannelMember
		}
	}

	if req.ToUser == nil && req.ToChannel == nil {
		return model.ErrInvalidTarget
	}

	if len(req.Content) == 0 && req.MediaURL == "" {
		return model.ErrEmptyMessage
	}

	return nil
}

func (s *MessageService) ResendFailedMessages(ctx context.Context) error {
	failedMessages, err := s.messageDao.GetMessagesByStatus(ctx, model.MessageStatusFailed, 100)
	if err != nil {
		return err
	}

	for _, message := range failedMessages {
		if err := s.processMessageDelivery(ctx, &message); err != nil {
			continue
		}
		s.messageDao.UpdateMessageStatus(ctx, message.ID, model.MessageStatusSent)
	}

	return nil
}
