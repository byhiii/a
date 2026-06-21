package handler

import (
	"log"
	"net/http"
	"strconv"

	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/service"
	"scheduling-saas/pkg/errcode"
	"scheduling-saas/pkg/response"

	"github.com/gin-gonic/gin"
)

type ServiceItemHandler struct {
	svc *service.ServiceItemService
}

func NewServiceItemHandler(svc *service.ServiceItemService) *ServiceItemHandler {
	return &ServiceItemHandler{svc: svc}
}

// tenantID 从 context 获取 JWT 解析出的租户 ID
func tenantID(c *gin.Context) uint {
	return c.GetUint("tenant_id")
}

// Create 创建服务项目
// POST /api/v1/services
func (h *ServiceItemHandler) Create(c *gin.Context) {
	var req dto.CreateServiceItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	item, code, err := h.svc.Create(tenantID(c), req.Name, req.Description, req.DurationMinutes, req.Price)
	if err != nil {
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}

	response.Created(c, dto.NewServiceItemResp(item))
}

// List 获取服务项目列表
// GET /api/v1/services
func (h *ServiceItemHandler) List(c *gin.Context) {
	tid := tenantID(c)
	log.Printf("[DEBUG] List services for tenant_id=%d", tid)
	items, total, code, err := h.svc.List(tid)
	if err != nil {
		log.Printf("[ERROR] List services failed: %v", err)
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}
	log.Printf("[DEBUG] List services success: %d items", len(items))

	list := dto.NewServiceItemRespList(items)
	response.Success(c, dto.ServiceItemListResp{List: list, Total: total})
}

// Stats 统计数据（仪表盘用）
// GET /api/v1/services/stats
func (h *ServiceItemHandler) Stats(c *gin.Context) {
	services, today, week := h.svc.GetStats(tenantID(c))
	response.Success(c, gin.H{
		"service_count":  services,
		"today_bookings": today,
		"week_bookings":  week,
	})
}

// Update 更新服务项目
// PUT /api/v1/services/:id
func (h *ServiceItemHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrBadRequest, "id 必须是数字")
		return
	}

	var req dto.UpdateServiceItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	code, err := h.svc.Update(tenantID(c), uint(id), req.Name, req.Description, req.DurationMinutes, req.Price, req.IsActive)
	if err != nil {
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "更新成功"})
}

// Delete 删除服务项目
// DELETE /api/v1/services/:id
func (h *ServiceItemHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrBadRequest, "id 必须是数字")
		return
	}

	code, err := h.svc.Delete(tenantID(c), uint(id))
	if err != nil {
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "删除成功"})
}
