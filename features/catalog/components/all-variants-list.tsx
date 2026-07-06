"use client"

import { PencilIcon, SearchIcon } from "lucide-react"
import Link from "next/link"
import { useState, useMemo } from "react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import {
  T_SHIRT_TYPES,
  tshirtTypeLabels,
  type ProductVariant,
} from "@/lib/domain/catalog"

type FlattenedVariant = ProductVariant & {
  productName: string
  productSlug: string
  productId: string
  basePrice: number
}

type AllVariantsListProps = {
  variants: FlattenedVariant[]
}

const selectClassName =
  "h-8 rounded-lg border border-input bg-background px-2.5 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"

export function AllVariantsList({ variants }: AllVariantsListProps) {
  const [query, setQuery] = useState("")
  const [typeFilter, setTypeFilter] = useState("")
  const [stockFilter, setStockFilter] = useState("")

  const filteredVariants = useMemo(() => {
    return variants.filter((v) => {
      const matchesQuery =
        v.productName.toLowerCase().includes(query.toLowerCase()) ||
        v.color_name.toLowerCase().includes(query.toLowerCase()) ||
        v.size.toLowerCase().includes(query.toLowerCase()) ||
        v.tshirt_type.toLowerCase().includes(query.toLowerCase())

      const matchesType = typeFilter ? v.tshirt_type === typeFilter : true

      let matchesStock = true
      if (stockFilter === "out") {
        matchesStock = v.stock_quantity === 0
      } else if (stockFilter === "low") {
        matchesStock = v.stock_quantity > 0 && v.stock_quantity <= 5
      }

      return matchesQuery && matchesType && matchesStock
    })
  }, [variants, query, typeFilter, stockFilter])

  return (
    <div className="space-y-4">
      {/* Filtering Toolbar */}
      <div className="flex flex-wrap items-center gap-3">
        <div className="relative flex-1 min-w-[240px]">
          <SearchIcon className="absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            placeholder="Search variants by size, color, or product..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            className="pl-9 h-8"
          />
        </div>

        <select
          value={typeFilter}
          onChange={(e) => setTypeFilter(e.target.value)}
          className={selectClassName}
        >
          <option value="">All fits</option>
          {T_SHIRT_TYPES.map((type) => (
            <option key={type} value={type}>
              {tshirtTypeLabels[type]}
            </option>
          ))}
        </select>

        <select
          value={stockFilter}
          onChange={(e) => setStockFilter(e.target.value)}
          className={selectClassName}
        >
          <option value="">All stock levels</option>
          <option value="low">Low stock (≤ 5)</option>
          <option value="out">Out of stock (0)</option>
        </select>

        <div className="text-xs text-muted-foreground font-medium">
          Showing {filteredVariants.length} of {variants.length} variants
        </div>
      </div>

      {/* Variants Table */}
      <div className="overflow-hidden rounded-md border bg-background">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Product</TableHead>
              <TableHead>Fit / Type</TableHead>
              <TableHead>Size</TableHead>
              <TableHead>Color</TableHead>
              <TableHead>Price (BDT)</TableHead>
              <TableHead>Stock / Available</TableHead>
              <TableHead>Status</TableHead>
              <TableHead className="text-right">Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {filteredVariants.map((v) => (
              <TableRow key={v.id}>
                <TableCell className="font-medium text-sm">
                  <Link
                    href={`/admin/products/${v.productId}`}
                    className="hover:underline text-primary"
                  >
                    {v.productName}
                  </Link>
                </TableCell>
                <TableCell className="text-sm">
                  {tshirtTypeLabels[v.tshirt_type]}
                </TableCell>
                <TableCell className="font-mono text-sm">{v.size}</TableCell>
                <TableCell>
                  <div className="flex items-center gap-2">
                    {v.color_hex && (
                      <div
                        className="size-3.5 shrink-0 rounded-full border border-border shadow-xs"
                        style={{ backgroundColor: v.color_hex }}
                      />
                    )}
                    <span className="text-sm">{v.color_name}</span>
                  </div>
                </TableCell>
                <TableCell className="text-sm">
                  {v.price_override ? (
                    <div className="flex items-center gap-1.5">
                      <span className="font-semibold text-emerald-700">৳{v.resolved_price}</span>
                      <span className="text-xs text-muted-foreground line-through">৳{v.basePrice}</span>
                    </div>
                  ) : (
                    <span>৳{v.resolved_price}</span>
                  )}
                </TableCell>
                <TableCell className="text-sm">
                  <span
                    className={`font-semibold ${
                      v.stock_quantity === 0
                        ? "text-rose-600"
                        : v.stock_quantity <= 5
                        ? "text-amber-600"
                        : ""
                    }`}
                  >
                    {v.stock_quantity}
                  </span>
                  <span className="mx-1 text-muted-foreground text-xs">/</span>
                  <span className="text-muted-foreground">{v.available_stock} available</span>
                </TableCell>
                <TableCell>
                  <span
                    className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium border ${
                      v.active
                        ? "bg-emerald-50 text-emerald-700 border-emerald-200"
                        : "bg-zinc-50 text-zinc-600 border-zinc-200"
                    }`}
                  >
                    {v.active ? "Active" : "Inactive"}
                  </span>
                </TableCell>
                <TableCell>
                  <div className="flex justify-end">
                    <Button
                      variant="outline"
                      size="sm"
                      render={<Link href={`/admin/products/${v.productId}`} />}
                    >
                      <PencilIcon className="size-3.5 mr-1" />
                      Manage
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            ))}

            {filteredVariants.length === 0 && (
              <TableRow>
                <TableCell
                  colSpan={8}
                  className="h-24 text-center text-muted-foreground text-sm"
                >
                  No variants found matching the filters.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
