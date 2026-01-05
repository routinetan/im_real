package model

import (
	"github.com/google/uuid"
	"time"
)

// Contact 联系人信息
type Contact struct {
	ID          uuid.UUID `json:"id" gorm:"primaryKey"`
	UserID      uuid.UUID `json:"user_id"`               // 用户ID
	ContactID   uuid.UUID `json:"contact_id"`            // 联系人ID
	ContactType ContactType `json:"contact_type"`        // 联系人类型
	Nickname    string     `json:"nickname"`             // 备注名
	Group       string     `json:"group"`                // 联系人分组
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ContactType string

const (
	ContactTypeUser    ContactType = "user"     // 用户联系人
	ContactTypeChannel ContactType = "channel"  // 频道联系人
)

// ContactGroup 联系人分组
type ContactGroup struct {
	ID          uuid.UUID `json:"id" gorm:"primaryKey"`
	UserID      uuid.UUID `json:"user_id"`     // 用户ID
	Name        string    `json:"name"`        // 分组名称
	Sort        int       `json:"sort"`        // 排序
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// 创建联系人请求
type CreateContactReq struct {
	ContactID   uuid.UUID   `json:"contact_id" binding:"required"`
	ContactType ContactType `json:"contact_type" binding:"required"`
	Nickname    string      `json:"nickname"`
	Group       string      `json:"group"`
}

// 更新联系人请求
type UpdateContactReq struct {
	Nickname string `json:"nickname"`
	Group    string `json:"group"`
}

// 创建联系人分组请求
type CreateContactGroupReq struct {
	Name string `json:"name" binding:"required"`
	Sort int    `json:"sort"`
}

// 联系人响应
type ContactRes struct {
	ID          uuid.UUID   `json:"id"`
	ContactID   uuid.UUID   `json:"contact_id"`
	ContactType ContactType `json:"contact_type"`
	Nickname    string      `json:"nickname"`
	Group       string      `json:"group"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	// 联系人详细信息
	ContactInfo interface{} `json:"contact_info,omitempty"`
}

// 联系人分组响应
type ContactGroupRes struct {
	ID        uuid.UUID    `json:"id"`
	Name      string       `json:"name"`
	Sort      int          `json:"sort"`
	CreatedAt time.Time    `json:"created_at"`
	Count     int          `json:"count"` // 分组中的联系人数量
}