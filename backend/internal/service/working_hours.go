package service

import (
	"fmt"
	"scheduling-saas/internal/database"
	"scheduling-saas/internal/model"
	"scheduling-saas/pkg/errcode"
)

type WorkingHoursService struct{}

func NewWorkingHoursService() *WorkingHoursService {
	return &WorkingHoursService{}
}

// Set 为某一天设置工作时间（同一租户同一天只能有一条，已存在则更新）
func (s *WorkingHoursService) Set(tenantID uint, dayOfWeek int, startTime, endTime string) (*model.WorkingHours, int, error) {
	// 校验时间格式：HH:MM，start < end
	if startTime >= endTime {
		return nil, errcode.ErrBadRequest, fmt.Errorf("开始时间必须早于结束时间")
	}

	// 查找是否已存在该天的设置
	var wh model.WorkingHours
	err := database.DB.Where("tenant_id = ? AND day_of_week = ?", tenantID, dayOfWeek).First(&wh).Error

	if err == nil {
		// 已存在，更新
		wh.StartTime = startTime
		wh.EndTime = endTime
		wh.IsActive = true
		if err := database.DB.Save(&wh).Error; err != nil {
			return nil, errcode.ErrInternal, fmt.Errorf("更新工作时间失败: %w", err)
		}
		return &wh, errcode.Success, nil
	}

	// 不存在，新建
	wh = model.WorkingHours{
		TenantID:  tenantID,
		DayOfWeek: dayOfWeek,
		StartTime: startTime,
		EndTime:   endTime,
		IsActive:  true,
	}
	if err := database.DB.Create(&wh).Error; err != nil {
		return nil, errcode.ErrInternal, fmt.Errorf("创建工作时间失败: %w", err)
	}
	return &wh, errcode.Success, nil
}

// List 获取租户一周的工作时间设置
func (s *WorkingHoursService) List(tenantID uint) ([]model.WorkingHours, int, error) {
	var list []model.WorkingHours
	if err := database.DB.Model(&model.WorkingHours{}).Where("tenant_id = ?", tenantID).
		Order("day_of_week ASC").Find(&list).Error; err != nil {
		return nil, errcode.ErrInternal, fmt.Errorf("查询工作时间失败: %w", err)
	}
	return list, errcode.Success, nil
}

// Delete 删除某一天的工作时间设置
func (s *WorkingHoursService) Delete(tenantID uint, dayOfWeek int) (int, error) {
	result := database.DB.Where("tenant_id = ? AND day_of_week = ?", tenantID, dayOfWeek).Delete(&model.WorkingHours{})
	if result.Error != nil {
		return errcode.ErrInternal, fmt.Errorf("删除工作时间失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errcode.ErrNotFound, fmt.Errorf("该天未设置工作时间")
	}
	return errcode.Success, nil
}
