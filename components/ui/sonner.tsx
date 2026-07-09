"use client"

import { useTheme } from "next-themes"
import { Toaster as Sonner, type ToasterProps } from "sonner"
import { CircleCheckIcon, InfoIcon, TriangleAlertIcon, OctagonXIcon, Loader2Icon } from "lucide-react"

const Toaster = ({ ...props }: ToasterProps) => {
  const { theme = "system" } = useTheme()

  return (
    <Sonner
      theme={theme as ToasterProps["theme"]}
      className="toaster group"
      icons={{
        success: (
          <CircleCheckIcon className="size-4 text-[#8aff00]" />
        ),
        info: (
          <InfoIcon className="size-4 text-zinc-400" />
        ),
        warning: (
          <TriangleAlertIcon className="size-4 text-amber-500" />
        ),
        error: (
          <OctagonXIcon className="size-4 text-red-500" />
        ),
        loading: (
          <Loader2Icon className="size-4 animate-spin text-[#8aff00]" />
        ),
      }}
      toastOptions={{
        classNames: {
          toast:
            "group toast group-[.toaster]:bg-[#09090b]/95 group-[.toaster]:text-white group-[.toaster]:border-white/10 group-[.toaster]:shadow-[0_20px_50px_rgba(0,0,0,0.5)] group-[.toaster]:rounded-xl font-sans border p-4 flex items-start gap-3 backdrop-blur-md",
          title: "text-xs font-black uppercase tracking-wider text-white",
          description: "group-[.toast]:text-zinc-500 text-[10px] font-bold mt-1 block uppercase tracking-wider",
          actionButton:
            "group-[.toast]:bg-zinc-100 group-[.toast]:text-zinc-900",
          cancelButton:
            "group-[.toast]:bg-zinc-800 group-[.toast]:text-zinc-400",
          success: "group-[.toaster]:border-[#8aff00]/30 group-[.toaster]:bg-[#0d1404]/95 group-[.toaster]:shadow-[0_0_25px_rgba(138,255,0,0.06)]",
          error: "group-[.toaster]:border-red-500/20 group-[.toaster]:bg-[#140404]/95 group-[.toaster]:shadow-[0_0_25px_rgba(239,68,68,0.06)]",
        },
      }}
      {...props}
    />
  )
}

export { Toaster }
