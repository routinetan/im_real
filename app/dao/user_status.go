package dao

import (
	"context"
	"time"

	"im-system/app/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
)

type UserStatusDao struct{}

var UserStatusDaoInstance = &UserStatusDao{}

func (dao *UserStatusDao) GetDB(ctx context.Context) gdb.DB {
	db, _ := gdb.Instance("default")
	return db
}

func (dao *UserStatusDao) SetUserOnline(ctx context.Context, userID uuid.UUID, connectionID, deviceType string) error {
	db := dao.GetDB(ctx)

	now := gtime.Now()

	// 删除旧的在线记录
	_, err := db.Model("user_online_status").Where("user_id = ?", userID).Delete()
	if err != nil {
		return err
	}

	// 创建新的在线记录
	status := model.UserOnlineStatus{
		ID:           uuid.New(),
		UserID:       userID,
		ConnectionID: connectionID,
		DeviceType:   deviceType,
		LastSeenAt:   now,
		CreatedAt:    now,
	}

	_, err = db.Model("user_online_status").Data(status).Insert()
	return err
}

func (dao *UserStatusDao) SetUserOffline(ctx context.Context, userID uuid.UUID) error {
	db := dao.GetDB(ctx)

	_, err := db.Model("user_online_status").Where("user_id = ?", userID).Delete()
	return err
}

func (dao *UserStatusDao) UpdateUserLastSeen(ctx context.Context, userID uuid.UUID) error {
	db := dao.GetDB(ctx)

	_, err := db.Model("user_online_status").Where("user_id = ?", userID).Data(map[string]interface{}{
		"last_seen_at": gtime.Now(),
	}).Update()
	return err
}

func (dao *UserStatusDao) GetUserOnlineStatus(ctx context.Context, userID uuid.UUID) (*model.UserOnlineStatus, error) {
	db := dao.GetDB(ctx)
	var status model.UserOnlineStatus

	err := db.Model("user_online_status").Where("user_id = ?", userID).Scan(&status)
	if err != nil {
		return nil, err
	}

	return &status, nil
}

func (dao *UserStatusDao) GetOnlineUsers(ctx context.Context) ([]model.UserOnlineStatus, error) {
	db := dao.GetDB(ctx)

	var statuses []model.UserOnlineStatus
	err := db.Model("user_online_status").OrderDesc("last_seen_at").Scan(&statuses)
	if err != nil {
		return nil, err
	}

	return statuses, nil
}

func (dao *UserStatusDao) IsUserOnline(ctx context.Context, userID uuid.UUID) (bool, error) {
	db := dao.GetDB(ctx)

	count, err := db.Model("user_online_status").Where("user_id = ?", userID).Count()
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (dao *UserStatusDao) GetUserDeviceInfo(ctx context.Context, userID uuid.UUID) (*model.UserOnlineStatus, error) {
	return dao.GetUserOnlineStatus(ctx, userID)
}

func (dao *UserStatusDao) CleanExpiredSessions(ctx context.Context, expireMinutes int) error {
	db := dao.GetDB(ctx)

	expireTime := gtime.Now().Add(-time.Duration(expireMinutes) * time.Minute)

	_, err := db.Model("user_online_status").Where("last_seen_at < ?", expireTime).Delete()
	return err
}

func (dao *UserStatusDao) GetOnlineCount(ctx context.Context) (int, error) {
	db := dao.GetDB(ctx)

	count, err := db.Model("user_online_status").Count()
	if err != nil {
		return 0, err
	}

	return count, nil
}
