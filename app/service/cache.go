package service

import (
	"context"
	"fmt"
	"time"

	"im-system/app/internal/cache"
	"im-system/app/model"

	"github.com/go-redis/redis/v8"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/google/uuid"
)

type CacheService struct {
	redisCache *cache.RedisCache
}

var CacheServiceInstance = &CacheService{}

func (s *CacheService) Init(redisClient *redis.Client, logger *glog.Logger) {
	if redisClient != nil {
		s.redisCache = cache.NewRedisCache(redisClient, logger)
	} else {
		// 如果Redis不可用，设置nil，模拟缓存行为
		s.redisCache = nil
	}
}

func (s *CacheService) SetUserOnline(ctx context.Context, userID uuid.UUID, connectionID string) error {
	if s.redisCache == nil {
		// Redis不可用时，模拟成功
		return nil
	}
	return s.redisCache.SetUserOnline(ctx, userID.String(), connectionID, 24*time.Hour)
}

func (s *CacheService) SetUserOffline(ctx context.Context, userID uuid.UUID) error {
	if s.redisCache == nil {
		// Redis不可用时，模拟成功
		return nil
	}
	return s.redisCache.SetUserOffline(ctx, userID.String())
}

func (s *CacheService) CleanupExpiredCache(ctx context.Context) error {
	if s.redisCache == nil {
		// Redis不可用时，模拟成功
		return nil
	}
	return s.redisCache.CleanupExpiredCache(ctx)
}

func (s *CacheService) IsUserOnline(ctx context.Context, userID uuid.UUID) (bool, error) {
	if s.redisCache == nil {
		// Redis不可用时，返回离线状态
		return false, nil
	}
	return s.redisCache.IsUserOnline(ctx, userID.String())
}

func (s *CacheService) GetUserConnectionID(ctx context.Context, userID uuid.UUID) (string, error) {
	if s.redisCache == nil {
		// Redis不可用时，返回空连接ID
		return "", nil
	}
	return s.redisCache.GetUserConnectionID(ctx, userID.String())
}

func (s *CacheService) CacheMessage(ctx context.Context, messageID uuid.UUID, message *model.Message) error {
	return s.redisCache.CacheMessage(ctx, messageID.String(), message, 24*time.Hour)
}

func (s *CacheService) GetCachedMessage(ctx context.Context, messageID uuid.UUID) (*model.Message, error) {
	result, err := s.redisCache.GetCachedMessage(ctx, messageID.String())
	if err != nil {
		return nil, err
	}

	if msg, ok := result.(*model.Message); ok {
		return msg, nil
	}

	return nil, nil
}

func (s *CacheService) CacheUserSession(ctx context.Context, token string, userID uuid.UUID) error {
	return s.redisCache.CacheUserSession(ctx, token, userID.String(), 72*time.Hour)
}

func (s *CacheService) GetUserSession(ctx context.Context, token string) (uuid.UUID, error) {
	result, err := s.redisCache.GetUserSession(ctx, token)
	if err != nil {
		return uuid.Nil, err
	}

	return uuid.Parse(result)
}

func (s *CacheService) DeleteUserSession(ctx context.Context, token string) error {
	return s.redisCache.DeleteUserSession(ctx, token)
}

func (s *CacheService) CacheGroupMembers(ctx context.Context, groupID uuid.UUID, members []model.GroupMember) error {
	// 转换GroupMember为字符串数组，只存储userID
	userIDs := make([]string, len(members))
	for i, member := range members {
		userIDs[i] = member.UserID.String()
	}
	return s.redisCache.CacheGroupMembers(ctx, groupID.String(), userIDs, 6*time.Hour)
}

func (s *CacheService) GetCachedGroupMembers(ctx context.Context, groupID uuid.UUID) ([]model.GroupMember, error) {
	userIDs, err := s.redisCache.GetCachedGroupMembers(ctx, groupID.String())
	if err != nil {
		return nil, err
	}

	// 转换字符串数组为GroupMember数组
	members := make([]model.GroupMember, len(userIDs))
	for i, userIDStr := range userIDs {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			continue
		}
		members[i] = model.GroupMember{
			UserID: userID,
			Role:   model.GroupMemberRoleNormal, // 默认角色
		}
	}

	return members, nil
}

func (s *CacheService) IncrementMessageCounter(ctx context.Context, userID uuid.UUID, counterType string) (int64, error) {
	err := s.redisCache.IncrementMessageCounter(ctx, userID.String(), counterType)
	if err != nil {
		return 0, err
	}
	// 获取更新后的值
	return s.redisCache.GetMessageCounter(ctx, userID.String(), counterType)
}

func (s *CacheService) GetMessageCounter(ctx context.Context, userID uuid.UUID, counterType string) (int64, error) {
	return s.redisCache.GetMessageCounter(ctx, userID.String(), counterType)
}

func (s *CacheService) CacheUserStatus(ctx context.Context, userID uuid.UUID, status model.UserStatus) error {
	return s.redisCache.CacheUserStatus(ctx, userID.String(), status.String(), 24*time.Hour)
}

func (s *CacheService) GetCachedUserStatus(ctx context.Context, userID uuid.UUID) (model.UserStatus, error) {
	statusStr, err := s.redisCache.GetCachedUserStatus(ctx, userID.String())
	if err != nil {
		return model.UserStatusOffline, err
	}

	// 将字符串转换为UserStatus
	switch statusStr {
	case "online":
		return model.UserStatusOnline, nil
	case "offline":
		return model.UserStatusOffline, nil
	case "away":
		return model.UserStatusAway, nil
	case "busy":
		return model.UserStatusBusy, nil
	default:
		return model.UserStatusOffline, nil
	}
}

func (s *CacheService) SetWithTTL(ctx context.Context, key, value interface{}, ttl time.Duration) error {
	keyStr, ok := key.(string)
	if !ok {
		return fmt.Errorf("key must be string")
	}
	return s.redisCache.SetWithTTL(ctx, keyStr, value, ttl)
}

func (s *CacheService) Get(ctx context.Context, key interface{}) (string, error) {
	keyStr, ok := key.(string)
	if !ok {
		return "", fmt.Errorf("key must be string")
	}
	result, err := s.redisCache.Get(ctx, keyStr)
	if err != nil {
		return "", err
	}

	// 转换为字符串
	resultStr, ok := result.(string)
	if !ok {
		return "", fmt.Errorf("result cannot be converted to string")
	}
	return resultStr, nil
}

func (s *CacheService) Delete(ctx context.Context, keys ...interface{}) error {
	keyStrs := make([]string, len(keys))
	for i, key := range keys {
		keyStr, ok := key.(string)
		if !ok {
			return fmt.Errorf("key %d must be string", i)
		}
		keyStrs[i] = keyStr
	}
	return s.redisCache.Delete(ctx, keyStrs...)
}

func (s *CacheService) Exists(ctx context.Context, key interface{}) (bool, error) {
	keyStr, ok := key.(string)
	if !ok {
		return false, fmt.Errorf("key must be string")
	}
	return s.redisCache.Exists(ctx, keyStr)
}

func (s *CacheService) Expire(ctx context.Context, key interface{}, ttl time.Duration) error {
	keyStr, ok := key.(string)
	if !ok {
		return fmt.Errorf("key must be string")
	}
	return s.redisCache.Expire(ctx, keyStr, ttl)
}

func (s *CacheService) GetPattern(ctx context.Context, pattern string) ([]string, error) {
	return s.redisCache.GetPattern(ctx, pattern)
}

func (s *CacheService) FlushAll(ctx context.Context) error {
	return s.redisCache.FlushAll(ctx)
}
