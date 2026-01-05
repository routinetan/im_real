package dao

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"im-system/app/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
)

type UserDao struct{}

var UserDaoIntance = &UserDao{}

func (dao *UserDao) GetDB(ctx context.Context) gdb.DB {
	db, _ := gdb.Instance("default")
	return db
}

func (dao *UserDao) hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func (dao *UserDao) CreateUser(ctx context.Context, req model.UserRegisterReq) (*model.User, error) {
	db := dao.GetDB(ctx)

	now := gtime.Now()
	user := model.User{
		ID:        uuid.New(),
		Username:  req.Username,
		Email:     req.Email,
		Password:  dao.hashPassword(req.Password),
		Status:    model.UserStatusOffline,
		CreatedAt: now,
		UpdatedAt: now,
	}

	_, err := db.Model("users").Data(user).Insert()
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (dao *UserDao) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	db := dao.GetDB(ctx)
	var user model.User

	err := db.Model("users").Where("username = ? AND deleted_at IS NULL", username).Scan(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (dao *UserDao) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	db := dao.GetDB(ctx)
	var user model.User

	err := db.Model("users").Where("email = ? AND deleted_at IS NULL", email).Scan(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (dao *UserDao) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	db := dao.GetDB(ctx)
	var user model.User

	err := db.Model("users").Where("id = ? AND deleted_at IS NULL", id).Scan(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (dao *UserDao) UpdateUser(ctx context.Context, id uuid.UUID, data map[string]interface{}) error {
	db := dao.GetDB(ctx)

	data["updated_at"] = time.Now()
	_, err := db.Model("users").Where("id = ?", id).Data(data).Update()
	return err
}

func (dao *UserDao) VerifyPassword(ctx context.Context, username, password string) (*model.User, error) {
	db := dao.GetDB(ctx)
	var user model.User

	err := db.Model("users").Where("username = ? AND deleted_at IS NULL", username).Scan(&user)
	if err != nil {
		return nil, err
	}

	if user.Password != dao.hashPassword(password) {
		return nil, nil
	}

	return &user, nil
}

func (dao *UserDao) UpdateUserStatus(ctx context.Context, id uuid.UUID, status model.UserStatus) error {
	db := dao.GetDB(ctx)

	data := map[string]interface{}{
		"status": status,
	}

	now := time.Now()
	if status == model.UserStatusOnline {
		data["online_at"] = now
	} else {
		data["offline_at"] = now
	}

	_, err := db.Model("users").Where("id = ?", id).Data(data).Update()
	return err
}

func (dao *UserDao) GetUserList(ctx context.Context, page, pageSize int, keyword string) ([]model.User, int, error) {
	db := dao.GetDB(ctx)

	// 构建查询条件
	var conditions []string
	var params []interface{}

	if keyword != "" {
		conditions = append(conditions, "(username LIKE ? OR email LIKE ?)")
		params = append(params, "%"+keyword+"%", "%"+keyword+"%")
	}

	conditions = append(conditions, "deleted_at IS NULL")

	whereClause := strings.Join(conditions, " AND ")

	// 获取总数
	total, err := db.Model("users").Where(whereClause, params...).Count()
	if err != nil {
		return nil, 0, err
	}

	// 计算偏移量
	offset := (page - 1) * pageSize

	// 获取用户列表
	var users []model.User
	err = db.Model("users").
		Where(whereClause, params...).
		OrderDesc("created_at").
		Limit(pageSize).
		Offset(offset).
		Scan(&users)

	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
