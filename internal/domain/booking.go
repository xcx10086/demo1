// Package domain 领域层：实体、状态机与仓储接口（不依赖外层实现）。
package domain

import (
	"fmt"
	"time"

	"meeting-room/internal/errcode"
)

const (
	// SlotGranularity 预订时间粒度（分钟），起止时间必须按其对齐。
	SlotGranularity = 15
	// MaxBookingDuration 单次预订最大时长。
	MaxBookingDuration = 24 * time.Hour
)

// BookingStatus 预订状态，流转仅允许 pending → cancelled / completed。
type BookingStatus string

const (
	// StatusPending 已创建、待使用。
	StatusPending BookingStatus = "pending"
	// StatusCancelled 已取消，不再占用会议室。
	StatusCancelled BookingStatus = "cancelled"
	// StatusCompleted 已完成（结束时间已过）。
	StatusCompleted BookingStatus = "completed"
)

// Booking 预订实体。时间统一以 UTC 存储，展示层负责时区转换。
type Booking struct {
	ID        uint64        `gorm:"primaryKey" json:"id"`
	RoomID    uint64        `gorm:"index;not null" json:"room_id"`
	Booker    string        `gorm:"size:64;not null" json:"booker"`
	Title     string        `gorm:"size:128" json:"title"`
	StartTime time.Time     `gorm:"index;not null" json:"start_time"`
	EndTime   time.Time     `gorm:"index;not null" json:"end_time"`
	Status    BookingStatus `gorm:"size:16;index;not null;default:pending" json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// TableName 指定 GORM 表名。
func (Booking) TableName() string { return "bookings" }

// Validate 校验预订基础约束：15 分钟粒度、时间顺序、时长上限。
func (b *Booking) Validate() error {
	if !b.EndTime.After(b.StartTime) {
		return fmt.Errorf("validate booking %s ~ %s: %w", b.StartTime, b.EndTime, errcode.ErrInvalidSlot)
	}
	if b.EndTime.Sub(b.StartTime) > MaxBookingDuration {
		return fmt.Errorf("validate booking duration %s: %w", b.EndTime.Sub(b.StartTime), errcode.ErrInvalidSlot)
	}
	if !alignedToSlot(b.StartTime) || !alignedToSlot(b.EndTime) {
		return fmt.Errorf("validate booking %s ~ %s: %w", b.StartTime, b.EndTime, errcode.ErrInvalidSlot)
	}
	return nil
}

// alignedToSlot 判断时刻是否对齐到 15 分钟粒度（秒与纳秒须为零）。
func alignedToSlot(t time.Time) bool {
	return t.Second() == 0 && t.Nanosecond() == 0 && t.Minute()%SlotGranularity == 0
}

// Overlaps 判断两个预订时间段是否重叠；边界相接（一方的结束等于另一方的开始）不算冲突。
func (b *Booking) Overlaps(other *Booking) bool {
	return b.StartTime.Before(other.EndTime) && other.StartTime.Before(b.EndTime)
}

// Cancel 将预订从 pending 流转为 cancelled；其余状态拒绝。
func (b *Booking) Cancel() error {
	if b.Status != StatusPending {
		return fmt.Errorf("cancel booking %d in status %s: %w", b.ID, b.Status, errcode.ErrInvalidTransition)
	}
	b.Status = StatusCancelled
	return nil
}

// Expire 将结束时间已过的 pending 预订落定为 completed。
func (b *Booking) Expire() error {
	if b.Status != StatusPending {
		return fmt.Errorf("expire booking %d in status %s: %w", b.ID, b.Status, errcode.ErrInvalidTransition)
	}
	b.Status = StatusCompleted
	return nil
}
