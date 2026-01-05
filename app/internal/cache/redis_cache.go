package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gogf/gf/v2/os/glog"
)

type RedisCache struct {
	client *redis.Client
	logger *glog.Logger
}

func NewRedisCache(client *redis.Client, logger *glog.Logger) *RedisCache {
	return &RedisCache{
		client: client,
		logger: logger,
	}
}

// 用户在线状态相关
func (c *RedisCache) SetUserOnline(ctx context.Context, userID string, connectionID string, ttl time.Duration) error {
	key := fmt.Sprintf("user:online:%s", userID)
	data := map[string]interface{}{
		"connection_id": connectionID,
		"last_seen":     time.Now().Unix(),
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, key, jsonData, ttl).Err()
}

func (c *RedisCache) SetUserOffline(ctx context.Context, userID string) error {
	key := fmt.Sprintf("user:online:%s", userID)
	return c.client.Del(ctx, key).Err()
}

func (c *RedisCache) IsUserOnline(ctx context.Context, userID string) (bool, error) {
	key := fmt.Sprintf("user:online:%s", userID)
	count, err := c.client.Exists(ctx, key).Result()
	return count > 0, err
}

func (c *RedisCache) GetUserConnectionID(ctx context.Context, userID string) (string, error) {
	key := fmt.Sprintf("user:online:%s", userID)
	result, err := c.client.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}

	var data map[string]interface{}
	err = json.Unmarshal([]byte(result), &data)
	if err != nil {
		return "", err
	}

	if connectionID, ok := data["connection_id"]; ok {
		return connectionID.(string), nil
	}

	return "", fmt.Errorf("connection ID not found")
}

// 消息缓存
func (c *RedisCache) CacheMessage(ctx context.Context, messageID string, message interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("message:%s", messageID)

	jsonData, err := json.Marshal(message)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, key, jsonData, ttl).Err()
}

func (c *RedisCache) GetCachedMessage(ctx context.Context, messageID string) (interface{}, error) {
	key := fmt.Sprintf("message:%s", messageID)
	result, err := c.client.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var message interface{}
	err = json.Unmarshal([]byte(result), &message)
	if err != nil {
		return nil, err
	}

	return message, nil
}

// 用户会话缓存
func (c *RedisCache) CacheUserSession(ctx context.Context, token string, userID string, ttl time.Duration) error {
	key := fmt.Sprintf("session:%s", token)
	return c.client.Set(ctx, key, userID, ttl).Err()
}

func (c *RedisCache) GetUserSession(ctx context.Context, token string) (string, error) {
	key := fmt.Sprintf("session:%s", token)
	return c.client.Get(ctx, key).Result()
}

func (c *RedisCache) DeleteUserSession(ctx context.Context, token string) error {
	key := fmt.Sprintf("session:%s", token)
	return c.client.Del(ctx, key).Err()
}

// 群组成员缓存
func (c *RedisCache) CacheGroupMembers(ctx context.Context, groupID string, members []string, ttl time.Duration) error {
	key := fmt.Sprintf("group:members:%s", groupID)

	jsonData, err := json.Marshal(members)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, key, jsonData, ttl).Err()
}

func (c *RedisCache) GetCachedGroupMembers(ctx context.Context, groupID string) ([]string, error) {
	key := fmt.Sprintf("group:members:%s", groupID)
	result, err := c.client.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var members []string
	err = json.Unmarshal([]byte(result), &members)
	if err != nil {
		return nil, err
	}

	return members, nil
}

// 消息计数器
func (c *RedisCache) IncrementMessageCounter(ctx context.Context, userID string, counterType string) error {
	key := fmt.Sprintf("counter:%s:%s", userID, counterType)
	return c.client.Incr(ctx, key).Err()
}

func (c *RedisCache) GetMessageCounter(ctx context.Context, userID string, counterType string) (int64, error) {
	key := fmt.Sprintf("counter:%s:%s", userID, counterType)
	return c.client.Get(ctx, key).Int64()
}

// 用户状态缓存
func (c *RedisCache) CacheUserStatus(ctx context.Context, userID string, status string, ttl time.Duration) error {
	key := fmt.Sprintf("user:status:%s", userID)
	return c.client.Set(ctx, key, status, ttl).Err()
}

func (c *RedisCache) GetCachedUserStatus(ctx context.Context, userID string) (string, error) {
	key := fmt.Sprintf("user:status:%s", userID)
	return c.client.Get(ctx, key).Result()
}

// 通用缓存操作
func (c *RedisCache) SetWithTTL(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, jsonData, ttl).Err()
}

func (c *RedisCache) Get(ctx context.Context, key string) (interface{}, error) {
	result, err := c.client.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var value interface{}
	err = json.Unmarshal([]byte(result), &value)
	if err != nil {
		return nil, err
	}

	return value, nil
}

func (c *RedisCache) Delete(ctx context.Context, keys ...string) error {
	return c.client.Del(ctx, keys...).Err()
}

func (c *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	count, err := c.client.Exists(ctx, key).Result()
	return count > 0, err
}

func (c *RedisCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return c.client.Expire(ctx, key, ttl).Err()
}

func (c *RedisCache) GetPattern(ctx context.Context, pattern string) ([]string, error) {
	return c.client.Keys(ctx, pattern).Result()
}

func (c *RedisCache) FlushAll(ctx context.Context) error {
	return c.client.FlushAll(ctx).Err()
}

// CleanupExpiredCache 清理过期缓存
func (c *RedisCache) CleanupExpiredCache(ctx context.Context) error {
	// Redis 自动处理过期键，这里可以做额外的清理工作
	// 例如清理一些自定义的过期数据

	// 获取所有可能的键前缀进行清理
	patterns := []string{
		"user:online:*",
		"message:*",
		"session:*",
		"group:members:*",
		"counter:*",
		"user:status:*",
	}

	for _, pattern := range patterns {
		keys, err := c.client.Keys(ctx, pattern).Result()
		if err != nil {
			c.logger.Warning(ctx, fmt.Sprintf("清理模式 %s 时出错: %v", pattern, err))
			continue
		}

		if len(keys) > 0 {
			err = c.client.Del(ctx, keys...).Err()
			if err != nil {
				c.logger.Warning(ctx, fmt.Sprintf("删除键 %v 时出错: %v", keys, err))
			}
		}
	}

	return nil
}
