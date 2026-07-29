import Link from "next/link"
import { notFound, permanentRedirect, redirect } from "next/navigation"
import { ChevronRight, X } from "lucide-react"
import type { Metadata } from "next"

import { CartProvider } from "@/components/storefront/cart-context"
import CartDrawer from "@/components/storefront/cart-drawer"
import Footer from "@/components/storefront/footer"
import { JsonLd } from "@/components/storefront/json-ld"
import Navbar from "@/components/storefront/navbar"
import ProductCard from "@/components/storefront/product-card"
import { CatalogueSearch } from "@/components/storefront/catalogue-search"
import { MobileCategoryFilter, ShopSortControl } from "@/components/storefront/shop-filters"
import { type PublicCategory, type PublicProductSort } from "@/lib/api/public-catalog"
import { absoluteUrl } from "@/lib/seo/site"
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
  const title = page > 1 ? `Shop Bangladesh-inspired merchandise — Page ${page}` : "Shop Bangladesh-inspired merchandise"
  const description = "Browse ready-stock TrendMerch products across apparel, headwear, bags, accessories, and collectible formats."
  return {
    title,
    description,
    alternates: { canonical },
    robots: search || (sort && sort !== "newest") ? { index: false, follow: true } : undefined,
    openGraph: {
      title,
      description,
      url: canonical,
      siteName: "TrendMerch",
      locale: "en_BD",
      type: "website",
      images: [{ url: "/brand/social/trendmerch-facebook-cover-abstract-v2.png", width: 1640, height: 624, alt: "TrendMerch merchandise catalogue" }],
    },
    twitter: {
      card: "summary_large_image",
      title,
      description,
      images: ["/brand/social/trendmerch-facebook-cover-abstract-v2.png"],
    },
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
  const sort = SHOP_SORTS.some((item) => item.value === requestedSort) ? requestedSort : search ? "relevance" : "newest"
  const page = Math.max(1, Number.parseInt(single(query.page) || "1", 10) || 1)

  const { categories, products, total, available, isPreview } = await getStorefrontCatalog(
    { search: search || undefined, category_slug: category || undefined, sort, page, limit: 12 },
    { includeCategories: true },
  )
  const pageCount = Math.max(1, Math.ceil(total / 12))
  if (available && page > pageCount) redirect(shopHref({ search, category: category || undefined, sort, page: pageCount }))
  const activeCategory = categories.find((item) => item.slug === category)
  if (category && available && categories.length > 0 && !activeCategory) {
    if (categoryOverride) notFound()
    redirect(shopHref({ search, sort }))
  }

  const categoryTree = buildPublicCategoryTree(categories)
  const activeTrail = getCategoryTrail(activeCategory, categories)
  const activeTrailIds = activeTrail.map((item) => item.id)
  const pageTitle = activeCategory?.name ?? (search ? `Search results for “${search}”` : "Shop Bangladesh-inspired merchandise")
  const pageDescription = activeCategory?.description
    ?? (!search ? "Browse ready-stock apparel, headwear, bags, accessories, and collectible formats made for culture-aware shoppers in Bangladesh." : undefined)
  const resultTitle = search
    ? `Results for “${search}”`
    : activeCategory
      ? `${activeCategory.name} products`
      : "All merchandise"
  const breadcrumbItems = [
    { name: "Home", url: absoluteUrl("/") },
    { name: "Shop", url: absoluteUrl("/shop") },
    ...activeTrail.map((item) => ({
      name: item.name,
      url: absoluteUrl(`/shop/category/${encodeURIComponent(item.slug)}`),
    })),
  ]
  const itemList = {
    "@type": "ItemList",
    numberOfItems: total,
    itemListElement: products.map((product, index) => ({
      "@type": "ListItem",
      position: (page - 1) * 12 + index + 1,
      name: product.name,
      url: absoluteUrl(`/products/${encodeURIComponent(product.id)}`),
    })),
  }
  const structuredData = [
    {
      "@context": "https://schema.org",
      "@type": "BreadcrumbList",
      itemListElement: breadcrumbItems.map((item, index) => ({
        "@type": "ListItem",
        position: index + 1,
        name: item.name,
        item: item.url,
      })),
    },
    {
      "@context": "https://schema.org",
      "@type": "CollectionPage",
      name: pageTitle,
      description: pageDescription,
      url: activeCategory
        ? absoluteUrl(`/shop/category/${encodeURIComponent(activeCategory.slug)}${page > 1 ? `?page=${page}` : ""}`)
        : absoluteUrl(page > 1 ? `/shop?page=${page}` : "/shop"),
      mainEntity: itemList,
    },
  ]

  return (
    <CartProvider>
      {!search && sort === "newest" ? <JsonLd data={structuredData} /> : null}
      <div className="min-h-screen bg-background text-foreground">
        <Navbar />
        <main>
          <header className="border-b border-border px-4 py-9 sm:px-6 sm:py-12">
            <div className="mx-auto max-w-[1600px]">
              <div className="mx-auto max-w-4xl text-center">
                <ShopBreadcrumbs trail={activeTrail} />
                <h1 className="mt-4 text-balance text-4xl font-bold tracking-[-0.035em] sm:text-5xl">{pageTitle}</h1>
                {pageDescription ? (
                  <p className="mx-auto mt-4 max-w-2xl text-pretty text-sm leading-6 text-muted-foreground sm:text-base">
                    {pageDescription}
                  </p>
                ) : null}
              </div>
            </div>
          </header>

          <section className="mx-auto max-w-[1600px] px-4 py-8 sm:px-6 lg:px-8 lg:py-12">
            <div className="flex gap-8 lg:gap-10 xl:gap-14">
              <aside className="hidden w-64 shrink-0 lg:block xl:w-72" aria-label="Shop filters">
                <div>
                  <p className="mb-3 text-xs font-bold uppercase">Search</p>
                  <CatalogueSearch source="shop" initialQuery={search} category={category || undefined} sort={sort} compact />
                </div>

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
                <div className="relative z-10 mb-5 lg:hidden">
                  <CatalogueSearch source="shop" initialQuery={search} category={category || undefined} sort={sort} compact />
                </div>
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
                  <div className="grid grid-cols-2 gap-x-3 gap-y-8 sm:gap-x-5 sm:gap-y-10 md:grid-cols-3 xl:grid-cols-4 2xl:grid-cols-5">
                    {products.map((product) => <ProductCard key={product.id} {...product} searchQuery={search || undefined} searchResultCount={total} />)}
                  </div>
                ) : (
                  <EmptyState title={search ? `No results for “${search}”` : "Nothing in this category yet"} body={search ? "Check the spelling, try a broader phrase, or clear the search to browse everything." : "Try another category or browse the full catalogue."} />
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

function ShopBreadcrumbs({ trail }: { trail: PublicCategory[] }) {
  return (
    <nav aria-label="Breadcrumb">
      <ol className="flex flex-wrap items-center justify-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
        <li><Link href="/" className="hover:text-foreground">Home</Link></li>
        <li aria-hidden>/</li>
        <li>
          {trail.length ? <Link href="/shop" className="hover:text-foreground">Shop</Link> : <span aria-current="page">Shop</span>}
        </li>
        {trail.map((item, index) => {
          const current = index === trail.length - 1
          return (
            <li key={item.id} className="contents">
              <span aria-hidden>/</span>
              {current ? (
                <span className="text-foreground" aria-current="page">{item.name}</span>
              ) : (
                <Link href={`/shop/category/${encodeURIComponent(item.slug)}`} className="hover:text-foreground">{item.name}</Link>
              )}
            </li>
          )
        })}
      </ol>
    </nav>
  )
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
