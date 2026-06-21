package handler

import (
	"net/http"

	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/service"
	"scheduling-saas/pkg/errcode"
	"scheduling-saas/pkg/response"

	"github.com/gin-gonic/gin"
)

type BookingHandler struct {
	svc *service.BookingService
}

func NewBookingHandler(svc *service.BookingService) *BookingHandler {
	return &BookingHandler{svc: svc}
}

// PublicPage 公开预约页（无需登录）
// GET /api/v1/book/:slug
func (h *BookingHandler) PublicPage(c *gin.Context) {
	slug := c.Param("slug")
	tenant, services, code, err := h.svc.GetPublicPage(slug)
	if err != nil {
		response.Fail(c, http.StatusNotFound, code)
		return
	}

	response.Success(c, dto.PublicTenantResp{
		Name:     tenant.Name,
		Slug:     tenant.Slug,
		Services: dto.NewPublicServiceItemList(services),
	})
}

// CreateBooking 客户提交预约（无需登录）
// POST /api/v1/book/:slug/booking
func (h *BookingHandler) CreateBooking(c *gin.Context) {
	slug := c.Param("slug")

	// 先查租户
	tenant, _, code, err := h.svc.GetPublicPage(slug)
	if err != nil {
		response.Fail(c, http.StatusNotFound, code)
		return
	}

	var req dto.BookingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	code, err = h.svc.CreateBooking(tenant.ID, req.CustomerName, req.CustomerPhone, req.CustomerEmail, req.BookDate, req.BookTime, req.ServiceItemID)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, code, err.Error())
		return
	}

	response.Created(c, gin.H{"message": "预约成功，请等待确认"})
}
