"use client"

import { Loader2Icon } from "lucide-react"
import { useActionState, useState } from "react"

import { Button } from "@/components/ui/button"
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import {
  PAYMENT_RULES,
  paymentRuleLabels,
  type Drop,
} from "@/lib/domain/drops"
import {
  initialDropsFormState,
  type DropsFormState,
} from "@/features/drops/drops-form-state"
import { poishaToTaka } from "@/lib/format/money"

type DropFormAction = (
  state: DropsFormState,
  formData: FormData,
) => Promise<DropsFormState>

const selectClassName =
  "h-8 w-full rounded-lg border border-input bg-transparent px-2.5 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50"

function toLocalDatetimeValue(iso: string | null | undefined): string {
  if (!iso) return ""
  try {
    const d = new Date(iso)
    // Format for datetime-local input: YYYY-MM-DDTHH:mm
    const pad = (n: number) => n.toString().padStart(2, "0")
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
  } catch {
    return ""
  }
}

export function DropForm({
  action,
  drop,
  mode,
}: {
  action: DropFormAction
  drop?: Drop
  mode: "create" | "edit"
}) {
  const [state, formAction, isPending] = useActionState(
    action,
    initialDropsFormState,
  )

  const [slug, setSlug] = useState(drop?.slug ?? "")
  const [isSlugManuallyEdited, setIsSlugManuallyEdited] = useState(false)

  const handleNameChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (mode === "create" && !isSlugManuallyEdited) {
      const generated = e.target.value
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, "-")
        .replace(/^-+|-+$/g, "")
      setSlug(generated)
    }
  }

  return (
    <form action={formAction} className="grid gap-5">
      <FieldGroup>
        {/* Name & Slug */}
        <div className="grid gap-5 sm:grid-cols-2">
          <Field data-invalid={Boolean(state.fieldErrors?.name)}>
            <FieldLabel htmlFor="drop-name">Drop Name</FieldLabel>
            <Input
              id="drop-name"
              name="name"
              defaultValue={drop?.name}
              onChange={handleNameChange}
              disabled={isPending}
              placeholder="e.g. Eid Collection 2026"
              required
            />
            <FieldError
              errors={state.fieldErrors?.name?.map((message) => ({ message }))}
            />
          </Field>

          <Field data-invalid={Boolean(state.fieldErrors?.slug)}>
            <FieldLabel htmlFor="drop-slug">Slug</FieldLabel>
            <Input
              id="drop-slug"
              name="slug"
              value={slug}
              onChange={(e) => {
                setSlug(e.target.value)
                setIsSlugManuallyEdited(true)
              }}
              disabled={isPending}
              placeholder="e.g. eid-collection-2026"
            />
            <FieldError
              errors={state.fieldErrors?.slug?.map((message) => ({ message }))}
            />
          </Field>
        </div>

        {/* Code & Theme */}
        <div className="grid gap-5 sm:grid-cols-2">
          {mode === "create" && (
            <Field data-invalid={Boolean(state.fieldErrors?.code)}>
              <FieldLabel htmlFor="drop-code">
                Code{" "}
                <span className="text-muted-foreground font-normal">
                  (auto-generated if empty)
                </span>
              </FieldLabel>
              <Input
                id="drop-code"
                name="code"
                disabled={isPending}
                placeholder="e.g. DROP-001"
              />
              <FieldError
                errors={state.fieldErrors?.code?.map((message) => ({
                  message,
                }))}
              />
            </Field>
          )}

          <Field data-invalid={Boolean(state.fieldErrors?.theme)}>
            <FieldLabel htmlFor="drop-theme">Theme</FieldLabel>
            <Input
              id="drop-theme"
              name="theme"
              defaultValue={drop?.theme}
              disabled={isPending}
              placeholder="e.g. Eid, Summer, Bengali New Year"
            />
          </Field>
        </div>

        {/* Description */}
        <Field data-invalid={Boolean(state.fieldErrors?.description)}>
          <FieldLabel htmlFor="drop-description">Description</FieldLabel>
          <Textarea
            id="drop-description"
            name="description"
            defaultValue={drop?.description}
            disabled={isPending}
            placeholder="Optional drop description..."
            rows={3}
          />
        </Field>

        {/* Dates */}
        <div className="grid gap-5 sm:grid-cols-2">
          <Field data-invalid={Boolean(state.fieldErrors?.starts_at)}>
            <FieldLabel htmlFor="drop-starts-at">Starts At</FieldLabel>
            <Input
              id="drop-starts-at"
              name="starts_at"
              type="datetime-local"
              defaultValue={toLocalDatetimeValue(drop?.starts_at)}
              disabled={isPending}
            />
          </Field>

          <Field data-invalid={Boolean(state.fieldErrors?.closes_at)}>
            <FieldLabel htmlFor="drop-closes-at">Closes At</FieldLabel>
            <Input
              id="drop-closes-at"
              name="closes_at"
              type="datetime-local"
              defaultValue={toLocalDatetimeValue(drop?.closes_at)}
              disabled={isPending}
            />
          </Field>
        </div>

        <div className="border-t pt-5">
          <div className="mb-4 grid gap-0.5">
            <h2 className="text-sm font-semibold">Delivery promise</h2>
            <p className="text-xs text-muted-foreground">
              These dates are required before a drop can be scheduled or opened.
            </p>
          </div>
          <div className="grid gap-5 sm:grid-cols-3">
            <Field data-invalid={Boolean(state.fieldErrors?.estimated_production_start)}>
              <FieldLabel htmlFor="estimated-production-start">Production starts</FieldLabel>
              <Input
                id="estimated-production-start"
                name="estimated_production_start"
                type="datetime-local"
                defaultValue={toLocalDatetimeValue(drop?.estimated_production_start)}
                disabled={isPending}
              />
            </Field>
            <Field data-invalid={Boolean(state.fieldErrors?.estimated_delivery_start)}>
              <FieldLabel htmlFor="estimated-delivery-start">Delivery starts</FieldLabel>
              <Input
                id="estimated-delivery-start"
                name="estimated_delivery_start"
                type="datetime-local"
                defaultValue={toLocalDatetimeValue(drop?.estimated_delivery_start)}
                disabled={isPending}
              />
            </Field>
            <Field data-invalid={Boolean(state.fieldErrors?.estimated_delivery_end)}>
              <FieldLabel htmlFor="estimated-delivery-end">Delivery ends</FieldLabel>
              <Input
                id="estimated-delivery-end"
                name="estimated_delivery_end"
                type="datetime-local"
                defaultValue={toLocalDatetimeValue(drop?.estimated_delivery_end)}
                disabled={isPending}
              />
            </Field>
          </div>
        </div>

        {/* Payment Config */}
        <div className="grid gap-5 sm:grid-cols-3">
          <Field data-invalid={Boolean(state.fieldErrors?.payment_rule)}>
            <FieldLabel htmlFor="drop-payment-rule">Payment Rule</FieldLabel>
            <select
              id="drop-payment-rule"
              name="payment_rule"
              defaultValue={drop?.payment_rule ?? "advance_required"}
              disabled={isPending}
              className={selectClassName}
            >
              {PAYMENT_RULES.map((rule) => (
                <option key={rule} value={rule}>
                  {paymentRuleLabels[rule]}
                </option>
              ))}
            </select>
          </Field>

          <Field
            data-invalid={Boolean(state.fieldErrors?.advance_amount)}
          >
            <FieldLabel htmlFor="drop-advance">Advance (৳)</FieldLabel>
            <Input
              id="drop-advance"
              name="advance_amount"
              type="number"
              min={0}
              defaultValue={
                drop?.advance_amount === null || drop?.advance_amount === undefined
                  ? ""
                  : poishaToTaka(drop.advance_amount)
              }
              disabled={isPending}
              placeholder="e.g. 200"
            />
            <FieldError
              errors={state.fieldErrors?.advance_amount?.map(
                (message) => ({ message }),
              )}
            />
          </Field>

          <Field
            data-invalid={Boolean(
              state.fieldErrors?.minimum_order_threshold,
            )}
          >
            <FieldLabel htmlFor="drop-min-orders">Min Orders</FieldLabel>
            <Input
              id="drop-min-orders"
              name="minimum_order_threshold"
              type="number"
              min={1}
              defaultValue={drop?.minimum_order_threshold ?? ""}
              disabled={isPending}
              placeholder="e.g. 50"
            />
            <FieldError
              errors={state.fieldErrors?.minimum_order_threshold?.map(
                (message) => ({ message }),
              )}
            />
          </Field>
        </div>

        {/* Social Post URL */}
        <Field data-invalid={Boolean(state.fieldErrors?.social_post_url)}>
          <FieldLabel htmlFor="drop-social-url">Social Post URL</FieldLabel>
          <Input
            id="drop-social-url"
            name="social_post_url"
            type="url"
            defaultValue={drop?.social_post_url}
            disabled={isPending}
            placeholder="https://facebook.com/..."
          />
        </Field>
      </FieldGroup>

      {/* Form-level message */}
      {state.message && (
        <p
          className={`text-sm ${state.ok ? "text-emerald-600" : "text-destructive"}`}
        >
          {state.message}
        </p>
      )}

      <Button type="submit" disabled={isPending} className="w-full sm:w-auto">
        {isPending && <Loader2Icon className="mr-2 size-4 animate-spin" />}
        {mode === "create" ? "Create Drop" : "Save Changes"}
      </Button>
    </form>
  )
}
