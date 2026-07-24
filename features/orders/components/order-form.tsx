"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import { toast } from "sonner"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import {
  Field,
  FieldError,
  FieldLabel,
} from "@/components/ui/field"
import { createOrderAction } from "../actions/orders-actions"
import type { Product } from "@/lib/domain/catalog"
import type { Drop, DropProduct } from "@/lib/domain/drops"
import {
  PAYMENT_PLANS,
  paymentPlanLabels,
  type OrderType,
  type PaymentPlan,
} from "@/lib/domain/orders"
import { listDropProducts } from "@/lib/api/drops"
import { formatBDT, takaToPoisha } from "@/lib/format/money"

interface OrderFormProps {
  products: Product[]
  drops: Drop[]
  token: string
  initialOrderType?: OrderType
  initialDropId?: string
}

type SelectedItem = {
  key: string // unique random string for keying
  product_id: string
  variant_id: string
  drop_id?: string | null
  quantity: number
  unit_price: number
  required_advance: number
  product_name: string
  variant_label: string
}

export function OrderForm({
  products,
  drops,
  token,
  initialOrderType = "ready_stock",
  initialDropId = "",
}: OrderFormProps) {
  const router = useRouter()
  const [isPending, startTransition] = React.useTransition()
  const [state, setState] = React.useState<{
    message?: string
    fieldErrors?: Record<string, string[]>
  }>({})

  // Form states
  const [orderType, setOrderType] = React.useState<OrderType>(initialOrderType)
  const [selectedDropId, setSelectedDropId] = React.useState<string>(initialDropId)
  const [dropProducts, setDropProducts] = React.useState<DropProduct[]>([])
  const [loadingDropProducts, setLoadingDropProducts] = React.useState(
    () => initialOrderType === "preorder" && Boolean(initialDropId),
  )

  // Items table state
  const [items, setItems] = React.useState<SelectedItem[]>([])

  // Pricing inputs
  const [deliveryCharge, setDeliveryCharge] = React.useState<number>(80)
  const [discount, setDiscount] = React.useState<number>(0)

  // Payment method locking states
  const [paymentPlan, setPaymentPlan] = React.useState<PaymentPlan>("cod_only")
  const [primaryPaymentMethod, setPrimaryPaymentMethod] = React.useState<string>("cod")
  const [remainingPaymentMethod, setRemainingPaymentMethod] = React.useState<string>("cod")

  // Customer Zone fields
  const [deliveryZone, setDeliveryZone] = React.useState<string>("inside_dhaka")
  const [district, setDistrict] = React.useState<string>("Dhaka")
  const [area, setArea] = React.useState<string>("")



  // Sum dynamic totals
  const subtotal = items.reduce((sum, item) => sum + item.unit_price * item.quantity, 0)
  const total = Math.max(0, subtotal + takaToPoisha(deliveryCharge) - takaToPoisha(discount))

  // Calculate Advance Required based on backend constraints
  let advanceRequired = 0
  if (paymentPlan === "full_prepaid" || paymentPlan === "manual_full") {
    advanceRequired = total
  } else if (paymentPlan === "advance_then_cod" || paymentPlan === "advance_then_manual") {
    if (orderType === "preorder" && selectedDropId) {
      advanceRequired = items.reduce(
        (sum, item) => sum + item.required_advance * item.quantity,
        0,
      )
    } else {
      advanceRequired = 20000 // flat ৳200 default for ready-stock advance plans
    }
  }
  if (advanceRequired > total) {
    advanceRequired = total
  }
  const amountDue = total - advanceRequired

  const handleAddItem = () => {
    const newItem: SelectedItem = {
      key: Math.random().toString(36).substring(2, 9),
      product_id: "",
      variant_id: "",
      quantity: 1,
      unit_price: 0,
      required_advance: 0,
      product_name: "",
      variant_label: "",
    }
    setItems((prev) => [...prev, newItem])
  }

  const handleRemoveItem = (index: number) => {
    setItems((prev) => prev.filter((_, i) => i !== index))
  }

  const handleItemProductChange = (index: number, productId: string) => {
    const matchedProduct = products.find((p) => p.id === productId)
    if (!matchedProduct) return

    setItems((prev) => {
      const next = [...prev]
      next[index] = {
        ...next[index],
        product_id: productId,
        product_name: matchedProduct.name,
        unit_price: matchedProduct.base_price,
        required_advance: 0,
        // Reset variant since product changed
        variant_id: "",
        variant_label: "",
      }
      return next
    })
  }

  const handleItemVariantChange = (index: number, variantId: string) => {
    const currentItem = items[index]
    const matchedProduct = products.find((p) => p.id === currentItem.product_id)
    const matchedVariant = matchedProduct?.variants?.find((v) => v.id === variantId)
    if (!matchedVariant) return

    const dropVariant = orderType === "preorder"
      ? dropProducts.find((product) => product.product_id === currentItem.product_id)
          ?.variants?.find((variant) => variant.variant_id === variantId)
      : undefined
    let price = dropVariant?.preorder_price ?? matchedVariant.resolved_price
    if (!dropVariant && matchedVariant.price_override !== null && matchedVariant.price_override !== undefined) {
      price = matchedVariant.price_override
    }

    const label = matchedVariant.option_values?.map((value) => value.label).join(" / ") || matchedVariant.sku || "Default"

    setItems((prev) => {
      const next = [...prev]
      next[index] = {
        ...next[index],
        variant_id: variantId,
        variant_label: label,
        unit_price: price,
        required_advance: dropVariant?.required_advance ?? 0,
      }
      return next
    })
  }

  const handleItemQtyChange = (index: number, qty: number) => {
    setItems((prev) => {
      const next = [...prev]
      next[index] = {
        ...next[index],
        quantity: Math.max(1, qty),
      }
      return next
    })
  }

  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setState({})

    if (items.length === 0) {
      toast.error("Please add at least one line item.")
      return
    }

    const missingVariants = items.some((item) => !item.variant_id)
    if (missingVariants) {
      toast.error("Please select variants for all selected products.")
      return
    }

    const formData = new FormData(e.currentTarget)

    // Map drop_id into items json list if preordering
    const finalItems = items.map((item) => ({
      product_id: item.product_id,
      variant_id: item.variant_id,
      drop_id: orderType === "preorder" ? selectedDropId : null,
      quantity: item.quantity,
    }))

    formData.set("items_json", JSON.stringify(finalItems))

    startTransition(async () => {
      const res = await createOrderAction({}, formData)
      if (res.fieldErrors || res.message) {
        setState(res)
        if (res.message) {
          toast.error(res.message)
        }
      }
    })
  }

  // Filter products dropdown options depending on fulfillment type
  const availableProductOptions = React.useMemo(() => {
    if (orderType === "preorder") {
      const activeIds = new Set(dropProducts.map((dp) => dp.product_id))
      return products.filter((p) => activeIds.has(p.id))
    }
    return products.filter((p) => p.status === "active")
  }, [orderType, dropProducts, products])

  const selectedDrop = React.useMemo(() => {
    if (orderType !== "preorder" || !selectedDropId) return null
    return drops.find((d) => d.id === selectedDropId) || null
  }, [orderType, selectedDropId, drops])

  const allowedPaymentPlans = React.useMemo(() => {
    if (orderType !== "preorder" || !selectedDrop) {
      return PAYMENT_PLANS
    }
    const rule = selectedDrop.payment_rule
    if (rule === "full_payment") {
      return ["full_prepaid", "manual_full"] as const
    }
    if (rule === "advance_required") {
      return ["advance_then_manual", "full_prepaid", "manual_full"] as const
    }
    if (rule === "cod_remaining_allowed") {
      return ["advance_then_cod", "advance_then_manual", "full_prepaid", "manual_full"] as const
    }
    return PAYMENT_PLANS
  }, [orderType, selectedDrop])

  // Reset payment plan if the selected one is not allowed anymore
  React.useEffect(() => {
    if (orderType === "preorder" && selectedDropId) {
      if (!(allowedPaymentPlans as readonly string[]).includes(paymentPlan)) {
        const fallbackPlan = allowedPaymentPlans[0] as PaymentPlan
        setTimeout(() => {
          setPaymentPlan(fallbackPlan)
          if (fallbackPlan === "full_prepaid") {
            setPrimaryPaymentMethod("bkash_manual")
            setRemainingPaymentMethod("")
          } else if (fallbackPlan === "advance_then_cod") {
            setPrimaryPaymentMethod("bkash_manual")
            setRemainingPaymentMethod("cod")
          } else if (fallbackPlan === "advance_then_manual") {
            setPrimaryPaymentMethod("bkash_manual")
            setRemainingPaymentMethod("cash_manual")
          } else if (fallbackPlan === "manual_full") {
            setPrimaryPaymentMethod("cash_manual")
            setRemainingPaymentMethod("")
          }
        }, 0)
      }
    }
  }, [allowedPaymentPlans, paymentPlan, orderType, selectedDropId])

  React.useEffect(() => {
    if (orderType !== "preorder" || !selectedDropId) return
    let cancelled = false
    listDropProducts(token, selectedDropId)
      .then((response) => {
        if (!cancelled) setDropProducts(response)
      })
      .catch(() => {
        if (!cancelled) toast.error("Failed to load the selected preorder assortment.")
      })
      .finally(() => {
        if (!cancelled) setLoadingDropProducts(false)
      })
    return () => { cancelled = true }
  }, [orderType, selectedDropId, token])

  return (
    <form onSubmit={handleSubmit} className="space-y-6 pb-12">
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        
        {/* Left Column (2/3) */}
        <div className="lg:col-span-2 space-y-6">
          
          {/* Fulfillment Type Selection */}
          <Card>
            <CardHeader>
              <CardTitle>Fulfillment Configuration</CardTitle>
            </CardHeader>
            <CardContent className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <Field data-invalid={Boolean(state.fieldErrors?.order_type)}>
                <FieldLabel htmlFor="order_type">Order Type</FieldLabel>
                <select
                  id="order_type"
                  name="order_type"
                  value={orderType}
                  onChange={(e) => {
                    const newType = e.target.value as OrderType
                    setOrderType(newType)
                    setSelectedDropId("")
                    setItems([])
                    setDropProducts([])
                  }}
                  disabled={isPending}
                  className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
                >
                  <option value="ready_stock">Ready Stock (Immediate shipment)</option>
                  <option value="preorder">Preorder (Associated with a Drop campaign)</option>
                </select>
                <FieldError errors={state.fieldErrors?.order_type?.map(m => ({ message: m }))} />
              </Field>

              {orderType === "preorder" && (
                <Field>
                  <FieldLabel htmlFor="drop_id">Drop Campaign</FieldLabel>
                  <select
                    id="drop_id"
                    value={selectedDropId}
                    onChange={(e) => {
                      const dropId = e.target.value
                    setSelectedDropId(dropId)
                    setItems([])
                    if (dropId) {
                      setLoadingDropProducts(true)
                    } else {
                      setDropProducts([])
                      setLoadingDropProducts(false)
                    }
                    }}
                    disabled={isPending}
                    required
                    className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
                  >
                    <option value="">Select Drop Campaign...</option>
                    {drops
                      .filter((d) => d.status === "live")
                      .map((d) => (
                        <option key={d.id} value={d.id}>
                          {d.name} ({d.code})
                        </option>
                      ))}
                  </select>
                </Field>
              )}
            </CardContent>
          </Card>

          {/* Line-Item Builder Card */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>Order Items</CardTitle>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={handleAddItem}
                disabled={isPending || (orderType === "preorder" && !selectedDropId) || loadingDropProducts}
              >
                + Add Item
              </Button>
            </CardHeader>
            <CardContent>
              {orderType === "preorder" && !selectedDropId ? (
                <p className="text-sm text-muted-foreground italic text-center py-6">
                  Please select a Drop Campaign above to enable adding preorder products.
                </p>
              ) : loadingDropProducts ? (
                <p className="text-sm text-muted-foreground italic text-center py-6">
                  Loading drop products...
                </p>
              ) : items.length === 0 ? (
                <p className="text-sm text-muted-foreground italic text-center py-6">
                  No items added yet. Click &quot;Add Item&quot; to start adding products to this order.
                </p>
              ) : (
                <div className="overflow-x-auto">
                  <table className="w-full border-collapse text-sm text-left">
                    <thead>
                      <tr className="border-b border-muted">
                        <th className="py-2 pr-4 font-semibold text-muted-foreground">Product</th>
                        <th className="py-2 pr-4 font-semibold text-muted-foreground">Size/Color Variant</th>
                        <th className="py-2 pr-4 font-semibold text-muted-foreground w-20">Qty</th>
                        <th className="py-2 pr-4 font-semibold text-muted-foreground text-right w-24">Price</th>
                        <th className="py-2 pr-4 font-semibold text-muted-foreground text-right w-24">Total</th>
                        <th className="py-2 text-center w-12"></th>
                      </tr>
                    </thead>
                    <tbody>
                      {items.map((item, index) => {
                        const selectedProductObj = products.find((p) => p.id === item.product_id)
                        const dropProduct = dropProducts.find((product) => product.product_id === item.product_id)
                        const preorderVariantIds = new Set(dropProduct?.variants?.map((variant) => variant.variant_id) ?? [])
                        const variantsList = (selectedProductObj?.variants || []).filter(
                          (variant) => orderType !== "preorder" || preorderVariantIds.has(variant.id),
                        )

                        return (
                          <tr key={item.key} className="border-b border-muted/50 align-top">
                            <td className="py-3 pr-4">
                              <select
                                value={item.product_id}
                                onChange={(e) => handleItemProductChange(index, e.target.value)}
                                disabled={isPending}
                                className="flex h-9 w-full rounded-md border border-input bg-transparent px-2 py-1 text-xs shadow-sm focus:outline-none"
                              >
                                <option value="">Select Product...</option>
                                {availableProductOptions.map((p) => (
                                  <option key={p.id} value={p.id}>
                                    {p.name} (৳{p.base_price})
                                  </option>
                                ))}
                              </select>
                            </td>
                            <td className="py-3 pr-4">
                              <select
                                value={item.variant_id}
                                onChange={(e) => handleItemVariantChange(index, e.target.value)}
                                disabled={isPending || !item.product_id}
                                className="flex h-9 w-full rounded-md border border-input bg-transparent px-2 py-1 text-xs shadow-sm focus:outline-none"
                              >
                                <option value="">Select Variant...</option>
                                {variantsList.map((v) => {
                                  const dropVariant = dropProduct?.variants?.find((variant) => variant.variant_id === v.id)
                                  return (
                                    <option key={v.id} value={v.id}>
                                      {v.option_values?.map((value) => value.label).join(" / ") || v.sku || "Default"} {orderType === "preorder" ? `(${formatBDT(dropVariant?.preorder_price ?? 0)} · advance ${formatBDT(dropVariant?.required_advance ?? 0)})` : v.price_override !== null && v.price_override !== undefined ? `(${formatBDT(v.price_override)})` : ""}
                                    </option>
                                  )
                                })}
                              </select>
                            </td>
                            <td className="py-3 pr-4">
                              <Input
                                type="number"
                                min={1}
                                value={item.quantity}
                                onChange={(e) => handleItemQtyChange(index, parseInt(e.target.value) || 1)}
                                disabled={isPending || !item.variant_id}
                                className="h-9 text-center"
                              />
                            </td>
                            <td className="py-3 pr-4 text-right align-middle font-medium">
                              {formatBDT(item.unit_price)}
                            </td>
                            <td className="py-3 pr-4 text-right align-middle font-semibold text-emerald-600">
                              {formatBDT(item.unit_price * item.quantity)}
                            </td>
                            <td className="py-3 text-center align-middle">
                              <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                className="text-rose-600 hover:text-rose-700 hover:bg-rose-50 h-8 w-8 p-0"
                                onClick={() => handleRemoveItem(index)}
                                disabled={isPending}
                              >
                                ✕
                              </Button>
                            </td>
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                  <input type="hidden" name="items_json" />
                  <FieldError errors={state.fieldErrors?.items_json?.map(m => ({ message: m }))} />
                </div>
              )}
            </CardContent>
          </Card>

          {/* Pricing Summary Card */}
          <Card>
            <CardHeader>
              <CardTitle>Financial Summary</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <div className="flex justify-between items-center text-sm">
                <span className="text-muted-foreground">Items Subtotal:</span>
                <span className="font-semibold">{formatBDT(subtotal)}</span>
              </div>
              <div className="flex justify-between items-center text-sm">
                <span className="text-muted-foreground">Delivery Charge:</span>
                <span className="font-semibold text-brand-accent-ink">+ ৳{deliveryCharge}</span>
              </div>
              <div className="flex justify-between items-center text-sm">
                <span className="text-muted-foreground">Discount Applied:</span>
                <span className="font-semibold text-destructive">- ৳{discount}</span>
              </div>
              <hr className="border-border" />
              <div className="flex justify-between items-center text-base font-bold">
                <span>Grand Total:</span>
                <span className="text-success text-lg">{formatBDT(total)}</span>
              </div>
              <div className="grid grid-cols-2 gap-4 pt-3 border-t border-border/50">
                <div className="bg-amber-50/80 border border-amber-200/80 dark:bg-amber-950/40 dark:border-amber-900/50 rounded-md p-3">
                  <span className="block text-xs font-semibold text-amber-800 dark:text-amber-300 uppercase tracking-wider">
                    Advance Required
                  </span>
                  <span className="text-xl font-bold text-amber-900 dark:text-amber-200">{formatBDT(advanceRequired)}</span>
                </div>
                <div className="bg-muted/50 border border-border rounded-md p-3">
                  <span className="block text-xs font-semibold text-muted-foreground uppercase tracking-wider">
                    Amount Due at Delivery
                  </span>
                  <span className="text-xl font-bold text-foreground">{formatBDT(amountDue)}</span>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* Right Column (1/3) */}
        <div className="space-y-6">
          
          {/* Customer Details */}
          <Card>
            <CardHeader>
              <CardTitle>Customer & Shipping Info</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <Field data-invalid={Boolean(state.fieldErrors?.customer_name)}>
                <FieldLabel htmlFor="customer_name">Customer Name</FieldLabel>
                <Input
                  id="customer_name"
                  name="customer_name"
                  required
                  placeholder="e.g. Prosanto Bhakta"
                  disabled={isPending}
                />
                <FieldError errors={state.fieldErrors?.customer_name?.map(m => ({ message: m }))} />
              </Field>

              <Field data-invalid={Boolean(state.fieldErrors?.customer_phone_raw)}>
                <FieldLabel htmlFor="customer_phone_raw">Mobile Phone</FieldLabel>
                <Input
                  id="customer_phone_raw"
                  name="customer_phone_raw"
                  required
                  placeholder="e.g. 01712345678"
                  disabled={isPending}
                />
                <FieldError errors={state.fieldErrors?.customer_phone_raw?.map(m => ({ message: m }))} />
              </Field>

              <Field data-invalid={Boolean(state.fieldErrors?.customer_email)}>
                <FieldLabel htmlFor="customer_email">Email Address (Optional)</FieldLabel>
                <Input
                  id="customer_email"
                  name="customer_email"
                  type="email"
                  placeholder="e.g. customer@example.com"
                  disabled={isPending}
                />
                <FieldError errors={state.fieldErrors?.customer_email?.map(m => ({ message: m }))} />
              </Field>

              <div className="grid grid-cols-2 gap-4">
                <Field>
                  <FieldLabel htmlFor="delivery_zone">Delivery Zone</FieldLabel>
                  <select
                    id="delivery_zone"
                    name="delivery_zone"
                    value={deliveryZone}
                    onChange={(e) => {
                      const zone = e.target.value
                      setDeliveryZone(zone)
                      if (zone === "inside_dhaka") {
                        setDistrict("Dhaka")
                        setDeliveryCharge(80)
                      } else if (zone === "outside_dhaka") {
                        setDeliveryCharge(130)
                      }
                    }}
                    disabled={isPending}
                    className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm focus:outline-none"
                  >
                    <option value="inside_dhaka">Inside Dhaka (৳80)</option>
                    <option value="outside_dhaka">Outside Dhaka (৳130)</option>
                  </select>
                </Field>

                <Field data-invalid={Boolean(state.fieldErrors?.delivery_charge)}>
                  <FieldLabel htmlFor="delivery_charge">Delivery Charge (৳)</FieldLabel>
                  <Input
                    id="delivery_charge"
                    name="delivery_charge"
                    type="number"
                    min={0}
                    value={deliveryCharge}
                    onChange={(e) => setDeliveryCharge(parseInt(e.target.value) || 0)}
                    disabled
                  />
                  <input type="hidden" name="delivery_charge" value={deliveryCharge} />
                  <FieldError errors={state.fieldErrors?.delivery_charge?.map(m => ({ message: m }))} />
                </Field>
              </div>

              <div className="grid grid-cols-2 gap-4">
                <Field data-invalid={Boolean(state.fieldErrors?.district)}>
                  <FieldLabel htmlFor="district">District</FieldLabel>
                  <Input
                    id="district"
                    name="district"
                    value={district}
                    onChange={(e) => setDistrict(e.target.value)}
                    required
                    placeholder="e.g. Dhaka"
                    disabled={isPending || deliveryZone === "inside_dhaka"}
                  />
                  {deliveryZone === "inside_dhaka" && (
                    <input type="hidden" name="district" value={district} />
                  )}
                  <FieldError errors={state.fieldErrors?.district?.map(m => ({ message: m }))} />
                </Field>

                <Field data-invalid={Boolean(state.fieldErrors?.area)}>
                  <FieldLabel htmlFor="area">Area/Thana</FieldLabel>
                  <Input
                    id="area"
                    name="area"
                    value={area}
                    onChange={(e) => setArea(e.target.value)}
                    required
                    placeholder="e.g. Dhanmondi"
                    disabled={isPending}
                  />
                  <FieldError errors={state.fieldErrors?.area?.map(m => ({ message: m }))} />
                </Field>
              </div>

              <Field data-invalid={Boolean(state.fieldErrors?.delivery_address)}>
                <FieldLabel htmlFor="delivery_address">Street Address</FieldLabel>
                <Textarea
                  id="delivery_address"
                  name="delivery_address"
                  required
                  placeholder="House 12, Road 4, Dhanmondi, Dhaka"
                  disabled={isPending}
                  rows={3}
                />
                <FieldError errors={state.fieldErrors?.delivery_address?.map(m => ({ message: m }))} />
              </Field>

              <Field data-invalid={Boolean(state.fieldErrors?.discount)}>
                <FieldLabel htmlFor="discount">Order Discount (৳)</FieldLabel>
                <Input
                  id="discount"
                  name="discount"
                  type="number"
                  min={0}
                  value={discount}
                  onChange={(e) => setDiscount(parseInt(e.target.value) || 0)}
                  disabled={isPending}
                />
                <FieldError errors={state.fieldErrors?.discount?.map(m => ({ message: m }))} />
              </Field>
            </CardContent>
          </Card>

          {/* Payment Configurations */}
          <Card>
            <CardHeader>
              <CardTitle>Payment Configuration</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <Field data-invalid={Boolean(state.fieldErrors?.payment_plan)}>
                <FieldLabel htmlFor="payment_plan">Payment Plan</FieldLabel>
                <select
                  id="payment_plan"
                  name="payment_plan"
                  value={paymentPlan}
                  onChange={(e) => {
                    const plan = e.target.value as PaymentPlan
                    setPaymentPlan(plan)
                    if (plan === "cod_only") {
                      setPrimaryPaymentMethod("cod")
                      setRemainingPaymentMethod("cod")
                    } else if (plan === "full_prepaid") {
                      setPrimaryPaymentMethod("bkash_manual")
                      setRemainingPaymentMethod("")
                    } else if (plan === "advance_then_cod") {
                      setPrimaryPaymentMethod("bkash_manual")
                      setRemainingPaymentMethod("cod")
                    } else if (plan === "advance_then_manual") {
                      setPrimaryPaymentMethod("bkash_manual")
                      setRemainingPaymentMethod("cash_manual")
                    } else if (plan === "manual_full") {
                      setPrimaryPaymentMethod("cash_manual")
                      setRemainingPaymentMethod("")
                    }
                  }}
                  disabled={isPending}
                  className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm focus:outline-none"
                >
                  {allowedPaymentPlans.map((plan) => (
                    <option key={plan} value={plan}>
                      {paymentPlanLabels[plan]}
                    </option>
                  ))}
                </select>
                <FieldError errors={state.fieldErrors?.payment_plan?.map(m => ({ message: m }))} />
              </Field>

              <div className="grid grid-cols-2 gap-4">
                <Field>
                  <FieldLabel htmlFor="primary_payment_method">Primary Method</FieldLabel>
                  <select
                    id="primary_payment_method"
                    name="primary_payment_method"
                    value={primaryPaymentMethod}
                    onChange={(e) => setPrimaryPaymentMethod(e.target.value)}
                    disabled={isPending || paymentPlan === "cod_only"}
                    className="flex h-9 w-full rounded-md border border-input bg-transparent px-2 py-1 text-xs shadow-sm focus:outline-none"
                  >
                    <option value="cod">COD (Cash on Delivery)</option>
                    <option value="bkash_manual">bKash (Manual)</option>
                    <option value="nagad_manual">Nagad (Manual)</option>
                    <option value="cash_manual">Cash / Bank (Manual)</option>
                  </select>
                  {paymentPlan === "cod_only" && (
                    <input type="hidden" name="primary_payment_method" value={primaryPaymentMethod} />
                  )}
                </Field>

                <Field>
                  <FieldLabel htmlFor="remaining_payment_method">Remaining Method</FieldLabel>
                  <select
                    id="remaining_payment_method"
                    name="remaining_payment_method"
                    value={remainingPaymentMethod}
                    onChange={(e) => setRemainingPaymentMethod(e.target.value)}
                    disabled={isPending || paymentPlan === "cod_only" || paymentPlan === "full_prepaid" || paymentPlan === "manual_full"}
                    className="flex h-9 w-full rounded-md border border-input bg-transparent px-2 py-1 text-xs shadow-sm focus:outline-none"
                  >
                    <option value="">None / Not Applicable</option>
                    <option value="cod">COD (Cash on Delivery)</option>
                    <option value="bkash_manual">bKash (Manual)</option>
                    <option value="nagad_manual">Nagad (Manual)</option>
                    <option value="cash_manual">Cash / Bank (Manual)</option>
                  </select>
                  {(paymentPlan === "cod_only" || paymentPlan === "full_prepaid" || paymentPlan === "manual_full") && (
                    <input type="hidden" name="remaining_payment_method" value={remainingPaymentMethod} />
                  )}
                </Field>
              </div>
            </CardContent>
          </Card>

          {/* Notes Card */}
          <Card>
            <CardHeader>
              <CardTitle>Internal & Customer Notes</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <Field>
                <FieldLabel htmlFor="notes_customer">Customer Notes (Printed on Invoice)</FieldLabel>
                <Textarea
                  id="notes_customer"
                  name="notes_customer"
                  placeholder="e.g. Call before delivery, delivery after 2 PM"
                  disabled={isPending}
                  rows={2}
                />
              </Field>

              <Field>
                <FieldLabel htmlFor="notes_admin">Admin Notes (Internal only)</FieldLabel>
                <Textarea
                  id="notes_admin"
                  name="notes_admin"
                  placeholder="e.g. Special VIP discount requested via chat"
                  disabled={isPending}
                  rows={2}
                />
              </Field>
            </CardContent>
          </Card>

          {/* Form Actions */}
          <div className="flex gap-4">
            <Button
              type="button"
              variant="outline"
              className="flex-1"
              onClick={() => router.back()}
              disabled={isPending}
            >
              Cancel
            </Button>
            <Button type="submit" className="flex-1 font-semibold" disabled={isPending}>
              {isPending ? "Creating Order..." : "Create Order"}
            </Button>
          </div>
        </div>
      </div>
    </form>
  )
}
