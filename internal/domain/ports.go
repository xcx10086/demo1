package domain

import (
	"context"
	"time"
)

// RoomRepository 会议室仓储接口。
type RoomRepository interface {
	// Create 写入会议室，名称冲突映射为 ErrRoomNameExists。
	Create(ctx context.Context, room *Room) error
	// GetByID 按 ID 查询，不存在时映射为 ErrRoomNotFound。
	GetByID(ctx context.Context, id uint64) (*Room, error)
	// List 返回全部会议室。
	List(ctx context.Context) ([]Room, error)
	// Update 更新会议室。
	Update(ctx context.Context, room *Room) error
	// Delete 删除会议室。
	Delete(ctx context.Context, id uint64) error
}

// BookingFilter 预订查询条件；零值字段表示不过滤。
type BookingFilter struct {
	From   time.Time
	To     time.Time
	RoomID uint64
	Booker string
}

// BookingRepository 预订仓储接口。跨表写入（预订 + 审计）必须事务化。
type BookingRepository interface {
	// Create 事务写入预订与审计记录。
	Create(ctx context.Context, b *Booking, audit *AuditLog) error
	// GetByID 按 ID 查询，不存在时映射为 ErrBookingNotFound。
	GetByID(ctx context.Context, id uint64) (*Booking, error)
	// UpdateStatus 条件更新状态 from → to（带审计），状态不符时返回 ErrInvalidTransition。
	UpdateStatus(ctx context.Context, id uint64, from, to BookingStatus, audit *AuditLog) error
	// ExpireCompleted 将结束时间早于 now 的 pending 预订批量落定为 completed（含审计）。
	ExpireCompleted(ctx context.Context, now time.Time) error
	// List 按过滤条件查询预订。
	List(ctx context.Context, filter BookingFilter) ([]Booking, error)
	// FindOverlaps 查询某会议室在 [start, end) 内的占用（pending/completed）。
	FindOverlaps(ctx context.Context, roomID uint64, start, end time.Time) ([]Booking, error)
	// CountByRoom 统计会议室关联预订总数（含已取消），用于删除保护。
	CountByRoom(ctx context.Context, roomID uint64) (int64, error)
}

// ReleaseFunc 释放锁的回调。
type ReleaseFunc func()

// LockManager 会议室级互斥锁，串行化同一会议室的「冲突检测 + 写入」。
// 单实例部署用内存实现，多实例可替换为 Redis 分布式锁实现。
type LockManager interface {
	// Lock 获取指定 key 的锁，返回释放函数。
	Lock(key string) ReleaseFunc
}
