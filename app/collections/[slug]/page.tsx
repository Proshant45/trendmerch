import { notFound } from "next/navigation"

import { CartProvider } from "@/components/storefront/cart-context"
import CartDrawer from "@/components/storefront/cart-drawer"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"
import ProductCard from "@/components/storefront/product-card"
import { ApiError } from "@/lib/api/client"
import { getPublicStorefrontCollection } from "@/lib/api/homepage"
import { toStorefrontProduct } from "@/lib/api/public-catalog"

export default async function CollectionPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params
  let collection
  try { collection = await getPublicStorefrontCollection(slug) } catch (error) { if (error instanceof ApiError && error.status === 404) notFound(); throw error }
  const products = collection.products.map(toStorefrontProduct)

  return <CartProvider><div className="min-h-screen bg-background text-foreground"><Navbar /><main><header className="border-b px-4 py-14 text-center sm:px-6 sm:py-20"><h1 className="text-balance text-4xl font-bold tracking-[-0.035em] sm:text-6xl">{collection.name}</h1>{collection.description ? <p className="mx-auto mt-4 max-w-2xl text-pretty leading-7 text-muted-foreground">{collection.description}</p> : null}</header><section className="mx-auto max-w-7xl px-4 py-12 sm:px-6 sm:py-16 lg:px-8"><div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">{products.map((product) => <ProductCard key={product.id} {...product} />)}</div></section></main><Footer /><CartDrawer /></div></CartProvider>
}
