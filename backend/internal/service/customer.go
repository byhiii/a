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

type CustomerService struct {
	jwt *jwtpkg.Manager
}

func NewCustomerService(jwtMgr *jwtpkg.Manager) *CustomerService {
	return &CustomerService{jwt: jwtMgr}
}

// Register 客户注册
func (s *CustomerService) Register(name, email, password, phone string) (int, error) {
	var existing model.Customer
	err := database.DB.Where("email = ?", email).First(&existing).Error
	if err == nil {
		return errcode.ErrCustomerEmailExists, fmt.Errorf("邮箱已注册: %s", email)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return errcode.ErrInternal, fmt.Errorf("查询客户失败: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errcode.ErrInternal, fmt.Errorf("密码加密失败: %w", err)
	}

	customer := model.Customer{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
		Phone:    phone,
	}
	if err := database.DB.Create(&customer).Error; err != nil {
		return errcode.ErrInternal, fmt.Errorf("创建客户失败: %w", err)
	}

	return errcode.Success, nil
}

// Login 客户登录，成功返回 JWT token + 客户信息
func (s *CustomerService) Login(email, password string) (token, name, emailOut string, code int, err error) {
	var customer model.Customer
	err = database.DB.Where("email = ?", email).First(&customer).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", "", errcode.ErrCustomerNotFound, fmt.Errorf("账号不存在")
	}
	if err != nil {
		return "", "", "", errcode.ErrInternal, fmt.Errorf("查询客户失败: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(customer.Password), []byte(password)); err != nil {
		return "", "", "", errcode.ErrCustomerWrongPassword, fmt.Errorf("密码错误")
	}

	token, err = s.jwt.Generate(map[string]any{
		"customer_id": customer.ID,
		"email":       customer.Email,
		"role":        "customer",
	})
	if err != nil {
		return "", "", "", errcode.ErrInternal, fmt.Errorf("生成token失败: %w", err)
	}

	return token, customer.Name, customer.Email, errcode.Success, nil
}

// FindByEmail 根据邮箱查找客户（供 handler 获取额外信息如 phone）
func (s *CustomerService) FindByEmail(email string) (*model.Customer, error) {
	var customer model.Customer
	err := database.DB.Where("email = ?", email).First(&customer).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// FindByID 根据 ID 查找客户
func (s *CustomerService) FindByID(id uint) (*model.Customer, error) {
	var customer model.Customer
	err := database.DB.Where("id = ?", id).First(&customer).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// ParseCustomerToken 解析客户 JWT token，返回 customer_id 和 email
func (s *CustomerService) ParseCustomerToken(tokenString string) (uint, string, error) {
	claims, err := s.jwt.Parse(tokenString)
	if err != nil {
		return 0, "", err
	}

	customerID := uint(claims["customer_id"].(float64))
	email := claims["email"].(string)
	return customerID, email, nil
}
