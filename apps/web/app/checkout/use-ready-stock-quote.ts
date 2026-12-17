import { useEffect, useState } from "react"
import { quoteReadyStockAction } from "@/features/customer/actions/customer-api"
import type { ReadyStockQuoteInput, ReadyStockQuoteResponse } from "@/lib/api/customer"

type QuoteResult = { request: ReadyStockQuoteInput; quote: ReadyStockQuoteResponse | null }

// The caller memoizes the request for the current bag, delivery zone and coupon.
// A changed request immediately hides the old price, even during the debounce.
export function useReadyStockQuote(request: ReadyStockQuoteInput | null) {
  const [result, setResult] = useState<QuoteResult | null>(null)
  const [revision, setRevision] = useState(0)

  useEffect(() => {
    if (!request) return
    let active = true
    let expiry: number | undefined
    const timer = window.setTimeout(async () => {
      try {
        const quote = await quoteReadyStockAction(request)
        if (!active) return
        const delay = Date.parse(quote.expires_at) - Date.now()
        if (!(delay > 0)) throw new Error("Expired quote")
        setResult({ request, quote })
        expiry = window.setTimeout(() => {
          setResult(null)
          setRevision((value) => value + 1)
        }, delay)
      } catch {
        if (active) setResult({ request, quote: null })
      }
    }, 250)
    return () => {
      active = false
      window.clearTimeout(timer)
      window.clearTimeout(expiry)
    }
  }, [request, revision])

  return {
    quote: result?.request === request ? result.quote : null,
    failed: result?.request === request && !result.quote,
    retry: () => {
      setResult(null)
      setRevision((value) => value + 1)
    },
  }
}
