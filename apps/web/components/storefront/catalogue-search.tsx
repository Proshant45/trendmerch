"use client"

import { Autocomplete } from "@base-ui/react/autocomplete"
import Image from "next/image"
import { useRouter } from "next/navigation"
import { FormEvent, useEffect, useMemo, useState } from "react"
import { ArrowRight, Folder, LoaderCircle, Search, Shapes, X } from "lucide-react"

import { formatBDT } from "@/lib/format/money"
import {
  getPopularSearches,
  getSearchSuggestions,
  recordSearchEvent,
  type SearchSuggestion,
  type SearchSuggestionResponse,
} from "@/lib/api/search"
import { shopHref } from "@/lib/storefront/shop-query"

type CatalogueSearchProps = {
  source: "navbar" | "shop"
  initialQuery?: string
  category?: string
  sort?: string
  autoFocus?: boolean
  onNavigate?: () => void
  compact?: boolean
}

export function flattenSearchSuggestions(response: SearchSuggestionResponse): SearchSuggestion[] {
  return [...(response.products ?? []), ...(response.categories ?? []), ...(response.collections ?? [])]
}

export function CatalogueSearch({ source, initialQuery = "", category, sort, autoFocus, onNavigate, compact }: CatalogueSearchProps) {
  const router = useRouter()
  const [query, setQuery] = useState(initialQuery)
  const [response, setResponse] = useState<SearchSuggestionResponse | null>(null)
  const [popular, setPopular] = useState<string[]>([])
  const [loading, setLoading] = useState(false)
  const [failed, setFailed] = useState(false)
  const [dismissedQuery, setDismissedQuery] = useState<string | null>(null)
  const normalized = query.trim().replace(/\s+/g, " ")
  const suggestionsOpen = normalized.length >= 2 && dismissedQuery !== normalized

  useEffect(() => {
    const controller = new AbortController()
    getPopularSearches(controller.signal).then((value) => setPopular(value.queries)).catch(() => undefined)
    return () => controller.abort()
  }, [])

  useEffect(() => {
    if (normalized.length < 2) {
      return
    }
    const controller = new AbortController()
    const timer = window.setTimeout(() => {
      setLoading(true)
      setFailed(false)
      getSearchSuggestions(normalized, controller.signal)
        .then(setResponse)
        .catch((error: unknown) => {
          if (!(error instanceof DOMException && error.name === "AbortError")) setFailed(true)
        })
        .finally(() => setLoading(false))
    }, 250)
    return () => { window.clearTimeout(timer); controller.abort() }
  }, [normalized])

  const currentResponse = response?.query === normalized.toLowerCase() ? response : null
  const items = useMemo<SearchSuggestion[]>(() => currentResponse ? flattenSearchSuggestions(currentResponse) : [], [currentResponse])

  function recordSubmittedSearch() {
    const event = { event_type: "submitted" as const, query: normalized, source, category_slug: category, sort }
    if (currentResponse) {
      void recordSearchEvent({ ...event, result_count: currentResponse.total_results })
      return
    }
    if (normalized.length >= 2) {
      void getSearchSuggestions(normalized)
        .then((value) => recordSearchEvent({ ...event, result_count: value.total_results }))
        .catch(() => undefined)
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    if (!normalized) {
      router.push(shopHref({ category, sort }))
      onNavigate?.()
      return
    }
    recordSubmittedSearch()
    router.push(shopHref({ search: normalized, category, sort: sort === "relevance" ? undefined : sort }))
    onNavigate?.()
  }

  function suggestionHref(item: SearchSuggestion) {
    if (item.type === "product") return `/products/${item.slug}`
    if (item.type === "category") return shopHref({ category: item.slug })
    return `/collections/${item.slug}`
  }

  function choose(item: SearchSuggestion) {
    void recordSearchEvent({ event_type: "suggestion_selected", query: normalized, source, result_count: currentResponse?.total_results ?? 0, selected_type: item.type, selected_slug: item.slug })
    router.push(suggestionHref(item))
    onNavigate?.()
  }

  function clear() {
    setQuery("")
    setDismissedQuery(null)
    setResponse(null)
    setFailed(false)
  }

  function updateQuery(value: string) {
    setQuery(value)
  }

  const resultsPosition = source === "navbar"
    ? "relative mt-3"
    : "absolute inset-x-0 top-full z-[60] mt-2"

  return (
    <Autocomplete.Root
      items={items}
      mode="none"
      inline
      open={suggestionsOpen}
      onOpenChange={(open, details) => {
        if (open) {
          setDismissedQuery(null)
          return
        }
        if (!open && ["escape-key", "outside-press", "focus-out", "item-press", "close-press"].includes(details.reason)) {
          setDismissedQuery(normalized)
        }
      }}
      value={query}
      onValueChange={updateQuery}
      itemToStringValue={(item) => item.name}
      openOnInputClick
    >
      <form
        action="/shop"
        role="search"
        onSubmit={submit}
        onBlur={(event) => {
          if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setDismissedQuery(normalized)
        }}
        className="relative"
      >
        <div className="flex items-stretch gap-2">
          <div className="relative min-w-0 flex-1">
            <Search className="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
            <Autocomplete.Input
              name="q"
              autoFocus={autoFocus}
              maxLength={100}
              onKeyDown={(event) => {
                if (event.key === "Escape") setDismissedQuery(normalized)
              }}
              aria-label="Search the catalogue"
              placeholder={compact ? "Search catalogue…" : "Search products, categories, or collections"}
              className={`${compact ? "h-11 pl-9 pr-8 text-sm" : "h-12 pl-10 pr-10 text-base"} w-full rounded-lg border border-input bg-background text-foreground outline-none transition-[border-color,box-shadow] duration-150 placeholder:text-muted-foreground focus:border-brand-accent-ink focus:ring-2 focus:ring-brand-accent-ink/15`}
            />
            {loading ? <LoaderCircle className="pointer-events-none absolute right-3.5 top-1/2 size-4 -translate-y-1/2 animate-spin text-muted-foreground" aria-hidden /> : null}
            {!loading && query ? (
              <button type="button" onClick={clear} aria-label="Clear search" className="absolute right-1.5 top-1/2 flex size-8 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink/30">
                <X className="size-4" aria-hidden />
              </button>
            ) : null}
          </div>
          <button type="submit" aria-label="Submit search" className={`${compact ? "h-11 px-3.5 text-xs font-semibold" : "h-12 px-4 sm:px-5 text-sm font-semibold"} shrink-0 rounded-lg bg-primary text-primary-foreground transition-colors hover:bg-primary/90 active:translate-y-px focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2`}>
            Search
          </button>
        </div>
        {category ? <input type="hidden" name="category" value={category} /> : null}
        {sort && sort !== "newest" && sort !== "relevance" ? <input type="hidden" name="sort" value={sort} /> : null}

        {suggestionsOpen ? (
          <div className={`${resultsPosition} max-h-[min(28rem,60svh)] overflow-y-auto rounded-xl bg-popover p-2 text-popover-foreground ring-1 ring-foreground/10 shadow-[0_4px_8px_rgb(0_0_0/0.08)]`}>
              <div className="flex items-center justify-between px-3 pb-1 pt-2">
                <p className="text-xs font-semibold text-muted-foreground">Suggestions</p>
                {currentResponse && !loading ? <p className="text-xs tabular-nums text-muted-foreground">{currentResponse.total_results} found</p> : null}
              </div>
              <Autocomplete.Status className="sr-only" />
              <Autocomplete.List className="mt-1">
                {items.map((item, index) => (
                  <Autocomplete.Item
                    key={`${item.type}-${item.slug}`}
                    value={item}
                    index={index}
                    onClick={() => choose(item)}
                    className="group flex min-h-16 cursor-default items-center gap-3 rounded-lg px-3 py-2 outline-none transition-colors data-highlighted:bg-secondary"
                  >
                    {item.type === "product" ? (
                      item.image_url ? <Image src={item.image_url} alt="" width={48} height={48} className="size-12 shrink-0 rounded-md bg-secondary object-cover" /> : <span className="flex size-12 shrink-0 items-center justify-center rounded-md bg-secondary"><Shapes className="size-4" aria-hidden /></span>
                    ) : (
                      <span className="flex size-12 shrink-0 items-center justify-center rounded-md bg-secondary">{item.type === "category" ? <Shapes className="size-4" aria-hidden /> : <Folder className="size-4" aria-hidden />}</span>
                    )}
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-sm font-semibold">{item.name}</span>
                      <span className="block truncate text-xs text-muted-foreground">{item.type === "product" ? `${item.category_name ?? "Merchandise"} · ${formatBDT(item.starting_price)}` : item.type === "category" ? "Category" : "Collection"}</span>
                    </span>
                    <ArrowRight className="size-4 shrink-0 text-muted-foreground transition-transform group-data-highlighted:translate-x-0.5 group-data-highlighted:text-foreground" aria-hidden />
                  </Autocomplete.Item>
                ))}
                {!loading && !failed && currentResponse && items.length === 0 ? (
                  <div className="px-3 py-4 text-sm text-muted-foreground">No quick matches. Try the full catalogue search.</div>
                ) : null}
                {!loading && normalized.length >= 2 ? (
                  <button type="submit" className="mt-1 flex min-h-12 w-full items-center justify-between border-t border-border px-3 pt-2 text-left text-sm font-semibold text-foreground hover:text-brand-accent-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink/30">
                    <span>{failed ? "Search the full catalogue" : `View all results for “${normalized}”`}</span>
                    <ArrowRight className="size-4" aria-hidden />
                  </button>
                ) : null}
              </Autocomplete.List>
          </div>
        ) : null}
      </form>

      {normalized.length < 2 && popular.length ? (
        <div className="mt-4">
          <p className="text-xs font-semibold text-muted-foreground">Popular right now</p>
          <div className="mt-2 flex flex-wrap gap-2">
            {popular.map((value) => <button key={value} type="button" onClick={() => updateQuery(value)} className="min-h-10 rounded-full bg-secondary px-3.5 text-xs font-medium text-foreground transition-colors hover:bg-border focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink/30">{value}</button>)}
          </div>
        </div>
      ) : null}
    </Autocomplete.Root>
  )
}
