package main

import (
	"context"
	"fmt"
	"time"

	"im-system/app/api"
	"im-system/app/config"
	"im-system/app/dao"
	"im-system/app/model"
	"im-system/app/rpc"
	"im-system/app/service"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

const version = "1.0.0"

func main() {
	// 创建根命令
	rootCmd := &cobra.Command{
		Use:   "business",
		Short: "IM System Business Service",
		Long:  `IM System Business Service - HTTP API Service for authentication, channels, and contacts`,
		Run: func(cmd *cobra.Command, args []string) {
			printBanner()

			ctx := gctx.New()

			// 初始化日志
			logger, err := config.InitLog()
			if err != nil {
				panic("Failed to initialize logger: " + err.Error())
			}
			logger.Info(ctx, "Starting Business service...")

			// 初始化数据库
			if err := config.InitDatabase(ctx); err != nil {
				logger.Error(ctx, "Failed to initialize database: "+err.Error())
				panic(err)
			}
			logger.Info(ctx, "Database initialized successfully")

			// 初始化Redis
			redisClient, err := config.InitRedis()
			if err != nil {
				logger.Warning(ctx, "Redis initialization failed: "+err.Error())
			} else {
				logger.Info(ctx, "Redis initialized successfully")
			}

			// 初始化缓存服务
			if redisClient != nil {
				config.InitCache(redisClient, logger)
				service.CacheServiceInstance.Init(redisClient, logger)
			} else {
				service.CacheServiceInstance.Init(nil, logger)
			}

			// 初始化DAO层
			dao.InitDAOs(ctx, logger)

			// 初始化用户服务
			if err := service.UserServiceIntance.Init(); err != nil {
				logger.Error(ctx, "Failed to initialize user service: "+err.Error())
				panic(err)
			}

			// 初始化通讯录服务
			if err := service.ContactServiceInstance.Init(); err != nil {
				logger.Error(ctx, "Failed to initialize contact service: "+err.Error())
				panic(err)
			}

			// 初始化频道服务
			channelService := service.ChannelServiceInstance
			channelService.Init(service.MessageServiceInstance, nil) // 不需要WebSocket处理器

			// 初始化HTTP服务器（端口8080）
			s := createBusinessServer(logger)

			// 启动后台任务
			go startBackgroundTasks(ctx, logger)

			logger.Info(ctx, "Business service started successfully on port 8080")

			// 启动服务器
			if err := s.Start(); err != nil {
				logger.Error(ctx, "Business server startup failed: "+err.Error())
				panic(err)
			}
		},
	}

	// 添加版本信息
	rootCmd.Version = version

	// 添加flags
	rootCmd.Flags().BoolP("version", "v", false, "Print the version number")

	// 执行命令
	if err := rootCmd.Execute(); err != nil {
		fmt.Println("Error executing business service:", err)
	}
}

func createBusinessServer(logger *glog.Logger) *ghttp.Server {
	s := api.CreateServer(logger, api.BusinessService)

	// 设置跨域中间件
	s.Use(ghttp.MiddlewareCORS)

	// 健康检查接口
	s.Group("/health", func(group *ghttp.RouterGroup) {
		group.GET("/", func(r *ghttp.Request) {
			r.Response.WriteJson(ghttp.DefaultHandlerResponse{
				Code:    200,
				Message: "Business Service is healthy",
				Data: map[string]string{
					"service": "business",
					"status":  "ok",
				},
			})
		})
	})

	// 注册API路由
	api.RegisterRoutes(s, nil, logger)

	// 服务间通信的HTTP端点
	s.Group("/api/v1/internal", func(group *ghttp.RouterGroup) {
		// 通知用户状态变化 - 供WebSocket服务调用
		group.POST("/user-status", func(r *ghttp.Request) {
			// 解析请求数据
			var statusReq struct {
				UserID string `json:"user_id"`
				Status string `json:"status"`
				Type   string `json:"type"`
			}
			if err := r.Parse(&statusReq); err != nil {
				r.Response.WriteJson(ghttp.DefaultHandlerResponse{
					Code:    400,
					Message: "请求参数错误: " + err.Error(),
					Data:    nil,
				})
				return
			}

			// 验证请求类型
			if statusReq.Type != "user_status_change" {
				r.Response.WriteJson(ghttp.DefaultHandlerResponse{
					Code:    400,
					Message: "无效的请求类型",
					Data:    nil,
				})
				return
			}

			// 解析用户ID
			userID, err := uuid.Parse(statusReq.UserID)
			if err != nil {
				r.Response.WriteJson(ghttp.DefaultHandlerResponse{
					Code:    400,
					Message: "无效的用户ID",
					Data:    nil,
				})
				return
			}

			// 更新用户状态
			var status model.UserStatus
			switch statusReq.Status {
			case "online":
				status = model.UserStatusOnline
			case "offline":
				status = model.UserStatusOffline
			case "away":
				status = model.UserStatusAway
			case "busy":
				status = model.UserStatusBusy
			default:
				status = model.UserStatusOffline
			}

			if err := service.UserServiceIntance.UpdateUserStatus(r.Context(), userID, status); err != nil {
				r.Response.WriteJson(ghttp.DefaultHandlerResponse{
					Code:    500,
					Message: "更新用户状态失败: " + err.Error(),
					Data:    nil,
				})
				return
			}

			r.Response.WriteJson(ghttp.DefaultHandlerResponse{
				Code:    200,
				Message: "用户状态更新成功",
				Data:    map[string]string{"user_id": statusReq.UserID, "status": statusReq.Status},
			})
		})

		// 获取用户频道 - 供WebSocket服务调用
		group.GET("/user-channels", func(r *ghttp.Request) {
			// 获取用户ID
			userIDStr := r.GetQuery("user_id").String()
			if userIDStr == "" {
				r.Response.WriteJson(ghttp.DefaultHandlerResponse{
					Code:    400,
					Message: "缺少用户ID参数",
					Data:    nil,
				})
				return
			}

			// 解析用户ID
			userID, err := uuid.Parse(userIDStr)
			if err != nil {
				r.Response.WriteJson(ghttp.DefaultHandlerResponse{
					Code:    400,
					Message: "无效的用户ID",
					Data:    nil,
				})
				return
			}

			// 获取用户频道
			channels, err := service.ChannelServiceInstance.GetUserChannels(r.Context(), userID)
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
				Message: "获取用户频道成功",
				Data:    channels,
			})
		})
	})

	// 初始化RPC客户端
	serviceURLs := config.GetServiceURLs()
	rpcClient := rpc.NewRPCClient(serviceURLs.WebSocketServiceURL, serviceURLs.BusinessServiceURL)

	// 将RPC客户端添加到服务实例中
	service.RPCClientInstance = rpcClient

	// 将RPC客户端添加到服务实例中
	service.RPCClientInstance = rpcClient

	return s
}

func startBackgroundTasks(ctx context.Context, logger *glog.Logger) {
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			logger.Info(ctx, "Running business service cleanup task...")

			// 清理过期的Redis缓存
			if service.CacheServiceInstance != nil {
				if err := service.CacheServiceInstance.CleanupExpiredCache(ctx); err != nil {
					logger.Error(ctx, "Failed to cleanup expired cache: "+err.Error())
				} else {
					logger.Info(ctx, "Successfully cleaned up expired cache")
				}
			}

			// 这里可以添加其他后台任务，如清理过期会话、更新统计信息等
			logger.Info(ctx, "Business service cleanup task completed")
		}
	}
}

func printBanner() {
	banner := `
    ╔═══════════════════════════════════════════════════════════════╗
    ║                   业务服务 - HTTP API                           ║
    ║                                                               ║
    ║  🚀 功能特性:                                                     ║
    ║     • 用户认证与授权                                             ║
    ║     • 频道管理API                                               ║
    ║     • 通讯录管理API                                             ║
    ║     • 用户管理API                                               ║
    ║     • HTTP API服务                                              ║
    ║                                                               ║
    ║  📊 技术栈:                                                      ║
    ║     • Go 1.21+                                                 ║
    ║     • GoFrame框架                                              ║
    ║     • MySQL数据库                                              ║
    ║     • Redis缓存                                                ║
    ║     • JWT认证                                                  ║
    ║     • HTTP/RESTful API                                         ║
    ║                                                               ║
    ║  🔗 端口: 8080                                                  ║
    ║  🌐 API: /api/*                                                ║
    ║  ❤️ 健康检查: /health                                           ║
    ╚═══════════════════════════════════════════════════════════════╝
    `
	fmt.Println(banner)
}
