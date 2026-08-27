// Package usecase 业务用例层：冲突检测、预订编排。
package usecase

import (
	"context"
	"fmt"

	"meeting-room/internal/domain"
	"meeting-room/internal/errcode"
)

// RoomUseCase 会议室管理用例。
type RoomUseCase struct {
	rooms    domain.RoomRepository
	bookings domain.BookingRepository
}

// NewRoomUseCase 构造会议室用例。
func NewRoomUseCase(rooms domain.RoomRepository, bookings domain.BookingRepository) *RoomUseCase {
	return &RoomUseCase{rooms: rooms, bookings: bookings}
}

// CreateRoom 创建会议室（校验后落库）。
func (u *RoomUseCase) CreateRoom(ctx context.Context, room *domain.Room) error {
	if err := room.Validate(); err != nil {
		return fmt.Errorf("create room: %w", err)
	}
	if err := u.rooms.Create(ctx, room); err != nil {
		return fmt.Errorf("create room: %w", err)
	}
	return nil
}

// UpdateRoom 更新会议室（存在性校验后落库）。
func (u *RoomUseCase) UpdateRoom(ctx context.Context, room *domain.Room) error {
	if _, err := u.rooms.GetByID(ctx, room.ID); err != nil {
		return fmt.Errorf("update room: %w", err)
	}
	if err := room.Validate(); err != nil {
		return fmt.Errorf("update room: %w", err)
	}
	if err := u.rooms.Update(ctx, room); err != nil {
		return fmt.Errorf("update room: %w", err)
	}
	return nil
}

// DeleteRoom 删除会议室；存在关联预订（含已取消）时拒绝。
func (u *RoomUseCase) DeleteRoom(ctx context.Context, id uint64) error {
	if _, err := u.rooms.GetByID(ctx, id); err != nil {
		return fmt.Errorf("delete room: %w", err)
	}
	n, err := u.bookings.CountByRoom(ctx, id)
	if err != nil {
		return fmt.Errorf("delete room: %w", err)
	}
	if n > 0 {
		return fmt.Errorf("delete room %d with %d bookings: %w", id, n, errcode.ErrRoomHasBookings)
	}
	if err := u.rooms.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete room: %w", err)
	}
	return nil
}

// ListRooms 返回全部会议室。
func (u *RoomUseCase) ListRooms(ctx context.Context) ([]domain.Room, error) {
	rooms, err := u.rooms.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	return rooms, nil
}
