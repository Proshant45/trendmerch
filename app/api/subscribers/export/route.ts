import { NextResponse } from "next/server"
import { apiEndpoint } from "@/lib/api/client"
import { getAdminToken } from "@/lib/auth/session"
export async function GET(request: Request) {
  const token = await getAdminToken()
  if (!token) return NextResponse.json({ error: "Unauthorized." }, { status: 401 })
  const query = new URL(request.url).search
  const upstream = await fetch(`${apiEndpoint("/admin/email-subscriptions/export")}${query}`, { cache: "no-store", headers: { Accept: "text/csv", Authorization: `Bearer ${token}` } })
  if (!upstream.ok) return NextResponse.json({ error: "Could not export subscriptions." }, { status: upstream.status })
  return new NextResponse(upstream.body, { headers: { "Content-Type": "text/csv; charset=utf-8", "Content-Disposition": "attachment; filename=subscribers.csv", "Cache-Control": "private, no-store" } })
}
