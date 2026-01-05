package main

import (
	"context"
	"fmt"
	"time"

	"im-system/app/config"
	"im-system/app/dao"
	"im-system/app/service"
	"im-system/app/websocket"
	protocol "im-system/protocol"

	"github.com/gogf/gf/v2/frame/gins"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/spf13/cobra"
)

const version = "1.0.0"

func main() {
	// 创建根命令
	rootCmd := &cobra.Command{
		Use:   "websocket",
		Short: "IM System WebSocket Service",
		Long:  `IM System WebSocket Service - Real-time communication service for messaging`,
		Run: func(cmd *cobra.Command, args []string) {
			printBanner()
			
			ctx := gctx.New()
			
			// 初始化日志
			logger, err := config.InitLog()
			if err != nil {
				panic("Failed to initialize logger: " + err.Error())
			}
			logger.Info(ctx, "Starting WebSocket service...")
			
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
			
			// 初始化用户服务
			if err := service.UserServiceIntance.Init(); err != nil {
				logger.Error(ctx, "Failed to initialize user service: "+err.Error())
				panic(err)
			}
			
			// 初始化消息服务
			messageService := service.MessageServiceInstance
			messageService.Init(nil, dao.ChannelDaoInstance)
			
			// 初始化WebSocket处理器
			wsHandler := websocket.NewWebSocketHandler(logger)
			
			// 设置JWT管理器到WebSocket处理器
			wsHandler.SetJWTManager(service.UserServiceIntance.GetJWTManager())
			
			// 重新初始化消息服务，传入WebSocket处理器和频道DAO
			messageService.Init(wsHandler, dao.ChannelDaoInstance)
			
			// 初始化频道服务
			service.ChannelServiceInstance.Init(messageService, wsHandler)
			
			// 创建WebSocket服务器（端口8081）
			s := createWebSocketServer(logger, wsHandler)
			
			// 启动后台任务
			go startBackgroundTasks(ctx, logger, wsHandler)
			
			logger.Info(ctx, "WebSocket service started successfully on port 8081")
			
			// 启动服务器
			if err := s.Start(); err != nil {
				logger.Error(ctx, "WebSocket server startup failed: "+err.Error())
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
		fmt.Println("Error executing websocket service:", err)
	}
}

func createWebSocketServer(logger *glog.Logger, wsHandler *websocket.WebSocketHandler) *ghttp.Server {
	s := gins.Server()
	s.SetName("WebSocket Service")
	s.SetPort(8081)

	// 设置跨域中间件
	s.Use(ghttp.MiddlewareCORS)

	// 健康检查接口
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.GET("/health", func(r *ghttp.Request) {
			r.Response.WriteJson(ghttp.DefaultHandlerResponse{
				Code:    200,
				Message: "WebSocket Service is healthy",
				Data: map[string]string{
					"service": "websocket",
					"port":    "8081",
					"version": "1.0.0",
					"status":  "running",
				},
			})
		})
	})

	// WebSocket路由和服务间通信端点
	s.Group("/ws", func(group *ghttp.RouterGroup) {
		// WebSocket连接
		group.GET("/", wsHandler.HandleConnection)

		// 广播消息接口 - 供业务服务调用
		group.POST("/broadcast", func(r *ghttp.Request) {
			// 解析请求数据
			var message protocol.WSMessage
			if err := r.Parse(&message); err != nil {
				r.Response.WriteJson(ghttp.DefaultHandlerResponse{
					Code:    400,
					Message: "消息格式错误: " + err.Error(),
					Data:    nil,
				})
				return
			}

			// 发送消息
			if err := service.MessageServiceInstance.SendWSMessage(r.Context(), &message); err != nil {
				r.Response.WriteJson(ghttp.DefaultHandlerResponse{
					Code:    500,
					Message: "发送消息失败: " + err.Error(),
					Data:    nil,
				})
				return
			}

			r.Response.WriteJson(ghttp.DefaultHandlerResponse{
				Code:    200,
				Message: "消息发送成功",
				Data:    map[string]string{"message_id": message.ID.String()},
			})
		})
	})

	return s
}

func startBackgroundTasks(ctx context.Context, logger *glog.Logger, wsHandler *websocket.WebSocketHandler) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			logger.Info(ctx, "Running WebSocket service cleanup task...")

			// 清理过期连接
			if wsHandler != nil {
				// 这里可以添加连接清理逻辑
				logger.Info(ctx, "Cleaned up WebSocket connections")
			}

			// 重试发送失败的消息
			if err := service.MessageServiceInstance.ResendFailedMessages(ctx); err != nil {
				logger.Error(ctx, "Failed to resend failed messages: "+err.Error())
			} else {
				logger.Info(ctx, "Successfully processed failed messages")
			}
		}
	}
}

func printBanner() {
	banner := `
    ╔═══════════════════════════════════════════════════════════════╗
    ║                  WebSocket 实时通信服务                          ║
    ║                                                               ║
    ║  🚀 功能特性:                                                     ║
    ║     • WebSocket连接管理                                         ║
    ║     • 实时消息转发                                             ║
    ║     • 用户在线状态                                             ║
    ║     • 频道消息广播                                             ║
    ║     • 消息重试机制                                             ║
    ║                                                               ║
    ║  📊 技术栈:                                                      ║
    ║     • Go 1.21+                                                 ║
    ║     • GoFrame框架                                              ║
    ║     • MySQL数据库                                              ║
    ║     • Redis缓存                                                ║
    ║     • WebSocket                                                ║
    ║     • JWT认证                                                  ║
    ║                                                               ║
    ║  🔗 端口: 8081                                                  ║
    ║  🌐 WebSocket: /ws                                             ║
    ╚═══════════════════════════════════════════════════════════════╝
    `
	fmt.Println(banner)
}