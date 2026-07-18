import Link from "next/link"

export default function NotFound() {
  return (
    <main className="grid min-h-screen place-items-center bg-background px-6 text-center text-foreground">
      <div>
        <p className="text-sm font-semibold text-brand-accent-ink">404</p>
        <h1 className="mt-3 text-balance text-4xl font-bold tracking-[-0.035em]">This page is not available</h1>
        <p className="mx-auto mt-4 max-w-md text-pretty text-sm leading-6 text-muted-foreground">
          The merchandise, collection, or drop may have moved or is no longer public.
        </p>
        <Link href="/shop" className="mt-7 inline-flex min-h-11 items-center font-semibold text-brand-accent-ink">
          Browse current merchandise
        </Link>
      </div>
    </main>
  )
}
