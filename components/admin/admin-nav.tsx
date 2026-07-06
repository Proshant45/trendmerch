"use client"

import Link from "next/link"
import { usePathname } from "next/navigation"
import { LayoutDashboardIcon, UsersIcon, type LucideIcon } from "lucide-react"

import { cn } from "@/lib/utils"

export type AdminNavItem = {
  href: string
  label: string
  iconName: "dashboard" | "users"
}

const iconMap: Record<AdminNavItem["iconName"], LucideIcon> = {
  dashboard: LayoutDashboardIcon,
  users: UsersIcon,
}

export function AdminNav({ items }: { items: AdminNavItem[] }) {
  const pathname = usePathname()

  return (
    <nav className="grid gap-1">
      {items.map((item) => {
        const Icon = iconMap[item.iconName]
        const active =
          pathname === item.href ||
          (item.href !== "/admin" && pathname.startsWith(item.href))

        return (
          <Link
            key={item.href}
            href={item.href}
            className={cn(
              "flex h-9 items-center gap-2 rounded-md px-3 text-sm font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground",
              active && "bg-muted text-foreground"
            )}
          >
            {Icon && <Icon className="size-4" aria-hidden />}
            {item.label}
          </Link>
        )
      })}
    </nav>
  )
}

