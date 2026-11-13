"use client"

import { useEffect, useState } from "react"
import { getStorefrontConfiguration, type StorefrontConfiguration } from "@/lib/api/site-operations"

let cached: StorefrontConfiguration | undefined
let pending: Promise<StorefrontConfiguration> | undefined

export function useStorefrontConfiguration() {
  const [configuration, setConfiguration] = useState(cached)
  useEffect(() => {
    if (cached) return
    pending ??= getStorefrontConfiguration()
    pending.then((value) => { cached = value; setConfiguration(value) }).catch(() => undefined)
  }, [])
  return configuration
}
