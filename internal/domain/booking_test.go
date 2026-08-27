package domain

import (
	"testing"
	"time"
)

func at(h, m int) time.Time { return time.Date(2026, 8, 27, h, m, 0, 0, time.UTC) }

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		start   time.Time
		end     time.Time
		wantErr bool
	}{
		{"正常一小时", at(9, 0), at(10, 0), false},
		{"边界相接 15 分钟", at(9, 0), at(9, 15), false},
		{"结束等于开始", at(9, 0), at(9, 0), true},
		{"结束早于开始", at(10, 0), at(9, 0), true},
		{"开始未对齐", at(9, 5), at(10, 0), true},
		{"结束未对齐", at(9, 0), at(10, 10), true},
		{"超出 24 小时", at(9, 0), at(9, 0).Add(24*time.Hour + 15*time.Minute), true},
		{"恰好 24 小时", at(9, 0), at(9, 0).Add(24 * time.Hour), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := &Booking{StartTime: tc.start, EndTime: tc.end}
			err := b.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestOverlaps(t *testing.T) {
	base := &Booking{StartTime: at(9, 0), EndTime: at(10, 0)}
	cases := []struct {
		name   string
		start  time.Time
		end    time.Time
		overlap bool
	}{
		{"完全包含", at(9, 15), at(9, 45), true},
		{"左半重叠", at(8, 0), at(9, 30), true},
		{"右半重叠", at(9, 30), at(11, 0), true},
		{"完全覆盖", at(8, 0), at(11, 0), true},
		{"前边界相接", at(8, 0), at(9, 0), false},
		{"后边界相接", at(10, 0), at(11, 0), false},
		{"完全不相交", at(11, 0), at(12, 0), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			other := &Booking{StartTime: tc.start, EndTime: tc.end}
			if got := base.Overlaps(other); got != tc.overlap {
				t.Fatalf("Overlaps() = %v, want %v", got, tc.overlap)
			}
		})
	}
}

func TestCancelStatusTransition(t *testing.T) {
	// 合法：pending → cancelled
	b := &Booking{Status: StatusPending}
	if err := b.Cancel(); err != nil {
		t.Fatalf("cancel pending: %v", err)
	}
	if b.Status != StatusCancelled {
		t.Fatalf("status = %s, want cancelled", b.Status)
	}
	// 非法：cancelled → cancelled / cancelled → completed
	if err := b.Cancel(); err == nil {
		t.Fatal("cancel cancelled should fail")
	}
	if err := b.Expire(); err == nil {
		t.Fatal("expire cancelled should fail")
	}
}

func TestExpireStatusTransition(t *testing.T) {
	// 合法：pending → completed
	b := &Booking{Status: StatusPending}
	if err := b.Expire(); err != nil {
		t.Fatalf("expire pending: %v", err)
	}
	if b.Status != StatusCompleted {
		t.Fatalf("status = %s, want completed", b.Status)
	}
	// 非法：completed → completed / completed → cancelled
	if err := b.Expire(); err == nil {
		t.Fatal("expire completed should fail")
	}
	if err := b.Cancel(); err == nil {
		t.Fatal("cancel completed should fail")
	}
}
