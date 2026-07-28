"use client"

import { useEffect, useState } from "react"

import { hasActiveStorefrontDrop } from "@/lib/api/public-drops"

let cached: boolean | undefined
let pending: Promise<boolean> | undefined

export function useActiveDrop() {
  const [active, setActive] = useState(cached ?? false)

  useEffect(() => {
    if (cached !== undefined) return

    pending ??= hasActiveStorefrontDrop()
    pending.then((value) => {
      cached = value
      setActive(value)
    })
  }, [])

  return active
}
