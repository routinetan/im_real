package controller

import (
	"im-system/app/internal/auth"
	"im-system/app/model"
	"im-system/app/service"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"
)

// ContactController 联系人控制器
type ContactController struct{}

var ContactControllerInstance = &ContactController{}

// 添加联系人
func (c *ContactController) AddContact(r *ghttp.Request) {
	var req model.CreateContactReq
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

	contact, err := service.ContactServiceInstance.AddContact(ctx, userID, req)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "添加联系人失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "添加联系人成功",
		Data:    contact,
	})
}

// 删除联系人
func (c *ContactController) RemoveContact(r *ghttp.Request) {
	contactIDStr := r.Get("contact_id").String()
	if contactIDStr == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "联系人ID不能为空",
			Data:    nil,
		})
		return
	}

	contactID, err := uuid.Parse(contactIDStr)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "无效的联系人ID",
			Data:    nil,
		})
		return
	}

	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	err = service.ContactServiceInstance.RemoveContact(ctx, userID, contactID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "删除联系人失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "删除联系人成功",
		Data:    nil,
	})
}

// 更新联系人
func (c *ContactController) UpdateContact(r *ghttp.Request) {
	contactIDStr := r.Get("contact_id").String()
	if contactIDStr == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "联系人ID不能为空",
			Data:    nil,
		})
		return
	}

	contactID, err := uuid.Parse(contactIDStr)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "无效的联系人ID",
			Data:    nil,
		})
		return
	}

	var req model.UpdateContactReq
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

	contact, err := service.ContactServiceInstance.UpdateContact(ctx, userID, contactID, req)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "更新联系人失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "更新联系人成功",
		Data:    contact,
	})
}

// 获取联系人
func (c *ContactController) GetContact(r *ghttp.Request) {
	contactIDStr := r.Get("contact_id").String()
	if contactIDStr == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "联系人ID不能为空",
			Data:    nil,
		})
		return
	}

	contactID, err := uuid.Parse(contactIDStr)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "无效的联系人ID",
			Data:    nil,
		})
		return
	}

	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	contact, err := service.ContactServiceInstance.GetContact(ctx, userID, contactID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "获取联系人失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取联系人成功",
		Data:    contact,
	})
}

// 获取用户的所有联系人
func (c *ContactController) GetUserContacts(r *ghttp.Request) {
	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	contacts, err := service.ContactServiceInstance.GetUserContacts(ctx, userID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "获取联系人列表失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取联系人列表成功",
		Data:    contacts,
	})
}

// 获取分组的联系人
func (c *ContactController) GetContactsByGroup(r *ghttp.Request) {
	group := r.Get("group").String()
	if group == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "分组名称不能为空",
			Data:    nil,
		})
		return
	}

	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	contacts, err := service.ContactServiceInstance.GetContactsByGroup(ctx, userID, group)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "获取分组联系人失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取分组联系人成功",
		Data:    contacts,
	})
}

// 创建联系人分组
func (c *ContactController) CreateContactGroup(r *ghttp.Request) {
	var req model.CreateContactGroupReq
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

	group, err := service.ContactServiceInstance.CreateContactGroup(ctx, userID, req)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "创建联系人分组失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "创建联系人分组成功",
		Data:    group,
	})
}

// 获取用户的联系人分组
func (c *ContactController) GetUserContactGroups(r *ghttp.Request) {
	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	groups, err := service.ContactServiceInstance.GetUserContactGroups(ctx, userID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "获取联系人分组失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取联系人分组成功",
		Data:    groups,
	})
}

// 更新联系人分组
func (c *ContactController) UpdateContactGroup(r *ghttp.Request) {
	groupIDStr := r.Get("group_id").String()
	if groupIDStr == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "分组ID不能为空",
			Data:    nil,
		})
		return
	}

	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "无效的分组ID",
			Data:    nil,
		})
		return
	}

	var req struct {
		Name string `json:"name"`
		Sort int    `json:"sort"`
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
	userID := auth.GetUserID(ctx)

	err = service.ContactServiceInstance.UpdateContactGroup(ctx, userID, groupID, req.Name, req.Sort)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "更新联系人分组失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "更新联系人分组成功",
		Data:    nil,
	})
}

// 删除联系人分组
func (c *ContactController) DeleteContactGroup(r *ghttp.Request) {
	groupIDStr := r.Get("group_id").String()
	if groupIDStr == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "分组ID不能为空",
			Data:    nil,
		})
		return
	}

	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "无效的分组ID",
			Data:    nil,
		})
		return
	}

	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	err = service.ContactServiceInstance.DeleteContactGroup(ctx, userID, groupID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "删除联系人分组失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "删除联系人分组成功",
		Data:    nil,
	})
}