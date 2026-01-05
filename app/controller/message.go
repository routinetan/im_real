package controller

import (
	"im-system/app/internal/auth"
	"im-system/app/model"
	"im-system/app/service"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"
)

type MessageController struct{}

var MessageControllerInstance = &MessageController{}

func (c *MessageController) SendMessage(r *ghttp.Request) {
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
	userID := auth.GetUserID(ctx)

	message, err := service.MessageServiceInstance.SendMessage(ctx, userID, req)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "发送失败: " + err.Error(),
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

func (c *MessageController) GetMessageHistory(r *ghttp.Request) {
	var req model.MessageHistoryReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if req.Limit == 0 {
		req.Limit = 20
	}

	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	result, err := service.MessageServiceInstance.GetMessageHistory(ctx, userID, req)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "获取历史消息失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取成功",
		Data:    result,
	})
}

func (c *MessageController) MarkAsRead(r *ghttp.Request) {
	messageIDStr := r.Get("message_id").String()
	if messageIDStr == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "消息ID不能为空",
			Data:    nil,
		})
		return
	}

	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	// 解析消息ID
	messageID, err := uuid.Parse(messageIDStr)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "无效的消息ID格式",
			Data:    nil,
		})
		return
	}

	err = service.MessageServiceInstance.MarkAsRead(ctx, userID, messageID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "标记已读失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "标记已读成功",
		Data:    nil,
	})
}

func (c *MessageController) GetUnreadCount(r *ghttp.Request) {
	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	count, err := service.MessageServiceInstance.GetUnreadCount(ctx, userID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "获取未读消息数量失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取成功",
		Data: map[string]interface{}{
			"count": count,
		},
	})
}

func (c *MessageController) GetConversationList(r *ghttp.Request) {
	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	conversations, err := service.MessageServiceInstance.GetConversationList(ctx, userID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "获取会话列表失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取成功",
		Data: map[string]interface{}{
			"conversations": conversations,
		},
	})
}
