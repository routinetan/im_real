package model

// UserError 用户相关错误
type UserError string

const (
	ErrInvalidCredentials UserError = "无效的用户凭据"
	ErrUserNotFound       UserError = "用户不存在"
	ErrUsernameExists     UserError = "用户名已存在"
	ErrEmailExists        UserError = "邮箱已存在"
	ErrWeakPassword       UserError = "密码强度不足"
)

func (e UserError) Error() string {
	return string(e)
}

// ContactError 联系人相关错误
type ContactError string

const (
	ErrContactNotFound      ContactError = "联系人不存在"
	ErrContactExists        ContactError = "联系人已存在"
	ErrContactGroupNotFound ContactError = "联系人分组不存在"
)

func (e ContactError) Error() string {
	return string(e)
}

// ChannelError 频道相关错误
type ChannelError string

const (
	ErrChannelNotFound    ChannelError = "频道不存在"
	ErrNotChannelOwner    ChannelError = "不是频道所有者"
	ErrNotChannelAdmin    ChannelError = "不是频道管理员"
	ErrNotChannelMember   ChannelError = "不是频道成员"
	ErrAlreadyInChannel   ChannelError = "已在频道中"
	ErrInvalidChannelName ChannelError = "无效的频道名称"
)

func (e ChannelError) Error() string {
	return string(e)
}

// GroupError 群组相关错误
type GroupError string

const (
	ErrGroupNotFound    GroupError = "群组不存在"
	ErrNotGroupOwner    GroupError = "不是群组所有者"
	ErrNotGroupAdmin    GroupError = "不是群组管理员"
	ErrNoPermission     GroupError = "没有权限执行该操作"
	ErrUnknownAction    GroupError = "未知的操作类型"
	ErrAlreadyInGroup   GroupError = "已在群组中"
	ErrNotGroupMember   GroupError = "不是群组成员"
	ErrInvalidGroupName GroupError = "无效的群组名称"
)

func (e GroupError) Error() string {
	return string(e)
}

// MessageError 消息相关错误
type MessageError string

const (
	ErrNotAuthorized MessageError = "无权限操作该消息"
	ErrInvalidTarget MessageError = "无效的目标用户"
	ErrEmptyMessage  MessageError = "消息内容不能为空"
)

func (e MessageError) Error() string {
	return string(e)
}

// CacheError 缓存相关错误
type CacheError string

const (
	ErrCacheNotFound CacheError = "缓存项不存在"
	ErrCacheExpired  CacheError = "缓存已过期"
)

func (e CacheError) Error() string {
	return string(e)
}

// HistoryError 历史记录相关错误
type HistoryError string

const (
	ErrInvalidExportType HistoryError = "无效的导出类型"
)

func (e HistoryError) Error() string {
	return string(e)
}
