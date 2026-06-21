package handler

import (
	"net/http"

	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/service"
	"scheduling-saas/pkg/errcode"
	"scheduling-saas/pkg/response"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// Register 租户注册
// POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	code, err := h.svc.Register(req.Name, req.Email, req.Password, req.Slug)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, code, err.Error())
		return
	}

	response.Created(c, gin.H{
		"message": "注册成功，请登录",
	})
}

// Login 租户登录
// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	token, name, email, slug, code, err := h.svc.Login(req.Email, req.Password)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, code)
		return
	}

	response.Success(c, dto.LoginResp{
		Token: token,
		Name:  name,
		Email: email,
		Slug:  slug,
	})
}
