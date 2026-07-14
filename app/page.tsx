import Image from "next/image";
import Link from "next/link";
import { ArrowRight, PackageCheck, Shapes, ShieldCheck, Truck } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import CartDrawer from "@/components/storefront/cart-drawer";
import CustomerReviews from "@/components/storefront/customer-reviews";
import Footer from "@/components/storefront/footer";
import HeroCarousel from "@/components/storefront/hero-carousel";
import Navbar from "@/components/storefront/navbar";
import ProductCard from "@/components/storefront/product-card";
import { getStorefrontCatalog } from "@/lib/storefront/catalog";
import { getStorefrontHeroSlides } from "@/lib/storefront/hero";
import type { PublicCategory, StorefrontProduct } from "@/lib/api/public-catalog";
import { getCurrentStorefrontDrop } from "@/lib/api/public-drops";
import { dropStatusLabels } from "@/lib/domain/drops";

export default async function Home() {
  const [catalog, currentDrop, heroSlides] = await Promise.all([
    getStorefrontCatalog({ sort: "newest", limit: 8 }, { includeCategories: true }),
    getCurrentStorefrontDrop().catch(() => null),
    getStorefrontHeroSlides(),
  ]);
  const bestSellers = catalog.products.slice(0, 3);
  const latestStock = catalog.products.slice(3, 6);

  return (
    <CartProvider>
      <div className="min-h-screen bg-background text-foreground">
        <Navbar />
        <main>
          <HeroCarousel slides={heroSlides} />

          <section className="border-b border-border" aria-labelledby="shop-by-format">
            <div className="mx-auto max-w-7xl px-4 py-12 sm:px-6 sm:py-16 lg:px-8">
              <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                  <h2 id="shop-by-format" className="text-balance text-3xl font-bold tracking-[-0.025em]">Choose what the idea lives on</h2>
                  <p className="mt-2 max-w-xl text-pretty text-sm leading-6 text-muted-foreground">Browse by physical format. Inspiration and drops remain separate, so one concept can appear across several products.</p>
                </div>
                <Link href="/shop" className="inline-flex min-h-11 items-center text-sm font-semibold text-brand-accent-ink">All merchandise <ArrowRight className="ml-2 size-4" aria-hidden /></Link>
              </div>
              <div className="mt-8 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                {catalog.categories.map((category) => <FormatLink key={category.id} category={category} />)}
              </div>
            </div>
          </section>

          {catalog.available && bestSellers.length > 0 ? <ProductCollection title="What people are carrying right now" body="Proven favourites across the current catalogue, ready for dispatch after confirmation." products={bestSellers} href="/shop?sort=newest" /> : <CatalogUnavailable />}

          {currentDrop && currentDrop.products.length > 0 && <section className="border-y border-border bg-primary text-primary-foreground">
            <div className="mx-auto grid max-w-7xl lg:grid-cols-12">
              <div className="relative min-h-[360px] lg:col-span-5 lg:min-h-[560px]">
                <Image src={currentDrop.products[0].image} alt={`${currentDrop.products[0].name} from ${currentDrop.name}`} fill sizes="(min-width: 1024px) 42vw, 100vw" className="object-cover" />
              </div>
              <div className="flex flex-col justify-center px-4 py-12 sm:px-6 lg:col-span-7 lg:px-16 lg:py-20">
                <p className="text-sm font-semibold text-primary-foreground/70">{currentDrop.code} · {dropStatusLabels[currentDrop.status]}</p>
                <h2 className="mt-4 max-w-2xl text-balance text-3xl font-bold tracking-[-0.03em] sm:text-5xl">{currentDrop.name}</h2>
                <p className="mt-5 max-w-xl text-pretty leading-7 text-primary-foreground/75">{currentDrop.description ?? "Check the campaign for its current ordering, production, and delivery status."}</p>
                <div className="mt-8 flex flex-wrap items-center gap-5">
                  <Link href="/drop" className="inline-flex min-h-11 items-center justify-center rounded-lg bg-brand-accent px-6 text-sm font-semibold text-white transition-colors hover:bg-brand-accent-hover">View drop status <ArrowRight className="ml-2 size-4" aria-hidden /></Link>
                  <span className="font-mono text-lg font-bold">From {Math.min(...currentDrop.products.map((product) => product.price)).toLocaleString("en-BD")} BDT</span>
                </div>
              </div>
            </div>
          </section>}

          {latestStock.length > 0 && <ProductCollection title="Fresh formats, familiar ideas" body="New physical expressions of the concepts people asked us to bring back." products={latestStock} href="/shop" muted />}

          <section className="border-y border-border">
            <div className="mx-auto grid max-w-7xl divide-y divide-border md:grid-cols-3 md:divide-x md:divide-y-0">
              <TrustItem icon={PackageCheck} title="Ready means ready" body="Stocked orders leave our counter within one business day." />
              <TrustItem icon={Shapes} title="Details that fit the product" body="Size, material, dimensions, finish, or capacity—only what matters for the item." />
              <TrustItem icon={ShieldCheck} title="Pay with confidence" body="Cash on delivery, bKash, and Nagad with clear verification." />
            </div>
          </section>

          <CustomerReviews />
        </main>
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  );
}

function FormatLink({ category }: { category: PublicCategory }) {
  return <Link href={`/shop?category=${encodeURIComponent(category.slug)}`} className="group overflow-hidden rounded-lg border border-border bg-background transition-colors hover:bg-muted/35 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2">
    {category.image_url ? <div className="relative aspect-[4/5] overflow-hidden bg-muted"><Image src={category.image_url} alt={category.image_alt_text ?? ""} fill sizes="(max-width: 639px) 100vw, (max-width: 1023px) 50vw, 25vw" className="object-cover transition-transform duration-500 ease-out group-hover:scale-[1.02]" /></div> : <div className="flex aspect-[4/5] items-end bg-muted/55 p-5"><span className="text-sm font-medium text-muted-foreground">Explore {category.name.toLowerCase()}</span></div>}
    <div className="p-5"><div className="flex items-start justify-between gap-3"><h3 className="text-xl font-semibold">{category.name}</h3><ArrowRight className="mt-1 size-4 shrink-0 text-brand-accent-ink transition-transform group-hover:translate-x-1" aria-hidden /></div><p className="mt-2 text-sm leading-6 text-muted-foreground">{category.description || `Browse ${category.name.toLowerCase()} across the current catalogue.`}</p></div>
  </Link>;
}

function ProductCollection({ title, body, products, href, muted = false }: { title: string; body: string; products: StorefrontProduct[]; href: string; muted?: boolean }) {
  return (
    <section className={`py-16 sm:py-20 lg:py-24 ${muted ? "bg-muted/40" : ""}`}>
      <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div className="mb-8 flex flex-col justify-between gap-5 sm:mb-10 sm:flex-row sm:items-end">
          <div><h2 className="max-w-2xl text-balance text-3xl font-bold tracking-[-0.025em] sm:text-4xl">{title}</h2><p className="mt-3 max-w-xl text-pretty text-sm leading-6 text-muted-foreground sm:text-base">{body}</p></div>
          <Link href={href} className="inline-flex min-h-11 items-center self-start text-sm font-semibold text-brand-accent-ink sm:self-auto">View all stock <ArrowRight className="ml-2 size-4" aria-hidden /></Link>
        </div>
        <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">{products.map((product) => <ProductCard key={product.id} {...product} />)}</div>
      </div>
    </section>
  );
}

function TrustItem({ icon: Icon, title, body }: { icon: typeof Truck; title: string; body: string }) {
  return <div className="px-4 py-8 sm:px-8 sm:py-10"><Icon className="size-5 text-brand-accent-ink" aria-hidden /><h3 className="mt-4 text-base font-semibold">{title}</h3><p className="mt-2 max-w-sm text-sm leading-6 text-muted-foreground">{body}</p></div>;
}

function CatalogUnavailable() {
  return <section className="border-b border-border py-16 sm:py-20"><div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8"><div role="status" className="max-w-xl"><h2 className="text-2xl font-bold tracking-[-0.02em]">The stock room is reconnecting</h2><p className="mt-3 text-sm leading-6 text-muted-foreground">We have paused product availability rather than show outdated stock. Visit the shop to try the live catalogue again.</p><Link href="/shop" className="mt-5 inline-flex min-h-11 items-center text-sm font-semibold text-brand-accent-ink">Try the shop <ArrowRight className="ml-2 size-4" aria-hidden /></Link></div></div></section>;
}
