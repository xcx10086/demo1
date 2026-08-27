// Package errcode 集中定义业务错误码与统一响应码。
package errcode

import "net/http"

// BizError 业务错误，携带业务码、展示信息与对应 HTTP 状态码。
type BizError struct {
	Code int    // 业务错误码
	Msg  string // 面向用户的展示信息
	HTTP int    // 映射的 HTTP 状态码
}

// Error 实现 error 接口。
func (e *BizError) Error() string { return e.Msg }

// NewBizError 构造一个业务错误。
func NewBizError(code int, msg string, httpStatus int) *BizError {
	return &BizError{Code: code, Msg: msg, HTTP: httpStatus}
}

// 集中定义的业务错误码。
var (
	// OK 成功。
	OK = NewBizError(0, "success", http.StatusOK)
	// ErrInvalidParam 参数错误。
	ErrInvalidParam = NewBizError(1001, "参数错误", http.StatusBadRequest)
	// ErrRoomNotFound 会议室不存在。
	ErrRoomNotFound = NewBizError(1002, "会议室不存在", http.StatusNotFound)
	// ErrBookingNotFound 预订不存在。
	ErrBookingNotFound = NewBizError(1003, "预订不存在", http.StatusNotFound)
	// ErrInvalidSlot 时间段不合法（15 分钟粒度 / 顺序 / 时长上限）。
	ErrInvalidSlot = NewBizError(1004, "时间段不合法：需按 15 分钟对齐、结束晚于开始、不超过 24 小时", http.StatusBadRequest)
	// ErrBookingConflict 预订时段冲突。
	ErrBookingConflict = NewBizError(1005, "该时段已被预订", http.StatusConflict)
	// ErrInvalidTransition 预订状态不允许该操作。
	ErrInvalidTransition = NewBizError(1006, "预订当前状态不允许该操作", http.StatusConflict)
	// ErrRoomHasBookings 会议室存在关联预订。
	ErrRoomHasBookings = NewBizError(1007, "会议室存在关联预订，无法删除", http.StatusConflict)
	// ErrRoomNameExists 会议室名称重复。
	ErrRoomNameExists = NewBizError(1008, "会议室名称已存在", http.StatusBadRequest)
	// ErrInternal 服务内部错误。
	ErrInternal = NewBizError(5000, "服务内部错误", http.StatusInternalServerError)
)
