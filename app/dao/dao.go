package dao

import (
	"context"
	"fmt"
	"im-system/app/config"
	"im-system/app/model"
	"time"

	"github.com/gogf/gf/v2/os/glog"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 全局数据库连接实例
var db *gorm.DB

// InitDAOs 初始化DAO层
func InitDAOs(ctx context.Context, logger *glog.Logger) error {
	// 获取数据库配置
	cfg := config.GetConfig()

	// 构建数据库连接字符串
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Database,
		cfg.Database.Charset,
	)

	// 配置GORM
	gormConfig := &gorm.Config{}

	// 连接数据库
	var err error
	db, err = gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		return fmt.Errorf("数据库连接失败: %w", err)
	}

	// 获取通用数据库对象并设置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("获取数据库对象失败: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpen)
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdle)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.Database.MaxLife) * time.Second)

	// 自动迁移数据库表结构
	if err := AutoMigrate(ctx); err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	logger.Info(ctx, "DAO层初始化成功")
	return nil
}

// AutoMigrate 自动迁移数据库表结构
func AutoMigrate(ctx context.Context) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Channel{},
		&model.ChannelMember{},
		&model.Message{},
		&model.Contact{},
		&model.ContactGroup{},
	)
}

// GetDB 获取数据库连接
func GetDB(ctx context.Context) *gorm.DB {
	return db.WithContext(ctx)
}
