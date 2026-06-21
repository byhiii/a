import http from "./http"
import type { ApiResponse } from "./types"

export interface TrendItem {
  date: string
  count: number
}

export interface TodayBookingItem {
  id: number
  time: string
  service_name: string
  customer_name: string
  customer_phone: string
  status: string
}

export interface BookingUpcomingItem {
  id: number
  service_name: string
  customer_name: string
  customer_phone: string
  book_date: string
  book_time: string
  status: string
  created_at: string
}

export interface DashboardFullData {
  service_count: number
  today_bookings: number
  week_bookings: number
  pending_count: number
  today_schedule: TodayBookingItem[]
  upcoming: BookingUpcomingItem[]
  trends: TrendItem[]
}

export function getDashboardFullApi(): Promise<ApiResponse<DashboardFullData>> {
  return http.get("/api/v1/dashboard/full")
}
