package domain

import "testing"

func TestRoomValidate(t *testing.T) {
	// 合法
	if err := (&Room{Name: "301", Capacity: 8}).Validate(); err != nil {
		t.Fatalf("valid room: %v", err)
	}
	// 名称为空
	if err := (&Room{Name: "  ", Capacity: 8}).Validate(); err == nil {
		t.Fatal("blank name should fail")
	}
	// 容量非正
	if err := (&Room{Name: "301", Capacity: 0}).Validate(); err == nil {
		t.Fatal("zero capacity should fail")
	}
}
