import { describe, expect, it } from "vitest"

import { flattenSearchSuggestions } from "@/components/storefront/catalogue-search"
import type { SearchSuggestionResponse } from "@/lib/api/search"

describe("flattenSearchSuggestions", () => {
  it("treats null suggestion groups from the API as empty arrays", () => {
    const response = {
      query: "caps",
      total_results: 0,
      products: null,
      categories: null,
      collections: null,
    } as unknown as SearchSuggestionResponse

    expect(flattenSearchSuggestions(response)).toEqual([])
  })
})
