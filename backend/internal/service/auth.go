package service

import (
	"errors"
	"fmt"

	"scheduling-saas/internal/database"
	"scheduling-saas/internal/model"
	"scheduling-saas/pkg/errcode"
	jwtpkg "scheduling-saas/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	jwt *jwtpkg.Manager
}

func NewAuthService(jwtMgr *jwtpkg.Manager) *AuthService {
	return &AuthService{jwt: jwtMgr}
}

// Register 注册新租户
func (s *AuthService) Register(name, email, password, slug string) (int, error) {
	var existing model.Tenant
	err := database.DB.Where("email = ?", email).First(&existing).Error
	if err == nil {
		return errcode.ErrTenantEmailExists, fmt.Errorf("邮箱已注册: %s", email)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return errcode.ErrInternal, fmt.Errorf("查询租户失败: %w", err)
	}

	err = database.DB.Where("slug = ?", slug).First(&existing).Error
	if err == nil {
		return errcode.ErrBadRequest, fmt.Errorf("链接标识已被占用: %s", slug)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errcode.ErrInternal, fmt.Errorf("密码加密失败: %w", err)
	}

	tenant := model.Tenant{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
		Slug:     slug,
	}
	if err := database.DB.Create(&tenant).Error; err != nil {
		return errcode.ErrInternal, fmt.Errorf("创建租户失败: %w", err)
	}

	return errcode.Success, nil
}

// Login 租户登录，成功返回 JWT token + 租户信息
func (s *AuthService) Login(email, password string) (token, name, emailOut, slug string, code int, err error) {
	var tenant model.Tenant
	err = database.DB.Where("email = ?", email).First(&tenant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", "", "", errcode.ErrTenantNotFound, fmt.Errorf("账号不存在")
	}
	if err != nil {
		return "", "", "", "", errcode.ErrInternal, fmt.Errorf("查询租户失败: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(tenant.Password), []byte(password)); err != nil {
		return "", "", "", "", errcode.ErrTenantWrongPassword, fmt.Errorf("密码错误")
	}

	token, err = s.jwt.Generate(map[string]any{
		"tenant_id": tenant.ID,
		"email":     tenant.Email,
		"role":      "tenant",
	})
	if err != nil {
		return "", "", "", "", errcode.ErrInternal, fmt.Errorf("生成token失败: %w", err)
	}

	return token, tenant.Name, tenant.Email, tenant.Slug, errcode.Success, nil
}

// ParseToken 解析租户 JWT token，返回 tenant_id 和 email
func (s *AuthService) ParseToken(tokenString string) (uint, string, error) {
	claims, err := s.jwt.Parse(tokenString)
	if err != nil {
		return 0, "", err
	}

	tenantID := uint(claims["tenant_id"].(float64))
	email := claims["email"].(string)
	return tenantID, email, nil
}
