package dao

import (
	"context"
	"im-system/app/model"

	"github.com/google/uuid"
)

// ContactDao 联系人数据访问接口
type ContactDao interface {
	// 联系人管理
	CreateContact(ctx context.Context, userID uuid.UUID, req model.CreateContactReq) (*model.Contact, error)
	DeleteContact(ctx context.Context, userID, contactID uuid.UUID) error
	UpdateContact(ctx context.Context, userID, contactID uuid.UUID, req model.UpdateContactReq) (*model.Contact, error)
	GetContact(ctx context.Context, userID, contactID uuid.UUID) (*model.Contact, error)
	GetUserContacts(ctx context.Context, userID uuid.UUID) ([]*model.Contact, error)
	GetContactsByGroup(ctx context.Context, userID uuid.UUID, group string) ([]*model.Contact, error)

	// 联系人分组管理
	CreateContactGroup(ctx context.Context, userID uuid.UUID, req model.CreateContactGroupReq) (*model.ContactGroup, error)
	GetUserContactGroups(ctx context.Context, userID uuid.UUID) ([]*model.ContactGroup, error)
	UpdateContactGroup(ctx context.Context, userID, groupID uuid.UUID, name string, sort int) error
	DeleteContactGroup(ctx context.Context, userID, groupID uuid.UUID) error

	// 检查联系人是否存在
	IsContactExists(ctx context.Context, userID, contactID uuid.UUID) (bool, error)
}

type contactDao struct{}

var ContactDaoInstance = &contactDao{}

func (d *contactDao) CreateContact(ctx context.Context, userID uuid.UUID, req model.CreateContactReq) (*model.Contact, error) {
	db := GetDB(ctx)
	contact := &model.Contact{
		ID:          uuid.New(),
		UserID:      userID,
		ContactID:   req.ContactID,
		ContactType: req.ContactType,
		Nickname:    req.Nickname,
		Group:       req.Group,
	}

	if err := db.Create(contact).Error; err != nil {
		return nil, err
	}

	return contact, nil
}

func (d *contactDao) DeleteContact(ctx context.Context, userID, contactID uuid.UUID) error {
	db := GetDB(ctx)
	return db.Where("user_id = ? AND contact_id = ?", userID, contactID).Delete(&model.Contact{}).Error
}

func (d *contactDao) UpdateContact(ctx context.Context, userID, contactID uuid.UUID, req model.UpdateContactReq) (*model.Contact, error) {
	db := GetDB(ctx)
	contact := &model.Contact{}

	if err := db.Where("user_id = ? AND contact_id = ?", userID, contactID).First(contact).Error; err != nil {
		return nil, err
	}

	if req.Nickname != "" {
		contact.Nickname = req.Nickname
	}
	if req.Group != "" {
		contact.Group = req.Group
	}

	if err := db.Save(contact).Error; err != nil {
		return nil, err
	}

	return contact, nil
}

func (d *contactDao) GetContact(ctx context.Context, userID, contactID uuid.UUID) (*model.Contact, error) {
	db := GetDB(ctx)
	contact := &model.Contact{}
	if err := db.Where("user_id = ? AND contact_id = ?", userID, contactID).First(contact).Error; err != nil {
		return nil, err
	}
	return contact, nil
}

func (d *contactDao) GetUserContacts(ctx context.Context, userID uuid.UUID) ([]*model.Contact, error) {
	db := GetDB(ctx)
	var contacts []*model.Contact
	if err := db.Where("user_id = ?", userID).Order("created_at desc").Find(&contacts).Error; err != nil {
		return nil, err
	}
	return contacts, nil
}

func (d *contactDao) GetContactsByGroup(ctx context.Context, userID uuid.UUID, group string) ([]*model.Contact, error) {
	db := GetDB(ctx)
	var contacts []*model.Contact
	if err := db.Where("user_id = ? AND `group` = ?", userID, group).Order("created_at desc").Find(&contacts).Error; err != nil {
		return nil, err
	}
	return contacts, nil
}

func (d *contactDao) CreateContactGroup(ctx context.Context, userID uuid.UUID, req model.CreateContactGroupReq) (*model.ContactGroup, error) {
	db := GetDB(ctx)
	group := &model.ContactGroup{
		ID:     uuid.New(),
		UserID: userID,
		Name:   req.Name,
		Sort:   req.Sort,
	}

	if err := db.Create(group).Error; err != nil {
		return nil, err
	}

	return group, nil
}

func (d *contactDao) GetUserContactGroups(ctx context.Context, userID uuid.UUID) ([]*model.ContactGroup, error) {
	db := GetDB(ctx)
	var groups []*model.ContactGroup
	if err := db.Where("user_id = ?", userID).Order("sort asc").Find(&groups).Error; err != nil {
		return nil, err
	}
	return groups, nil
}

func (d *contactDao) UpdateContactGroup(ctx context.Context, userID, groupID uuid.UUID, name string, sort int) error {
	db := GetDB(ctx)
	return db.Model(&model.ContactGroup{}).
		Where("user_id = ? AND id = ?", userID, groupID).
		Updates(map[string]interface{}{
			"name": name,
			"sort": sort,
		}).Error
}

func (d *contactDao) DeleteContactGroup(ctx context.Context, userID, groupID uuid.UUID) error {
	db := GetDB(ctx)
	// 先删除分组下的所有联系人
	if err := db.Where("user_id = ? AND `group` = (SELECT name FROM contact_groups WHERE id = ? AND user_id = ?)",
		userID, groupID, userID).Delete(&model.Contact{}).Error; err != nil {
		return err
	}

	return db.Where("user_id = ? AND id = ?", userID, groupID).Delete(&model.ContactGroup{}).Error
}

func (d *contactDao) IsContactExists(ctx context.Context, userID, contactID uuid.UUID) (bool, error) {
	db := GetDB(ctx)
	var count int64
	if err := db.Model(&model.Contact{}).
		Where("user_id = ? AND contact_id = ?", userID, contactID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
