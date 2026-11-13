const compactNumber = new Intl.NumberFormat("en-BD", {
  notation: "compact",
  maximumFractionDigits: 1,
})

const number = new Intl.NumberFormat("en-BD")

const dateTime = new Intl.DateTimeFormat("en-BD", {
  dateStyle: "medium",
  timeStyle: "short",
  timeZone: "Asia/Dhaka",
})

export function formatCompactBDT(poisha: number) {
  return `৳${compactNumber.format(poisha / 100)}`
}
export function formatCount(value: number) {
  return number.format(value)
}

export function formatDashboardDateTime(value: string) {
  return dateTime.format(new Date(value))
}

export function formatDuration(seconds: number) {
  if (seconds <= 0) return "—"
  if (seconds < 3600) return `${Math.round(seconds / 60)}m`
  if (seconds < 86400) return `${(seconds / 3600).toFixed(1)}h`
  return `${(seconds / 86400).toFixed(1)}d`
}

export function formatPercent(numerator: number, denominator: number) {
  if (denominator <= 0) return "—"
  return `${((numerator / denominator) * 100).toFixed(1)}%`
}

export function formatAge(value: string, now = Date.now()) {
  const milliseconds = Math.max(0, now - new Date(value).getTime())
  const minutes = Math.floor(milliseconds / 60000)
  if (minutes < 1) return "just now"
  if (minutes < 60) return `${minutes}m`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}h`
  return `${Math.floor(hours / 24)}d`
}
