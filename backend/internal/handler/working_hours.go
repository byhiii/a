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

type WorkingHoursHandler struct {
	svc *service.WorkingHoursService
}

func NewWorkingHoursHandler(svc *service.WorkingHoursService) *WorkingHoursHandler {
	return &WorkingHoursHandler{svc: svc}
}

// Set 设置某天的工作时间
// POST /api/v1/working-hours
func (h *WorkingHoursHandler) Set(c *gin.Context) {
	var req dto.SetWorkingHoursReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrValidation, err.Error())
		return
	}

	wh, code, err := h.svc.Set(tenantID(c), req.DayOfWeek, req.StartTime, req.EndTime)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, code, err.Error())
		return
	}

	response.Success(c, dto.NewWorkingHoursResp(wh))
}

// List 获取一周工作时间
// GET /api/v1/working-hours
func (h *WorkingHoursHandler) List(c *gin.Context) {
	list, code, err := h.svc.List(tenantID(c))
	if err != nil {
		response.FailWithMsg(c, http.StatusInternalServerError, code, err.Error())
		return
	}

	resp := dto.NewWorkingHoursRespList(list)
	response.Success(c, dto.WorkingHoursListResp{List: resp})
}

// Delete 删除某天的工作时间
// DELETE /api/v1/working-hours/:day
func (h *WorkingHoursHandler) Delete(c *gin.Context) {
	day, err := strconv.Atoi(c.Param("day"))
	if err != nil || day < 0 || day > 6 {
		response.FailWithMsg(c, http.StatusBadRequest, errcode.ErrBadRequest, "day 必须是 0-6 的整数")
		return
	}

	code, err := h.svc.Delete(tenantID(c), day)
	if err != nil {
		response.FailWithMsg(c, http.StatusBadRequest, code, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "删除成功"})
}
