import type {
  StorefrontOptionValue,
  StorefrontVariant,
} from "@/lib/api/public-catalog"

export type StorefrontFulfilmentMode = "preorder" | "ready_stock"

export function isStorefrontVariantAvailable(
  variant: StorefrontVariant,
  mode: StorefrontFulfilmentMode,
) {
  return mode === "preorder" || variant.availableStock > 0
}

export function initialStorefrontVariantId(
  variants: StorefrontVariant[],
  mode: StorefrontFulfilmentMode,
  requestedId?: string,
) {
  const requested = variants.find((variant) => variant.id === requestedId)
  return (
    (requested && isStorefrontVariantAvailable(requested, mode) ? requested : undefined)
    ?? variants.find((variant) => isStorefrontVariantAvailable(variant, mode))
    ?? requested
    ?? variants[0]
  )?.id ?? ""
}

export function storefrontOptionValueAvailable(
  variants: StorefrontVariant[],
  mode: StorefrontFulfilmentMode,
  value: StorefrontOptionValue,
) {
  return variants.some(
    (variant) =>
      isStorefrontVariantAvailable(variant, mode)
      && variantHasOptionValue(variant, value),
  )
}

export function storefrontVariantForOptionValue(
  variants: StorefrontVariant[],
  mode: StorefrontFulfilmentMode,
  selectedVariant: StorefrontVariant | undefined,
  value: StorefrontOptionValue,
) {
  const candidates = variants.filter(
    (variant) =>
      isStorefrontVariantAvailable(variant, mode)
      && variantHasOptionValue(variant, value),
  )

  if (!selectedVariant || candidates.length < 2) return candidates[0]

  const currentSelections = new Map(
    selectedVariant.options
      .filter((option) => option.optionId !== value.optionId)
      .map((option) => [option.optionId, option.id]),
  )

  return candidates.reduce((best, candidate) =>
    matchingSelectionCount(candidate, currentSelections)
      > matchingSelectionCount(best, currentSelections)
      ? candidate
      : best,
  )
}

function variantHasOptionValue(
  variant: StorefrontVariant,
  value: StorefrontOptionValue,
) {
  return variant.options.some(
    (option) => option.optionId === value.optionId && option.id === value.id,
  )
}

function matchingSelectionCount(
  variant: StorefrontVariant,
  selections: Map<string, string>,
) {
  return Array.from(selections).filter(([optionId, valueId]) =>
    variant.options.some(
      (option) => option.optionId === optionId && option.id === valueId,
    ),
  ).length
}
