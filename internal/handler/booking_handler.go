package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"meeting-room/internal/domain"
	"meeting-room/internal/errcode"
	"meeting-room/internal/usecase"
)

// BookingHandler 预订 HTTP 处理器。
type BookingHandler struct {
	uc *usecase.BookingUseCase
}

// NewBookingHandler 构造预订处理器。
func NewBookingHandler(uc *usecase.BookingUseCase) *BookingHandler {
	return &BookingHandler{uc: uc}
}

// bookingPayload 创建预订请求体。
type bookingPayload struct {
	RoomID    uint64 `json:"room_id"`
	Booker    string `json:"booker"`
	Title     string `json:"title"`
	StartTime string `json:"start_time"` // RFC3339，展示层负责时区，存储统一 UTC
	EndTime   string `json:"end_time"`
}

// parseBookingTime 解析 RFC3339 时间并转为 UTC。
func parseBookingTime(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

// Create POST /api/bookings
func (h *BookingHandler) Create(c *gin.Context) {
	var p bookingPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		Fail(c, err)
		return
	}
	start, err := parseBookingTime(p.StartTime)
	if err != nil {
		Fail(c, errcode.ErrInvalidParam)
		return
	}
	end, err := parseBookingTime(p.EndTime)
	if err != nil {
		Fail(c, errcode.ErrInvalidParam)
		return
	}
	b := domain.Booking{
		RoomID:    p.RoomID,
		Booker:    p.Booker,
		Title:     p.Title,
		StartTime: start,
		EndTime:   end,
		Status:    domain.StatusPending,
	}
	if err := h.uc.CreateBooking(c.Request.Context(), &b); err != nil {
		Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, Response{Code: 0, Msg: "success", Data: b})
}

// Cancel POST /api/bookings/:id/cancel
func (h *BookingHandler) Cancel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, err)
		return
	}
	operator := c.Query("operator")
	if operator == "" {
		operator = "anonymous"
	}
	b, err := h.uc.CancelBooking(c.Request.Context(), id, operator)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, b)
}

// List GET /api/bookings?date=&room_id=&booker=
func (h *BookingHandler) List(c *gin.Context) {
	filter := domain.BookingFilter{
		RoomID: parseUintQuery(c, "room_id"),
		Booker: c.Query("booker"),
	}
	if date := c.Query("date"); date != "" {
		day, err := time.Parse("2006-01-02", date)
		if err != nil {
			Fail(c, errcode.ErrInvalidParam)
			return
		}
		// date 按本机时区理解为一整天，过滤区间 [day, day+24h)，UTC 存储自动换算。
		filter.From = day
		filter.To = day.Add(24 * time.Hour)
	}
	bookings, err := h.uc.ListBookings(c.Request.Context(), filter)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, bookings)
}

// parseUintQuery 解析可选的 uint64 查询参数，缺省为 0。
func parseUintQuery(c *gin.Context, key string) uint64 {
	v := c.Query(key)
	if v == "" {
		return 0
	}
	n, err := strconv.ParseUint(v, 10, 64)
	if err != nil {
		return 0
	}
	return n
}
