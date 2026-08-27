// Package repository GORM 仓储实现层。
package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"meeting-room/internal/domain"
	"meeting-room/internal/errcode"
)

// RoomRepo RoomRepository 的 GORM 实现。
type RoomRepo struct {
	db *gorm.DB
}

// NewRoomRepo 构造会议室仓储。
func NewRoomRepo(db *gorm.DB) *RoomRepo { return &RoomRepo{db: db} }

// Create 写入会议室，唯一索引冲突映射为 ErrRoomNameExists。
func (r *RoomRepo) Create(ctx context.Context, room *domain.Room) error {
	if err := r.db.WithContext(ctx).Create(room).Error; err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("create room %q: %w", room.Name, errcode.ErrRoomNameExists)
		}
		return fmt.Errorf("create room %q: %w", room.Name, err)
	}
	return nil
}

// GetByID 按 ID 查询会议室，不存在映射为 ErrRoomNotFound。
func (r *RoomRepo) GetByID(ctx context.Context, id uint64) (*domain.Room, error) {
	var room domain.Room
	if err := r.db.WithContext(ctx).First(&room, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("get room %d: %w", id, errcode.ErrRoomNotFound)
		}
		return nil, fmt.Errorf("get room %d: %w", id, err)
	}
	return &room, nil
}

// List 返回全部会议室。
func (r *RoomRepo) List(ctx context.Context) ([]domain.Room, error) {
	var rooms []domain.Room
	if err := r.db.WithContext(ctx).Order("id").Find(&rooms).Error; err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	return rooms, nil
}

// Update 更新会议室。
func (r *RoomRepo) Update(ctx context.Context, room *domain.Room) error {
	if err := r.db.WithContext(ctx).Save(room).Error; err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("update room %q: %w", room.Name, errcode.ErrRoomNameExists)
		}
		return fmt.Errorf("update room %q: %w", room.Name, err)
	}
	return nil
}

// Delete 删除会议室。
func (r *RoomRepo) Delete(ctx context.Context, id uint64) error {
	if err := r.db.WithContext(ctx).Delete(&domain.Room{}, id).Error; err != nil {
		return fmt.Errorf("delete room %d: %w", id, err)
	}
	return nil
}

// isUniqueViolation 判断是否唯一约束冲突（SQLite/MySQL 文案兼容）。
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate")
}

// MapTo 参数便捷函数：检查房间名重复（更新时排除自身）。
func (r *RoomRepo) dbWithContext() *gorm.DB { return r.db }
