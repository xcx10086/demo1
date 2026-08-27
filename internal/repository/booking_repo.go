package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"meeting-room/internal/domain"
	"meeting-room/internal/errcode"
)

// BookingRepo BookingRepository 的 GORM 实现。跨表写入（预订 + 审计）使用事务保证一致性。
type BookingRepo struct {
	db *gorm.DB
}

// NewBookingRepo 构造预订仓储。
func NewBookingRepo(db *gorm.DB) *BookingRepo { return &BookingRepo{db: db} }

// Create 事务写入预订与审计记录。
func (r *BookingRepo) Create(ctx context.Context, b *domain.Booking, audit *domain.AuditLog) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(b).Error; err != nil {
			return fmt.Errorf("insert booking: %w", err)
		}
		audit.BookingID = b.ID
		if err := tx.Create(audit).Error; err != nil {
			return fmt.Errorf("insert audit: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("create booking room=%d %s~%s: %w", b.RoomID, b.StartTime, b.EndTime, err)
	}
	return nil
}

// GetByID 按 ID 查询预订，不存在映射为 ErrBookingNotFound。
func (r *BookingRepo) GetByID(ctx context.Context, id uint64) (*domain.Booking, error) {
	var b domain.Booking
	if err := r.db.WithContext(ctx).First(&b, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("get booking %d: %w", id, errcode.ErrBookingNotFound)
		}
		return nil, fmt.Errorf("get booking %d: %w", id, err)
	}
	return &b, nil
}

// UpdateStatus 条件更新状态 from → to（同事务写审计），状态不符返回 ErrInvalidTransition。
func (r *BookingRepo) UpdateStatus(ctx context.Context, id uint64, from, to domain.BookingStatus, audit *domain.AuditLog) error {
	var affected int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&domain.Booking{}).
			Where("id = ? AND status = ?", id, from).
			Update("status", to)
		if res.Error != nil {
			return fmt.Errorf("update status %d %s->%s: %w", id, from, to, res.Error)
		}
		affected = res.RowsAffected
		if affected == 0 {
			return fmt.Errorf("update status %d %s->%s: %w", id, from, to, errcode.ErrInvalidTransition)
		}
		audit.BookingID = id
		if err := tx.Create(audit).Error; err != nil {
			return fmt.Errorf("insert audit: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("update booking status: %w", err)
	}
	return nil
}

// ExpireCompleted 将结束时间早于 now 的 pending 预订批量落定为 completed（含审计）。
func (r *BookingRepo) ExpireCompleted(ctx context.Context, now time.Time) error {
	var expired []domain.Booking
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("status = ? AND end_time < ?", domain.StatusPending, now).
			Find(&expired).Error; err != nil {
			return fmt.Errorf("query expired: %w", err)
		}
		if len(expired) == 0 {
			return nil
		}
		ids := make([]uint64, 0, len(expired))
		for _, b := range expired {
			ids = append(ids, b.ID)
		}
		if err := tx.Model(&domain.Booking{}).
			Where("id IN ? AND status = ?", ids, domain.StatusPending).
			Update("status", domain.StatusCompleted).Error; err != nil {
			return fmt.Errorf("batch expire: %w", err)
		}
		logs := make([]domain.AuditLog, 0, len(expired))
		for _, b := range expired {
			logs = append(logs, domain.AuditLog{
				BookingID: b.ID,
				Action:    string(domain.AuditComplete),
				Operator:  "system",
			})
		}
		if err := tx.Create(&logs).Error; err != nil {
			return fmt.Errorf("insert expire audits: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("expire completed: %w", err)
	}
	return nil
}

// List 按过滤条件查询预订。
func (r *BookingRepo) List(ctx context.Context, filter domain.BookingFilter) ([]domain.Booking, error) {
	q := r.db.WithContext(ctx).Model(&domain.Booking{})
	if !filter.From.IsZero() {
		q = q.Where("end_time > ?", filter.From)
	}
	if !filter.To.IsZero() {
		q = q.Where("start_time < ?", filter.To)
	}
	if filter.RoomID != 0 {
		q = q.Where("room_id = ?", filter.RoomID)
	}
	if filter.Booker != "" {
		q = q.Where("booker = ?", filter.Booker)
	}
	var bookings []domain.Booking
	if err := q.Order("start_time").Find(&bookings).Error; err != nil {
		return nil, fmt.Errorf("list bookings %+v: %w", filter, err)
	}
	return bookings, nil
}

// FindOverlaps 查询某会议室在 [start, end) 内的占用（pending/completed）。
// 内存锁保证与写入串行，此查询作为冲突检测的读端。
func (r *BookingRepo) FindOverlaps(ctx context.Context, roomID uint64, start, end time.Time) ([]domain.Booking, error) {
	var bookings []domain.Booking
	err := r.db.WithContext(ctx).
		Where("room_id = ? AND status IN ? AND start_time < ? AND end_time > ?",
			roomID, []domain.BookingStatus{domain.StatusPending, domain.StatusCompleted}, end, start).
		Find(&bookings).Error
	if err != nil {
		return nil, fmt.Errorf("find overlaps room=%d %s~%s: %w", roomID, start, end, err)
	}
	return bookings, nil
}

// CountByRoom 统计会议室关联预订总数（含已取消），用于删除保护。
func (r *BookingRepo) CountByRoom(ctx context.Context, roomID uint64) (int64, error) {
	var n int64
	if err := r.db.WithContext(ctx).Model(&domain.Booking{}).
		Where("room_id = ?", roomID).Count(&n).Error; err != nil {
		return 0, fmt.Errorf("count bookings room=%d: %w", roomID, err)
	}
	return n, nil
}
