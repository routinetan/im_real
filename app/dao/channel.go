package dao

import (
	"context"

	"im-system/app/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
)

type ChannelDao struct{}

var ChannelDaoInstance = &ChannelDao{}

// 为了向后兼容，保留GroupDao别名
var GroupDaoInstance = ChannelDaoInstance

func (dao *ChannelDao) GetDB(ctx context.Context) gdb.DB {
	db, _ := gdb.Instance("default")
	return db
}

func (dao *ChannelDao) CreateChannel(ctx context.Context, req model.CreateChannelReq, ownerID uuid.UUID) (*model.Channel, error) {
	db := dao.GetDB(ctx)

	now := gtime.Now()
	channel := model.Channel{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		OwnerID:     ownerID,
		Type:        req.Type,
		MemberCount: 1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err := db.Model("channels").Data(channel).Insert()
	if err != nil {
		return nil, err
	}

	// 添加频道拥有者为成员
	ownerMember := model.ChannelMember{
		ID:        uuid.New(),
		ChannelID: channel.ID,
		UserID:    ownerID,
		Role:      model.ChannelMemberRoleOwner,
		JoinAt:    now,
	}

	_, err = db.Model("channel_members").Data(ownerMember).Insert()
	if err != nil {
		return nil, err
	}

	// 添加其他成员
	for _, userID := range req.MemberIDs {
		member := model.ChannelMember{
			ID:        uuid.New(),
			ChannelID: channel.ID,
			UserID:    userID,
			Role:      model.ChannelMemberRoleNormal,
			JoinAt:    now,
		}
		_, err = db.Model("channel_members").Data(member).Insert()
		if err != nil {
			return nil, err
		}
	}

	// 更新成员数量
	_, err = db.Model("channels").Where("id = ?", channel.ID).Data(map[string]interface{}{
		"member_count": len(req.MemberIDs) + 1,
	}).Update()

	return &channel, err
}

// 为了向后兼容，保留CreateGroup方法
func (dao *ChannelDao) CreateGroup(ctx context.Context, req model.CreateGroupReq, ownerID uuid.UUID) (*model.Group, error) {
	channel, err := dao.CreateChannel(ctx, req, ownerID)
	if err != nil {
		return nil, err
	}
	return (*model.Group)(channel), nil
}

func (dao *ChannelDao) GetChannelByID(ctx context.Context, id uuid.UUID) (*model.Channel, error) {
	db := dao.GetDB(ctx)
	var channel model.Channel

	err := db.Model("channels").Where("id = ?", id).Scan(&channel)
	if err != nil {
		return nil, err
	}

	return &channel, nil
}

func (dao *ChannelDao) GetChannelMembers(ctx context.Context, channelID uuid.UUID) ([]model.ChannelMember, error) {
	db := dao.GetDB(ctx)

	var members []model.ChannelMember
	err := db.Model("channel_members").Where("channel_id = ?", channelID).OrderAsc("join_at").Scan(&members)
	if err != nil {
		return nil, err
	}

	return members, nil
}

func (dao *ChannelDao) CheckUserInChannel(ctx context.Context, userID, channelID uuid.UUID) error {
	db := dao.GetDB(ctx)

	count, err := db.Model("channel_members").Where("channel_id = ? AND user_id = ?", channelID, userID).Count()
	if err != nil {
		return err
	}

	if count == 0 {
		return ErrUserNotInChannel
	}

	return nil
}

func (dao *ChannelDao) AddMember(ctx context.Context, channelID, userID uuid.UUID, role model.ChannelMemberRole) error {
	db := dao.GetDB(ctx)

	now := gtime.Now()
	member := model.ChannelMember{
		ID:        uuid.New(),
		ChannelID: channelID,
		UserID:    userID,
		Role:      role,
		JoinAt:    now,
	}

	_, err := db.Model("channel_members").Data(member).Insert()
	if err != nil {
		return err
	}

	// 更新成员数量
	_, err = db.Exec(ctx, "UPDATE channels SET member_count = member_count + 1 WHERE id = ?", channelID)
	return err
}

func (dao *ChannelDao) RemoveMember(ctx context.Context, channelID, userID uuid.UUID) error {
	db := dao.GetDB(ctx)

	_, err := db.Model("channel_members").Where("channel_id = ? AND user_id = ?", channelID, userID).Delete()
	if err != nil {
		return err
	}

	// 更新成员数量
	_, err = db.Exec(ctx, "UPDATE channels SET member_count = member_count - 1 WHERE id = ?", channelID)
	return err
}

func (dao *ChannelDao) UpdateMemberRole(ctx context.Context, channelID, userID uuid.UUID, role model.ChannelMemberRole) error {
	db := dao.GetDB(ctx)

	_, err := db.Model("channel_members").Where("channel_id = ? AND user_id = ?", channelID, userID).Data(map[string]interface{}{
		"role": role,
	}).Update()

	return err
}

func (dao *ChannelDao) GetUserChannels(ctx context.Context, userID uuid.UUID) ([]model.Channel, error) {
	db := dao.GetDB(ctx)

	sql := `
		SELECT c.* 
		FROM channels c 
		INNER JOIN channel_members cm ON c.id = cm.channel_id 
		WHERE cm.user_id = ?
		ORDER BY c.updated_at DESC
	`

	var channels []model.Channel
	err := db.Raw(sql, userID).Scan(&channels)
	if err != nil {
		return nil, err
	}

	return channels, nil
}

func (dao *ChannelDao) GetMemberCount(ctx context.Context, channelID uuid.UUID) (int, error) {
	db := dao.GetDB(ctx)

	count, err := db.Model("channel_members").Where("channel_id = ?", channelID).Count()
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (dao *ChannelDao) UpdateChannel(ctx context.Context, id uuid.UUID, data map[string]interface{}) error {
	db := dao.GetDB(ctx)

	data["updated_at"] = gtime.Now()
	_, err := db.Model("channels").Where("id = ?", id).Data(data).Update()
	return err
}

func (dao *ChannelDao) DeleteChannel(ctx context.Context, id uuid.UUID) error {
	db := dao.GetDB(ctx)

	_, err := db.Model("channels").Where("id = ?", id).Delete()
	return err
}

// 为了向后兼容，保留所有Group相关的方法别名
func (dao *ChannelDao) GetGroupByID(ctx context.Context, id uuid.UUID) (*model.Group, error) {
	channel, err := dao.GetChannelByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return (*model.Group)(channel), nil
}

func (dao *ChannelDao) GetGroupMembers(ctx context.Context, groupID uuid.UUID) ([]model.GroupMember, error) {
	members, err := dao.GetChannelMembers(ctx, groupID)
	if err != nil {
		return nil, err
	}
	// 类型转换
	result := make([]model.GroupMember, len(members))
	for i, member := range members {
		result[i] = model.GroupMember(member)
	}
	return result, nil
}

func (dao *ChannelDao) CheckUserInGroup(ctx context.Context, userID, groupID uuid.UUID) error {
	return dao.CheckUserInChannel(ctx, userID, groupID)
}

func (dao *ChannelDao) GetUserGroups(ctx context.Context, userID uuid.UUID) ([]model.Group, error) {
	channels, err := dao.GetUserChannels(ctx, userID)
	if err != nil {
		return nil, err
	}
	// 类型转换
	result := make([]model.Group, len(channels))
	for i, channel := range channels {
		result[i] = model.Group(channel)
	}
	return result, nil
}

func (dao *ChannelDao) UpdateGroup(ctx context.Context, id uuid.UUID, data map[string]interface{}) error {
	return dao.UpdateChannel(ctx, id, data)
}

func (dao *ChannelDao) DeleteGroup(ctx context.Context, id uuid.UUID) error {
	return dao.DeleteChannel(ctx, id)
}

type Error string

const (
	ErrUserNotInChannel Error = "用户不在频道中"
)

// 为了向后兼容
var ErrUserNotInGroup = ErrUserNotInChannel

func (e Error) Error() string {
	return string(e)
}
