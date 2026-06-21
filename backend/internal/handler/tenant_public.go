package handler

import (
	"net/http"
	"strconv"

	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/service"
	"scheduling-saas/pkg/response"

	"github.com/gin-gonic/gin"
)

type TenantPublicHandler struct {
	svc *service.TenantPublicService
}

func NewTenantPublicHandler(svc *service.TenantPublicService) *TenantPublicHandler {
	return &TenantPublicHandler{svc: svc}
}

// List 公开租户列表
// GET /api/v1/tenants?page=1&size=12
func (h *TenantPublicHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "12"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 12
	}

	tenants, total, code, err := h.svc.ListAll(page, size)
	if err != nil {
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}

	list := make([]dto.TenantPublicItem, 0, len(tenants))
	for _, t := range tenants {
		stats, _ := h.svc.GetStats(t.ID)
		list = append(list, dto.TenantPublicItem{
			ID:           t.ID,
			Name:         t.Name,
			Slug:         t.Slug,
			ServiceCount: stats.ServiceCount,
			BookingCount: stats.BookingCount,
			FirstService: stats.FirstService,
		})
	}

	response.Success(c, dto.TenantPublicListResp{List: list, Total: total})
}

// Detail 租户详情（公开，含服务+工作时间）
// GET /api/v1/tenants/:slug
func (h *TenantPublicHandler) Detail(c *gin.Context) {
	slug := c.Param("slug")

	tenant, services, hours, code, err := h.svc.GetBySlug(slug)
	if err != nil {
		response.Fail(c, http.StatusNotFound, code)
		return
	}

	svcList := dto.NewPublicServiceItemList(services)
	hourList := dto.NewWorkingHoursRespList(hours)

	response.Success(c, dto.TenantDetailResp{
		ID:          tenant.ID,
		Name:        tenant.Name,
		Slug:        tenant.Slug,
		Description: tenant.Name + " — 专业服务，在线预约",
		Services:    svcList,
		Hours:       hourList,
	})
}
