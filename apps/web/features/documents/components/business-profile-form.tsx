"use client"

import { useActionState } from "react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import type { BusinessProfile } from "@/lib/api/documents"
import type { AdminManualPaymentMethod } from "@/lib/api/payment-methods"
import {
  updateBusinessProfileAction,
  type BusinessProfileFormState,
} from "../actions/business-profile-actions"

function FieldError({ messages }: { messages?: string[] }) {
  return messages?.[0] ? (
    <p className="text-xs font-medium text-destructive">{messages[0]}</p>
  ) : null
}

export function BusinessProfileForm({ profile, paymentMethods = [] }: { profile?: BusinessProfile; paymentMethods?: AdminManualPaymentMethod[] }) {
  const [state, action, pending] = useActionState<
    BusinessProfileFormState,
    FormData
  >(updateBusinessProfileAction, {})

  return (
    <form action={action} className="grid gap-7">
      {state.message ? (
        <div
          role="status"
          className={`rounded-lg px-4 py-3 text-sm font-medium ${
            state.ok
              ? "bg-success/10 text-success"
              : "bg-destructive/10 text-destructive"
          }`}
        >
          {state.message}
        </div>
      ) : null}

      <fieldset className="grid gap-5" disabled={pending}>
        <legend className="mb-4 text-sm font-semibold">Required issuer details</legend>
        <div className="grid gap-5 sm:grid-cols-2">
          <div className="grid gap-2">
            <Label htmlFor="trading_name">Trading name</Label>
            <Input id="trading_name" name="trading_name" defaultValue={profile?.trading_name ?? ""} required />
            <FieldError messages={state.fieldErrors?.trading_name} />
          </div>
          <div className="grid gap-2">
            <Label htmlFor="phone">Business phone</Label>
            <Input id="phone" name="phone" defaultValue={profile?.phone ?? ""} required />
            <FieldError messages={state.fieldErrors?.phone} />
          </div>
        </div>
        <div className="grid gap-2">
          <Label htmlFor="address">Business address</Label>
          <Textarea id="address" name="address" defaultValue={profile?.address ?? ""} rows={3} required />
          <FieldError messages={state.fieldErrors?.address} />
        </div>
      </fieldset>

      <fieldset className="grid gap-5 border-t pt-6" disabled={pending}>
        <legend className="mb-1 text-sm font-semibold">Manual payment destinations</legend>
        <p className="text-xs leading-relaxed text-muted-foreground">
          Checkout shows only enabled methods. Enabling a method requires a valid Bangladesh wallet number.
        </p>
        {(["bkash_manual", "nagad_manual"] as const).map((method) => {
          const prefix = method === "bkash_manual" ? "bkash" : "nagad"
          const label = method === "bkash_manual" ? "bKash" : "Nagad"
          const configured = paymentMethods.find((item) => item.method === method)
          return (
            <div key={method} className="grid gap-4 rounded-lg border p-4">
              <label className="flex items-center gap-3 text-sm font-semibold">
                <input type="checkbox" name={`${prefix}_enabled`} defaultChecked={configured?.enabled ?? false} className="size-4" />
                Enable {label} at checkout
              </label>
              <div className="grid gap-2">
                <Label htmlFor={`${prefix}_destination`}>{label} wallet number</Label>
                <Input id={`${prefix}_destination`} name={`${prefix}_destination`} type="tel" defaultValue={configured?.destination ?? ""} placeholder="01XXXXXXXXX" />
                <FieldError messages={state.fieldErrors?.[`${prefix}_destination`]} />
              </div>
              <div className="grid gap-2">
                <Label htmlFor={`${prefix}_instructions`}>Customer instructions</Label>
                <Textarea id={`${prefix}_instructions`} name={`${prefix}_instructions`} defaultValue={configured?.instructions ?? ""} rows={2} placeholder="For example: choose Send Money and include your order reference." />
              </div>
            </div>
          )
        })}
      </fieldset>

      <fieldset className="grid gap-5 border-t pt-6" disabled={pending}>
        <legend className="mb-4 text-sm font-semibold">Optional identity</legend>
        <div className="grid gap-5 sm:grid-cols-2">
          <div className="grid gap-2">
            <Label htmlFor="legal_name">Legal name</Label>
            <Input id="legal_name" name="legal_name" defaultValue={profile?.legal_name ?? ""} />
          </div>
          <div className="grid gap-2">
            <Label htmlFor="email">Business email</Label>
            <Input id="email" name="email" type="email" defaultValue={profile?.email ?? ""} />
            <FieldError messages={state.fieldErrors?.email} />
          </div>
          <div className="grid gap-2 sm:col-span-2">
            <Label htmlFor="logo_url">Logo URL</Label>
            <Input id="logo_url" name="logo_url" type="url" defaultValue={profile?.logo_url ?? ""} placeholder="https://…" />
            <FieldError messages={state.fieldErrors?.logo_url} />
          </div>
          <div className="grid gap-2 sm:col-span-2">
            <Label htmlFor="tax_identifier">Tax identifier</Label>
            <Input id="tax_identifier" name="tax_identifier" defaultValue={profile?.tax_identifier ?? ""} />
            <p className="text-xs leading-relaxed text-muted-foreground">
              Stored for future configuration. Documents remain commercial invoices and do not show a VAT breakdown.
            </p>
          </div>
          <div className="grid gap-2 sm:col-span-2">
            <Label htmlFor="trade_license_number">Trade licence number</Label>
            <Input id="trade_license_number" name="trade_license_number" defaultValue={profile?.trade_license_number ?? ""} maxLength={160} />
            <p className="text-xs leading-relaxed text-muted-foreground">Shown publicly when provided. This is distinct from TIN or BIN.</p>
          </div>
        </div>
      </fieldset>

      <div className="flex items-center justify-between gap-4 border-t pt-5">
        <p className="text-xs text-muted-foreground">Currency BDT · Timezone Asia/Dhaka</p>
        <Button type="submit" disabled={pending}>
          {pending ? "Saving…" : "Save business profile"}
        </Button>
      </div>
    </form>
  )
}
