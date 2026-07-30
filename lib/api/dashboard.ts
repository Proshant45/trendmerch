import { apiFetch } from "@/lib/api/client"
import type {
  AdminDashboard,
  DashboardQuery,
} from "@/lib/domain/dashboard"

export function getAdminDashboard(token: string, query: DashboardQuery) {
  return apiFetch<AdminDashboard>("/admin/dashboard", {
    token,
    query: {
      range: query.range,
      start: query.start,
      end: query.end,
    },
  })
}
