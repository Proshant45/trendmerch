import { apiFetch } from "@/lib/api/client"

export type CreateReviewInput = {
  rating: number
  comment: string
  customer_name?: string
  location?: string
}

export type ReviewResponse = {
  id: string
  customer_name: string
  location?: string
  rating: number
  comment: string
  created_at: string
}

export type ListReviewsResponse = {
  total: number
  page: number
  limit: number
  data: ReviewResponse[]
}

export async function listServiceReviews(page = 1, limit = 20) {
  return apiFetch<ListReviewsResponse>("/service-reviews", {
    query: {
      page: page.toString(),
      limit: limit.toString(),
    },
  })
}

export async function listProductReviews(productId: string, page = 1, limit = 20) {
  return apiFetch<ListReviewsResponse>(`/product-reviews/${productId}`, {
    query: {
      page: page.toString(),
      limit: limit.toString(),
    },
  })
}

export async function submitServiceReview(token: string, input: CreateReviewInput) {
  return apiFetch<ReviewResponse>("/service-reviews", {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function submitProductReview(token: string, productId: string, input: CreateReviewInput) {
  return apiFetch<ReviewResponse>(`/product-reviews/${productId}`, {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}
