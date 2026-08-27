package usecase

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"meeting-room/internal/domain"
	"meeting-room/internal/errcode"
	"meeting-room/internal/infra"
	"meeting-room/internal/repository"
)

// newTestStack 构造基于临时文件 SQLite 的测试栈。
// 不能用 :memory::GORM 连接池下每个连接各自新建独立内存库，会出现 no such table。
func newTestStack(t *testing.T) (*RoomUseCase, *BookingUseCase) {
	t.Helper()
	db, err := infra.NewDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	roomRepo := repository.NewRoomRepo(db)
	bookingRepo := repository.NewBookingRepo(db)
	locks := infra.NewMemoryLock()
	return NewRoomUseCase(roomRepo, bookingRepo), NewBookingUseCase(roomRepo, bookingRepo, locks)
}

func tm(h, m int) time.Time { return time.Date(2027, 1, 15, h, m, 0, 0, time.UTC) }

func mustRoom(t *testing.T, roomUC *RoomUseCase) *domain.Room {
	t.Helper()
	room := &domain.Room{Name: "301", Capacity: 8, Location: "3F"}
	if err := roomUC.CreateRoom(context.Background(), room); err != nil {
		t.Fatalf("create room: %v", err)
	}
	return room
}

func mustCreate(t *testing.T, uc *BookingUseCase, b *domain.Booking) {
	t.Helper()
	if err := uc.CreateBooking(context.Background(), b); err != nil {
		t.Fatalf("create booking %s~%s: %v", b.StartTime, b.EndTime, err)
	}
}

func TestCreateBookingConflict(t *testing.T) {
	roomUC, bookingUC := newTestStack(t)
	room := mustRoom(t, roomUC)
	mustCreate(t, bookingUC, &domain.Booking{
		RoomID: room.ID, Booker: "张三", Title: "周会",
		StartTime: tm(9, 0), EndTime: tm(10, 0),
	})

	cases := []struct {
		name  string
		start time.Time
		end   time.Time
	}{
		{"完全相同", tm(9, 0), tm(10, 0)},
		{"被包含", tm(9, 15), tm(9, 45)},
		{"左半重叠", tm(8, 0), tm(9, 30)},
		{"右半重叠", tm(9, 30), tm(11, 0)},
		{"完全覆盖", tm(8, 0), tm(11, 0)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := bookingUC.CreateBooking(context.Background(), &domain.Booking{
				RoomID: room.ID, Booker: "李四",
				StartTime: tc.start, EndTime: tc.end,
			})
			if !errors.Is(err, errcode.ErrBookingConflict) {
				t.Fatalf("err = %v, want ErrBookingConflict", err)
			}
		})
	}
}

func TestCreateBookingBoundaryTouchOK(t *testing.T) {
	roomUC, bookingUC := newTestStack(t)
	room := mustRoom(t, roomUC)
	mustCreate(t, bookingUC, &domain.Booking{
		RoomID: room.ID, Booker: "张三",
		StartTime: tm(9, 0), EndTime: tm(10, 0),
	})
	// 前边界相接
	mustCreate(t, bookingUC, &domain.Booking{
		RoomID: room.ID, Booker: "李四",
		StartTime: tm(8, 0), EndTime: tm(9, 0),
	})
	// 后边界相接
	mustCreate(t, bookingUC, &domain.Booking{
		RoomID: room.ID, Booker: "王五",
		StartTime: tm(10, 0), EndTime: tm(11, 0),
	})
}

func TestCreateBookingValidation(t *testing.T) {
	roomUC, bookingUC := newTestStack(t)
	room := mustRoom(t, roomUC)
	// 未对齐 15 分钟
	err := bookingUC.CreateBooking(context.Background(), &domain.Booking{
		RoomID: room.ID, Booker: "张三", StartTime: tm(9, 5), EndTime: tm(10, 0),
	})
	if !errors.Is(err, errcode.ErrInvalidSlot) {
		t.Fatalf("err = %v, want ErrInvalidSlot", err)
	}
	// 会议室不存在
	err = bookingUC.CreateBooking(context.Background(), &domain.Booking{
		RoomID: 999, Booker: "张三", StartTime: tm(9, 0), EndTime: tm(10, 0),
	})
	if !errors.Is(err, errcode.ErrRoomNotFound) {
		t.Fatalf("err = %v, want ErrRoomNotFound", err)
	}
}

func TestCancelBooking(t *testing.T) {
	roomUC, bookingUC := newTestStack(t)
	room := mustRoom(t, roomUC)
	b := &domain.Booking{
		RoomID: room.ID, Booker: "张三",
		StartTime: tm(9, 0), EndTime: tm(10, 0),
	}
	mustCreate(t, bookingUC, b)

	// 取消成功
	got, err := bookingUC.CancelBooking(context.Background(), b.ID, "张三")
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if got.Status != domain.StatusCancelled {
		t.Fatalf("status = %s, want cancelled", got.Status)
	}
	// 重复取消 → 状态机拒绝
	if _, err := bookingUC.CancelBooking(context.Background(), b.ID, "张三"); !errors.Is(err, errcode.ErrInvalidTransition) {
		t.Fatalf("double cancel err = %v, want ErrInvalidTransition", err)
	}
	// 取消后相同时段可再次预订
	mustCreate(t, bookingUC, &domain.Booking{
		RoomID: room.ID, Booker: "李四",
		StartTime: tm(9, 0), EndTime: tm(10, 0),
	})
}

// TestConcurrentCreateBooking 并发抢同一时段：内存锁串行化「检测+写入」，
// 只允许一个成功，其余必须收到冲突错误。go test -race 下同时验证数据竞争。
func TestConcurrentCreateBooking(t *testing.T) {
	roomUC, bookingUC := newTestStack(t)
	room := mustRoom(t, roomUC)

	const n = 20
	var wg sync.WaitGroup
	var mu sync.Mutex
	conflicts, others := 0, 0
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			err := bookingUC.CreateBooking(context.Background(), &domain.Booking{
				RoomID: room.ID, Booker: "user",
				StartTime: tm(9, 0), EndTime: tm(10, 0),
			})
			mu.Lock()
			defer mu.Unlock()
			if errors.Is(err, errcode.ErrBookingConflict) {
				conflicts++
			} else if err != nil {
				others++
			}
		}(i)
	}
	wg.Wait()

	if conflicts != n-1 || others != 0 {
		t.Fatalf("conflicts = %d, others = %d, want conflicts = %d, others = 0", conflicts, others, n-1)
	}
	// 查库确认只有一条有效预订
	bookings, err := bookingUC.ListBookings(context.Background(), domain.BookingFilter{
		From: tm(0, 0), To: tm(23, 59),
	})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(bookings) != 1 {
		t.Fatalf("bookings = %d, want 1", len(bookings))
	}
}

func TestDeleteRoomGuard(t *testing.T) {
	roomUC, bookingUC := newTestStack(t)
	room := mustRoom(t, roomUC)
	// 删除无预订的房间
	if err := roomUC.DeleteRoom(context.Background(), room.ID); err != nil {
		t.Fatalf("delete empty room: %v", err)
	}
	// 有预订的房间拒绝删除
	room2 := mustRoom(t, roomUC)
	mustCreate(t, bookingUC, &domain.Booking{
		RoomID: room2.ID, Booker: "张三",
		StartTime: tm(9, 0), EndTime: tm(10, 0),
	})
	if err := roomUC.DeleteRoom(context.Background(), room2.ID); !errors.Is(err, errcode.ErrRoomHasBookings) {
		t.Fatalf("err = %v, want ErrRoomHasBookings", err)
	}
}

func TestDuplicateRoomName(t *testing.T) {
	roomUC, _ := newTestStack(t)
	mustRoom(t, roomUC)
	err := roomUC.CreateRoom(context.Background(), &domain.Room{Name: "301", Capacity: 4})
	if !errors.Is(err, errcode.ErrRoomNameExists) {
		t.Fatalf("err = %v, want ErrRoomNameExists", err)
	}
}
