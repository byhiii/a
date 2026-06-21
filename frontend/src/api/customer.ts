import http from "./http"
import type { ApiResponse } from "./types"

// --- Request types ---
export interface CustomerRegisterReq {
  name: string
  email: string
  password: string
  phone?: string
}

export interface CustomerLoginReq {
  email: string
  password: string
}

export interface CreateBookingReq {
  tenant_id: number
  service_item_id: number
  book_date: string
  book_time: string
  remark?: string
}

// --- Response types ---
export interface CustomerLoginResp {
  token: string
  name: string
  email: string
  phone: string
}

export interface CustomerBookingItem {
  id: number
  tenant_name: string
  tenant_slug: string
  service_name: string
  book_date: string
  book_time: string
  status: string
  created_at: string
}

export interface CustomerBookingListData {
  list: CustomerBookingItem[]
  total: number
}

// --- APIs ---
export function customerRegisterApi(data: CustomerRegisterReq): Promise<ApiResponse<{ message: string }>> {
  return http.post("/api/v1/customer/register", data)
}

export function customerLoginApi(data: CustomerLoginReq): Promise<ApiResponse<CustomerLoginResp>> {
  return http.post("/api/v1/customer/login", data)
}

export function getMyBookingsApi(): Promise<ApiResponse<CustomerBookingListData>> {
  return http.get("/api/v1/customer/bookings")
}

export function createBookingApi(data: CreateBookingReq): Promise<ApiResponse<{ message: string }>> {
  return http.post("/api/v1/customer/bookings", data)
}
