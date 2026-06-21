package service

import (
	"fmt"
	"time"

	"scheduling-saas/internal/database"
	"scheduling-saas/internal/model"
	"scheduling-saas/pkg/errcode"
)

type ServiceItemService struct{}

func NewServiceItemService() *ServiceItemService {
	return &ServiceItemService{}
}

// GetStats 获取租户的统计数据（服务数、今日预约数、本周预约数）
func (s *ServiceItemService) GetStats(tenantID uint) (serviceCount int64, todayBookings int64, weekBookings int64) {
	database.DB.Model(&model.ServiceItem{}).Where("tenant_id = ?", tenantID).Count(&serviceCount)

	today := time.Now().Format("2006-01-02")
	database.DB.Model(&model.Booking{}).Where("tenant_id = ? AND book_date = ?", tenantID, today).Count(&todayBookings)

	weekStart := time.Now().AddDate(0, 0, -int(time.Now().Weekday())).Format("2006-01-02")
	database.DB.Model(&model.Booking{}).Where("tenant_id = ? AND book_date >= ?", tenantID, weekStart).Count(&weekBookings)

	return
}

// Create 创建服务项目
func (s *ServiceItemService) Create(tenantID uint, name, description string, duration int, price int) (*model.ServiceItem, int, error) {
	item := model.ServiceItem{
		TenantID:        tenantID,
		Name:            name,
		Description:     description,
		DurationMinutes: duration,
		Price:           price,
		IsActive:        true,
	}
	if err := database.DB.Create(&item).Error; err != nil {
		return nil, errcode.ErrInternal, fmt.Errorf("创建服务项目失败: %w", err)
	}
	return &item, errcode.Success, nil
}

// List 获取租户的所有服务项目
func (s *ServiceItemService) List(tenantID uint) ([]model.ServiceItem, int64, int, error) {
	var items []model.ServiceItem
	var total int64

	if err := database.DB.Model(&model.ServiceItem{}).Where("tenant_id = ?", tenantID).Count(&total).Error; err != nil {
		return nil, 0, errcode.ErrInternal, fmt.Errorf("查询数量失败: %w", err)
	}

	if err := database.DB.Model(&model.ServiceItem{}).Where("tenant_id = ?", tenantID).
		Order("id DESC").Find(&items).Error; err != nil {
		return nil, 0, errcode.ErrInternal, fmt.Errorf("查询服务列表失败: %w", err)
	}

	return items, total, errcode.Success, nil
}

// GetByID 获取单个服务项目（必须属于该租户）
func (s *ServiceItemService) GetByID(tenantID, itemID uint) (*model.ServiceItem, int, error) {
	var item model.ServiceItem
	err := database.DB.Where("id = ? AND tenant_id = ?", itemID, tenantID).First(&item).Error
	if err != nil {
		return nil, errcode.ErrServiceNotFound, fmt.Errorf("服务项目不存在")
	}
	return &item, errcode.Success, nil
}

// Update 更新服务项目
func (s *ServiceItemService) Update(tenantID, itemID uint, name, description string, duration, price int, isActive bool) (int, error) {
	item, code, err := s.GetByID(tenantID, itemID)
	if err != nil {
		return code, err
	}

	item.Name = name
	item.Description = description
	item.DurationMinutes = duration
	item.Price = price
	item.IsActive = isActive

	if err := database.DB.Save(item).Error; err != nil {
		return errcode.ErrInternal, fmt.Errorf("更新服务项目失败: %w", err)
	}
	return errcode.Success, nil
}

// Delete 删除服务项目
func (s *ServiceItemService) Delete(tenantID, itemID uint) (int, error) {
	_, code, err := s.GetByID(tenantID, itemID)
	if err != nil {
		return code, err
	}
	if err := database.DB.Where("id = ? AND tenant_id = ?", itemID, tenantID).Delete(&model.ServiceItem{}).Error; err != nil {
		return errcode.ErrInternal, fmt.Errorf("删除服务项目失败: %w", err)
	}
	return errcode.Success, nil
}
