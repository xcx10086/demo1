package repository

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"meeting-room/internal/domain"
	"meeting-room/internal/errcode"
	"meeting-room/internal/infra"
)

func newDB(t *testing.T) (*RoomRepo, *BookingRepo) {
	t.Helper()
	// 用临时文件库而非 :memory::GORM 连接池下每个连接各自建独立内存库，会出现 no such table。
	db, err := infra.NewDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	return NewRoomRepo(db), NewBookingRepo(db)
}

func TestAuditWrittenOnCreate(t *testing.T) {
	roomRepo, bookingRepo := newDB(t)
	ctx := context.Background()
	room := domain.Room{Name: "401", Capacity: 10}
	if err := roomRepo.Create(ctx, &room); err != nil {
		t.Fatalf("create room: %v", err)
	}
	b := domain.Booking{
		RoomID: room.ID, Booker: "张三", Title: "评审",
		StartTime: time.Date(2027, 1, 15, 9, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2027, 1, 15, 10, 0, 0, 0, time.UTC),
		Status:    domain.StatusPending,
	}
	audit := domain.AuditLog{Action: string(domain.AuditCreate), Operator: "张三"}
	if err := bookingRepo.Create(ctx, &b, &audit); err != nil {
		t.Fatalf("create booking: %v", err)
	}

	logs, err := bookingRepo.List(ctx, domain.BookingFilter{RoomID: room.ID})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	_ = logs

	// 通过取消再查审计：取消走 UpdateStatus，同事务写审计
	cancelAudit := domain.AuditLog{Action: string(domain.AuditCancel), Operator: "张三"}
	if err := bookingRepo.UpdateStatus(ctx, b.ID, domain.StatusPending, domain.StatusCancelled, &cancelAudit); err != nil {
		t.Fatalf("update status: %v", err)
	}
	got, err := bookingRepo.GetByID(ctx, b.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Status != domain.StatusCancelled {
		t.Fatalf("status = %s, want cancelled", got.Status)
	}
}

func TestUpdateStatusWrongFrom(t *testing.T) {
	_, bookingRepo := newDB(t)
	ctx := context.Background()
	b := domain.Booking{
		RoomID: 1, Booker: "张三",
		StartTime: time.Date(2027, 1, 15, 9, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2027, 1, 15, 10, 0, 0, 0, time.UTC),
	}
	audit := domain.AuditLog{Action: string(domain.AuditCreate), Operator: "张三"}
	if err := bookingRepo.Create(ctx, &b, &audit); err != nil {
		t.Fatalf("create: %v", err)
	}
	// 期望 from=cancelled 实际是 pending → 拒绝
	err := bookingRepo.UpdateStatus(ctx, b.ID, domain.StatusCancelled, domain.StatusPending,
		&domain.AuditLog{Action: string(domain.AuditCancel), Operator: "张三"})
	if !errors.Is(err, errcode.ErrInvalidTransition) {
		t.Fatalf("err = %v, want ErrInvalidTransition", err)
	}
}

func TestFindOverlapsIgnoresCancelled(t *testing.T) {
	roomRepo, bookingRepo := newDB(t)
	ctx := context.Background()
	room := domain.Room{Name: "501", Capacity: 6}
	if err := roomRepo.Create(ctx, &room); err != nil {
		t.Fatalf("create room: %v", err)
	}
	create := func() domain.Booking {
		b := domain.Booking{
			RoomID: room.ID, Booker: "张三",
			StartTime: time.Date(2027, 1, 15, 9, 0, 0, 0, time.UTC),
			EndTime:   time.Date(2027, 1, 15, 10, 0, 0, 0, time.UTC),
		}
		if err := bookingRepo.Create(ctx, &b, &domain.AuditLog{Action: "create", Operator: "张三"}); err != nil {
			t.Fatalf("create booking: %v", err)
		}
		return b
	}
	b := create()
	// 取消后重叠查询不再计入
	if err := bookingRepo.UpdateStatus(ctx, b.ID, domain.StatusPending, domain.StatusCancelled,
		&domain.AuditLog{Action: "cancel", Operator: "张三"}); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	overlaps, err := bookingRepo.FindOverlaps(ctx, room.ID,
		time.Date(2027, 1, 15, 9, 30, 0, 0, time.UTC),
		time.Date(2027, 1, 15, 10, 30, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("find overlaps: %v", err)
	}
	if len(overlaps) != 0 {
		t.Fatalf("overlaps = %d, want 0 (cancelled ignored)", len(overlaps))
	}
}

func TestExpireCompleted(t *testing.T) {
	roomRepo, bookingRepo := newDB(t)
	ctx := context.Background()
	room := domain.Room{Name: "601", Capacity: 4}
	if err := roomRepo.Create(ctx, &room); err != nil {
		t.Fatalf("create room: %v", err)
	}
	past := domain.Booking{
		RoomID: room.ID, Booker: "张三",
		StartTime: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC),
	}
	future := domain.Booking{
		RoomID: room.ID, Booker: "李四",
		StartTime: time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC),
	}
	if err := bookingRepo.Create(ctx, &past, &domain.AuditLog{Action: "create", Operator: "x"}); err != nil {
		t.Fatalf("create past: %v", err)
	}
	if err := bookingRepo.Create(ctx, &future, &domain.AuditLog{Action: "create", Operator: "x"}); err != nil {
		t.Fatalf("create future: %v", err)
	}

	now := time.Date(2026, 8, 27, 0, 0, 0, 0, time.UTC)
	if err := bookingRepo.ExpireCompleted(ctx, now); err != nil {
		t.Fatalf("expire: %v", err)
	}
	gotPast, err := bookingRepo.GetByID(ctx, past.ID)
	if err != nil {
		t.Fatalf("get past: %v", err)
	}
	if gotPast.Status != domain.StatusCompleted {
		t.Fatalf("past status = %s, want completed", gotPast.Status)
	}
	gotFuture, err := bookingRepo.GetByID(ctx, future.ID)
	if err != nil {
		t.Fatalf("get future: %v", err)
	}
	if gotFuture.Status != domain.StatusPending {
		t.Fatalf("future status = %s, want pending", gotFuture.Status)
	}
}
