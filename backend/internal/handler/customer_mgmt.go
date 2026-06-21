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

type CustomerMgmtHandler struct {
	svc *service.CustomerMgmtService
}

func NewCustomerMgmtHandler(svc *service.CustomerMgmtService) *CustomerMgmtHandler {
	return &CustomerMgmtHandler{svc: svc}
}

// List 客户列表（从预约聚合）
// GET /api/v1/customers?page=1&size=15&search=张三
func (h *CustomerMgmtHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "15"))
	search := c.Query("search")

	list, total, code, err := h.svc.ListAggregated(tenantID(c), search, page, size)
	if err != nil {
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}

	response.Success(c, dto.CustomerListResp{List: list, Total: total})
}

// GetBookings 查看某客户的预约历史
// GET /api/v1/customers/bookings?phone=138xxxx
func (h *CustomerMgmtHandler) GetBookings(c *gin.Context) {
	phone := c.Query("phone")
	if phone == "" {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrBadRequest, "手机号不能为空")
		return
	}

	rows, code, err := h.svc.GetCustomerBookings(tenantID(c), phone)
	if err != nil {
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}

	response.Success(c, gin.H{"list": rows, "total": len(rows)})
}
