package main

import (
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"scheduling-saas/internal/config"
	"scheduling-saas/internal/model"
)

func main() {
	cfg, _ := config.Load("config/config.yaml")

	db, err := gorm.Open(mysql.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	db.AutoMigrate(&model.Tenant{}, &model.ServiceItem{}, &model.WorkingHours{}, &model.Booking{})

	hash := func(pw string) string {
		h, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		return string(h)
	}

	type TenantSeed struct {
		Name     string
		Email    string
		Slug     string
		Services []struct {
			Name, Desc string
			Dur, Price int
		}
	}

	tenants := []TenantSeed{
		{
			Name: "张医生牙科诊所", Email: "zhang@test.com", Slug: "dentist",
			Services: []struct {
				Name, Desc string
				Dur, Price int
			}{
				{"超声波洗牙", "深层清洁除牙结石", 30, 20000},
				{"牙齿美白", "冷光美白一次见效", 60, 80000},
				{"儿童窝沟封闭", "预防蛀牙从娃娃抓起", 20, 15000},
			},
		},
		{
			Name: "李教练驾校", Email: "li@test.com", Slug: "driving",
			Services: []struct {
				Name, Desc string
				Dur, Price int
			}{
				{"科目二陪练", "倒车入库+侧方停车", 60, 12000},
				{"科目三路训", "实际道路驾驶训练", 90, 18000},
				{"新手陪驾", "已拿证新手城市道路陪练", 120, 20000},
			},
		},
		{
			Name: "王老师钢琴工作室", Email: "wang@test.com", Slug: "piano",
			Services: []struct {
				Name, Desc string
				Dur, Price int
			}{
				{"启蒙体验课", "4-6岁零基础体验", 30, 5000},
				{"一对一钢琴课", "考级/兴趣系统教学", 45, 15000},
				{"艺考冲刺辅导", "专业院校备考训练", 90, 30000},
			},
		},
		{
			Name: "陈律师法律咨询", Email: "chen@test.com", Slug: "lawyer",
			Services: []struct {
				Name, Desc string
				Dur, Price int
			}{
				{"婚前财产咨询", "婚前协议/财产规划", 60, 50000},
				{"劳务纠纷咨询", "劳动合同/仲裁指导", 45, 30000},
				{"企业法律顾问", "常年法律顾问服务", 120, 100000},
			},
		},
		{
			Name: "阳光心理咨询中心", Email: "sun@test.com", Slug: "psy",
			Services: []struct {
				Name, Desc string
				Dur, Price int
			}{
				{"首次评估访谈", "了解情况/制定方案", 60, 30000},
				{"一对一心理咨询", "深度心理疏导", 50, 40000},
				{"青少年心理辅导", "学业压力/亲子关系", 60, 35000},
			},
		},
		{
			Name: "刘教练健身工作室", Email: "liu@test.com", Slug: "fitness",
			Services: []struct {
				Name, Desc string
				Dur, Price int
			}{
				{"体态评估+定制计划", "全面体测+训练方案", 60, 15000},
				{"一对一私教课", "增肌/减脂/塑形", 60, 25000},
				{"产后恢复训练", "产后核心修复+体态矫正", 90, 30000},
			},
		},
	}

	for _, t := range tenants {
		db.Where("email = ?", t.Email).Delete(&model.Tenant{}) // 先清旧的
		tenant := model.Tenant{
			Name: t.Name, Email: t.Email, Password: hash("123456"), Slug: t.Slug,
		}
		db.Create(&tenant)
		log.Printf("[OK] 租户: %s  (slug=%s)", tenant.Name, tenant.Slug)

		for _, s := range t.Services {
			db.Create(&model.ServiceItem{
				TenantID: tenant.ID, Name: s.Name, Description: s.Desc,
				DurationMinutes: s.Dur, Price: s.Price, IsActive: true,
			})
		}
		log.Printf("   └─ %d 个服务", len(t.Services))

		// 工作时间：周一到周五 9:00-18:00，周末休息
		for d := 1; d <= 5; d++ {
			db.Create(&model.WorkingHours{
				TenantID: tenant.ID, DayOfWeek: d,
				StartTime: "09:00", EndTime: "18:00", IsActive: true,
			})
		}
	}

	log.Println("种子数据写入完成")
}
