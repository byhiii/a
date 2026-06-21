package handler

import (
	"net/http"

	"scheduling-saas/internal/service"
	"scheduling-saas/pkg/response"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	svc *service.DashboardService
}

func NewDashboardHandler(svc *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

// Full 获取仪表盘全量数据
// GET /api/v1/dashboard/full
func (h *DashboardHandler) Full(c *gin.Context) {
	data, code, err := h.svc.GetFull(tenantID(c))
	if err != nil {
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}
	response.Success(c, data)
}
