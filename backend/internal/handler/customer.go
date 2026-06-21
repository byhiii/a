package handler

import (
	"net/http"

	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/service"
	"scheduling-saas/pkg/errcode"
	"scheduling-saas/pkg/response"

	"github.com/gin-gonic/gin"
)

type CustomerHandler struct {
	customerSvc *service.CustomerService
	bookingSvc  *service.BookingService
}

func NewCustomerHandler(customerSvc *service.CustomerService, bookingSvc *service.BookingService) *CustomerHandler {
	return &CustomerHandler{customerSvc: customerSvc, bookingSvc: bookingSvc}
}

// customerIDFromCtx 从 Gin context 获取登录客户的 ID
func customerIDFromCtx(c *gin.Context) uint {
	return c.GetUint("customer_id")
}

// Register 客户注册
// POST /api/v1/customer/register
func (h *CustomerHandler) Register(c *gin.Context) {
	var req dto.CustomerRegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	code, err := h.customerSvc.Register(req.Name, req.Email, req.Password, req.Phone)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, code, err.Error())
		return
	}

	response.Created(c, gin.H{"message": "注册成功，请登录"})
}

// Login 客户登录
// POST /api/v1/customer/login
func (h *CustomerHandler) Login(c *gin.Context) {
	var req dto.CustomerLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	token, name, email, code, err := h.customerSvc.Login(req.Email, req.Password)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, code, err.Error())
		return
	}

	phone := ""
	if c, err := h.customerSvc.FindByEmail(email); err == nil {
		phone = c.Phone
	}

	response.Success(c, dto.CustomerLoginResp{
		Token: token,
		Name:  name,
		Email: email,
		Phone: phone,
	})
}

// GetMyBookings 客户查看自己的预约列表
// GET /api/v1/customer/bookings
func (h *CustomerHandler) GetMyBookings(c *gin.Context) {
	customerID := customerIDFromCtx(c)
	rows, code, err := h.bookingSvc.GetCustomerBookings(customerID)
	if err != nil {
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}

	response.Success(c, gin.H{"list": rows, "total": len(rows)})
}

// CreateBooking 登录客户创建预约
// POST /api/v1/customer/bookings
func (h *CustomerHandler) CreateBooking(c *gin.Context) {
	customerID := customerIDFromCtx(c)

	var req dto.CustomerBookingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	customer, err := h.customerSvc.FindByID(customerID)
	if err != nil {
		response.FailWithMsg(c, http.StatusNotFound, errcode.ErrCustomerNotFound, "客户信息不存在")
		return
	}

	code, err := h.bookingSvc.CreateBookingForCustomer(
		req.TenantID, customerID,
		customer.Name, customer.Phone, customer.Email,
		req.BookDate, req.BookTime,
		req.ServiceItemID, req.Remark,
	)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, code, err.Error())
		return
	}

	response.Created(c, gin.H{"message": "预约成功，请等待确认"})
}
