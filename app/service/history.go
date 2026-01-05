package service

import (
	"context"
	"time"

	"im-system/app/dao"
	"im-system/app/model"

	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/google/uuid"
)

type HistoryService struct {
	messageDao    *dao.MessageDao
	userDao       *dao.UserDao
	channelDao    *dao.ChannelDao
	retentionDays int
}

var HistoryServiceInstance = &HistoryService{
	messageDao: dao.MessageDaoInstance,
	userDao:    dao.UserDaoIntance,
	channelDao: dao.ChannelDaoInstance,
}

func (s *HistoryService) Init() error {
	ctx := gctx.New()
	config, err := gcfg.Instance().Get(ctx, "message.retention_days")
	if err != nil {
		return err
	}
	s.retentionDays = config.Int()
	return nil
}

func (s *HistoryService) GetPrivateMessageHistory(ctx context.Context, userID, targetUserID uuid.UUID, limit int, beforeID uuid.UUID) (*model.MessageHistoryRes, error) {
	messages, err := s.messageDao.GetUserMessages(ctx, userID, targetUserID, limit, beforeID)
	if err != nil {
		return nil, err
	}

	hasMore := len(messages) == limit
	if hasMore && len(messages) > 0 {
		messages = messages[:len(messages)-1]
	}

	// 转换消息格式
	s.convertMessagesToProtocol(messages)

	return &model.MessageHistoryRes{
		Messages: messages,
		HasMore:  hasMore,
	}, nil
}

func (s *HistoryService) GetGroupMessageHistory(ctx context.Context, userID, groupID uuid.UUID, limit int, beforeID uuid.UUID) (*model.MessageHistoryRes, error) {
	// 检查用户是否为群组成员
	if err := s.channelDao.CheckUserInChannel(ctx, userID, groupID); err != nil {
		return nil, model.ErrNotChannelMember
	}

	messages, err := s.messageDao.GetChannelMessages(ctx, groupID, limit, beforeID)
	if err != nil {
		return nil, err
	}

	hasMore := len(messages) == limit
	if hasMore && len(messages) > 0 {
		messages = messages[:len(messages)-1]
	}

	return &model.MessageHistoryRes{
		Messages: messages,
		HasMore:  hasMore,
	}, nil
}

func (s *HistoryService) GetConversationSummary(ctx context.Context, userID uuid.UUID) ([]map[string]interface{}, error) {
	conversations, err := s.messageDao.GetConversationList(ctx, userID)
	if err != nil {
		return nil, err
	}

	for i, conv := range conversations {
		otherUserID := conv["other_user_id"].(uuid.UUID)
		user, err := s.userDao.GetUserByID(ctx, otherUserID)
		if err != nil {
			continue
		}

		conv["user_info"] = map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
			"avatar":   user.Avatar,
			"status":   user.Status,
		}

		conversations[i] = conv
	}

	return conversations, nil
}

func (s *HistoryService) SearchMessages(ctx context.Context, userID uuid.UUID, keyword string, limit int) ([]model.Message, error) {
	if limit == 0 {
		limit = 50
	}

	// 构建搜索查询
	searchQuery := `
		SELECT DISTINCT m.* 
		FROM messages m
		WHERE ((m.from_user = ? AND m.to_user = ?) OR (m.from_user = ? AND m.to_user = ?))
		AND m.content LIKE ?
		ORDER BY m.created_at DESC
		LIMIT ?
	`

	db := dao.MessageDaoInstance.GetDB(ctx)
	var messages []model.Message
	err := db.Raw(searchQuery, userID, userID, userID, userID, "%"+keyword+"%", limit).Scan(&messages)
	if err != nil {
		return nil, err
	}

	return messages, nil
}

func (s *HistoryService) GetMessageByID(ctx context.Context, id uuid.UUID) (*model.Message, error) {
	return s.messageDao.GetMessageByID(ctx, id)
}

func (s *HistoryService) DeleteMessage(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	message, err := s.messageDao.GetMessageByID(ctx, id)
	if err != nil {
		return err
	}

	// 只有发送者可以删除自己的消息
	if message.FromUser != userID {
		return model.ErrNotAuthorized
	}

	return s.messageDao.DeleteMessage(ctx, id)
}

func (s *HistoryService) GetMessageStatistics(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {

	// 统计发送的消息数
	sentCount, err := s.messageDao.GetDB(ctx).Model("messages").Where("from_user = ?", userID).Count()
	if err != nil {
		return nil, err
	}

	// 统计接收的消息数
	receivedCount, err := s.messageDao.GetDB(ctx).Model("messages").Where("to_user = ?", userID).Count()
	if err != nil {
		return nil, err
	}

	// 统计未读消息数
	unreadCount, err := s.messageDao.GetUnreadMessageCount(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 统计群组消息数
	groupCount, err := s.messageDao.GetDB(ctx).Model("messages").Where("from_user = ? AND to_group IS NOT NULL", userID).Count()
	if err != nil {
		return nil, err
	}

	// 统计本月消息数
	monthStart := time.Now().Truncate(24*time.Hour).AddDate(0, 0, -time.Now().Day()+1)
	monthCount, err := s.messageDao.GetDB(ctx).Model("messages").Where("from_user = ? AND created_at >= ?", userID, monthStart).Count()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"sent_messages":     sentCount,
		"received_messages": receivedCount,
		"unread_messages":   unreadCount,
		"group_messages":    groupCount,
		"this_month_count":  monthCount,
	}, nil
}

func (s *HistoryService) CleanupExpiredMessages(ctx context.Context) error {
	if s.retentionDays <= 0 {
		return nil // 如果设置为0，则不清理
	}

	expireTime := time.Now().Add(-time.Duration(s.retentionDays) * 24 * time.Hour)

	db := s.messageDao.GetDB(ctx)
	_, err := db.Model("messages").Where("created_at < ?", expireTime).Delete()
	return err
}

func (s *HistoryService) ExportMessageHistory(ctx context.Context, userID uuid.UUID, exportType string) ([]model.Message, error) {
	var messages []model.Message
	var err error

	switch exportType {
	case "sent":
		err = s.messageDao.GetDB(ctx).Model("messages").Where("from_user = ?", userID).OrderAsc("created_at").Scan(&messages)
	case "received":
		err = s.messageDao.GetDB(ctx).Model("messages").Where("to_user = ?", userID).OrderAsc("created_at").Scan(&messages)
	case "all":
		err = s.messageDao.GetDB(ctx).Model("messages").Where("(from_user = ? OR to_user = ?)", userID, userID).OrderAsc("created_at").Scan(&messages)
	default:
		return nil, model.HistoryError(model.ErrInvalidExportType)
	}

	return messages, err
}

func (s *HistoryService) GetMessagesByDateRange(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time) ([]model.Message, error) {
	db := s.messageDao.GetDB(ctx)

	var messages []model.Message
	err := db.Model("messages").
		Where("(from_user = ? OR to_user = ?)", userID, userID).
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		OrderAsc("created_at").
		Scan(&messages)

	return messages, err
}

func (s *HistoryService) GetMessageAttachmentHistory(ctx context.Context, userID uuid.UUID, mediaType model.MediaType) ([]model.Message, error) {
	db := s.messageDao.GetDB(ctx)

	var messages []model.Message
	err := db.Model("messages").
		Where("(from_user = ? OR to_user = ?)", userID, userID).
		Where("media_type = ?", mediaType).
		Where("media_url IS NOT NULL AND media_url != ''").
		OrderDesc("created_at").
		Scan(&messages)

	return messages, err
}

func (s *HistoryService) convertMessagesToProtocol(messages []model.Message) []map[string]interface{} {
	var result []map[string]interface{}

	for _, msg := range messages {
		messageData := map[string]interface{}{
			"message_id": msg.ID,
			"from_user":  msg.FromUser,
			"to_user":    msg.ToUser,
			"to_channel": msg.ToChannel,
			"type":       msg.Type.String(),
			"content":    msg.Content,
			"media_type": msg.MediaType.String(),
			"media_url":  msg.MediaURL,
			"status":     msg.Status,
			"created_at": msg.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		result = append(result, messageData)
	}

	return result
}

func (s *HistoryService) BatchMarkAsRead(ctx context.Context, userID uuid.UUID, messageIDs []uuid.UUID) error {
	for _, messageID := range messageIDs {
		if err := s.messageDao.UpdateMessageStatus(ctx, messageID, model.MessageStatusRead); err != nil {
			return err
		}
	}
	return nil
}

func (s *HistoryService) GetMessageTimeline(ctx context.Context, userID uuid.UUID, days int) (map[string]int, error) {
	if days <= 0 {
		days = 30
	}

	startDate := time.Now().AddDate(0, 0, -days)

	db := s.messageDao.GetDB(ctx)

	sql := `
		SELECT 
			DATE(created_at) as date,
			COUNT(*) as count
		FROM messages 
		WHERE (from_user = ? OR to_user = ?)
		AND created_at >= ?
		GROUP BY DATE(created_at)
		ORDER BY date
	`

	type TimelineData struct {
		Date  string `json:"date"`
		Count int    `json:"count"`
	}

	var timeline []TimelineData
	err := db.Raw(sql, userID, userID, startDate).Scan(&timeline)
	if err != nil {
		return nil, err
	}

	result := make(map[string]int)
	for _, item := range timeline {
		result[item.Date] = item.Count
	}

	return result, nil
}
