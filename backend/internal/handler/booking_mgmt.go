package handler

import (
	"net/http"
	"strconv"

	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/service"
	"scheduling-saas/pkg/errcode"
	"scheduling-saas/pkg/response"

	"github.com/gin-gonic/gin"
)

type BookingMgmtHandler struct {
	svc *service.BookingService
}

func NewBookingMgmtHandler(svc *service.BookingService) *BookingMgmtHandler {
	return &BookingMgmtHandler{svc: svc}
}

// List 预约列表（管理端）
// GET /api/v1/bookings?page=1&size=15&status=pending&service_id=1&date_from=2026-06-01&date_to=2026-06-30&search=张三
func (h *BookingMgmtHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "15"))
	serviceID, _ := strconv.ParseUint(c.DefaultQuery("service_id", "0"), 10, 64)

	req := dto.BookingListReq{
		Page:      page,
		Size:      size,
		Status:    c.Query("status"),
		ServiceID: uint(serviceID),
		DateFrom:  c.Query("date_from"),
		DateTo:    c.Query("date_to"),
		Search:    c.Query("search"),
	}

	rows, total, code, err := h.svc.ListForTenant(tenantID(c), req)
	if err != nil {
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}

	response.Success(c, dto.BookingListResp{List: rows, Total: total})
}

// Detail 预约详情
// GET /api/v1/bookings/:id
func (h *BookingMgmtHandler) Detail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrBadRequest, "id 必须是数字")
		return
	}

	detail, code, err := h.svc.GetDetail(tenantID(c), uint(id))
	if err != nil {
		response.FailWithMsg(c, http.StatusNotFound, code, err.Error())
		return
	}

	response.Success(c, detail)
}

// UpdateStatus 更新预约状态
// PUT /api/v1/bookings/:id/status
func (h *BookingMgmtHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrBadRequest, "id 必须是数字")
		return
	}

	var req dto.UpdateBookingStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	code, err := h.svc.UpdateStatus(tenantID(c), uint(id), req.Status, req.CancelReason)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, code, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "状态更新成功"})
}

// BatchStatus 批量更新状态
// POST /api/v1/bookings/batch-status
func (h *BookingMgmtHandler) BatchStatus(c *gin.Context) {
	var req dto.BatchStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	code, err := h.svc.BatchUpdateStatus(tenantID(c), req.IDs, req.Status)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, code, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "批量更新成功"})
}
