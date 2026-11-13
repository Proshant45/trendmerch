import { NextRequest, NextResponse } from "next/server"

import { apiEndpoint } from "@/lib/api/client"
import { getCustomerToken } from "@/lib/auth/customer-session"
import { getAdminToken } from "@/lib/auth/session"

type DocumentRouteContext = {
  params: Promise<{ documentId: string; format: string }>
}

export async function GET(
  request: NextRequest,
  { params }: DocumentRouteContext,
) {
  const { documentId, format } = await params
  if (format !== "html" && format !== "pdf") {
    return NextResponse.json(
      { error: "Unsupported document format." },
      { status: 404 },
    )
  }

  const admin = request.nextUrl.searchParams.get("scope") === "admin"
  const token = admin ? await getAdminToken() : await getCustomerToken()
  if (!token) {
    return NextResponse.json({ error: "Unauthorized." }, { status: 401 })
  }

  const upstreamPath = admin
    ? `/admin/documents/${documentId}/${format}`
    : `/customer/me/documents/${documentId}/${format}`
  const response = await fetch(apiEndpoint(upstreamPath), {
    cache: "no-store",
    headers: {
      Accept: format === "pdf" ? "application/pdf" : "text/html",
      Authorization: `Bearer ${token}`,
    },
  })

  if (!response.ok) {
    return NextResponse.json(
      {
        error:
          response.status === 404
            ? "Document not found."
            : "Could not load document.",
      },
      { status: response.status },
    )
  }

  const headers = new Headers()
  headers.set(
    "Content-Type",
    response.headers.get("Content-Type") ??
      (format === "pdf" ? "application/pdf" : "text/html; charset=utf-8"),
  )
  const disposition = response.headers.get("Content-Disposition")
  if (disposition) headers.set("Content-Disposition", disposition)
  headers.set("Cache-Control", "private, no-store")

  return new NextResponse(response.body, { status: 200, headers })
}
