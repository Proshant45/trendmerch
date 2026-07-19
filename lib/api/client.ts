const DEFAULT_API_BASE_URL = "http://localhost:8080"

type ApiFetchOptions = RequestInit & {
  token?: string
  query?: Record<string, string | undefined>
}

type ApiErrorBody = {
  error?: string
  message?: string
}

export class ApiError extends Error {
  status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = "ApiError"
    this.status = status
  }
}

function apiBaseUrl() {
  const configured =
    process.env.NEXT_PUBLIC_API_BASE_URL ?? process.env.API_BASE_URL
  const base = (configured || DEFAULT_API_BASE_URL).replace(/\/+$/, "")

  return base.endsWith("/v1") ? base : `${base}/v1`
}

export function apiEndpoint(path: string) {
  return `${apiBaseUrl()}${path.startsWith("/") ? path : `/${path}`}`
}

function withQuery(url: URL, query?: Record<string, string | undefined>) {
  if (!query) {
    return
  }

  for (const [key, value] of Object.entries(query)) {
    if (value) {
      url.searchParams.set(key, value)
    }
  }
}

function parseErrorBody(text: string): string | null {
  if (!text) {
    return null
  }

  try {
    const body = JSON.parse(text) as ApiErrorBody
    return body.error ?? body.message ?? null
  } catch {
    return null
  }
}

export async function apiFetch<T>(
  path: string,
  { token, query, headers, ...init }: ApiFetchOptions = {}
): Promise<T> {
  const url = new URL(apiEndpoint(path))
  withQuery(url, query)

  const requestHeaders = new Headers(headers)
  requestHeaders.set("Accept", "application/json")

  if (init.body && !requestHeaders.has("Content-Type")) {
    requestHeaders.set("Content-Type", "application/json")
  }

  if (token) {
    requestHeaders.set("Authorization", `Bearer ${token}`)
  }

  let response: Response

  try {
    response = await fetch(url, {
      ...init,
      cache: init.cache ?? "no-store",
      headers: requestHeaders,
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") {
      throw error
    }
    throw new ApiError(`Could not reach TrendMerch API at ${apiBaseUrl()}.`, 0)
  }

  if (response.status === 204) {
    return undefined as T
  }

  const text = await response.text()

  if (!response.ok) {
    const message = parseErrorBody(text) ?? response.statusText
    throw new ApiError(message, response.status)
  }

  if (!text) {
    return undefined as T
  }

  return JSON.parse(text) as T
}
