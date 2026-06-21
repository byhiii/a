import axios from "axios"
import { showToast } from "@/utils/toast"

const http = axios.create({
  baseURL: "",
  timeout: 10000,
  headers: { "Content-Type": "application/json" }
})

// 请求拦截：带 token（租户或客户）
http.interceptors.request.use((config) => {
  const customerToken = localStorage.getItem("customer_token")
  const tenantToken = localStorage.getItem("token")
  const token = customerToken || tenantToken
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

// 响应拦截：统一错误提示
http.interceptors.response.use(
  (res) => {
    if (res.data.code !== 0) {
      showToast(res.data.message || "请求失败", "error")
      return Promise.reject(res.data)
    }
    return res.data
  },
  (err) => {
    const msg = err.response?.data?.message || err.message || "网络错误"
    showToast(msg, "error")
    if (err.response?.status === 401) {
      localStorage.removeItem("token")
      localStorage.removeItem("customer_token")
      const isCustomer = err.config?.url?.includes("/customer/")
      location.href = isCustomer ? "/#/customer/login" : "/#/login"
    }
    return Promise.reject(err)
  }
)

export default http
