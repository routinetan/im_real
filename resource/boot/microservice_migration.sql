-- 联系人表
CREATE TABLE IF NOT EXISTS contacts (
    id CHAR(36) PRIMARY KEY,
    user_id CHAR(36) NOT NULL,
    contact_id CHAR(36) NOT NULL,
    contact_type ENUM('user', 'channel') NOT NULL DEFAULT 'user',
    nickname VARCHAR(255),
    group_name VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY unique_user_contact (user_id, contact_id),
    INDEX idx_user_id (user_id),
    INDEX idx_contact_id (contact_id),
    INDEX idx_group_name (group_name)
);

-- 联系人分组表
CREATE TABLE IF NOT EXISTS contact_groups (
    id CHAR(36) PRIMARY KEY,
    user_id CHAR(36) NOT NULL,
    name VARCHAR(255) NOT NULL,
    sort INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY unique_user_group (user_id, name),
    INDEX idx_user_id (user_id),
    INDEX idx_sort (sort)
);

-- 频道表 (重命名groups表)
RENAME TABLE IF EXISTS groups TO channels;
ALTER TABLE channels 
    CHANGE COLUMN group_id channel_id CHAR(36) NOT NULL,
    CHANGE COLUMN group_name channel_name VARCHAR(255) NOT NULL,
    CHANGE COLUMN group_description channel_description TEXT,
    CHANGE COLUMN group_type channel_type ENUM('private', 'public', 'group') NOT NULL DEFAULT 'private';

-- 频道成员表 (重命名group_members表)
RENAME TABLE IF EXISTS group_members TO channel_members;
ALTER TABLE channel_members
    CHANGE COLUMN group_id channel_id CHAR(36) NOT NULL,
    CHANGE COLUMN member_role member_role ENUM('owner', 'admin', 'member') NOT NULL DEFAULT 'member',
    CHANGE COLUMN joined_at joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHANGE COLUMN status status ENUM('active', 'inactive') NOT NULL DEFAULT 'active';

-- 消息表更新
ALTER TABLE messages 
    CHANGE COLUMN to_group_id to_channel_id CHAR(36);

-- 消息索引更新
DROP INDEX IF EXISTS idx_messages_to_group_id;
CREATE INDEX idx_messages_to_channel_id ON messages (to_channel_id);

-- 添加外键约束
ALTER TABLE contacts
    ADD CONSTRAINT fk_contacts_user_id 
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE contacts
    ADD CONSTRAINT fk_contacts_contact_id 
    FOREIGN KEY (contact_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE contact_groups
    ADD CONSTRAINT fk_contact_groups_user_id 
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE channel_members
    ADD CONSTRAINT fk_channel_members_user_id 
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE channel_members
    ADD CONSTRAINT fk_channel_members_channel_id 
    FOREIGN KEY (channel_id) REFERENCES channels(channel_id) ON DELETE CASCADE;

-- 消息表外键更新
ALTER TABLE messages
    ADD CONSTRAINT fk_messages_to_channel_id 
    FOREIGN KEY (to_channel_id) REFERENCES channels(channel_id) ON DELETE CASCADE;