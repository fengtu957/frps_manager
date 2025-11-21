package dao

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/fengtu957/frps_manager/internal/conf"
	"github.com/fengtu957/frps_manager/internal/domain"

	"github.com/glebarez/sqlite"
	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
)

// DB 数据库实例
type DB struct {
	db     *gorm.DB
	logger *log.Helper
}

// NewDB 创建数据库连接
func NewDB(config *conf.ServerDatabase, logger log.Logger) (*DB, error) {
	helper := log.NewHelper(logger)

	if config == nil || config.SQLitePath == "" {
		helper.Error("数据库配置不能为空")
		return nil, fmt.Errorf("数据库配置不能为空")
	}

	// 确保数据库目录存在
	dbPath := config.SQLitePath
	dbDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		helper.Errorf("创建数据库目录失败: %v", err)
		return nil, fmt.Errorf("创建数据库目录失败: %w", err)
	}

	// 尝试连接SQLite数据库
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		helper.Warnf("连接数据库失败: %v，尝试创建新数据库", err)

		// 如果数据库文件存在，尝试备份旧数据库
		if _, statErr := os.Stat(dbPath); statErr == nil {
			backupPath := dbPath + ".backup." + fmt.Sprintf("%d", os.Getpid())
			if renameErr := os.Rename(dbPath, backupPath); renameErr == nil {
				helper.Infof("已备份旧数据库到: %s", backupPath)
			} else {
				// 如果重命名失败，尝试删除
				if removeErr := os.Remove(dbPath); removeErr == nil {
					helper.Infof("已删除损坏的数据库文件: %s", dbPath)
				} else {
					helper.Warnf("无法删除损坏的数据库文件: %v", removeErr)
				}
			}
		}

		// 重新尝试创建和连接数据库
		db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
		if err != nil {
			helper.Errorf("创建新数据库失败: %v", err)
			return nil, fmt.Errorf("创建新数据库失败: %w", err)
		}

		helper.Infof("已创建新数据库: %s", dbPath)
	} else {
		helper.Infof("数据库连接成功: %s", dbPath)
	}

	// 自动迁移
	if err := db.AutoMigrate(&domain.FrpsInstance{}); err != nil {
		helper.Errorf("数据库迁移失败: %v", err)
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	return &DB{
		db:     db,
		logger: helper,
	}, nil
}

// GetDB 获取GORM数据库实例
func (d *DB) GetDB() *gorm.DB {
	return d.db
}

// Close 关闭数据库连接（SQLite通常不需要显式关闭）
func (d *DB) Close() error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
