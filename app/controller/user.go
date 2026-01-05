package controller

import (
	"im-system/app/internal/auth"
	"im-system/app/model"
	"im-system/app/service"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"
)

type UserController struct{}

var UserControllerInstance = &UserController{}

func (c *UserController) Register(r *ghttp.Request) {
	var req model.UserRegisterReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
			Data:    nil,
		})
		return
	}

	ctx := r.Context()
	user, err := service.UserServiceIntance.Register(ctx, req)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "注册成功",
		Data:    user,
	})
}

func (c *UserController) Login(r *ghttp.Request) {
	var req model.UserLoginReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
			Data:    nil,
		})
		return
	}

	ctx := r.Context()
	result, err := service.UserServiceIntance.Login(ctx, req)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    401,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "登录成功",
		Data:    result,
	})
}

func (c *UserController) Logout(r *ghttp.Request) {
	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	err := service.UserServiceIntance.Logout(ctx, userID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "登出失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "登出成功",
		Data:    nil,
	})
}

func (c *UserController) GetProfile(r *ghttp.Request) {
	ctx := r.Context()
	userID := auth.GetUserID(ctx)

	user, err := service.UserServiceIntance.GetUserByID(ctx, userID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    404,
			Message: "用户不存在",
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取成功",
		Data:    user,
	})
}

func (c *UserController) UpdateProfile(r *ghttp.Request) {
	var req model.UserUpdateReq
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

	err := service.UserServiceIntance.UpdateUser(ctx, userID, req)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "登出失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "更新成功",
		Data:    nil,
	})
}

func (c *UserController) GetUserList(r *ghttp.Request) {
	page := r.Get("page").Int()
	if page <= 0 {
		page = 1
	}

	pageSize := r.Get("page_size").Int()
	if pageSize <= 0 {
		pageSize = 20
	}

	if pageSize > 100 {
		pageSize = 100
	}

	keyword := r.Get("keyword").String()

	ctx := r.Context()

	// 调用用户服务获取用户列表
	users, total, err := service.UserServiceIntance.GetUserList(ctx, page, pageSize, keyword)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    500,
			Message: "获取用户列表失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取成功",
		Data: map[string]interface{}{
			"users": users,
			"total": total,
			"page":  page,
			"size":  pageSize,
		},
	})
}

func (c *UserController) GetUserByID(r *ghttp.Request) {
	userIDStr := r.Get("id").String()
	if userIDStr == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "用户ID不能为空",
			Data:    nil,
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    400,
			Message: "无效的用户ID格式",
			Data:    nil,
		})
		return
	}

	ctx := r.Context()
	user, err := service.UserServiceIntance.GetUserByID(ctx, userID)
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    404,
			Message: "用户不存在",
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(ghttp.DefaultHandlerResponse{
		Code:    200,
		Message: "获取成功",
		Data:    user,
	})
}
