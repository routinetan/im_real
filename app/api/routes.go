package api

import (
	"im-system/app/controller"
	"im-system/app/internal/auth"
	"im-system/app/service"
	"im-system/app/websocket"

	"github.com/gogf/gf/v2/frame/gins"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
)

// 服务类型枚举
type ServiceType string

const (
	BusinessService  ServiceType = "business"
	WebSocketService ServiceType = "websocket"
)

func CreateServer(logger *glog.Logger, serviceType ServiceType) *ghttp.Server {
	s := gins.Server()
	s.SetName("IM System " + string(serviceType) + " Service")

	// 设置服务端口
	if serviceType == BusinessService {
		s.SetPort(8080)
	} else if serviceType == WebSocketService {
		s.SetPort(8081)
	}

	return s
}

func RegisterRoutes(s *ghttp.Server, wsHandler *websocket.WebSocketHandler, logger *glog.Logger) {
	s.Use(ghttp.MiddlewareCORS)

	authMiddleware := auth.NewAuthMiddleware(service.UserServiceIntance.GetJWTManager())

	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(ghttp.MiddlewareHandlerResponse)

		// 公开API - 不需要认证
		group.POST("/auth/register", controller.UserControllerInstance.Register)
		group.POST("/auth/login", controller.UserControllerInstance.Login)

		// 需要认证的API
		group.POST("/auth/logout", authMiddleware.AuthRequired, controller.UserControllerInstance.Logout)

		group.GET("/auth/profile", authMiddleware.AuthRequired, controller.UserControllerInstance.GetProfile)
		group.PUT("/auth/profile", authMiddleware.AuthRequired, controller.UserControllerInstance.UpdateProfile)
		group.GET("/users", authMiddleware.AuthRequired, controller.UserControllerInstance.GetUserList)
		group.GET("/users/:id", authMiddleware.AuthRequired, controller.UserControllerInstance.GetUserByID)

		group.POST("/messages", authMiddleware.AuthRequired, controller.MessageControllerInstance.SendMessage)
		group.GET("/messages/history", authMiddleware.AuthRequired, controller.MessageControllerInstance.GetMessageHistory)
		group.PUT("/messages/:id/read", authMiddleware.AuthRequired, controller.MessageControllerInstance.MarkAsRead)
		group.GET("/messages/unread-count", authMiddleware.AuthRequired, controller.MessageControllerInstance.GetUnreadCount)
		group.GET("/conversations", authMiddleware.AuthRequired, controller.MessageControllerInstance.GetConversationList)

		// 频道相关API
		group.POST("/channels", authMiddleware.AuthRequired, controller.ChannelControllerInstance.CreateChannel)
		group.GET("/channels", authMiddleware.AuthRequired, controller.ChannelControllerInstance.GetUserChannels)
		group.GET("/channels/:channel_id", authMiddleware.AuthRequired, controller.ChannelControllerInstance.GetChannelInfo)
		group.GET("/channels/:channel_id/members", authMiddleware.AuthRequired, controller.ChannelControllerInstance.GetChannelMembers)
		group.POST("/channels/:channel_id/members", authMiddleware.AuthRequired, controller.ChannelControllerInstance.AddMember)
		group.DELETE("/channels/:channel_id/members/:user_id", authMiddleware.AuthRequired, controller.ChannelControllerInstance.RemoveMember)
		group.POST("/channels/:channel_id/leave", authMiddleware.AuthRequired, controller.ChannelControllerInstance.LeaveChannel)
		group.PUT("/channels/:channel_id/members/:user_id/role", authMiddleware.AuthRequired, controller.ChannelControllerInstance.UpdateMemberRole)
		group.POST("/channels/:channel_id/messages", authMiddleware.AuthRequired, controller.ChannelControllerInstance.SendChannelMessage)

		// 通讯录相关API
		group.GET("/contacts", authMiddleware.AuthRequired, controller.ContactControllerInstance.GetUserContacts)
		group.GET("/contacts/:contact_id", authMiddleware.AuthRequired, controller.ContactControllerInstance.GetContact)
		group.POST("/contacts", authMiddleware.AuthRequired, controller.ContactControllerInstance.AddContact)
		group.PUT("/contacts/:contact_id", authMiddleware.AuthRequired, controller.ContactControllerInstance.UpdateContact)
		group.DELETE("/contacts/:contact_id", authMiddleware.AuthRequired, controller.ContactControllerInstance.RemoveContact)
		group.GET("/contacts/groups", authMiddleware.AuthRequired, controller.ContactControllerInstance.GetUserContactGroups)
		group.GET("/contacts/groups/:group_id", authMiddleware.AuthRequired, controller.ContactControllerInstance.GetContactsByGroup)
		group.POST("/contacts/groups", authMiddleware.AuthRequired, controller.ContactControllerInstance.CreateContactGroup)
		group.PUT("/contacts/groups/:group_id", authMiddleware.AuthRequired, controller.ContactControllerInstance.UpdateContactGroup)
		group.DELETE("/contacts/groups/:group_id", authMiddleware.AuthRequired, controller.ContactControllerInstance.DeleteContactGroup)

		// 内部API - 用于服务间通信
		s.Group("/internal", func(internalGroup *ghttp.RouterGroup) {
			// 这些接口不需要认证，但可以添加其他安全措施
			// 如IP白名单、签名验证等

			// 用户状态变更通知
			// 注意：实际生产环境中应添加更严格的认证
			// 如API密钥、IP白名单或签名验证
			//
			// 目前仅为演示目的，这些接口是公开的
			// 内部WebSocket服务可以调用这些接口更新用户状态
			// 并获取用户频道信息
			//
			// 这不是生产级的安全实现，生产环境中应当添加更严格的验证机制
			//
			// 以下是WebSocket服务可以调用的接口:
			// POST /api/v1/internal/user-status
			// GET /api/v1/internal/user-channels
			//
			// 这些接口的具体实现在business-service/main.go中
			//
			// WebSocket服务可以使用以下URL调用:
			// http://business-service-host:8080/api/v1/internal/user-status
			// http://business-service-host:8080/api/v1/internal/user-channels
			//
			// 其中business-service-host是业务服务的主机名或IP地址
			//
			// WebSocket服务中的RPC客户端会使用配置中的businessURL
			// 来构建这些调用
		})
	})

	// WebSocket路由 - 只在WebSocket服务中注册
	if wsHandler != nil {
		s.Group("/ws", func(group *ghttp.RouterGroup) {
			group.GET("/", wsHandler.HandleConnection)
		})
	}
}
