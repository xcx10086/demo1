// Package infra 基础设施实现：数据库连接与内存锁。
package infra

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"meeting-room/internal/domain"
)

// NewDB 打开 SQLite 数据库并自动迁移表结构。本地形态：文件库 meeting.db，
// 换 MySQL 只需替换此处驱动与 DSN（模型写法保持 MySQL 兼容）。
func NewDB(dsn string) (*gorm.DB, error) {
	if dsn == "" {
		dsn = "meeting.db"
	}
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", dsn, err)
	}
	if err := db.AutoMigrate(&domain.Room{}, &domain.Booking{}, &domain.AuditLog{}); err != nil {
		return nil, fmt.Errorf("automigrate: %w", err)
	}
	return db, nil
}
