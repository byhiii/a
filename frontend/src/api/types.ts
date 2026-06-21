/** 后端统一响应结构 */
export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
}

/** 分页数据 */
export interface PageData<T = any> {
  list: T[]
  total: number
}
