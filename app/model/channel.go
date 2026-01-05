package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
)

type Channel struct {
	ID          uuid.UUID     `json:"id"          db:"id"          description:"频道ID"`
	Name        string        `json:"name"        db:"name"        description:"频道名称"`
	Description string        `json:"description" db:"description" description:"频道描述"`
	Avatar      string        `json:"avatar"      db:"avatar"      description:"频道头像"`
	OwnerID     uuid.UUID     `json:"owner_id"    db:"owner_id"    description:"频道拥有者ID"`
	Type        ChannelType   `json:"type"        db:"type"        description:"频道类型"`
	Status      ChannelStatus `json:"status"      db:"status"      description:"频道状态"`
	MemberCount int           `json:"member_count" db:"member_count" description:"成员数量"`
	CreatedAt   *gtime.Time   `json:"created_at"  db:"created_at"  description:"创建时间"`
	UpdatedAt   *gtime.Time   `json:"updated_at"  db:"updated_at"  description:"更新时间"`
}

type ChannelType int

const (
	ChannelTypePrivate ChannelType = iota
	ChannelTypeGroup
	ChannelTypePublic
)

type ChannelStatus int

const (
	ChannelStatusActive ChannelStatus = iota
	ChannelStatusInactive
	ChannelStatusBanned
)

type ChannelMember struct {
	ID        uuid.UUID         `json:"id"        db:"id"        description:"频道成员ID"`
	ChannelID uuid.UUID         `json:"channel_id"  db:"channel_id"  description:"频道ID"`
	UserID    uuid.UUID         `json:"user_id"   db:"user_id"   description:"用户ID"`
	Role      ChannelMemberRole `json:"role"      db:"role"      description:"成员角色"`
	JoinAt    *gtime.Time       `json:"join_at"   db:"join_at"   description:"加入时间"`
	CreatedAt *gtime.Time       `json:"created_at" db:"created_at" description:"创建时间"`
}

type ChannelMemberRole int

const (
	ChannelMemberRoleNormal ChannelMemberRole = iota
	ChannelMemberRoleAdmin
	ChannelMemberRoleOwner
)

type CreateChannelReq struct {
	Name        string      `json:"name"        binding:"required,min=1,max=50"`
	Description string      `json:"description"`
	Type        ChannelType `json:"type"        binding:"omitempty"`
	MemberIDs   []uuid.UUID `json:"member_ids"`
}

type JoinChannelReq struct {
	ChannelID uuid.UUID `json:"channel_id" binding:"required"`
}

// 保留旧的Group别名以确保向后兼容
type Group = Channel
type GroupType = ChannelType
type GroupStatus = ChannelStatus
type GroupMember = ChannelMember
type GroupMemberRole = ChannelMemberRole
type CreateGroupReq = CreateChannelReq
type JoinGroupReq = JoinChannelReq

const (
	GroupTypePrivate = ChannelTypePrivate
	GroupTypeGroup   = ChannelTypeGroup
	GroupTypeChannel = ChannelTypePublic

	GroupStatusActive   = ChannelStatusActive
	GroupStatusInactive = ChannelStatusInactive
	GroupStatusBanned   = ChannelStatusBanned

	GroupMemberRoleNormal = ChannelMemberRoleNormal
	GroupMemberRoleAdmin  = ChannelMemberRoleAdmin
	GroupMemberRoleOwner  = ChannelMemberRoleOwner
)
