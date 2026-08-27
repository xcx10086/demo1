package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"meeting-room/internal/domain"
	"meeting-room/internal/usecase"
)

// RoomHandler 会议室 HTTP 处理器。
type RoomHandler struct {
	uc *usecase.RoomUseCase
}

// NewRoomHandler 构造会议室处理器。
func NewRoomHandler(uc *usecase.RoomUseCase) *RoomHandler { return &RoomHandler{uc: uc} }

// roomPayload 会议室创建/更新请求体。
type roomPayload struct {
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
	Location string `json:"location"`
}

// toDomain 请求体转领域实体。
func (p roomPayload) toDomain(id uint64) domain.Room {
	return domain.Room{ID: id, Name: p.Name, Capacity: p.Capacity, Location: p.Location}
}

// List GET /api/rooms
func (h *RoomHandler) List(c *gin.Context) {
	rooms, err := h.uc.ListRooms(c.Request.Context())
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, rooms)
}

// Create POST /api/rooms
func (h *RoomHandler) Create(c *gin.Context) {
	var p roomPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		Fail(c, err)
		return
	}
	room := p.toDomain(0)
	if err := h.uc.CreateRoom(c.Request.Context(), &room); err != nil {
		Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, Response{Code: 0, Msg: "success", Data: room})
}

// Update PUT /api/rooms/:id
func (h *RoomHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, err)
		return
	}
	var p roomPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		Fail(c, err)
		return
	}
	room := p.toDomain(id)
	if err := h.uc.UpdateRoom(c.Request.Context(), &room); err != nil {
		Fail(c, err)
		return
	}
	OK(c, room)
}

// Delete DELETE /api/rooms/:id
func (h *RoomHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, err)
		return
	}
	if err := h.uc.DeleteRoom(c.Request.Context(), id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, nil)
}
