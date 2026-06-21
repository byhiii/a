package service

import (
	"fmt"

	"scheduling-saas/internal/database"
	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/model"
	"scheduling-saas/pkg/errcode"

	"gorm.io/gorm"
)

type SettingsService struct{}

func NewSettingsService() *SettingsService {
	return &SettingsService{}
}

// Get 获取租户设置（不存在则创建默认设置）
func (s *SettingsService) Get(tenantID uint) (*dto.TenantSettingResp, int, error) {
	var tenant model.Tenant
	if err := database.DB.Where("id = ?", tenantID).First(&tenant).Error; err != nil {
		return nil, errcode.ErrNotFound, fmt.Errorf("租户不存在")
	}

	var setting model.TenantSetting
	err := database.DB.Where("tenant_id = ?", tenantID).First(&setting).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, errcode.ErrInternal, fmt.Errorf("查询设置失败: %w", err)
	}
	if err == gorm.ErrRecordNotFound {
		setting = model.TenantSetting{
			TenantID:          tenantID,
			AutoConfirm:       false,
			CancelBeforeHours: 24,
			BookingPageTitle:  tenant.Name + " — 在线预约",
			ThankYouMessage:   "预约成功，请等待商家确认",
		}
		database.DB.Create(&setting)
	}

	return &dto.TenantSettingResp{
		TenantName:        tenant.Name,
		Slug:              tenant.Slug,
		Description:       tenant.Description,
		AutoConfirm:       setting.AutoConfirm,
		CancelBeforeHours: setting.CancelBeforeHours,
		BookingPageTitle:  setting.BookingPageTitle,
		ThankYouMessage:   setting.ThankYouMessage,
	}, errcode.Success, nil
}

// Update 更新租户设置
func (s *SettingsService) Update(tenantID uint, req dto.UpdateSettingsReq) (int, error) {
	// 检查 slug 是否被其他租户占用
	var existing model.Tenant
	if err := database.DB.Where("slug = ? AND id != ?", req.Slug, tenantID).First(&existing).Error; err == nil {
		return errcode.ErrBadRequest, fmt.Errorf("链接标识已被占用")
	}

	// 更新租户
	if err := database.DB.Model(&model.Tenant{}).Where("id = ?", tenantID).Updates(map[string]any{
		"name":        req.TenantName,
		"slug":        req.Slug,
		"description": req.Description,
	}).Error; err != nil {
		return errcode.ErrInternal, fmt.Errorf("更新租户信息失败: %w", err)
	}

	// 更新或创建设置
	var setting model.TenantSetting
	err := database.DB.Where("tenant_id = ?", tenantID).First(&setting).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return errcode.ErrInternal, fmt.Errorf("查询设置失败: %w", err)
	}
	if err == gorm.ErrRecordNotFound {
		setting = model.TenantSetting{TenantID: tenantID}
	}

	setting.AutoConfirm = req.AutoConfirm
	setting.CancelBeforeHours = req.CancelBeforeHours
	setting.BookingPageTitle = req.BookingPageTitle
	setting.ThankYouMessage = req.ThankYouMessage

	if err := database.DB.Save(&setting).Error; err != nil {
		return errcode.ErrInternal, fmt.Errorf("保存设置失败: %w", err)
	}

	return errcode.Success, nil
}
