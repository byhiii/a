import http from "./http"
import type { ApiResponse } from "./types"

// --- Response types ---
export interface TenantPublicItem {
  id: number
  name: string
  slug: string
  service_count: number
  booking_count: number
  first_service: string
}

export interface TenantListData {
  list: TenantPublicItem[]
  total: number
}

export interface PublicServiceItem {
  id: number
  name: string
  description: string
  duration_minutes: number
  price: number
}

export interface WorkingHoursItem {
  id: number
  day_of_week: number
  day_name: string
  start_time: string
  end_time: string
  is_active: boolean
}

export interface TenantDetail {
  id: number
  name: string
  slug: string
  description: string
  services: PublicServiceItem[]
  working_hours: WorkingHoursItem[]
}

// --- APIs ---
export function getTenantsApi(page = 1, size = 12): Promise<ApiResponse<TenantListData>> {
  return http.get("/api/v1/tenants", { params: { page, size } })
}

export function getTenantDetailApi(slug: string): Promise<ApiResponse<TenantDetail>> {
  return http.get(`/api/v1/tenants/${slug}`)
}
