import Image from "next/image";
import Link from "next/link";
import { ArrowRight, PackageCheck, Shapes, ShieldCheck, Truck } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import CartDrawer from "@/components/storefront/cart-drawer";
import CustomerReviews from "@/components/storefront/customer-reviews";
import Footer from "@/components/storefront/footer";
import Navbar from "@/components/storefront/navbar";
import ProductCard from "@/components/storefront/product-card";
import { getStorefrontCatalog } from "@/lib/storefront/catalog";
import type { StorefrontProduct } from "@/lib/api/public-catalog";
import { getCurrentStorefrontDrop } from "@/lib/api/public-drops";
import { dropStatusLabels } from "@/lib/domain/drops";

export default async function Home() {
  const [catalog, currentDrop] = await Promise.all([
    getStorefrontCatalog({ sort: "newest", limit: 8 }),
    getCurrentStorefrontDrop().catch(() => null),
  ]);
  const featured = catalog.products[0];
  const bestSellers = catalog.products.slice(0, 3);
  const latestStock = catalog.products.slice(3, 6);

  return (
    <CartProvider>
      <div className="min-h-screen bg-background text-foreground">
        <Navbar />
        <main>
          <section className="border-b border-border">
            <div className="mx-auto grid max-w-7xl items-stretch lg:grid-cols-12">
              <div className="flex flex-col justify-center px-4 py-12 sm:px-6 sm:py-16 lg:col-span-5 lg:px-8 lg:py-24">
                <p className="text-sm font-semibold text-brand-accent-ink">Culture moves. We make it tangible.</p>
                <h1 className="mt-4 max-w-xl text-balance text-4xl font-bold leading-[1.05] tracking-[-0.035em] sm:text-5xl lg:text-6xl">
                  Whatever people are talking about, make it yours.
                </h1>
                <p className="mt-5 max-w-lg text-pretty text-base leading-7 text-muted-foreground">
                  Memes, movies, anime, local culture, and internet moments—translated into apparel, caps, bags, accessories, and limited objects made for Bangladesh.
                </p>
                <div className="mt-8 flex flex-wrap gap-3">
                  <Link href="/shop" className="inline-flex min-h-11 items-center justify-center rounded-lg bg-primary px-6 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2">
                    Explore merchandise <ArrowRight className="ml-2 size-4" aria-hidden />
                  </Link>
                  <Link href="/drop" className="inline-flex min-h-11 items-center justify-center rounded-lg border border-border px-6 text-sm font-semibold transition-colors hover:border-foreground/30 hover:bg-muted">
                    Explore the drop
                  </Link>
                </div>
                <dl className="mt-10 grid grid-cols-3 gap-4 border-t border-border pt-5 text-sm">
                  <div><dt className="text-muted-foreground">Delivery</dt><dd className="mt-1 font-semibold">2–4 days</dd></div>
                  <div><dt className="text-muted-foreground">Payment</dt><dd className="mt-1 font-semibold">COD available</dd></div>
                  <div><dt className="text-muted-foreground">Formats</dt><dd className="mt-1 font-semibold">Apparel + objects</dd></div>
                </dl>
              </div>
              <div className="group relative min-h-[420px] overflow-hidden bg-secondary lg:col-span-7 lg:min-h-[640px]">
                <Image src={featured?.image ?? "/images/chaos_dhaka_tee.jpg"} alt={featured ? `${featured.name}, featured TrendMerch merchandise` : "Featured TrendMerch graphic merchandise"} fill priority sizes="(min-width: 1024px) 58vw, 100vw" className="object-cover transition-transform duration-700 ease-out group-hover:scale-[1.025]" />
                <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/80 to-transparent p-6 pt-24 text-white sm:p-8">
                  <p className="text-sm font-medium text-white/80">{featured ? "Featured ready stock" : "Heavyweight cotton, made in Bangladesh"}</p>
                  <div className="mt-2 flex items-end justify-between gap-4">
                    <h2 className="text-balance text-2xl font-semibold sm:text-3xl">{featured?.name ?? "The TrendMerch standard"}</h2>
                    {featured && <Link href={`/products/${featured.id}`} className="inline-flex min-h-11 shrink-0 items-center font-semibold">View product <ArrowRight className="ml-2 size-4" aria-hidden /></Link>}
                  </div>
                </div>
              </div>
            </div>
          </section>

          <section className="border-b border-border" aria-labelledby="shop-by-format">
            <div className="mx-auto max-w-7xl px-4 py-12 sm:px-6 sm:py-16 lg:px-8">
              <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                  <h2 id="shop-by-format" className="text-balance text-3xl font-bold tracking-[-0.025em]">Choose what the idea lives on</h2>
                  <p className="mt-2 max-w-xl text-pretty text-sm leading-6 text-muted-foreground">Browse by physical format. Inspiration and drops remain separate, so one concept can appear across several products.</p>
                </div>
                <Link href="/shop" className="inline-flex min-h-11 items-center text-sm font-semibold text-brand-accent-ink">All merchandise <ArrowRight className="ml-2 size-4" aria-hidden /></Link>
              </div>
              <div className="mt-8 grid border-y border-border sm:grid-cols-2 lg:grid-cols-4">
                <FormatLink href="/shop?category=t-shirt" title="T-shirts" body="Graphic, embroidered, regular and oversized" />
                <FormatLink href="/shop?category=hoodie" title="Hoodies" body="Layered pieces for cooler days and late nights" />
                <FormatLink href="/shop?category=cap" title="Caps" body="Embroidered and printed headwear" />
                <FormatLink href="/shop?category=bag" title="Bags" body="Totes, carryalls, and everyday utility" />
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

function FormatLink({ href, title, body }: { href: string; title: string; body: string }) {
  return <Link href={href} className="group min-h-36 border-b border-border p-5 transition-colors hover:bg-muted/45 sm:border-r lg:border-b-0"><h3 className="text-xl font-semibold">{title}</h3><p className="mt-2 max-w-xs text-sm leading-6 text-muted-foreground">{body}</p><ArrowRight className="mt-5 size-4 text-brand-accent-ink transition-transform group-hover:translate-x-1" aria-hidden /></Link>;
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
