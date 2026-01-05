package model

import (
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID   `json:"id"           db:"id"          description:"用户ID"`
	Username  string      `json:"username"     db:"username"     description:"用户名"`
	Email     string      `json:"email"        db:"email"        description:"邮箱"`
	Password  string      `json:"-"            db:"password"     description:"密码（加密）"`
	Avatar    string      `json:"avatar"       db:"avatar"       description:"头像URL"`
	Status    UserStatus  `json:"status"       db:"status"       description:"用户状态"`
	OnlineAt  *gtime.Time `json:"online_at"   db:"online_at"    description:"上线时间"`
	OfflineAt *gtime.Time `json:"offline_at"  db:"offline_at"   description:"离线时间"`
	CreatedAt *gtime.Time `json:"created_at"  db:"created_at"   description:"创建时间"`
	UpdatedAt *gtime.Time `json:"updated_at"  db:"updated_at"   description:"更新时间"`
	DeletedAt *gtime.Time `json:"deleted_at"  db:"deleted_at"   description:"删除时间"`
}

type UserStatus int

const (
	UserStatusOffline UserStatus = iota
	UserStatusOnline
	UserStatusAway
	UserStatusBusy
)

type UserLoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserLoginRes struct {
	Token     string    `json:"token"`
	User      User      `json:"user"`
	ExpiresAt time.Time `json:"expires_at"`
}

type UserRegisterReq struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type UserUpdateReq struct {
	Username string `json:"username" binding:"omitempty,min=3,max=20"`
	Email    string `json:"email" binding:"omitempty,email"`
	Avatar   string `json:"avatar"`
}

type UserOnlineStatus struct {
	ID           uuid.UUID   `json:"id"           db:"id"           description:"记录ID"`
	UserID       uuid.UUID   `json:"user_id"      db:"user_id"      description:"用户ID"`
	ConnectionID string      `json:"connection_id" db:"connection_id" description:"连接ID"`
	DeviceType   string      `json:"device_type"  db:"device_type"  description:"设备类型"`
	LastSeenAt   *gtime.Time `json:"last_seen_at" db:"last_seen_at" description:"最后活动时间"`
	CreatedAt    *gtime.Time `json:"created_at"   db:"created_at"   description:"创建时间"`
}

// String 实现UserStatus的String方法
func (s UserStatus) String() string {
	switch s {
	case UserStatusOnline:
		return "online"
	case UserStatusOffline:
		return "offline"
	case UserStatusAway:
		return "away"
	case UserStatusBusy:
		return "busy"
	default:
		return "offline"
	}
}
