package dao

import (
	"context"
	"strings"
	"time"

	"im-system/app/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
)

type MessageDao struct{}

var MessageDaoInstance = &MessageDao{}

func (dao *MessageDao) GetDB(ctx context.Context) gdb.DB {
	db, _ := gdb.Instance("default")
	return db
}

func (dao *MessageDao) CreateMessage(ctx context.Context, message *model.Message) error {
	db := dao.GetDB(ctx)

	now := gtime.Now()
	message.CreatedAt = now

	_, err := db.Model("messages").Data(message).Insert()
	return err
}

func (dao *MessageDao) GetMessageByID(ctx context.Context, id uuid.UUID) (*model.Message, error) {
	db := dao.GetDB(ctx)
	var message model.Message

	err := db.Model("messages").Where("id = ?", id).Scan(&message)
	if err != nil {
		return nil, err
	}

	return &message, nil
}

func (dao *MessageDao) GetUserMessages(ctx context.Context, userID uuid.UUID, withUserID uuid.UUID, limit int, beforeID uuid.UUID) ([]model.Message, error) {
	db := dao.GetDB(ctx)

	var conditions []string
	var params []interface{}

	// 条件：用户A发送且用户B接收，或用户B发送且用户A接收
	conditions = append(conditions, "((from_user = ? AND to_user = ?) OR (from_user = ? AND to_user = ?))")
	params = append(params, userID, withUserID, withUserID, userID)

	if beforeID != uuid.Nil {
		conditions = append(conditions, "id < ?")
		params = append(params, beforeID)
	}

	whereClause := "(" + strings.Join(conditions, " AND ") + ")"
	query := db.Model("messages").Where(whereClause, params...)

	if limit > 0 {
		query = query.Limit(limit)
	}

	var messages []model.Message
	err := query.OrderDesc("created_at").Scan(&messages)
	if err != nil {
		return nil, err
	}

	return messages, nil
}

func (dao *MessageDao) GetChannelMessages(ctx context.Context, channelID uuid.UUID, limit int, beforeID uuid.UUID) ([]model.Message, error) {
	db := dao.GetDB(ctx)

	var conditions []string
	var params []interface{}

	conditions = append(conditions, "to_channel = ?")
	params = append(params, channelID)

	if beforeID != uuid.Nil {
		conditions = append(conditions, "id < ?")
		params = append(params, beforeID)
	}

	whereClause := "(" + strings.Join(conditions, " AND ") + ")"
	query := db.Model("messages").Where(whereClause, params...)

	if limit > 0 {
		query = query.Limit(limit)
	}

	var messages []model.Message
	err := query.OrderDesc("created_at").Scan(&messages)
	if err != nil {
		return nil, err
	}

	return messages, nil
}

func (dao *MessageDao) UpdateMessageStatus(ctx context.Context, id uuid.UUID, status model.MessageStatus) error {
	db := dao.GetDB(ctx)

	data := map[string]interface{}{
		"status": status,
	}

	if status == model.MessageStatusRead {
		data["read_at"] = gtime.Now()
	}

	_, err := db.Model("messages").Where("id = ?", id).Data(data).Update()
	return err
}

func (dao *MessageDao) GetUnreadMessageCount(ctx context.Context, userID uuid.UUID) (int, error) {
	db := dao.GetDB(ctx)

	count, err := db.Model("messages").Where("to_user = ? AND status < ?", userID, model.MessageStatusRead).Count()
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (dao *MessageDao) MarkMessagesAsRead(ctx context.Context, userID uuid.UUID, withUserID uuid.UUID) error {
	db := dao.GetDB(ctx)

	_, err := db.Model("messages").Where("from_user = ? AND to_user = ?", withUserID, userID).Data(map[string]interface{}{
		"status":  model.MessageStatusRead,
		"read_at": time.Now(),
	}).Update()

	return err
}

func (dao *MessageDao) GetConversationList(ctx context.Context, userID uuid.UUID) ([]map[string]interface{}, error) {
	db := dao.GetDB(ctx)

	sql := `
		SELECT 
			CASE 
				WHEN from_user = ? THEN to_user
				ELSE from_user
			END as other_user_id,
			MAX(created_at) as last_message_time,
			COUNT(CASE WHEN to_user = ? AND status < ? THEN 1 END) as unread_count,
			(SELECT content FROM messages m2 
			 WHERE ((m2.from_user = ? AND m2.to_user = CASE WHEN from_user = ? THEN to_user ELSE from_user END) 
			        OR (m2.from_user = CASE WHEN from_user = ? THEN to_user ELSE from_user END AND m2.to_user = ?))
			 ORDER BY m2.created_at DESC LIMIT 1) as last_message
		FROM messages 
		WHERE (from_user = ? OR to_user = ?)
		GROUP BY other_user_id
		ORDER BY last_message_time DESC
	`

	var results []map[string]interface{}
	err := db.Raw(sql, userID, userID, model.MessageStatusRead, userID, userID, userID, userID, userID, userID).Scan(&results)
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (dao *MessageDao) DeleteMessage(ctx context.Context, id uuid.UUID) error {
	db := dao.GetDB(ctx)
	_, err := db.Model("messages").Where("id = ?", id).Delete()
	return err
}

func (dao *MessageDao) GetMessagesByStatus(ctx context.Context, status model.MessageStatus, limit int) ([]model.Message, error) {
	db := dao.GetDB(ctx)

	var messages []model.Message
	err := db.Model("messages").Where("status = ?", status).Limit(limit).OrderAsc("created_at").Scan(&messages)
	if err != nil {
		return nil, err
	}

	return messages, nil
}
