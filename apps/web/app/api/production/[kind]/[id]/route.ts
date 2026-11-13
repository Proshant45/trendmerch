import { NextResponse } from "next/server"

import { apiEndpoint } from "@/lib/api/client"
import { getAdminToken } from "@/lib/auth/session"

export async function GET(_request: Request, { params }: { params: Promise<{ kind: string; id: string }> }) {
  const { kind, id } = await params
  if (kind !== "plan" && kind !== "batch") return NextResponse.json({ error: "Not found." }, { status: 404 })
  const token = await getAdminToken()
  if (!token) return NextResponse.json({ error: "Unauthorized." }, { status: 401 })
  const path = kind === "plan" ? `/admin/production-plans/${id}/export.csv` : `/admin/production-batches/${id}/export.csv`
  const response = await fetch(apiEndpoint(path), { cache: "no-store", headers: { Accept: "text/csv", Authorization: `Bearer ${token}` } })
  if (!response.ok) return NextResponse.json({ error: "Could not export production data." }, { status: response.status })
  const headers = new Headers({ "Content-Type": response.headers.get("Content-Type") ?? "text/csv; charset=utf-8", "Cache-Control": "private, no-store" })
  headers.set("Content-Disposition", response.headers.get("Content-Disposition") ?? `attachment; filename="production-${kind}.csv"`)
  return new NextResponse(response.body, { headers })
}
