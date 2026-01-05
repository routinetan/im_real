package service

import (
	"context"

	"im-system/app/dao"
	"im-system/app/model"
	"im-system/app/websocket"
	"im-system/protocol"

	"github.com/google/uuid"
)

type ChannelService struct {
	channelDao *dao.ChannelDao
	messageSvc *MessageService
	wsHandler  *websocket.WebSocketHandler
}

var ChannelServiceInstance = &ChannelService{
	channelDao: dao.ChannelDaoInstance,
}

// 为了向后兼容，保留GroupService别名
var GroupServiceInstance = ChannelServiceInstance

func (s *ChannelService) Init(messageSvc *MessageService, wsHandler *websocket.WebSocketHandler) {
	s.messageSvc = messageSvc
	s.wsHandler = wsHandler
}

func (s *ChannelService) CreateChannel(ctx context.Context, userID uuid.UUID, req model.CreateChannelReq) (*model.Channel, error) {
	channel, err := s.channelDao.CreateChannel(ctx, req, userID)
	if err != nil {
		return nil, err
	}

	s.notifyChannelCreated(channel)
	return channel, nil
}

func (s *ChannelService) GetChannelByID(ctx context.Context, id uuid.UUID) (*model.Channel, error) {
	return s.channelDao.GetChannelByID(ctx, id)
}

func (s *ChannelService) GetChannelMembers(ctx context.Context, channelID uuid.UUID) ([]model.ChannelMember, error) {
	return s.channelDao.GetChannelMembers(ctx, channelID)
}

func (s *ChannelService) AddMember(ctx context.Context, channelID, userID uuid.UUID) error {
	if err := s.checkChannelPermission(ctx, channelID, userID, "add_member"); err != nil {
		return err
	}

	if err := s.channelDao.AddMember(ctx, channelID, userID, model.ChannelMemberRoleNormal); err != nil {
		return err
	}

	s.notifyMemberAdded(channelID, userID)
	return nil
}

func (s *ChannelService) RemoveMember(ctx context.Context, channelID, userID uuid.UUID) error {
	if err := s.checkChannelPermission(ctx, channelID, userID, "remove_member"); err != nil {
		return err
	}

	if err := s.channelDao.RemoveMember(ctx, channelID, userID); err != nil {
		return err
	}

	s.notifyMemberRemoved(channelID, userID)
	return nil
}

func (s *ChannelService) LeaveChannel(ctx context.Context, channelID, userID uuid.UUID) error {
	if err := s.channelDao.RemoveMember(ctx, channelID, userID); err != nil {
		return err
	}

	s.notifyMemberRemoved(channelID, userID)
	return nil
}

func (s *ChannelService) UpdateMemberRole(ctx context.Context, channelID, userID uuid.UUID, newRole model.ChannelMemberRole) error {
	if err := s.checkChannelPermission(ctx, channelID, userID, "update_role"); err != nil {
		return err
	}

	if err := s.channelDao.UpdateMemberRole(ctx, channelID, userID, newRole); err != nil {
		return err
	}

	s.notifyMemberRoleUpdated(channelID, userID, newRole)
	return nil
}

func (s *ChannelService) GetUserChannels(ctx context.Context, userID uuid.UUID) ([]model.Channel, error) {
	return s.channelDao.GetUserChannels(ctx, userID)
}

// SyncChannelMembers 同步频道成员
func (s *ChannelService) SyncChannelMembers(ctx context.Context, channelID uuid.UUID) error {
	// 刷新缓存或更新成员列表
	// 这里可以添加具体的同步逻辑
	// 例如：刷新Redis缓存或更新成员关系

	return nil
}

func (s *ChannelService) SendChannelMessage(ctx context.Context, fromUserID uuid.UUID, channelID uuid.UUID, req model.SendMessageReq) (*model.Message, error) {
	if err := s.checkChannelPermission(ctx, channelID, fromUserID, "send_message"); err != nil {
		return nil, err
	}

	req.ToChannel = &channelID
	message, err := s.messageSvc.SendMessage(ctx, fromUserID, req)
	if err != nil {
		return nil, err
	}

	return message, nil
}

func (s *ChannelService) checkChannelPermission(ctx context.Context, channelID, userID uuid.UUID, action string) error {
	members, err := s.channelDao.GetChannelMembers(ctx, channelID)
	if err != nil {
		return err
	}

	var userMember *model.ChannelMember
	for _, member := range members {
		if member.UserID == userID {
			userMember = &member
			break
		}
	}

	if userMember == nil {
		return model.ErrNotChannelMember
	}

	switch action {
	case "add_member", "remove_member", "update_role":
		if userMember.Role != model.ChannelMemberRoleOwner && userMember.Role != model.ChannelMemberRoleAdmin {
			return model.ErrNoPermission
		}
	case "send_message":
		// 频道成员都可以发送消息
		return nil
	default:
		return model.ErrUnknownAction
	}

	return nil
}

func (s *ChannelService) notifyChannelCreated(channel *model.Channel) {
	if s.wsHandler == nil {
		return
	}

	members, _ := s.GetChannelMembers(nil, channel.ID)
	for _, member := range members {
		notification := &protocol.WSMessage{
			Type: protocol.MsgTypeStatus,
			Data: map[string]interface{}{
				"type":         "channel_created",
				"channel_id":   channel.ID,
				"channel_name": channel.Name,
				"message":      "您被邀请加入频道",
			},
		}

		s.wsHandler.SendMessageToUser(context.Background(), member.UserID, notification)
	}
}

func (s *ChannelService) notifyMemberAdded(channelID, userID uuid.UUID) {
	if s.wsHandler == nil {
		return
	}

	members, _ := s.GetChannelMembers(nil, channelID)
	for _, member := range members {
		notification := &protocol.WSMessage{
			Type: protocol.MsgTypeStatus,
			Data: map[string]interface{}{
				"type":       "member_added",
				"channel_id": channelID,
				"user_id":    userID,
				"message":    "有成员加入频道",
			},
		}

		s.wsHandler.SendMessageToUser(context.Background(), member.UserID, notification)
	}
}

func (s *ChannelService) notifyMemberRemoved(channelID, userID uuid.UUID) {
	if s.wsHandler == nil {
		return
	}

	members, _ := s.GetChannelMembers(nil, channelID)
	for _, member := range members {
		notification := &protocol.WSMessage{
			Type: protocol.MsgTypeStatus,
			Data: map[string]interface{}{
				"type":       "member_removed",
				"channel_id": channelID,
				"user_id":    userID,
				"message":    "有成员离开频道",
			},
		}

		s.wsHandler.SendMessageToUser(context.Background(), member.UserID, notification)
	}
}

func (s *ChannelService) notifyMemberRoleUpdated(channelID, userID uuid.UUID, newRole model.ChannelMemberRole) {
	if s.wsHandler == nil {
		return
	}

	members, _ := s.GetChannelMembers(nil, channelID)
	for _, member := range members {
		notification := &protocol.WSMessage{
			Type: protocol.MsgTypeStatus,
			Data: map[string]interface{}{
				"type":       "member_role_updated",
				"channel_id": channelID,
				"user_id":    userID,
				"new_role":   newRole,
				"message":    "频道成员角色已更新",
			},
		}

		s.wsHandler.SendMessageToUser(context.Background(), member.UserID, notification)
	}
}

func (s *ChannelService) GetChannelMemberCount(ctx context.Context, channelID uuid.UUID) (int, error) {
	return s.channelDao.GetMemberCount(ctx, channelID)
}

func (s *ChannelService) UpdateChannelInfo(ctx context.Context, id uuid.UUID, data map[string]interface{}) error {
	return s.channelDao.UpdateChannel(ctx, id, data)
}

func (s *ChannelService) DeleteChannel(ctx context.Context, id uuid.UUID) error {
	return s.channelDao.DeleteChannel(ctx, id)
}

// 为了向后兼容，保留所有Group相关的方法别名
func (s *ChannelService) CreateGroup(ctx context.Context, userID uuid.UUID, req model.CreateGroupReq) (*model.Group, error) {
	channel, err := s.CreateChannel(ctx, userID, req)
	if err != nil {
		return nil, err
	}
	return (*model.Group)(channel), nil
}

func (s *ChannelService) GetGroupByID(ctx context.Context, id uuid.UUID) (*model.Group, error) {
	channel, err := s.GetChannelByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return (*model.Group)(channel), nil
}

func (s *ChannelService) GetGroupMembers(ctx context.Context, groupID uuid.UUID) ([]model.GroupMember, error) {
	members, err := s.GetChannelMembers(ctx, groupID)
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

func (s *ChannelService) AddMemberToGroup(ctx context.Context, groupID, userID uuid.UUID) error {
	return s.AddMember(ctx, groupID, userID)
}

func (s *ChannelService) RemoveMemberFromGroup(ctx context.Context, groupID, userID uuid.UUID) error {
	return s.RemoveMember(ctx, groupID, userID)
}

func (s *ChannelService) LeaveGroup(ctx context.Context, groupID, userID uuid.UUID) error {
	return s.LeaveChannel(ctx, groupID, userID)
}

func (s *ChannelService) UpdateMemberRoleInGroup(ctx context.Context, groupID, userID uuid.UUID, newRole model.GroupMemberRole) error {
	return s.UpdateMemberRole(ctx, groupID, userID, model.ChannelMemberRole(newRole))
}

func (s *ChannelService) GetUserGroups(ctx context.Context, userID uuid.UUID) ([]model.Group, error) {
	channels, err := s.GetUserChannels(ctx, userID)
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

func (s *ChannelService) SendGroupMessage(ctx context.Context, fromUserID uuid.UUID, groupID uuid.UUID, req model.SendMessageReq) (*model.Message, error) {
	return s.SendChannelMessage(ctx, fromUserID, groupID, req)
}

func (s *ChannelService) GetGroupMemberCount(ctx context.Context, groupID uuid.UUID) (int, error) {
	return s.GetChannelMemberCount(ctx, groupID)
}

func (s *ChannelService) UpdateGroupInfo(ctx context.Context, id uuid.UUID, data map[string]interface{}) error {
	return s.UpdateChannelInfo(ctx, id, data)
}

func (s *ChannelService) DeleteGroup(ctx context.Context, id uuid.UUID) error {
	return s.DeleteChannel(ctx, id)
}
