package usecase

import (
	"context"
	"fmt"
	"time"

	"meeting-room/internal/domain"
	"meeting-room/internal/errcode"
)

// BookingUseCase 预订用例：创建（含冲突检测）、取消、查询。
type BookingUseCase struct {
	rooms    domain.RoomRepository
	bookings domain.BookingRepository
	locks    domain.LockManager
}

// NewBookingUseCase 构造预订用例。
func NewBookingUseCase(rooms domain.RoomRepository, bookings domain.BookingRepository, locks domain.LockManager) *BookingUseCase {
	return &BookingUseCase{rooms: rooms, bookings: bookings, locks: locks}
}

// CreateBooking 创建预订：校验 → 加会议室锁 → 冲突检测 → 事务写入（含审计）。
// 同一会议室的检测与写入被锁串行化，保证单实例下的并发正确性。
func (u *BookingUseCase) CreateBooking(ctx context.Context, b *domain.Booking) error {
	if _, err := u.rooms.GetByID(ctx, b.RoomID); err != nil {
		return fmt.Errorf("create booking: %w", err)
	}
	if err := b.Validate(); err != nil {
		return fmt.Errorf("create booking: %w", err)
	}

	unlock := u.locks.Lock(fmt.Sprintf("room:%d", b.RoomID))
	defer unlock()

	overlaps, err := u.bookings.FindOverlaps(ctx, b.RoomID, b.StartTime, b.EndTime)
	if err != nil {
		return fmt.Errorf("create booking: %w", err)
	}
	if len(overlaps) > 0 {
		return fmt.Errorf("create booking room=%d conflict with booking %d: %w",
			b.RoomID, overlaps[0].ID, errcode.ErrBookingConflict)
	}

	audit := &domain.AuditLog{Action: string(domain.AuditCreate), Operator: b.Booker}
	if err := u.bookings.Create(ctx, b, audit); err != nil {
		return fmt.Errorf("create booking: %w", err)
	}
	return nil
}

// CancelBooking 取消预订（仅 pending → cancelled），写入审计。
func (u *BookingUseCase) CancelBooking(ctx context.Context, id uint64, operator string) (*domain.Booking, error) {
	b, err := u.bookings.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("cancel booking: %w", err)
	}
	if err := b.Cancel(); err != nil {
		return nil, fmt.Errorf("cancel booking: %w", err)
	}
	audit := &domain.AuditLog{Action: string(domain.AuditCancel), Operator: operator}
	if err := u.bookings.UpdateStatus(ctx, id, domain.StatusPending, domain.StatusCancelled, audit); err != nil {
		return nil, fmt.Errorf("cancel booking: %w", err)
	}
	return b, nil
}

// ListBookings 按过滤条件查询预订，并顺带把已过期的 pending 落定为 completed。
func (u *BookingUseCase) ListBookings(ctx context.Context, filter domain.BookingFilter) ([]domain.Booking, error) {
	if err := u.bookings.ExpireCompleted(ctx, time.Now().UTC()); err != nil {
		return nil, fmt.Errorf("list bookings: %w", err)
	}
	bookings, err := u.bookings.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list bookings: %w", err)
	}
	return bookings, nil
}

// GetBooking 按 ID 查询预订详情。
func (u *BookingUseCase) GetBooking(ctx context.Context, id uint64) (*domain.Booking, error) {
	b, err := u.bookings.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get booking: %w", err)
	}
	return b, nil
}
