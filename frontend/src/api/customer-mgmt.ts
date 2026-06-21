import http from "./http"
import type { ApiResponse } from "./types"
import type { CustomerBookingItem } from "./customer"

export interface CustomerListItem {
  customer_name: string
  customer_phone: string
  customer_email: string
  booking_count: number
  last_booking_at: string
}

export interface CustomerListData {
  list: CustomerListItem[]
  total: number
}

// 客户列表（聚合）
export function getCustomersApi(params: { page?: number; size?: number; search?: string } = {}) {
  return http.get("/api/v1/customers", { params }) as Promise<ApiResponse<CustomerListData>>
}

// 某客户的预约历史
export function getCustomerBookingsApi(phone: string) {
  return http.get("/api/v1/customers/bookings", { params: { phone } }) as Promise<ApiResponse<{ list: CustomerBookingItem[]; total: number }>>
}
