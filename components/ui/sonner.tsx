"use client"

import { Toaster as Sonner, type ToasterProps } from "sonner"
import { CircleCheckIcon, InfoIcon, TriangleAlertIcon, OctagonXIcon, Loader2Icon } from "lucide-react"

const Toaster = ({ ...props }: ToasterProps) => {
  return (
    <Sonner
      theme="light"
      className="toaster group"
      icons={{
        success: (
          <CircleCheckIcon className="size-4 text-success" />
        ),
        info: (
          <InfoIcon className="size-4 text-muted-foreground" />
        ),
        warning: (
          <TriangleAlertIcon className="size-4 text-amber-600" />
        ),
        error: (
          <OctagonXIcon className="size-4 text-destructive" />
        ),
        loading: (
          <Loader2Icon className="size-4 animate-spin text-brand-accent" />
        ),
      }}
      toastOptions={{
        classNames: {
          toast:
            "group toast group-[.toaster]:bg-card group-[.toaster]:text-foreground group-[.toaster]:border-border group-[.toaster]:shadow-[0_2px_8px_rgba(0,0,0,0.06)] group-[.toaster]:rounded-xl font-sans border p-4 flex items-start gap-3",
          title: "text-xs font-black uppercase tracking-wider text-foreground",
          description: "group-[.toast]:text-muted-foreground text-[10px] font-bold mt-1 block uppercase tracking-wider",
          actionButton:
            "group-[.toast]:bg-brand-accent group-[.toast]:text-white group-[.toast]:hover:bg-brand-accent-hover",
          cancelButton:
            "group-[.toast]:bg-secondary group-[.toast]:text-foreground",
          success: "group-[.toaster]:border-success/30 group-[.toaster]:bg-success/[0.04]",
          error: "group-[.toaster]:border-destructive/30 group-[.toaster]:bg-destructive/[0.04]",
        },
      }}
      {...props}
    />
  )
}

export { Toaster }