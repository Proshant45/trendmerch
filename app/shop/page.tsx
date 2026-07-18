import Link from "next/link"
import { notFound, permanentRedirect, redirect } from "next/navigation"
import { ChevronRight, Search, X } from "lucide-react"
import type { Metadata } from "next"

import { CartProvider } from "@/components/storefront/cart-context"
import CartDrawer from "@/components/storefront/cart-drawer"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"
import ProductCard from "@/components/storefront/product-card"
import { MobileCategoryFilter, ShopSortControl } from "@/components/storefront/shop-filters"
import { type PublicProductSort } from "@/lib/api/public-catalog"
import { getStorefrontCatalog } from "@/lib/storefront/catalog"
import { buildPublicCategoryTree, getCategoryTrail, type PublicCategoryNode } from "@/lib/storefront/categories"
import { SHOP_SORTS, shopHref } from "@/lib/storefront/shop-query"

export type ShopQuery = {
  q?: string | string[]
  category?: string | string[]
  sort?: string | string[]
  page?: string | string[]
}

export async function generateMetadata({ searchParams }: { searchParams: Promise<ShopQuery> }): Promise<Metadata> {
  const query = await searchParams
  const search = single(query.q).trim()
  const sort = single(query.sort)
  const page = Math.max(1, Number.parseInt(single(query.page) || "1", 10) || 1)
  const canonical = page > 1 ? `/shop?page=${page}` : "/shop"
  return {
    title: page > 1 ? `Shop merchandise — Page ${page}` : "Shop merchandise",
    description: "Browse ready-stock TrendMerch products across apparel, headwear, bags, accessories, and collectible formats.",
    alternates: { canonical },
    robots: search || (sort && sort !== "newest") ? { index: false, follow: true } : undefined,
  }
}

export default async function Shop({ searchParams }: { searchParams: Promise<ShopQuery> }) {
  const query = await searchParams
  const legacyCategory = single(query.category)
  if (legacyCategory) {
    const target = new URLSearchParams()
    const search = single(query.q).trim()
    const sort = single(query.sort)
    const page = single(query.page)
    if (search) target.set("q", search)
    if (sort && sort !== "newest") target.set("sort", sort)
    if (page && page !== "1") target.set("page", page)
    permanentRedirect(`/shop/category/${encodeURIComponent(legacyCategory)}${target.size ? `?${target}` : ""}`)
  }
  return <ShopResults query={query} />
}

export async function ShopResults({ query, categoryOverride }: { query: ShopQuery; categoryOverride?: string }) {
  const search = single(query.q).trim()
  const category = categoryOverride ?? single(query.category)
  const requestedSort = single(query.sort) as PublicProductSort
  const sort = SHOP_SORTS.some((item) => item.value === requestedSort) ? requestedSort : "newest"
  const page = Math.max(1, Number.parseInt(single(query.page) || "1", 10) || 1)

  const { categories, products, total, available, isPreview } = await getStorefrontCatalog(
    { search: search || undefined, category_slug: category || undefined, sort, page, limit: 12 },
    { includeCategories: true },
  )
  const pageCount = Math.max(1, Math.ceil(total / 12))
  if (available && page > pageCount) notFound()
  const activeCategory = categories.find((item) => item.slug === category)
  if (category && available && categories.length > 0 && !activeCategory) {
    if (categoryOverride) notFound()
    redirect(shopHref({ search, sort }))
  }

  const categoryTree = buildPublicCategoryTree(categories)
  const activeTrail = getCategoryTrail(activeCategory, categories)
  const activeTrailIds = activeTrail.map((item) => item.id)
  const resultTitle = activeCategory?.name ?? (search ? `Results for “${search}”` : "All merchandise")

  return (
    <CartProvider>
      <div className="min-h-screen bg-background text-foreground">
        <Navbar />
        <main>
          <header className="border-b border-border px-4 py-12 text-center sm:px-6 sm:py-16">
            <p className="text-xs text-muted-foreground">
              <Link href="/" className="hover:text-foreground">Home</Link>
              <span className="mx-2" aria-hidden>/</span>
              Shop
            </p>
            <h1 className="mt-3 text-4xl font-bold tracking-[-0.035em] sm:text-5xl">Shop</h1>
          </header>

          <section className="mx-auto max-w-[1480px] px-4 py-8 sm:px-6 lg:px-8 lg:py-12">
            <div className="flex gap-10 xl:gap-14">
              <aside className="hidden w-56 shrink-0 lg:block" aria-label="Shop filters">
                <form action={category ? `/shop/category/${encodeURIComponent(category)}` : "/shop"} role="search">
                  <label htmlFor="shop-search" className="text-xs font-bold uppercase">Search</label>
                  <div className="relative mt-3">
                    <input
                      id="shop-search"
                      name="q"
                      defaultValue={search}
                      placeholder="Search products"
                      className="h-11 w-full rounded-md border border-border bg-background pl-3 pr-10 text-sm placeholder:text-muted-foreground focus:border-brand-accent-ink focus:outline-none focus:ring-1 focus:ring-brand-accent-ink"
                    />
                    <Search className="pointer-events-none absolute right-3 top-1/2 size-4 -translate-y-1/2" aria-hidden />
                  </div>
                  {category ? <input type="hidden" name="category" value={category} /> : null}
                  {sort !== "newest" ? <input type="hidden" name="sort" value={sort} /> : null}
                </form>

                <div className="mt-8 border-t border-border pt-8">
                  <h2 className="text-sm font-semibold">Categories</h2>
                  <nav className="mt-4 space-y-1" aria-label="Product categories">
                    <SidebarCategory href={shopHref({ search, sort })} active={!category}>All merchandise</SidebarCategory>
                    {categoryTree.map((item) => (
                      <DesktopCategoryBranch
                        key={item.id}
                        category={item}
                        activeCategoryId={activeCategory?.id}
                        activeTrailIds={new Set(activeTrailIds)}
                        search={search}
                        sort={sort}
                      />
                    ))}
                  </nav>
                </div>
              </aside>

              <div className="min-w-0 flex-1">
                <div className="mb-5 flex flex-col gap-4 border-b border-border pb-5 sm:flex-row sm:items-end sm:justify-between">
                  <div>
                    <h2 className="text-xl font-semibold tracking-[-0.02em]">{resultTitle}</h2>
                    <p className="mt-1 text-xs text-muted-foreground">
                      {available
                        ? `${total} ${total === 1 ? "product" : "products"}${isPreview ? " · preview catalogue" : ""}`
                        : "Live inventory unavailable"}
                    </p>
                  </div>

                  <div className="hidden lg:block">
                    <ShopSortControl search={search} category={category || undefined} sort={sort} />
                  </div>
                </div>

                <div className="mb-5 grid grid-cols-2 gap-2 lg:hidden">
                  <MobileCategoryFilter
                    key={activeCategory?.id ?? "all-categories"}
                    categories={categoryTree}
                    activeCategoryId={activeCategory?.id}
                    activeCategoryName={activeCategory?.name}
                    activeTrailIds={activeTrailIds}
                    search={search}
                    sort={sort}
                  />
                  <ShopSortControl search={search} category={category || undefined} sort={sort} />
                </div>

                <AppliedFilters
                  search={search}
                  activeCategoryPath={activeTrail.map((item) => item.name)}
                  category={category || undefined}
                  sort={sort}
                />

                {!available ? (
                  <EmptyState title="The stock room is reconnecting" body="We paused purchasing rather than show outdated availability. Please try again shortly." />
                ) : products.length ? (
                  <div className="grid grid-cols-2 gap-x-3 gap-y-8 sm:gap-x-5 sm:gap-y-10 md:grid-cols-3 xl:grid-cols-4">
                    {products.map((product) => <ProductCard key={product.id} {...product} />)}
                  </div>
                ) : (
                  <EmptyState title="Nothing here yet" body="Try another category or clear your search to see the full catalogue." />
                )}

                {pageCount > 1 ? (
                  <nav className="mt-12 flex items-center justify-center gap-4" aria-label="Catalog pages">
                    {page > 1 ? <PageLink href={shopHref({ search, category, sort, page: page - 1 })}>Previous</PageLink> : null}
                    <span className="text-sm text-muted-foreground">{page} / {pageCount}</span>
                    {page < pageCount ? <PageLink href={shopHref({ search, category, sort, page: page + 1 })}>Next</PageLink> : null}
                  </nav>
                ) : null}
              </div>
            </div>
          </section>
        </main>
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  )
}

function single(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] ?? "" : value ?? ""
}

function SidebarCategory({ href, active, children }: { href: string; active: boolean; children: React.ReactNode }) {
  return (
    <Link href={href} aria-current={active ? "page" : undefined} className={`flex min-h-10 items-center rounded-md px-2.5 text-sm outline-none transition-colors focus-visible:ring-2 focus-visible:ring-brand-accent-ink/30 ${active ? "bg-primary font-semibold text-primary-foreground" : "text-muted-foreground hover:bg-secondary hover:text-foreground"}`}>
      {children}
    </Link>
  )
}

function DesktopCategoryBranch({
  category,
  activeCategoryId,
  activeTrailIds,
  search,
  sort,
}: {
  category: PublicCategoryNode
  activeCategoryId?: string
  activeTrailIds: Set<string>
  search: string
  sort: PublicProductSort
}) {
  const expanded = activeTrailIds.has(category.id)

  return (
    <div>
      <Link
        href={shopHref({ search, sort, category: category.slug })}
        aria-current={activeCategoryId === category.id ? "page" : undefined}
        className={`flex min-h-10 items-center justify-between gap-2 rounded-md px-2.5 text-sm outline-none transition-colors focus-visible:ring-2 focus-visible:ring-brand-accent-ink/30 ${
          activeCategoryId === category.id
            ? "bg-primary font-semibold text-primary-foreground"
            : expanded
              ? "bg-secondary font-semibold text-foreground"
              : "text-muted-foreground hover:bg-secondary hover:text-foreground"
        }`}
      >
        <span>{category.name}</span>
        {category.children.length > 0 ? <ChevronRight className={`size-4 shrink-0 transition-transform ${expanded ? "rotate-90" : ""}`} aria-hidden /> : null}
      </Link>
      {expanded && category.children.length > 0 ? (
        <div className="ml-3 border-l border-border pl-2">
          {category.children.map((child) => (
            <DesktopCategoryBranch
              key={child.id}
              category={child}
              activeCategoryId={activeCategoryId}
              activeTrailIds={activeTrailIds}
              search={search}
              sort={sort}
            />
          ))}
        </div>
      ) : null}
    </div>
  )
}

function AppliedFilters({
  search,
  category,
  activeCategoryPath,
  sort,
}: {
  search: string
  category?: string
  activeCategoryPath: string[]
  sort: PublicProductSort
}) {
  if (!search && !category) return null

  return (
    <div className="mb-6 flex flex-wrap items-center gap-2" aria-label="Applied filters">
      <span className="mr-1 text-sm font-medium">Filtered by</span>
      {search ? (
        <FilterChip href={shopHref({ category, sort })} label={`Search: ${search}`} />
      ) : null}
      {category ? (
        <FilterChip href={shopHref({ search, sort })} label={activeCategoryPath.join(" / ")} />
      ) : null}
      {search && category ? (
        <Link href={shopHref({ sort })} className="inline-flex min-h-11 items-center px-2 text-sm font-semibold underline decoration-border underline-offset-4 hover:decoration-foreground">
          Clear all
        </Link>
      ) : null}
    </div>
  )
}

function FilterChip({ href, label }: { href: string; label: string }) {
  return (
    <Link href={href} className="inline-flex min-h-11 max-w-full items-center gap-2 rounded-md bg-secondary px-3 text-sm font-medium outline-none hover:bg-border focus-visible:ring-2 focus-visible:ring-brand-accent-ink/30">
      <span className="truncate">{label}</span>
      <X className="size-3.5 shrink-0" aria-hidden />
    </Link>
  )
}

function PageLink({ href, children }: { href: string; children: React.ReactNode }) {
  return <Link href={href} className="inline-flex h-10 items-center rounded-md border border-border px-4 text-sm font-semibold hover:border-foreground/30">{children}</Link>
}

function EmptyState({ title, body }: { title: string; body: string }) {
  return (
    <div className="border-y border-border py-20 text-center">
      <h2 className="text-xl font-semibold">{title}</h2>
      <p className="mx-auto mt-2 max-w-md text-sm leading-6 text-muted-foreground">{body}</p>
      <Link href="/shop" className="mt-6 inline-flex h-10 items-center rounded-md bg-primary px-5 text-sm font-semibold text-primary-foreground">View all products</Link>
    </div>
  )
}
