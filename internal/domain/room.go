package domain

import (
	"fmt"
	"strings"
	"time"

	"meeting-room/internal/errcode"
)

// Room 会议室实体。
type Room struct {
	ID        uint64 `gorm:"primaryKey" json:"id"`
	Name      string `gorm:"size:64;uniqueIndex;not null" json:"name"`
	Capacity  int    `gorm:"not null" json:"capacity"`
	Location  string `gorm:"size:128" json:"location"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定 GORM 表名。
func (Room) TableName() string { return "rooms" }

// Validate 校验会议室名称与容量。
func (r *Room) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("validate room name: %w", errcode.ErrInvalidParam)
	}
	if r.Capacity <= 0 {
		return fmt.Errorf("validate room %q capacity %d: %w", r.Name, r.Capacity, errcode.ErrInvalidParam)
	}
	return nil
}
