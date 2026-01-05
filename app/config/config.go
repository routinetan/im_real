package config

import (
	"context"

	"im-system/app/internal/cache"

	"github.com/go-redis/redis/v8"
	"github.com/gogf/gf/v2/os/glog"
)

// AppConfig 应用配置
type AppConfig struct {
	Database    DatabaseConfig
	Redis       RedisConfig
	ServiceURLs ServiceURLConfig
}

// ServiceURLConfig 服务URL配置
type ServiceURLConfig struct {
	BusinessServiceURL  string
	WebSocketServiceURL string
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	Charset  string
	MaxOpen  int
	MaxIdle  int
	MaxLife  int
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
	PoolSize int
}

// InitLog 初始化日志
func InitLog() (*glog.Logger, error) {
	logger := glog.New()
	logger.SetPath("./logs")
	return logger, nil
}

// InitRedis 初始化Redis
func InitRedis() (*redis.Client, error) {
	// 使用默认配置
	redisConfig := "localhost:6379"

	client := redis.NewClient(&redis.Options{
		Addr:     redisConfig,
		Password: "",
		DB:       0,
		PoolSize: 10,
	})

	// 测试连接，但不强制要求成功
	ctx := context.Background()
	_, err := client.Ping(ctx).Result()
	if err != nil {
		// 如果Redis连接失败，返回nil客户端，程序可以继续运行
		return nil, err
	}

	return client, nil
}

// InitDatabase 初始化数据库
func InitDatabase(ctx context.Context) error {
	// 暂时使用空实现，因为数据库配置比较复杂
	return nil
}

// InitCache 初始化缓存
func InitCache(redisClient *redis.Client, logger *glog.Logger) *cache.RedisCache {
	return cache.NewRedisCache(redisClient, logger)
}

// GetConfig 获取配置
func GetConfig() *AppConfig {
	return &AppConfig{
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     3306,
			User:     "root",
			Password: "",
			Database: "im_system",
			Charset:  "utf8mb4",
			MaxOpen:  100,
			MaxIdle:  50,
			MaxLife:  300,
		},
		Redis: RedisConfig{
			Host:     "localhost",
			Port:     6379,
			Password: "",
			DB:       0,
			PoolSize: 10,
		},
		ServiceURLs: ServiceURLConfig{
			BusinessServiceURL:  "http://localhost:8080",
			WebSocketServiceURL: "http://localhost:8081",
		},
	}
}

// GetServiceURLs 获取服务URL配置
func GetServiceURLs() ServiceURLConfig {
	return GetConfig().ServiceURLs
}
