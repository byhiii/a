/** 格式化价格：分为单位 → 显示字符串 */
export function fmtPrice(cents: number): string {
  if (cents === 0) return "免费"
  return `¥${(cents / 100).toFixed(2)}`
}

/** 格式化时长：分钟 → 显示字符串 */
export function fmtDuration(minutes: number): string {
  if (minutes >= 60) return `${minutes / 60}小时`
  return `${minutes}分钟`
}
