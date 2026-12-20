export function formatMoney(cents: number): string {
  const yuan = cents / 100
  return `¥${Number.isInteger(yuan) ? yuan : yuan.toFixed(2)}`
}

export function formatDistance(meters: number | null): string {
  if (meters === null) return '距离 --'
  if (meters < 1000) return `${meters} m`
  return `${(meters / 1000).toFixed(1)} km`
}

// formatClockHM 从 "YYYY-MM-DD HH:mm:ss" 提取 HH:mm。
export function formatClockHM(dateTime: string): string {
  return dateTime.length >= 16 ? dateTime.slice(11, 16) : dateTime
}

// formatDateLabel 把 "YYYY-MM-DD HH:mm:ss" 的日期部分转换为 今天 / 明天 / MM-DD。
export function formatDateLabel(dateTime: string): string {
  const datePart = dateTime.slice(0, 10)
  const now = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  const today = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
  if (datePart === today) return '今天'
  const tomorrowDate = new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1)
  const tomorrow = `${tomorrowDate.getFullYear()}-${pad(tomorrowDate.getMonth() + 1)}-${pad(tomorrowDate.getDate())}`
  if (datePart === tomorrow) return '明天'
  return datePart.slice(5)
}

export function formatDateTimeLabel(dateTime: string): string {
  return `${formatDateLabel(dateTime)} ${formatClockHM(dateTime)}`
}
