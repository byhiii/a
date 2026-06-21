import http from "./http"
import type { ApiResponse } from "./types"

export interface RegisterReq {
  name: string
  email: string
  password: string
  slug: string
}

export interface LoginReq {
  email: string
  password: string
}

export interface LoginResp {
  token: string
  name: string
  email: string
  slug: string
}

export function registerApi(data: RegisterReq): Promise<ApiResponse<{ message: string }>> {
  return http.post("/api/v1/auth/register", data)
}

export function loginApi(data: LoginReq): Promise<ApiResponse<LoginResp>> {
  return http.post("/api/v1/auth/login", data)
}
