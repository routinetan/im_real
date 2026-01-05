package controller

import (
	"im-system/app/internal/auth"
	"im-system/app/model"
	"im-system/app/service"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"
)

type ChannelController struct{}

var ChannelControllerInstance = &ChannelController{}

func (c *ChannelController) CreateChannel(r *ghttp.Request) {
	var req model.CreateChannelReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
			Data:    nil,
		})
		return
	}

	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	channel, err := service.ChannelServiceInstance.CreateChannel(ctx, userID, req)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "创建频道失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "创建频道成功",
		Data:    channel,
	})
}

func (c *ChannelController) GetChannelInfo(r *ghttp.Request) {
	channelIDStr := r.Get("channel_id").String()
	if channelIDStr == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "频道ID不能为空",
			Data:    nil,
		})
		return
	}

	ctx := r.Context()

	// 解析频道ID
	channelID, err := uuid.Parse(channelIDStr)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "无效的频道ID格式",
			Data:    nil,
		})
		return
	}

	channel, err := service.ChannelServiceInstance.GetChannelByID(ctx, channelID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "获取频道信息失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取成功",
		Data:    channel,
	})
}

func (c *ChannelController) GetChannelMembers(r *ghttp.Request) {
	channelIDStr := r.Get("channel_id").String()
	if channelIDStr == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "频道ID不能为空",
			Data:    nil,
		})
		return
	}

	ctx := r.Context()

	// 解析频道ID
	channelID, err := uuid.Parse(channelIDStr)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "无效的频道ID格式",
			Data:    nil,
		})
		return
	}

	members, err := service.ChannelServiceInstance.GetChannelMembers(ctx, channelID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "获取频道成员失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取成功",
		Data: map[string]interface{}{
			"members": members,
		},
	})
}

func (c *ChannelController) AddMember(r *ghttp.Request) {
	var req struct {
		ChannelID uuid.UUID `json:"channel_id"`
		UserID    uuid.UUID `json:"user_id"`
	}

	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
			Data:    nil,
		})
		return
	}

	ctx := r.Context()

	err := service.ChannelServiceInstance.AddMember(ctx, req.ChannelID, req.UserID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "添加成员失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "添加成员成功",
		Data:    nil,
	})
}

func (c *ChannelController) RemoveMember(r *ghttp.Request) {
	var req struct {
		ChannelID uuid.UUID `json:"channel_id"`
		UserID    uuid.UUID `json:"user_id"`
	}

	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
			Data:    nil,
		})
		return
	}

	ctx := r.Context()

	err := service.ChannelServiceInstance.RemoveMember(ctx, req.ChannelID, req.UserID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "移除成员失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "移除成员成功",
		Data:    nil,
	})
}

func (c *ChannelController) LeaveChannel(r *ghttp.Request) {
	channelIDStr := r.Get("channel_id").String()
	if channelIDStr == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "频道ID不能为空",
			Data:    nil,
		})
		return
	}

	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	// 解析频道ID
	channelID, err := uuid.Parse(channelIDStr)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "无效的频道ID格式",
			Data:    nil,
		})
		return
	}

	err = service.ChannelServiceInstance.LeaveChannel(ctx, channelID, userID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "离开频道失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "离开频道成功",
		Data:    nil,
	})
}

func (c *ChannelController) GetUserChannels(r *ghttp.Request) {
	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	channels, err := service.ChannelServiceInstance.GetUserChannels(ctx, userID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "获取用户频道失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取成功",
		Data: map[string]interface{}{
			"channels": channels,
		},
	})
}

func (c *ChannelController) SendChannelMessage(r *ghttp.Request) {
	channelIDStr := r.Get("channel_id").String()
	if channelIDStr == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "频道ID不能为空",
			Data:    nil,
		})
		return
	}

	var req model.SendMessageReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
			Data:    nil,
		})
		return
	}

	ctx := r.Context()
	fromUserID := auth.GetUserID(ctx)

	// 解析频道ID
	channelID, err := uuid.Parse(channelIDStr)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "无效的频道ID格式",
			Data:    nil,
		})
		return
	}

	message, err := service.ChannelServiceInstance.SendChannelMessage(ctx, fromUserID, channelID, req)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "发送频道消息失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "发送成功",
		Data:    message,
	})
}

func (c *ChannelController) UpdateMemberRole(r *ghttp.Request) {
	var req struct {
		ChannelID uuid.UUID               `json:"channel_id"`
		UserID    uuid.UUID               `json:"user_id"`
		NewRole   model.ChannelMemberRole `json:"new_role"`
	}

	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
			Data:    nil,
		})
		return
	}

	ctx := r.Context()

	err := service.ChannelServiceInstance.UpdateMemberRole(ctx, req.ChannelID, req.UserID, req.NewRole)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "更新成员角色失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "更新成员角色成功",
		Data:    nil,
	})
}

// 为了向后兼容，保留群组相关的API方法
func (c *ChannelController) CreateGroup(r *ghttp.Request) {
	// 直接调用CreateChannel
	c.CreateChannel(r)
}

func (c *ChannelController) GetGroupInfo(r *ghttp.Request) {
	// 直接调用GetChannelInfo
	c.GetChannelInfo(r)
}

func (c *ChannelController) GetGroupMembers(r *ghttp.Request) {
	// 直接调用GetChannelMembers
	c.GetChannelMembers(r)
}

func (c *ChannelController) AddMemberToGroup(r *ghttp.Request) {
	// 直接调用AddMember
	c.AddMember(r)
}

func (c *ChannelController) RemoveMemberFromGroup(r *ghttp.Request) {
	// 直接调用RemoveMember
	c.RemoveMember(r)
}

func (c *ChannelController) LeaveGroup(r *ghttp.Request) {
	// 直接调用LeaveChannel
	c.LeaveChannel(r)
}

func (c *ChannelController) GetUserGroups(r *ghttp.Request) {
	// 直接调用GetUserChannels
	c.GetUserChannels(r)
}

func (c *ChannelController) SendGroupMessage(r *ghttp.Request) {
	// 直接调用SendChannelMessage
	c.SendChannelMessage(r)
}
