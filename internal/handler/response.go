// Package handler Gin HTTP 处理层：统一响应结构与路由绑定。
package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"meeting-room/internal/errcode"
)

// Response 统一响应结构。
type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// OK 写入成功响应。
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Code: errcode.OK.Code, Msg: errcode.OK.Msg, Data: data})
}

// Fail 写入失败响应：优先透出业务错误，其余按内部错误处理。
func Fail(c *gin.Context, err error) {
	var biz *errcode.BizError
	if errors.As(err, &biz) {
		c.JSON(biz.HTTP, Response{Code: biz.Code, Msg: biz.Msg})
		return
	}
	c.JSON(errcode.ErrInternal.HTTP, Response{Code: errcode.ErrInternal.Code, Msg: errcode.ErrInternal.Msg})
}
