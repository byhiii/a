import http from "./http"
import type { ApiResponse } from "./types"

export interface TenantSettings {
  tenant_name: string
  slug: string
  description: string
  auto_confirm: boolean
  cancel_before_hours: number
  booking_page_title: string
  thank_you_message: string
}

export function getSettingsApi(): Promise<ApiResponse<TenantSettings>> {
  return http.get("/api/v1/settings")
}

export function updateSettingsApi(data: Partial<TenantSettings>): Promise<ApiResponse<{ message: string }>> {
  return http.put("/api/v1/settings", data)
}
