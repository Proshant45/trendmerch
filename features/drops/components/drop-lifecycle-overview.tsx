import { CheckIcon, CircleAlertIcon, CircleIcon } from "lucide-react"

import { DropStatusBadge } from "@/components/admin/status-badge"
import type { Product } from "@/lib/domain/catalog"
import {
  dropLifecycleStatuses,
  dropStatusLabels,
  type DropDetail,
} from "@/lib/domain/drops"
import { cn } from "@/lib/utils"

type ReadinessCheck = {
  label: string
  ready: boolean
  detail: string
}

export function getDropReadiness(
  drop: DropDetail,
  catalogProducts: Product[],
): ReadinessCheck[] {
  const productsById = new Map(catalogProducts.map((product) => [product.id, product]))
  const hasValidWindow = Boolean(
    drop.starts_at &&
      drop.closes_at &&
      new Date(drop.closes_at).getTime() > new Date(drop.starts_at).getTime(),
  )
  const hasDeliveryWindow = Boolean(
    drop.estimated_delivery_start &&
      drop.estimated_delivery_end &&
      new Date(drop.estimated_delivery_end).getTime() >=
        new Date(drop.estimated_delivery_start).getTime(),
  )
  const products = drop.products ?? []
  const inactiveProducts = products.filter(
    (product) => productsById.get(product.product_id)?.status !== "active",
  )
  const missingMinimums = products.filter(
    (product) => !product.production_minimum || product.production_minimum < 1,
  )
  const missingVariants = products.filter(
    (product) => !product.variants || product.variants.length === 0,
  )
  const unavailableVariants = products.flatMap((product) => {
    const catalogVariants = new Map(
      (productsById.get(product.product_id)?.variants ?? []).map((variant) => [
        variant.id,
        variant,
      ]),
    )
    return (product.variants ?? []).filter(
      (variant) => !catalogVariants.get(variant.variant_id)?.active,
    )
  })
  const invalidTerms = products.flatMap((product) => product.variants ?? []).filter(
    (variant) =>
      variant.preorder_price < 0 ||
      variant.required_advance < 0 ||
      variant.required_advance > variant.preorder_price ||
      (drop.payment_rule === "full_payment" &&
        variant.required_advance !== variant.preorder_price),
  )

  return [
    {
      label: "Ordering window",
      ready: hasValidWindow,
      detail: hasValidWindow
        ? "Start and close times are set."
        : "Set a start time and a later close time.",
    },
    {
      label: "Customer delivery promise",
      ready: hasDeliveryWindow,
      detail: hasDeliveryWindow
        ? "Estimated delivery start and end are set."
        : "Set a valid estimated delivery window.",
    },
    {
      label: "Storefront-ready assortment",
      ready: products.length > 0 && inactiveProducts.length === 0,
      detail:
        products.length === 0
          ? "Add at least one active product."
          : inactiveProducts.length > 0
            ? `${inactiveProducts.length} product${inactiveProducts.length === 1 ? " is" : "s are"} not active.`
            : `${products.length} active product${products.length === 1 ? "" : "s"} selected.`,
    },
    {
      label: "Production minimums",
      ready: products.length > 0 && missingMinimums.length === 0,
      detail:
        missingMinimums.length > 0
          ? `${missingMinimums.length} product${missingMinimums.length === 1 ? " needs" : "s need"} a positive minimum.`
          : "Every product has a production minimum.",
    },
    {
      label: "Variant payment terms",
      ready:
        products.length > 0 &&
        missingVariants.length === 0 &&
        unavailableVariants.length === 0 &&
        invalidTerms.length === 0,
      detail:
        missingVariants.length > 0
          ? `${missingVariants.length} product${missingVariants.length === 1 ? " needs" : "s need"} a variant.`
          : unavailableVariants.length > 0
            ? `${unavailableVariants.length} selected variant${unavailableVariants.length === 1 ? " is" : "s are"} inactive or unavailable.`
          : invalidTerms.length > 0
            ? `${invalidTerms.length} variant${invalidTerms.length === 1 ? " has" : "s have"} invalid payment terms.`
            : "Every product has valid preorder variants and terms.",
    },
  ]
}

export function DropLifecycleOverview({
  drop,
  catalogProducts,
}: {
  drop: DropDetail
  catalogProducts: Product[]
}) {
  const readiness = getDropReadiness(drop, catalogProducts)
  const readyCount = readiness.filter((check) => check.ready).length
  const currentIndex = dropLifecycleStatuses.indexOf(drop.status)
  const isCancelled = drop.status === "cancelled"

  return (
    <div className="grid gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="text-xs font-medium text-muted-foreground">Current phase</p>
          <div className="mt-1.5">
            <DropStatusBadge status={drop.status} />
          </div>
        </div>
        <p className="text-sm font-medium text-foreground">
          {readyCount} of {readiness.length} opening checks complete
        </p>
      </div>

      <ol
        className="grid grid-cols-2 gap-x-3 gap-y-2 border-y py-4 sm:grid-cols-3 xl:grid-cols-5"
        aria-label="Drop lifecycle"
      >
        {dropLifecycleStatuses.map((status, index) => {
          const isCurrent = status === drop.status
          const isComplete = !isCancelled && currentIndex > index
          return (
            <li
              key={status}
              className={cn(
                "flex min-w-0 items-center gap-2 text-xs",
                isCurrent || isComplete ? "text-foreground" : "text-muted-foreground",
              )}
              aria-current={isCurrent ? "step" : undefined}
            >
              <span
                className={cn(
                  "grid size-5 shrink-0 place-items-center rounded-full border",
                  isComplete && "border-success bg-success text-white",
                  isCurrent && "border-brand-accent bg-brand-accent text-white",
                )}
              >
                {isComplete ? (
                  <CheckIcon className="size-3" aria-hidden />
                ) : (
                  <CircleIcon className="size-2 fill-current" aria-hidden />
                )}
              </span>
              <span className={cn("truncate", isCurrent && "font-semibold")}>
                {dropStatusLabels[status]}
              </span>
            </li>
          )
        })}
      </ol>

      {(drop.status === "draft" || drop.status === "scheduled") && (
        <div>
          <h3 className="text-sm font-semibold">Opening readiness</h3>
          <p className="mt-0.5 text-xs text-muted-foreground">
            Complete these visible checks before scheduling or opening. The backend also
            rejects overlapping product windows on the final transition.
          </p>
          <ul className="mt-3 grid gap-2 sm:grid-cols-2">
            {readiness.map((check) => (
              <li key={check.label} className="flex gap-2.5 rounded-lg bg-muted/55 p-3">
                {check.ready ? (
                  <CheckIcon className="mt-0.5 size-4 shrink-0 text-success" aria-hidden />
                ) : (
                  <CircleAlertIcon
                    className="mt-0.5 size-4 shrink-0 text-amber-700"
                    aria-hidden
                  />
                )}
                <div>
                  <p className="text-xs font-semibold text-foreground">{check.label}</p>
                  <p className="mt-0.5 text-xs leading-5 text-muted-foreground">
                    {check.detail}
                  </p>
                </div>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  )
}
