import http from "./http"
import type { ApiResponse } from "./types"

export interface BookingListItem {
  id: number
  service_name: string
  customer_name: string
  customer_phone: string
  book_date: string
  book_time: string
  status: string
  created_at: string
}

export interface BookingListData {
  list: BookingListItem[]
  total: number
}

export interface BookingDetail {
  id: number
  tenant_id: number
  service_name: string
  service_duration: number
  service_price: number
  customer_name: string
  customer_phone: string
  customer_email: string
  book_date: string
  book_time: string
  end_time: string
  status: string
  remark: string
  cancel_reason: string
  created_at: string
}

export interface BookingListParams {
  page?: number
  size?: number
  status?: string
  service_id?: number
  date_from?: string
  date_to?: string
  search?: string
}

// 预约列表
export function getBookingsApi(params: BookingListParams = {}): Promise<ApiResponse<BookingListData>> {
  return http.get("/api/v1/bookings", { params })
}

// 预约详情
export function getBookingDetailApi(id: number): Promise<ApiResponse<BookingDetail>> {
  return http.get(`/api/v1/bookings/${id}`)
}

// 更新状态
export function updateBookingStatusApi(id: number, data: { status: string; cancel_reason?: string }) {
  return http.put(`/api/v1/bookings/${id}/status`, data)
}

// 批量更新状态
export function batchUpdateStatusApi(data: { ids: number[]; status: string }) {
  return http.post("/api/v1/bookings/batch-status", data)
}
