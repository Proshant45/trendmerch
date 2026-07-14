import Image from "next/image";
import Link from "next/link";
import { ArrowRight, Search, SlidersHorizontal, Truck } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import CartDrawer from "@/components/storefront/cart-drawer";
import Footer from "@/components/storefront/footer";
import Navbar from "@/components/storefront/navbar";
import ProductCard from "@/components/storefront/product-card";
import { type PublicProductSort } from "@/lib/api/public-catalog";
import { getStorefrontCatalog } from "@/lib/storefront/catalog";

const SORTS: Array<{ value: PublicProductSort; label: string }> = [
  { value: "newest", label: "Newest first" },
  { value: "price_asc", label: "Price: low to high" },
  { value: "price_desc", label: "Price: high to low" },
  { value: "name_asc", label: "Name: A–Z" },
];

type ShopQuery = { q?: string | string[]; category?: string | string[]; sort?: string | string[]; page?: string | string[] };

export default async function Shop({ searchParams }: { searchParams: Promise<ShopQuery> }) {
  const query = await searchParams;
  const search = single(query.q).trim();
  const category = single(query.category);
  const requestedSort = single(query.sort) as PublicProductSort;
  const sort = SORTS.some((item) => item.value === requestedSort) ? requestedSort : "newest";
  const page = Math.max(1, Number.parseInt(single(query.page) || "1", 10) || 1);

  const { categories, products, total, available, isPreview } = await getStorefrontCatalog(
    { search: search || undefined, category_slug: category || undefined, sort, page, limit: 12 },
    { includeCategories: true }
  );
  const pageCount = Math.max(1, Math.ceil(total / 12));

  return (
    <CartProvider>
      <div className="min-h-screen bg-background text-foreground">
        <Navbar />
        <main>
          <section className="border-b border-border bg-muted/35">
            <div className="mx-auto grid max-w-7xl items-center gap-8 px-4 py-10 sm:px-6 sm:py-14 lg:grid-cols-12 lg:px-8">
              <div className="lg:col-span-8">
                <p className="text-sm font-semibold text-brand-accent-ink">Ready stock · nationwide delivery</p>
                <h1 className="mt-3 max-w-3xl text-balance text-4xl font-bold leading-[1.08] tracking-[-0.035em] sm:text-5xl">Find the format that makes the moment yours.</h1>
                <p className="mt-4 max-w-2xl text-pretty text-base leading-7 text-muted-foreground">Browse in-stock apparel, caps, bags, accessories, and objects. Each product shows the options and specifications that matter for that physical item.</p>
              </div>
              <div className="flex gap-6 border-t border-border pt-5 text-sm lg:col-span-4 lg:border-l lg:border-t-0 lg:pl-8 lg:pt-0">
                <Truck className="mt-0.5 size-5 shrink-0 text-brand-accent-ink" aria-hidden />
                <div><p className="font-semibold">Ready when you are</p><p className="mt-1 leading-6 text-muted-foreground">COD available · delivery in 2–4 days</p></div>
              </div>
            </div>
          </section>

          <section className="border-b border-border" aria-label="Featured ways to shop">
            <div className="mx-auto grid max-w-7xl sm:grid-cols-3">
              <MerchLink href="/shop?sort=newest" title="New arrivals" body="The latest designs on the shelf" />
              <MerchLink href="/shop" title="All merchandise" body="Browse the complete ready-stock catalogue" />
              <MerchLink href="/drop" title="Limited drops" body="One concept, released across a focused assortment" />
            </div>
          </section>

          <section className="py-10 sm:py-14">
            <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
              <form action="/shop" className="grid gap-3 border-b border-border pb-6 md:grid-cols-[minmax(240px,1fr)_220px_auto]" role="search">
                <div className="relative">
                  <Search className="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
                  <label htmlFor="shop-search" className="sr-only">Search ready-stock products</label>
                  <input id="shop-search" name="q" defaultValue={search} placeholder="Search by name or collection" className="min-h-11 w-full rounded-lg border border-border bg-background pl-10 pr-4 text-sm text-foreground placeholder:text-muted-foreground focus:border-brand-accent-ink focus:outline-none focus:ring-1 focus:ring-brand-accent-ink" />
                </div>
                <div className="relative">
                  <SlidersHorizontal className="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
                  <label htmlFor="shop-sort" className="sr-only">Sort products</label>
                  <select id="shop-sort" name="sort" defaultValue={sort} className="min-h-11 w-full appearance-none rounded-lg border border-border bg-background pl-10 pr-8 text-sm font-medium text-foreground">
                    {SORTS.map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
                  </select>
                </div>
                {category && <input type="hidden" name="category" value={category} />}
                <button className="min-h-11 rounded-lg bg-primary px-6 text-sm font-semibold text-primary-foreground hover:bg-primary/90">Apply</button>
              </form>

              <nav className="flex gap-2 overflow-x-auto py-5" aria-label="Product categories">
                <CategoryLink href={shopHref({ search, sort })} active={!category}>All stock</CategoryLink>
                {categories.map((item) => <CategoryLink key={item.slug} href={shopHref({ search, sort, category: item.slug })} active={category === item.slug}>{item.name}</CategoryLink>)}
              </nav>

              <div className="mb-7 flex flex-wrap items-end justify-between gap-4">
                <div><h2 className="text-2xl font-bold tracking-[-0.02em]">{category || (search ? `Results for “${search}”` : "All ready stock")}</h2><p className="mt-1 text-sm text-muted-foreground">{available ? `${total} ${total === 1 ? "product" : "products"} available${isPreview ? " in the development preview" : ""}` : "Live inventory is temporarily unavailable"}</p></div>
                {(search || category || sort !== "newest") && <Link href="/shop" className="inline-flex min-h-11 items-center text-sm font-semibold text-brand-accent-ink">Clear filters</Link>}
              </div>

              {!available ? (
                <div role="alert" className="border-y border-border py-20 text-center"><h2 className="text-xl font-semibold">We cannot reach the stock room right now</h2><p className="mx-auto mt-2 max-w-md text-sm leading-6 text-muted-foreground">Purchasing is paused so we do not show outdated availability. Please try again shortly.</p><Link href="/shop" className="mt-6 inline-flex min-h-11 items-center rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground">Try again</Link></div>
              ) : products.length ? (
                <div className="grid grid-cols-1 gap-x-5 gap-y-10 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">{products.map((product) => <ProductCard key={product.id} {...product} />)}</div>
              ) : (
                <div className="border-y border-border py-20 text-center"><h2 className="text-xl font-semibold">Nothing on this shelf yet</h2><p className="mx-auto mt-2 max-w-md text-sm leading-6 text-muted-foreground">Try another collection or clear your search to see everything currently in stock.</p><Link href="/shop" className="mt-6 inline-flex min-h-11 items-center rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground">See all stock</Link></div>
              )}

              {pageCount > 1 && <nav className="mt-12 flex items-center justify-center gap-3" aria-label="Catalog pages">
                {page > 1 && <Link className="inline-flex min-h-11 items-center rounded-lg border border-border px-4 text-sm font-semibold" href={shopHref({ search, category, sort, page: page - 1 })}>Previous</Link>}
                <span className="text-sm text-muted-foreground">Page {page} of {pageCount}</span>
                {page < pageCount && <Link className="inline-flex min-h-11 items-center rounded-lg border border-border px-4 text-sm font-semibold" href={shopHref({ search, category, sort, page: page + 1 })}>Next</Link>}
              </nav>}

              <aside className="mt-16 grid overflow-hidden rounded-xl bg-primary text-primary-foreground md:grid-cols-12">
                <div className="relative min-h-64 md:col-span-5"><Image src="/images/neon_rickshaw_tee.jpg" alt="Neon Rickshaw artwork from the current limited merchandise drop" fill sizes="(min-width: 768px) 42vw, 100vw" className="object-cover" /></div>
                <div className="flex flex-col justify-center p-7 sm:p-10 md:col-span-7"><p className="text-sm font-semibold text-primary-foreground/70">Want the newest concepts?</p><h2 className="mt-3 text-balance text-3xl font-bold tracking-[-0.025em]">Drops turn one cultural moment into a limited assortment.</h2><p className="mt-3 max-w-xl text-sm leading-6 text-primary-foreground/75">Each made-to-order run can include several merchandise formats. Check the live window and available options before ordering.</p><Link href="/drop" className="mt-6 inline-flex min-h-11 items-center self-start rounded-lg bg-brand-accent px-5 text-sm font-semibold text-white">View drop status <ArrowRight className="ml-2 size-4" aria-hidden /></Link></div>
              </aside>
            </div>
          </section>
        </main>
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  );
}

function single(value: string | string[] | undefined) { return Array.isArray(value) ? value[0] ?? "" : value ?? ""; }
function shopHref(values: { search?: string; category?: string; sort?: string; page?: number }) { const params = new URLSearchParams(); if (values.search) params.set("q", values.search); if (values.category) params.set("category", values.category); if (values.sort && values.sort !== "newest") params.set("sort", values.sort); if (values.page && values.page > 1) params.set("page", String(values.page)); const query = params.toString(); return query ? `/shop?${query}` : "/shop"; }

function CategoryLink({ href, active, children }: { href: string; active: boolean; children: React.ReactNode }) { return <Link href={href} aria-current={active ? "page" : undefined} className={`inline-flex min-h-11 shrink-0 items-center rounded-lg border px-4 text-sm font-medium transition-colors ${active ? "border-primary bg-primary text-primary-foreground" : "border-border text-muted-foreground hover:border-foreground/30 hover:text-foreground"}`}>{children}</Link>; }
function MerchLink({ href, title, body }: { href: string; title: string; body: string }) { return <Link href={href} className="group border-b border-border px-4 py-6 sm:border-b-0 sm:border-r sm:px-6 lg:px-8"><span className="text-base font-semibold group-hover:text-brand-accent-ink">{title}</span><span className="mt-1 block text-sm text-muted-foreground">{body}</span></Link>; }
