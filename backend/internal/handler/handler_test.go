package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scheduling-saas/internal/service"
	jwtpkg "scheduling-saas/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// 测试空 body 时的校验（不依赖 DB）
func TestAuthHandler_Login_EmptyBody(t *testing.T) {
	r := setupRouter()
	jwtMgr := jwtpkg.New("test-secret", 1)
	authSvc := service.NewAuthService(jwtMgr)
	h := NewAuthHandler(authSvc)
	r.POST("/api/v1/auth/login", h.Login)

	req, _ := http.NewRequest("POST", "/api/v1/auth/login", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("空参数应返回 400, 实际 %d", w.Code)
	}
}

// 测试无效 status 的校验
func TestBookingMgmtHandler_UpdateStatus_InvalidStatus(t *testing.T) {
	r := setupRouter()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", uint(1))
		c.Next()
	})
	bSvc := service.NewBookingService()
	h := NewBookingMgmtHandler(bSvc)
	r.PUT("/api/v1/bookings/:id/status", h.UpdateStatus)

	body := `{"status":"invalid"}`
	req, _ := http.NewRequest("PUT", "/api/v1/bookings/1/status", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// 无效 status 应当被 binding 拦截返回 400（即使 DB 没连，校验也先执行）
	if w.Code == 200 {
		t.Errorf("无效 status 应返回 400, 实际 %d", w.Code)
	}
}

// 测试密码过短的校验
func TestCustomerHandler_Register_ShortPassword(t *testing.T) {
	r := setupRouter()
	jwtMgr := jwtpkg.New("test-secret", 1)
	cSvc := service.NewCustomerService(jwtMgr)
	bSvc := service.NewBookingService()
	h := NewCustomerHandler(cSvc, bSvc)
	r.POST("/api/v1/customer/register", h.Register)

	body := `{"name":"test","email":"test@test.com","password":"12"}`
	req, _ := http.NewRequest("POST", "/api/v1/customer/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("密码过短应返回 400, 实际 %d", w.Code)
	}
}

// 测试无效 day_of_week
func TestWorkingHoursHandler_Set_InvalidDay(t *testing.T) {
	r := setupRouter()
	wSvc := service.NewWorkingHoursService()
	h := NewWorkingHoursHandler(wSvc)
	r.POST("/api/v1/working-hours", func(c *gin.Context) {
		c.Set("tenant_id", uint(1))
		h.Set(c)
	})

	body := `{"day_of_week":999,"start_time":"09:00","end_time":"17:00"}`
	req, _ := http.NewRequest("POST", "/api/v1/working-hours", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("无效 day_of_week 应返回 400, 实际 %d", w.Code)
	}
}
