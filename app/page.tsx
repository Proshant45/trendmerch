import Image from "next/image";
import Link from "next/link";
import { ArrowRight } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import CartDrawer from "@/components/storefront/cart-drawer";
import Footer from "@/components/storefront/footer";
import HeroCarousel from "@/components/storefront/hero-carousel";
import Navbar from "@/components/storefront/navbar";
import ProductCard from "@/components/storefront/product-card";
import { toStorefrontHeroSlides } from "@/lib/storefront/hero";
import { toStorefrontProduct, type PublicCategory, type StorefrontProduct } from "@/lib/api/public-catalog";
import { getPublicHomepage, type PublicHomepageSection } from "@/lib/api/homepage";
import { previewHeroSlides } from "@/lib/hero-slides";
import { readyStock } from "@/lib/mock-data";
import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Culture made tangible",
  description: "Discover Bangladesh-relevant ready-stock merchandise, limited preorder drops, and distinctive cultural concepts from TrendMerch.",
  alternates: { canonical: "/" },
};

export default async function Home() {
  const discoveryInit: RequestInit = { cache: "force-cache", next: { revalidate: 60, tags: ["storefront-home"] } }
  const homepage = await getPublicHomepage(discoveryInit).catch(() => null)
  const heroSlides = homepage ? toStorefrontHeroSlides(homepage.hero_slides ?? []) : process.env.NODE_ENV === "production" ? [] : previewHeroSlides
  const categories = homepage?.categories ?? []
  const rootCategoryIds = new Set(categories.map((category) => category.id))
  const rootCategories = categories
    .filter((category) => !category.parent_category_id || !rootCategoryIds.has(category.parent_category_id))
    .sort((a, b) => a.sort_order - b.sort_order || a.name.localeCompare(b.name))
  const sections = homepage?.sections ?? fallbackSections

  return (
    <CartProvider>
      <div className="min-h-screen bg-background text-foreground">
        <Navbar />
        <main>
          <h1 className="sr-only">Bangladesh-relevant culture, made tangible.</h1>
          <HeroCarousel slides={heroSlides} />

          {sections.map((section, index) => {
            const muted = index % 2 === 1
            if (section.kind === "categories" && rootCategories.length > 0) return <CategorySection key={section.id} section={section} categories={rootCategories} />
            const products = homepage ? (section.products ?? []).map(toStorefrontProduct) : previewSectionProducts(section.kind)
            if (["new_arrivals", "on_sale", "trending_now", "fresh_formats"].includes(section.kind)) return products.length > 0 ? <ProductCollection key={section.id} title={section.title} body={section.description} products={products} href={section.kind === "new_arrivals" ? "/shop?sort=newest" : "/shop"} actionLabel={section.action_label} muted={muted} /> : <CatalogUnavailable key={section.id} />
            if (section.kind === "curated_collection" && section.collection?.products.length) return <ProductCollection key={section.id} title={section.title} body={section.description || section.collection.description} products={section.collection.products.map(toStorefrontProduct)} href={`/collections/${section.collection.slug}`} actionLabel={section.action_label || "View collection"} muted={muted} />
            return null
          })}

        </main>
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  );
}

function previewSectionProducts(kind: PublicHomepageSection["kind"]): StorefrontProduct[] {
  if (process.env.NODE_ENV === "production") return []
  const products = kind === "fresh_formats" ? readyStock.slice(3, 6) : readyStock.slice(0, 3)
  return products.map((product) => ({ ...product, offerKind: "ready_stock", variants: [], contentSections: [] }))
}

const fallbackSections: PublicHomepageSection[] = [
  { id: "categories", kind: "categories", title: "Shop by category", description: "", action_label: "All categories", sort_order: 0 },
  { id: "new-arrivals", kind: "new_arrivals", title: "New arrivals", description: "The latest ready-stock merchandise, available for dispatch after confirmation.", action_label: "View new arrivals", sort_order: 10 },
  { id: "on-sale", kind: "on_sale", title: "On sale", description: "Current offers on ready-stock merchandise, with sale prices shown before you choose an option.", action_label: "Shop all offers", sort_order: 20 },
  { id: "trending", kind: "trending_now", title: "Trending now", description: "Featured merchandise selected from the ideas and formats getting attention right now.", action_label: "Explore featured products", sort_order: 30 },
  { id: "fresh", kind: "fresh_formats", title: "Fresh formats, familiar ideas", description: "New physical expressions of the concepts people asked us to bring back.", action_label: "View all stock", sort_order: 50 },
]

function CategorySection({ section, categories }: { section: PublicHomepageSection; categories: PublicCategory[] }) {
  return <section className="border-b border-border" aria-labelledby={`section-${section.id}`}><div className="mx-auto max-w-[1600px] px-4 py-10 sm:px-6 sm:py-12 lg:px-8 lg:py-14"><div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end"><h2 id={`section-${section.id}`} className="text-balance text-2xl font-bold tracking-[-0.025em] sm:text-3xl">{section.title}</h2><Link href="/shop" className="inline-flex min-h-11 items-center text-sm font-semibold text-foreground">{section.action_label} <ArrowRight className="ml-2 size-4" aria-hidden /></Link></div>{section.description ? <p className="mt-2 max-w-xl text-sm leading-6 text-muted-foreground sm:text-base">{section.description}</p> : null}<div className="mt-6 grid grid-cols-2 gap-3 lg:grid-cols-4">{categories.map((category) => <FormatLink key={category.id} category={category} />)}</div></div></section>
}


function FormatLink({ category }: { category: PublicCategory }) {
  return <Link href={`/shop/category/${encodeURIComponent(category.slug)}`} className="group block focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2">
    <div className="relative aspect-square overflow-hidden bg-muted">
      {category.image_url ? <Image src={category.image_url} alt="" fill sizes="(max-width: 639px) 50vw, (max-width: 1023px) 50vw, 25vw" className="object-cover transition-transform duration-500 ease-out group-hover:scale-[1.025] motion-reduce:transition-none motion-reduce:group-hover:scale-100" /> : <div className="absolute inset-0 bg-secondary" />}
      <div className="absolute inset-x-0 bottom-0 bg-black/75 px-4 py-3 text-white">
        <div className="flex items-center justify-between gap-3"><h3 className="text-lg font-semibold">{category.name}</h3><ArrowRight className="size-4 shrink-0 transition-transform group-hover:translate-x-1" aria-hidden /></div>
      </div>
    </div>
  </Link>;
}

function ProductCollection({ title, body, products, href, actionLabel, muted = false }: { title: string; body: string; products: StorefrontProduct[]; href: string; actionLabel: string; muted?: boolean }) {
  return (
    <section className={`py-10 sm:py-12 lg:py-16 ${muted ? "bg-muted/40" : ""}`}>
      <div className="mx-auto max-w-[1600px] px-4 sm:px-6 lg:px-8">
        <div className="mb-6 flex flex-col justify-between gap-3 sm:mb-8 sm:flex-row sm:items-end">
          <div><h2 className="max-w-2xl text-balance text-2xl font-bold tracking-[-0.025em] sm:text-3xl">{title}</h2><p className="mt-2 max-w-xl text-pretty text-sm leading-6 text-muted-foreground sm:text-base">{body}</p></div>
          {actionLabel ? <Link href={href} className="inline-flex min-h-11 items-center self-start text-sm font-semibold text-brand-accent-ink sm:self-auto">{actionLabel} <ArrowRight className="ml-2 size-4" aria-hidden /></Link> : null}
        </div>
        <div className="grid grid-cols-2 gap-x-3 gap-y-8 sm:gap-x-5 lg:grid-cols-4 xl:gap-x-6 2xl:grid-cols-5">{products.map((product) => <ProductCard key={product.id} {...product} />)}</div>
      </div>
    </section>
  );
}

function CatalogUnavailable() {
  return <section className="border-b border-border py-16 sm:py-20"><div className="mx-auto max-w-[1800px] px-4 sm:px-6 lg:px-8"><div role="status" className="max-w-xl"><h2 className="text-2xl font-bold tracking-[-0.02em]">The stock room is reconnecting</h2><p className="mt-3 text-sm leading-6 text-muted-foreground">We have paused product availability rather than show outdated stock. Visit the shop to try the live catalogue again.</p><Link href="/shop" className="mt-5 inline-flex min-h-11 items-center text-sm font-semibold text-brand-accent-ink">Try the shop <ArrowRight className="ml-2 size-4" aria-hidden /></Link></div></div></section>;
}
