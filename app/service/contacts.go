package service

import (
	"context"
	"im-system/app/dao"
	"im-system/app/model"

	"github.com/google/uuid"
)

// ContactService 联系人服务
type ContactService struct {
	contactDao dao.ContactDao
}

var ContactServiceInstance = &ContactService{
	contactDao: dao.ContactDaoInstance,
}

func (s *ContactService) Init() error {
	return nil
}

// 添加联系人
func (s *ContactService) AddContact(ctx context.Context, userID uuid.UUID, req model.CreateContactReq) (*model.ContactRes, error) {
	// 检查联系人是否已存在
	exists, err := s.contactDao.IsContactExists(ctx, userID, req.ContactID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, model.ContactError("联系人已存在")
	}

	contact, err := s.contactDao.CreateContact(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	return s.toContactRes(contact), nil
}

// 删除联系人
func (s *ContactService) RemoveContact(ctx context.Context, userID, contactID uuid.UUID) error {
	return s.contactDao.DeleteContact(ctx, userID, contactID)
}

// 更新联系人
func (s *ContactService) UpdateContact(ctx context.Context, userID, contactID uuid.UUID, req model.UpdateContactReq) (*model.ContactRes, error) {
	contact, err := s.contactDao.UpdateContact(ctx, userID, contactID, req)
	if err != nil {
		return nil, err
	}

	return s.toContactRes(contact), nil
}

// 获取联系人
func (s *ContactService) GetContact(ctx context.Context, userID, contactID uuid.UUID) (*model.ContactRes, error) {
	contact, err := s.contactDao.GetContact(ctx, userID, contactID)
	if err != nil {
		return nil, err
	}

	return s.toContactRes(contact), nil
}

// 获取用户的所有联系人
func (s *ContactService) GetUserContacts(ctx context.Context, userID uuid.UUID) ([]*model.ContactRes, error) {
	contacts, err := s.contactDao.GetUserContacts(ctx, userID)
	if err != nil {
		return nil, err
	}

	var results []*model.ContactRes
	for _, contact := range contacts {
		results = append(results, s.toContactRes(contact))
	}

	return results, nil
}

// 获取分组的联系人
func (s *ContactService) GetContactsByGroup(ctx context.Context, userID uuid.UUID, group string) ([]*model.ContactRes, error) {
	contacts, err := s.contactDao.GetContactsByGroup(ctx, userID, group)
	if err != nil {
		return nil, err
	}

	var results []*model.ContactRes
	for _, contact := range contacts {
		results = append(results, s.toContactRes(contact))
	}

	return results, nil
}

// 创建联系人分组
func (s *ContactService) CreateContactGroup(ctx context.Context, userID uuid.UUID, req model.CreateContactGroupReq) (*model.ContactGroupRes, error) {
	group, err := s.contactDao.CreateContactGroup(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	return &model.ContactGroupRes{
		ID:        group.ID,
		Name:      group.Name,
		Sort:      group.Sort,
		CreatedAt: group.CreatedAt,
		Count:     0, // 后续可以通过查询计算
	}, nil
}

// 获取用户的联系人分组
func (s *ContactService) GetUserContactGroups(ctx context.Context, userID uuid.UUID) ([]*model.ContactGroupRes, error) {
	groups, err := s.contactDao.GetUserContactGroups(ctx, userID)
	if err != nil {
		return nil, err
	}

	var results []*model.ContactGroupRes
	for _, group := range groups {
		// 计算每个分组的联系人数量
		count, err := s.getContactCountInGroup(ctx, userID, group.Name)
		if err != nil {
			count = 0
		}

		results = append(results, &model.ContactGroupRes{
			ID:        group.ID,
			Name:      group.Name,
			Sort:      group.Sort,
			CreatedAt: group.CreatedAt,
			Count:     count,
		})
	}

	return results, nil
}

// 更新联系人分组
func (s *ContactService) UpdateContactGroup(ctx context.Context, userID, groupID uuid.UUID, name string, sort int) error {
	return s.contactDao.UpdateContactGroup(ctx, userID, groupID, name, sort)
}

// 删除联系人分组
func (s *ContactService) DeleteContactGroup(ctx context.Context, userID, groupID uuid.UUID) error {
	return s.contactDao.DeleteContactGroup(ctx, userID, groupID)
}

// 私有方法：将Contact转换为ContactRes
func (s *ContactService) toContactRes(contact *model.Contact) *model.ContactRes {
	return &model.ContactRes{
		ID:          contact.ID,
		ContactID:   contact.ContactID,
		ContactType: contact.ContactType,
		Nickname:    contact.Nickname,
		Group:       contact.Group,
		CreatedAt:   contact.CreatedAt,
		UpdatedAt:   contact.UpdatedAt,
	}
}

// 获取分组中的联系人数量
func (s *ContactService) getContactCountInGroup(ctx context.Context, userID uuid.UUID, groupName string) (int, error) {
	contacts, err := s.contactDao.GetContactsByGroup(ctx, userID, groupName)
	if err != nil {
		return 0, err
	}
	return len(contacts), nil
}

// 添加联系人错误类型
type ContactError string

func (e ContactError) Error() string {
	return string(e)
}
