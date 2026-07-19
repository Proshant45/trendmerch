"use client"

import Link from "next/link"
import { useRouter } from "next/navigation"
import { useId, useState, useTransition } from "react"
import { ChevronDown, ChevronRight, LoaderCircle, Search, SlidersHorizontal, X } from "lucide-react"

import {
  Sheet,
  SheetClose,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import type { PublicProductSort } from "@/lib/api/public-catalog"
import type { PublicCategoryNode } from "@/lib/storefront/categories"
import { SHOP_SORTS, shopHref } from "@/lib/storefront/shop-query"

type FilterState = {
  search: string
  category?: string
  sort: PublicProductSort
}

export function ShopSortControl({ search, category, sort }: FilterState) {
  const router = useRouter()
  const [isPending, startTransition] = useTransition()
  const selectId = useId()

  return (
    <div className="relative min-w-0">
      <label htmlFor={selectId} className="sr-only">Sort products</label>
      <select
        id={selectId}
        value={sort}
        disabled={isPending}
        aria-busy={isPending}
        onChange={(event) => {
          const nextSort = event.target.value as PublicProductSort
          startTransition(() => router.push(shopHref({ search, category, sort: nextSort })))
        }}
        className="h-11 w-full appearance-none rounded-md border border-border bg-background pl-3 pr-10 text-sm font-medium outline-none transition-colors hover:border-foreground/30 focus-visible:border-brand-accent-ink focus-visible:ring-2 focus-visible:ring-brand-accent-ink/20 disabled:cursor-wait disabled:opacity-60 sm:w-52"
      >
        {SHOP_SORTS.map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
      </select>
      {isPending ? (
        <LoaderCircle className="pointer-events-none absolute right-3 top-1/2 size-4 -translate-y-1/2 animate-spin" aria-hidden />
      ) : (
        <ChevronDown className="pointer-events-none absolute right-3 top-1/2 size-4 -translate-y-1/2" aria-hidden />
      )}
    </div>
  )
}

export function MobileCategoryFilter({
  categories,
  activeCategoryId,
  activeCategoryName,
  activeTrailIds,
  search,
  sort,
}: FilterState & {
  categories: PublicCategoryNode[]
  activeCategoryId?: string
  activeCategoryName?: string
  activeTrailIds: string[]
}) {
  const [open, setOpen] = useState(false)
  const activeIds = new Set(activeTrailIds)
  const [expandedIds, setExpandedIds] = useState(() => new Set(activeTrailIds))

  const toggleCategory = (categoryId: string) => {
    setExpandedIds((current) => {
      const next = new Set(current)
      if (next.has(categoryId)) next.delete(categoryId)
      else next.add(categoryId)
      return next
    })
  }

  return (
    <Sheet open={open} onOpenChange={setOpen}>
      <button
        type="button"
        onClick={() => setOpen(true)}
        className="inline-flex h-11 min-w-0 items-center justify-between gap-3 rounded-md border border-border bg-background px-3 text-left text-sm font-medium outline-none transition-colors hover:border-foreground/30 focus-visible:border-brand-accent-ink focus-visible:ring-2 focus-visible:ring-brand-accent-ink/20 lg:hidden"
        aria-label={`Filter by category. Current selection: ${activeCategoryName ?? "All merchandise"}`}
      >
        <span className="inline-flex min-w-0 items-center gap-2">
          <SlidersHorizontal className="size-4 shrink-0" aria-hidden />
          <span className="truncate">{activeCategoryName ?? "Categories"}</span>
        </span>
        {activeCategoryId ? <span className="size-2 shrink-0 rounded-full bg-primary" aria-hidden /> : null}
      </button>

      <SheetContent
        side="bottom"
        className="max-h-[88svh] gap-0 rounded-t-xl p-0 shadow-none"
        showCloseButton={false}
      >
        <SheetClose
          render={
            <button
              type="button"
              className="absolute right-2 top-2 z-10 flex size-11 items-center justify-center rounded-md text-muted-foreground outline-none hover:bg-secondary hover:text-foreground focus-visible:ring-2 focus-visible:ring-brand-accent-ink/30"
              aria-label="Close category filters"
            />
          }
        >
          <X className="size-5" aria-hidden />
        </SheetClose>
        <SheetHeader className="border-b border-border px-4 py-5 pr-14 text-left">
          <SheetTitle className="text-lg font-semibold">Shop categories</SheetTitle>
          <SheetDescription className="sr-only">Choose a category to reveal its relevant subcategories.</SheetDescription>
        </SheetHeader>

        <div className="overflow-y-auto overscroll-contain px-4 pt-4" style={{ paddingBottom: "max(1.25rem, env(safe-area-inset-bottom))" }}>
          <form action="/shop" role="search" className="mb-5">
            <label htmlFor="mobile-shop-search" className="sr-only">Search products</label>
            <div className="flex gap-2">
              <div className="relative min-w-0 flex-1">
                <input
                  id="mobile-shop-search"
                  name="q"
                  defaultValue={search}
                  placeholder="Search products"
                  className="h-11 w-full rounded-md border border-border bg-background pl-3 pr-10 text-base placeholder:text-muted-foreground outline-none focus-visible:border-brand-accent-ink focus-visible:ring-2 focus-visible:ring-brand-accent-ink/20"
                />
                <Search className="pointer-events-none absolute right-3 top-1/2 size-4 -translate-y-1/2" aria-hidden />
              </div>
              {activeCategoryId ? <input type="hidden" name="category" value={findSlug(categories, activeCategoryId) ?? ""} /> : null}
              {sort !== "newest" ? <input type="hidden" name="sort" value={sort} /> : null}
              <button type="submit" className="h-11 rounded-md bg-primary px-4 text-sm font-semibold text-primary-foreground">Search</button>
            </div>
          </form>

          <nav aria-label="Product categories" className="space-y-1">
            <CategoryLink
              href={shopHref({ search, sort })}
              active={!activeCategoryId}
              label="All merchandise"
              onNavigate={() => setOpen(false)}
            />
            {categories.map((category) => (
              <MobileCategoryBranch
                key={category.id}
                category={category}
                activeCategoryId={activeCategoryId}
                activeIds={activeIds}
                expandedIds={expandedIds}
                depth={0}
                search={search}
                sort={sort}
                onNavigate={() => setOpen(false)}
                onToggle={toggleCategory}
              />
            ))}
          </nav>
        </div>
      </SheetContent>
    </Sheet>
  )
}

function MobileCategoryBranch({
  category,
  activeCategoryId,
  activeIds,
  expandedIds,
  depth,
  search,
  sort,
  onNavigate,
  onToggle,
}: {
  category: PublicCategoryNode
  activeCategoryId?: string
  activeIds: Set<string>
  expandedIds: Set<string>
  depth: number
  search: string
  sort: PublicProductSort
  onNavigate: () => void
  onToggle: (categoryId: string) => void
}) {
  const expanded = expandedIds.has(category.id)
  const selectedBranch = activeIds.has(category.id)
  const childRegionId = `mobile-category-children-${category.id}`

  return (
    <div>
      {category.children.length > 0 ? (
        <button
          type="button"
          onClick={() => onToggle(category.id)}
          aria-expanded={expanded}
          aria-controls={childRegionId}
          className={`flex min-h-11 w-full items-center justify-between gap-3 rounded-md px-3 text-left text-sm outline-none transition-colors focus-visible:ring-2 focus-visible:ring-brand-accent-ink/30 ${
            selectedBranch ? "bg-secondary font-semibold text-foreground" : "text-foreground hover:bg-secondary"
          }`}
          style={depth ? { paddingLeft: `${Math.min(depth, 3) * 0.5 + 0.75}rem` } : undefined}
        >
          <span>{category.name}</span>
          <ChevronRight className={`size-4 shrink-0 transition-transform ${expanded ? "rotate-90" : ""}`} aria-hidden />
        </button>
      ) : (
        <CategoryLink
          href={shopHref({ search, category: category.slug, sort })}
          active={activeCategoryId === category.id}
          label={category.name}
          depth={depth}
          onNavigate={onNavigate}
        />
      )}
      {expanded && category.children.length > 0 ? (
        <div id={childRegionId} className="ml-4 border-l border-border pl-2">
          <CategoryLink
            href={shopHref({ search, category: category.slug, sort })}
            active={activeCategoryId === category.id}
            label={`All ${category.name}`}
            depth={depth + 1}
            onNavigate={onNavigate}
          />
          {category.children.map((child) => (
            <MobileCategoryBranch
              key={child.id}
              category={child}
              activeCategoryId={activeCategoryId}
              activeIds={activeIds}
              expandedIds={expandedIds}
              depth={depth + 1}
              search={search}
              sort={sort}
              onNavigate={onNavigate}
              onToggle={onToggle}
            />
          ))}
        </div>
      ) : null}
    </div>
  )
}

function CategoryLink({
  href,
  active,
  label,
  depth = 0,
  onNavigate,
}: {
  href: string
  active: boolean
  label: string
  depth?: number
  onNavigate: () => void
}) {
  return (
    <Link
      href={href}
      onClick={onNavigate}
      aria-current={active ? "page" : undefined}
      className={`flex min-h-11 items-center justify-between gap-3 rounded-md px-3 text-sm outline-none transition-colors focus-visible:ring-2 focus-visible:ring-brand-accent-ink/30 ${
        active
          ? "bg-primary font-semibold text-primary-foreground"
          : "text-foreground hover:bg-secondary"
      }`}
      style={depth ? { paddingLeft: `${Math.min(depth, 3) * 0.5 + 0.75}rem` } : undefined}
    >
      <span>{label}</span>
    </Link>
  )
}

function findSlug(categories: PublicCategoryNode[], categoryId: string): string | undefined {
  for (const category of categories) {
    if (category.id === categoryId) return category.slug
    const childSlug = findSlug(category.children, categoryId)
    if (childSlug) return childSlug
  }
}
