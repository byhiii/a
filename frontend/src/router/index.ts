import { createRouter, createWebHashHistory } from "vue-router"

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    // ===== 客户端（无需登录也可浏览）=====
    {
      path: "/tenants",
      name: "TenantList",
      component: () => import("@/views/TenantListView.vue")
    },
    {
      path: "/tenants/:slug",
      name: "TenantDetail",
      component: () => import("@/views/TenantDetailView.vue")
    },
    {
      path: "/customer/login",
      name: "CustomerLogin",
      component: () => import("@/views/CustomerLoginView.vue")
    },
    {
      path: "/customer/register",
      name: "CustomerRegister",
      component: () => import("@/views/CustomerRegisterView.vue")
    },
    {
      path: "/my-bookings",
      name: "MyBookings",
      component: () => import("@/views/MyBookingsView.vue"),
      meta: { requireCustomer: true }
    },

    // ===== 公开预约页 =====
    {
      path: "/book/:slug",
      name: "Booking",
      component: () => import("@/views/BookingView.vue")
    },

    // ===== 租户管理端 =====
    {
      path: "/login",
      name: "Login",
      component: () => import("@/views/LoginView.vue")
    },
    {
      path: "/register",
      name: "Register",
      component: () => import("@/views/RegisterView.vue")
    },
    {
      path: "/",
      component: () => import("@/components/AppLayout.vue"),
      children: [
        {
          path: "dashboard",
          name: "Dashboard",
          component: () => import("@/views/DashboardView.vue")
        },
        {
          path: "bookings",
          name: "Bookings",
          component: () => import("@/views/BookingsView.vue")
        },
        {
          path: "customers",
          name: "Customers",
          component: () => import("@/views/CustomersView.vue")
        },
        {
          path: "services",
          name: "Services",
          component: () => import("@/views/ServicesView.vue")
        },
        {
          path: "schedule",
          name: "Schedule",
          component: () => import("@/views/ScheduleView.vue")
        },
        {
          path: "settings",
          name: "Settings",
          component: () => import("@/views/SettingsView.vue")
        }
      ]
    }
  ]
})

// 路由守卫
router.beforeEach((to, _from) => {
  const tenantToken = localStorage.getItem("token")
  const customerToken = localStorage.getItem("customer_token")

  const publicPaths = ["/login", "/register", "/customer/login", "/customer/register"]
  const isPublic = publicPaths.includes(to.path)
  const isBookPage = to.path.startsWith("/book/")
  const isTenantPage = to.path.startsWith("/tenants/") || to.path === "/tenants"
  const isCustomerMy = to.path === "/my-bookings"

  // 公开预约和租户列表：任何人都能访问
  if (isBookPage || isTenantPage) return true

  // 客户预约历史：必须客户登录
  if (isCustomerMy) {
    if (!customerToken) return "/customer/login"
    return true
  }

  // 客户登录/注册页：已登录就去租户列表
  if (customerToken && (to.path === "/customer/login" || to.path === "/customer/register")) {
    return "/tenants"
  }

  // 租户登录/注册页：已登录就去仪表盘
  if (tenantToken && (to.path === "/login" || to.path === "/register")) {
    return "/dashboard"
  }

  // 根路径 → 统一去登录页
  if (to.path === "/") return "/login"

  // 管理端子页面：需要租户登录
  if (!isPublic && !tenantToken) {
    return "/login"
  }

  return true
})

export default router