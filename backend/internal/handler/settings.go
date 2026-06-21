package handler

import (
	"net/http"

	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/service"
	"scheduling-saas/pkg/errcode"
	"scheduling-saas/pkg/response"

	"github.com/gin-gonic/gin"
)

type SettingsHandler struct {
	svc *service.SettingsService
}

func NewSettingsHandler(svc *service.SettingsService) *SettingsHandler {
	return &SettingsHandler{svc: svc}
}

// Get 获取设置
// GET /api/v1/settings
func (h *SettingsHandler) Get(c *gin.Context) {
	data, code, err := h.svc.Get(tenantID(c))
	if err != nil {
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}
	response.Success(c, data)
}

// Update 更新设置
// PUT /api/v1/settings
func (h *SettingsHandler) Update(c *gin.Context) {
	var req dto.UpdateSettingsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	code, err := h.svc.Update(tenantID(c), req)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, code, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "设置已保存"})
}
