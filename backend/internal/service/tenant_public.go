package service

import (
	"fmt"

	"scheduling-saas/internal/database"
	"scheduling-saas/internal/model"
	"scheduling-saas/pkg/errcode"
)

type TenantPublicService struct{}

func NewTenantPublicService() *TenantPublicService {
	return &TenantPublicService{}
}

// TenantStats 租户统计信息
type TenantStats struct {
	ServiceCount int64
	BookingCount int64
	FirstService string
}

// GetStats 获取单个租户的统计信息
func (s *TenantPublicService) GetStats(tenantID uint) (TenantStats, error) {
	var stats TenantStats

	if err := database.DB.Model(&model.ServiceItem{}).
		Where("tenant_id = ? AND is_active = ?", tenantID, true).
		Count(&stats.ServiceCount).Error; err != nil {
		return stats, fmt.Errorf("查询服务数量失败: %w", err)
	}

	if err := database.DB.Model(&model.Booking{}).
		Where("tenant_id = ?", tenantID).
		Count(&stats.BookingCount).Error; err != nil {
		return stats, fmt.Errorf("查询预约数量失败: %w", err)
	}

	var first model.ServiceItem
	if err := database.DB.Model(&model.ServiceItem{}).
		Where("tenant_id = ? AND is_active = ?", tenantID, true).
		Order("id ASC").First(&first).Error; err == nil {
		stats.FirstService = first.Name
	}

	return stats, nil
}

// ListAll 列出所有租户（公开浏览）
func (s *TenantPublicService) ListAll(page, size int) ([]model.Tenant, int64, int, error) {
	var tenants []model.Tenant
	var total int64

	if err := database.DB.Model(&model.Tenant{}).Count(&total).Error; err != nil {
		return nil, 0, errcode.ErrInternal, fmt.Errorf("查询租户数量失败: %w", err)
	}

	offset := (page - 1) * size
	if err := database.DB.Model(&model.Tenant{}).
		Order("id DESC").
		Offset(offset).Limit(size).
		Find(&tenants).Error; err != nil {
		return nil, 0, errcode.ErrInternal, fmt.Errorf("查询租户列表失败: %w", err)
	}

	return tenants, total, errcode.Success, nil
}

// GetBySlug 根据 slug 获取租户完整信息（含服务和工作时间）
func (s *TenantPublicService) GetBySlug(slug string) (*model.Tenant, []model.ServiceItem, []model.WorkingHours, int, error) {
	var tenant model.Tenant
	if err := database.DB.Where("slug = ?", slug).First(&tenant).Error; err != nil {
		return nil, nil, nil, errcode.ErrNotFound, fmt.Errorf("租户不存在")
	}

	var services []model.ServiceItem
	if err := database.DB.Model(&model.ServiceItem{}).
		Where("tenant_id = ? AND is_active = ?", tenant.ID, true).
		Order("id ASC").
		Find(&services).Error; err != nil {
		return nil, nil, nil, errcode.ErrInternal, fmt.Errorf("查询服务失败: %w", err)
	}

	var hours []model.WorkingHours
	if err := database.DB.Model(&model.WorkingHours{}).
		Where("tenant_id = ? AND is_active = ?", tenant.ID, true).
		Order("day_of_week ASC").
		Find(&hours).Error; err != nil {
		return nil, nil, nil, errcode.ErrInternal, fmt.Errorf("查询工作时间失败: %w", err)
	}

	return &tenant, services, hours, errcode.Success, nil
}
