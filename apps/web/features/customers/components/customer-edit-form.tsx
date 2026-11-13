"use client"

import { Loader2Icon, SaveIcon } from "lucide-react"
import * as React from "react"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { updateCustomerAction } from "@/features/customers/actions/customer-actions"
import type { CustomerProfile } from "@/lib/domain/orders"

interface CustomerEditFormProps {
  customer: CustomerProfile
}

export function CustomerEditForm({ customer }: CustomerEditFormProps) {
  const [state, formAction, isPending] = React.useActionState(
    updateCustomerAction.bind(null, customer.id),
    {}
  )

  return (
    <div className="grid gap-6 md:grid-cols-3">
      {/* Profile Form Card */}
      <form action={formAction} noValidate className="md:col-span-2">
        <Card>
          <CardHeader>
            <CardTitle>Edit Profile Details</CardTitle>
            <CardDescription>Update customer profile information and default preferences.</CardDescription>
          </CardHeader>
          <CardContent className="grid gap-5">
            <FieldGroup>
              {/* Phone (Immutable) */}
              <Field>
                <FieldLabel>Verified Mobile Contact</FieldLabel>
                <Input
                  disabled
                  value={customer.phone_normalized}
                  className="bg-zinc-550/30 cursor-not-allowed font-mono"
                />
              </Field>

              {/* Name */}
              <Field data-invalid={Boolean(state.fieldErrors?.name)}>
                <FieldLabel htmlFor="customer-name">Full Name</FieldLabel>
                <Input
                  id="customer-name"
                  name="name"
                  type="text"
                  placeholder="E.g. Proshanta"
                  defaultValue={customer.name || ""}
                  disabled={isPending}
                />
                <FieldError
                  errors={state.fieldErrors?.name?.map((message) => ({ message }))}
                />
              </Field>

              {/* Email */}
              <Field data-invalid={Boolean(state.fieldErrors?.email)}>
                <FieldLabel htmlFor="customer-email">Email Address</FieldLabel>
                <Input
                  id="customer-email"
                  name="email"
                  type="email"
                  placeholder="E.g. proshanta@example.com"
                  defaultValue={customer.email || ""}
                  disabled={isPending}
                />
                <FieldError
                  errors={state.fieldErrors?.email?.map((message) => ({ message }))}
                />
              </Field>

              {/* Location details */}
              <div className="grid grid-cols-2 gap-4">
                <Field data-invalid={Boolean(state.fieldErrors?.default_district)}>
                  <FieldLabel htmlFor="customer-district">Default District</FieldLabel>
                  <Input
                    id="customer-district"
                    name="default_district"
                    type="text"
                    placeholder="E.g. Dhaka"
                    defaultValue={customer.default_district || ""}
                    disabled={isPending}
                  />
                  <FieldError
                    errors={state.fieldErrors?.default_district?.map((message) => ({ message }))}
                  />
                </Field>

                <Field data-invalid={Boolean(state.fieldErrors?.default_area)}>
                  <FieldLabel htmlFor="customer-area">Default Area / Thana</FieldLabel>
                  <Input
                    id="customer-area"
                    name="default_area"
                    type="text"
                    placeholder="E.g. Mirpur"
                    defaultValue={customer.default_area || ""}
                    disabled={isPending}
                  />
                  <FieldError
                    errors={state.fieldErrors?.default_area?.map((message) => ({ message }))}
                  />
                </Field>
              </div>

              {/* Address */}
              <Field data-invalid={Boolean(state.fieldErrors?.default_address)}>
                <FieldLabel htmlFor="customer-address">Default Delivery Address</FieldLabel>
                <Textarea
                  id="customer-address"
                  name="default_address"
                  rows={3}
                  placeholder="Detailed street address..."
                  defaultValue={customer.default_address || ""}
                  disabled={isPending}
                />
                <FieldError
                  errors={state.fieldErrors?.default_address?.map((message) => ({ message }))}
                />
              </Field>

              {/* Notes */}
              <Field data-invalid={Boolean(state.fieldErrors?.notes)}>
                <FieldLabel htmlFor="customer-notes">Staff Operator Notes</FieldLabel>
                <Textarea
                  id="customer-notes"
                  name="notes"
                  rows={3}
                  placeholder="Operational notes, internal observations..."
                  defaultValue={customer.notes || ""}
                  disabled={isPending}
                />
                <FieldError
                  errors={state.fieldErrors?.notes?.map((message) => ({ message }))}
                />
              </Field>
            </FieldGroup>

            {state.message && (
              <p
                className="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900"
                role="status"
              >
                {state.message}
              </p>
            )}

            <Button type="submit" size="lg" disabled={isPending} className="w-full sm:w-auto">
              {isPending && <Loader2Icon className="animate-spin" />}
              <SaveIcon aria-hidden />
              Save changes
            </Button>
          </CardContent>
        </Card>
      </form>

      {/* Overview Analytics Card */}
      <div className="space-y-6">
        <Card>
          <CardHeader>
            <CardTitle>Delivery Analytics</CardTitle>
            <CardDescription>Courier success logs for this customer record.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div>
              <span className="text-xs font-semibold text-muted-foreground block uppercase tracking-wider">
                Successful Orders
              </span>
              <span className="text-xl font-bold font-mono text-emerald-600">
                {customer.successful_order_count}
              </span>
            </div>

            <div>
              <span className="text-xs font-semibold text-muted-foreground block uppercase tracking-wider">
                Failed Deliveries
              </span>
              <span className="text-xl font-bold font-mono text-red-600">
                {customer.failed_delivery_count}
              </span>
            </div>

            <div>
              <span className="text-xs font-semibold text-muted-foreground block uppercase tracking-wider">
                Customer Joined
              </span>
              <span className="text-xs font-semibold text-foreground">
                {new Date(customer.created_at).toLocaleDateString()} at {new Date(customer.created_at).toLocaleTimeString()}
              </span>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
