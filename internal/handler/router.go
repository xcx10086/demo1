package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"meeting-room/internal/usecase"
)

// Router 装配全部路由并返回 Gin 引擎。
func Router(roomUC *usecase.RoomUseCase, bookingUC *usecase.BookingUseCase) *gin.Engine {
	r := gin.Default()

	rooms := NewRoomHandler(roomUC)
	bookings := NewBookingHandler(bookingUC)

	api := r.Group("/api")
	{
		api.GET("/rooms", rooms.List)
		api.POST("/rooms", rooms.Create)
		api.PUT("/rooms/:id", rooms.Update)
		api.DELETE("/rooms/:id", rooms.Delete)

		api.POST("/bookings", bookings.Create)
		api.GET("/bookings", bookings.List)
		api.POST("/bookings/:id/cancel", bookings.Cancel)
	}

	// 健康检查。
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, Response{Code: 0, Msg: "ok"})
	})

	// 前端单页（静态托管）。
	r.StaticFile("/favicon.ico", "./web/favicon.svg")
	r.NoRoute(func(c *gin.Context) {
		if c.Request.Method == http.MethodGet && !isAPIPath(c) {
			c.File("./web/index.html")
			return
		}
		c.JSON(http.StatusNotFound, Response{Code: 404, Msg: "not found"})
	})
	return r
}

// nowFunc 可注入的当前时间（测试用），默认取真实 UTC 时间。
var nowFunc = func() time.Time { return time.Now().UTC() }

// isAPIPath 判断请求是否命中 API 前缀。
func isAPIPath(c *gin.Context) bool {
	return len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api"
}
