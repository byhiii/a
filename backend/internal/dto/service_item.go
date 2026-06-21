package dto

import "scheduling-saas/internal/model"

// CreateServiceItemReq 创建服务项目请求
type CreateServiceItemReq struct {
	Name            string `json:"name"             binding:"required,min=1,max=100"`
	Description     string `json:"description"      binding:"max=500"`
	DurationMinutes int    `json:"duration_minutes" binding:"required,min=5,max=480"` // 5分钟~8小时
	Price           int    `json:"price"            binding:"min=0"`
}

// UpdateServiceItemReq 更新服务项目请求
type UpdateServiceItemReq struct {
	Name            string `json:"name"             binding:"required,min=1,max=100"`
	Description     string `json:"description"      binding:"max=500"`
	DurationMinutes int    `json:"duration_minutes" binding:"required,min=5,max=480"`
	Price           int    `json:"price"            binding:"min=0"`
	IsActive        bool   `json:"is_active"`
}

// ServiceItemResp 服务项目响应
type ServiceItemResp struct {
	ID              uint   `json:"id"`
	TenantID        uint   `json:"tenant_id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"duration_minutes"`
	Price           int    `json:"price"`
	IsActive        bool   `json:"is_active"`
}

// ServiceItemListResp 服务项目列表响应
type ServiceItemListResp struct {
	List  []ServiceItemResp `json:"list"`
	Total int64             `json:"total"`
}

// NewServiceItemResp 从 model 转换单个 ServiceItem 响应
func NewServiceItemResp(m *model.ServiceItem) ServiceItemResp {
	return ServiceItemResp{
		ID:              m.ID,
		TenantID:        m.TenantID,
		Name:            m.Name,
		Description:     m.Description,
		DurationMinutes: m.DurationMinutes,
		Price:           m.Price,
		IsActive:        m.IsActive,
	}
}

// NewServiceItemRespList 从 model 列表转换 ServiceItem 响应列表
func NewServiceItemRespList(items []model.ServiceItem) []ServiceItemResp {
	list := make([]ServiceItemResp, 0, len(items))
	for i := range items {
		list = append(list, NewServiceItemResp(&items[i]))
	}
	return list
}

// NewPublicServiceItemList 从 model 列表转换为公开服务列表（不含租户ID等信息）
func NewPublicServiceItemList(items []model.ServiceItem) []PublicServiceItem {
	list := make([]PublicServiceItem, 0, len(items))
	for i := range items {
		list = append(list, PublicServiceItem{
			ID:              items[i].ID,
			Name:            items[i].Name,
			Description:     items[i].Description,
			DurationMinutes: items[i].DurationMinutes,
			Price:           items[i].Price,
		})
	}
	return list
}
