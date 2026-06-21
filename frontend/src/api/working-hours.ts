import http from "./http"
import type { ApiResponse } from "./types"

export interface WorkingHours {
  id: number
  tenant_id: number
  day_of_week: number
  day_name: string
  start_time: string
  end_time: string
  is_active: boolean
}

export interface WorkingHoursListData {
  list: WorkingHours[]
}

export interface SetWorkingHoursReq {
  day_of_week: number
  start_time: string
  end_time: string
}

export function setWorkingHoursApi(data: SetWorkingHoursReq): Promise<ApiResponse<WorkingHours>> {
  return http.post("/api/v1/working-hours", data)
}

export function getWorkingHoursApi(): Promise<ApiResponse<WorkingHoursListData>> {
  return http.get("/api/v1/working-hours")
}

export function deleteWorkingHoursApi(day: number): Promise<ApiResponse<{ message: string }>> {
  return http.delete(`/api/v1/working-hours/${day}`)
}
