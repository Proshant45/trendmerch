"use client"

import { RotateCcwIcon, SearchIcon } from "lucide-react"
import Link from "next/link"

import { Button } from "@/components/ui/button"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"

export type FilterField =
  | {
      type: "text"
      name: string
      label?: string
      placeholder?: string
      defaultValue?: string
      className?: string
      showIcon?: boolean
    }
  | {
      type: "select"
      name: string
      label?: string
      placeholder?: string // E.g. "All statuses" or "Fulfillment Status (All)"
      options: { value: string; label: string }[]
      defaultValue?: string
      className?: string
    }

export type FilterRowProps = {
  action?: string // Defaults to empty (current page)
  fields: FilterField[]
  resetUrl: string
  submitLabel?: string // Defaults to "Apply filters"
  className?: string
  hiddenFields?: Record<string, string>
}

const inputClassName =
  "h-11 rounded-lg border border-input bg-background px-3 py-1 text-sm outline-none transition-colors placeholder:text-muted-foreground focus-visible:border-brand-accent-ink focus-visible:ring-2 focus-visible:ring-brand-accent-ink/20 sm:h-8"

export function FilterRow({
  action = "",
  fields,
  resetUrl,
  submitLabel = "Apply filters",
  className = "",
  hiddenFields,
}: FilterRowProps) {
  // Check if any filter has a value set other than empty string
  const hasActiveFilters = fields.some(
    (f) => f.defaultValue !== undefined && f.defaultValue !== ""
  )

  return (
    <div className={`flex flex-col gap-4 rounded-xl bg-card p-4 ring-1 ring-foreground/10 ${className}`}>
      <form method="GET" action={action} className="grid w-full gap-3 sm:flex sm:flex-wrap sm:items-end">
        {Object.entries(hiddenFields ?? {}).map(([name, value]) => (
          <input key={name} type="hidden" name={name} value={value} />
        ))}
        {fields.map((field) => {
          const key = field.name

          return (
            <div key={key} className="flex min-w-[120px] flex-col gap-1.5 text-sm">
              {field.label && (
                <label htmlFor={`filter-${field.name}`} className="text-xs font-semibold text-foreground/80">
                  {field.label}
                </label>
              )}
              {field.type === "text" ? (
                <div className="relative flex items-center">
                  {field.showIcon !== false && (
                    <SearchIcon className="absolute left-2.5 h-3.5 w-3.5 text-muted-foreground pointer-events-none" />
                  )}
                  <input
                    id={`filter-${field.name}`}
                    type="text"
                    name={field.name}
                    defaultValue={field.defaultValue ?? ""}
                    placeholder={field.placeholder}
                    aria-label={field.label ? undefined : (field.placeholder || field.name)}
                    className={`${inputClassName} ${
                      field.showIcon !== false ? "pl-8" : ""
                    } ${field.className ?? "w-full sm:w-60"}`}
                  />
                </div>
              ) : (
                (() => {
                  const selectItems = [
                    ...(field.placeholder ? [{ value: "", label: field.placeholder }] : []),
                    ...field.options,
                  ]

                  return (
                    <Select
                      key={`${field.name}-${field.defaultValue ?? ""}`}
                      name={field.name}
                      id={`filter-${field.name}`}
                      defaultValue={field.defaultValue ?? ""}
                      items={selectItems}
                    >
                      <SelectTrigger
                        aria-label={field.label ? undefined : (field.placeholder || field.name)}
                        className={`h-11 w-full min-w-[160px] sm:h-8 sm:w-fit ${field.className ?? ""}`}
                      >
                        <SelectValue placeholder={field.placeholder} />
                      </SelectTrigger>
                      <SelectContent align="start">
                        {field.placeholder && (
                          <SelectItem value="">
                            {field.placeholder}
                          </SelectItem>
                        )}
                        {field.options.map((opt) => (
                          <SelectItem key={opt.value} value={opt.value}>
                            {opt.label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  )
                })()
              )}
            </div>
          )
        })}

        <div className="flex items-center gap-2">
          <Button type="submit" size="sm" className="h-11 flex-1 font-semibold sm:h-8 sm:flex-none">
            {submitLabel}
          </Button>

          {hasActiveFilters && (
            <Button
              variant="ghost"
              size="sm"
              className="h-11 px-3 font-medium text-muted-foreground hover:text-foreground sm:h-8"
              render={<Link href={resetUrl} />}
            >
              <RotateCcwIcon className="size-4 mr-1.5" />
              Reset
            </Button>
          )}
        </div>
      </form>
    </div>
  )
}
