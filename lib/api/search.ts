import { apiFetch } from "@/lib/api/client"

export type SearchProductSuggestion = {
  type: "product"
  name: string
  slug: string
  image_url?: string
  category_name?: string
  starting_price: number
}

export type SearchTaxonomySuggestion = {
  type: "category" | "collection"
  name: string
  slug: string
  description?: string
}

export type SearchSuggestion = SearchProductSuggestion | SearchTaxonomySuggestion

export type SearchSuggestionResponse = {
  query: string
  total_results: number
  products?: SearchProductSuggestion[] | null
  categories?: SearchTaxonomySuggestion[] | null
  collections?: SearchTaxonomySuggestion[] | null
}

export type SearchEvent = {
  event_type: "submitted" | "suggestion_selected" | "result_selected"
  query: string
  source: "navbar" | "shop"
  result_count: number
  category_slug?: string
  sort?: string
  selected_type?: SearchSuggestion["type"]
  selected_slug?: string
}

export function getSearchSuggestions(query: string, signal?: AbortSignal) {
  return apiFetch<SearchSuggestionResponse>("/search/suggestions", {
    query: { q: query, limit: "8" },
    signal,
  })
}

export function getPopularSearches(signal?: AbortSignal) {
  return apiFetch<{ queries: string[] }>("/search/popular", { signal })
}

export function recordSearchEvent(event: SearchEvent) {
  return apiFetch<void>("/search/events", {
    method: "POST",
    body: JSON.stringify(event),
    keepalive: true,
  }).catch(() => undefined)
}
