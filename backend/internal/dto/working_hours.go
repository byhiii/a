package dto

import "scheduling-saas/internal/model"

// SetWorkingHoursReq 设置某天的工作时间
type SetWorkingHoursReq struct {
	DayOfWeek int    `json:"day_of_week" binding:"required,min=0,max=6"`
	StartTime string `json:"start_time" binding:"required,len=5"` // "09:00"
	EndTime   string `json:"end_time"   binding:"required,len=5"` // "17:00"
}

// WorkingHoursResp 工作时间响应
type WorkingHoursResp struct {
	ID        uint   `json:"id"`
	TenantID  uint   `json:"tenant_id"`
	DayOfWeek int    `json:"day_of_week"`
	DayName   string `json:"day_name"` // "周一"
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	IsActive  bool   `json:"is_active"`
}

// WorkingHoursListResp 工作时间列表响应
type WorkingHoursListResp struct {
	List []WorkingHoursResp `json:"list"`
}

// NewWorkingHoursResp 从 model 转换单个工作时间响应
func NewWorkingHoursResp(m *model.WorkingHours) WorkingHoursResp {
	return WorkingHoursResp{
		ID:        m.ID,
		TenantID:  m.TenantID,
		DayOfWeek: m.DayOfWeek,
		DayName:   m.WeekDayName(),
		StartTime: m.StartTime,
		EndTime:   m.EndTime,
		IsActive:  m.IsActive,
	}
}

// NewWorkingHoursRespList 从 model 列表转换工作时间响应列表
func NewWorkingHoursRespList(items []model.WorkingHours) []WorkingHoursResp {
	list := make([]WorkingHoursResp, 0, len(items))
	for i := range items {
		list = append(list, NewWorkingHoursResp(&items[i]))
	}
	return list
}
