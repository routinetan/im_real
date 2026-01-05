package service

import (
	"context"
	"fmt"
	"time"

	"im-system/app/dao"
	"im-system/app/internal/auth"
	"im-system/app/model"

	"github.com/google/uuid"
)

type UserService struct {
	userDao *dao.UserDao
	jwtMgr  *auth.JWTManager
}

var UserServiceIntance = &UserService{
	userDao: dao.UserDaoIntance,
}

func (s *UserService) Init() error {
	// 使用默认的JWT密钥，不依赖外部配置文件
	// 生产环境中应该从环境变量或安全的配置管理系统获取
	s.jwtMgr = auth.NewJWTManager("default_jwt_secret_key_change_in_production")
	return nil
}

func (s *UserService) GetJWTManager() *auth.JWTManager {
	return s.jwtMgr
}

func (s *UserService) Register(ctx context.Context, req model.UserRegisterReq) (*model.User, error) {
	if _, err := s.userDao.GetUserByUsername(ctx, req.Username); err == nil {
		return nil, fmt.Errorf("用户名已存在")
	}

	if _, err := s.userDao.GetUserByEmail(ctx, req.Email); err == nil {
		return nil, fmt.Errorf("邮箱已存在")
	}

	user, err := s.userDao.CreateUser(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) Login(ctx context.Context, req model.UserLoginReq) (*model.UserLoginRes, error) {
	user, err := s.userDao.VerifyPassword(ctx, req.Username, req.Password)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	if err := s.userDao.UpdateUserStatus(ctx, user.ID, model.UserStatusOnline); err != nil {
		return nil, err
	}

	token, err := s.jwtMgr.GenerateToken(user.ID, user.Username, 72*time.Hour)
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(72 * time.Hour)
	return &model.UserLoginRes{
		Token:     token,
		User:      *user,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *UserService) Logout(ctx context.Context, userID uuid.UUID) error {
	return s.userDao.UpdateUserStatus(ctx, userID, model.UserStatusOffline)
}

func (s *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	return s.userDao.GetUserByID(ctx, id)
}

func (s *UserService) UpdateUser(ctx context.Context, id uuid.UUID, req model.UserUpdateReq) error {
	data := make(map[string]interface{})

	if req.Username != "" {
		data["username"] = req.Username
	}
	if req.Email != "" {
		data["email"] = req.Email
	}
	if req.Avatar != "" {
		data["avatar"] = req.Avatar
	}

	return s.userDao.UpdateUser(ctx, id, data)
}

func (s *UserService) UpdateStatus(ctx context.Context, userID uuid.UUID, status model.UserStatus) error {
	return s.userDao.UpdateUserStatus(ctx, userID, status)
}

func (s *UserService) GetUserList(ctx context.Context, page, pageSize int, keyword string) ([]model.User, int, error) {
	return s.userDao.GetUserList(ctx, page, pageSize, keyword)
}

// UpdateUserStatus 更新用户状态
func (s *UserService) UpdateUserStatus(ctx context.Context, userID uuid.UUID, status model.UserStatus) error {
	return s.userDao.UpdateUserStatus(ctx, userID, status)
}

// UpdateOnlineUsers 更新在线用户列表
func (s *UserService) UpdateOnlineUsers(ctx context.Context, userIDs []uuid.UUID) error {
	for _, userID := range userIDs {
		if err := s.userDao.UpdateUserStatus(ctx, userID, model.UserStatusOnline); err != nil {
			return err
		}
	}
	return nil
}
