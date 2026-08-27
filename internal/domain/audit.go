package domain

import "time"

// AuditAction 审计操作类型。
type AuditAction string

const (
	// AuditCreate 创建预订。
	AuditCreate AuditAction = "create"
	// AuditCancel 取消预订。
	AuditCancel AuditAction = "cancel"
	// AuditComplete 系统自动落定完成。
	AuditComplete AuditAction = "complete"
)

// AuditLog 预订操作审计记录：所有创建、修改、取消操作必须记录操作人、时间与类型。
type AuditLog struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	BookingID uint64    `gorm:"index;not null" json:"booking_id"`
	Action    string    `gorm:"size:16;not null" json:"action"`
	Operator  string    `gorm:"size:64;not null" json:"operator"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName 指定 GORM 表名。
func (AuditLog) TableName() string { return "booking_audit" }
