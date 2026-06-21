import http from "./http"
import type { ApiResponse } from "./types"
import type { PublicServiceItem } from "./tenant"

export interface PublicTenantData {
  name: string
  slug: string
  services: PublicServiceItem[]
}

export interface PublicBookingReq {
  service_item_id: number
  customer_name: string
  customer_phone: string
  customer_email: string
  book_date: string
  book_time: string
}

export function getPublicPageApi(slug: string): Promise<ApiResponse<PublicTenantData>> {
  return http.get(`/api/v1/book/${slug}`)
}

export function createPublicBookingApi(slug: string, data: PublicBookingReq): Promise<ApiResponse<{ message: string }>> {
  return http.post(`/api/v1/book/${slug}/booking`, data)
}
