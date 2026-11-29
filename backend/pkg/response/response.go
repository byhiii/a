package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"scheduling-saas/pkg/errcode"
)

// Resp 统一响应结构
type Resp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// Success 成功响应 (200)
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Resp{
		Code:    errcode.Success,
		Message: "success",
		Data:    data,
	})
}

// Created 创建成功响应 (201)
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, Resp{
		Code:    errcode.Success,
		Message: "success",
		Data:    data,
	})
}

// Fail 业务错误响应 (httpStatus 建议用 200/400/401...)
func Fail(c *gin.Context, httpStatus int, code int) {
	c.AbortWithStatusJSON(httpStatus, Resp{
		Code:    code,
		Message: errcode.Message(code),
		Data:    nil,
	})
}

// FailWithMsg 带自定义消息的错误响应
func FailWithMsg(c *gin.Context, httpStatus int, code int, msg string) {
	c.AbortWithStatusJSON(httpStatus, Resp{
		Code:    code,
		Message: msg,
		Data:    nil,
	})
}

// PageData 分页数据
type PageData struct {
	List  any   `json:"list"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
}

// SuccessPage 分页成功响应
func SuccessPage(c *gin.Context, data PageData) {
	c.JSON(http.StatusOK, Resp{
		Code:    errcode.Success,
		Message: "success",
		Data:    data,
	})
}
