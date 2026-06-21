import http from "./http"
import type { ApiResponse } from "./types"

export interface ServiceItem {
  id: number
  tenant_id: number
  name: string
  description: string
  duration_minutes: number
  price: number
  is_active: boolean
}

export interface ServiceListData {
  list: ServiceItem[]
  total: number
}

export interface ServiceStatsData {
  service_count: number
  today_bookings: number
  week_bookings: number
}

export interface CreateServiceReq {
  name: string
  description: string
  duration_minutes: number
  price: number
}

export interface UpdateServiceReq {
  name: string
  description: string
  duration_minutes: number
  price: number
  is_active: boolean
}

export function createServiceApi(data: CreateServiceReq): Promise<ApiResponse<ServiceItem>> {
  return http.post("/api/v1/services", data)
}

export function getServicesApi(): Promise<ApiResponse<ServiceListData>> {
  return http.get("/api/v1/services")
}

export function getServiceStatsApi(): Promise<ApiResponse<ServiceStatsData>> {
  return http.get("/api/v1/services/stats")
}

export function updateServiceApi(id: number, data: UpdateServiceReq): Promise<ApiResponse<{ message: string }>> {
  return http.put(`/api/v1/services/${id}`, data)
}

export function deleteServiceApi(id: number): Promise<ApiResponse<{ message: string }>> {
  return http.delete(`/api/v1/services/${id}`)
}
