"use client"

import Link from "next/link"
import { usePathname } from "next/navigation"
import {
  BoxesIcon,
  ClipboardListIcon,
  FactoryIcon,
  Layers3Icon,
  LayoutDashboardIcon,
  MessageSquareIcon,
  ImagesIcon,
  PackageIcon,
  WarehouseIcon,
  PackagePlusIcon,
  ShapesIcon,
  Settings2Icon,
  TagsIcon,
  TruckIcon,
  UsersIcon,
  WalletCardsIcon,
  type LucideIcon,
} from "lucide-react"

import { cn } from "@/lib/utils"

export type AdminNavItem = {
  href: string
  label: string
  iconName:
    | "bulkRequests"
    | "categories"
    | "customRequests"
    | "coupons"
    | "dashboard"
    | "deliveries"
    | "drops"
    | "orders"
    | "payments"
    | "refunds"
    | "production"
    | "products"
    | "users"
    | "variants"
    | "reviews"
    | "inventory"
    | "homepage"
    | "settings"
    | "notices"
  disabled?: boolean
}

export type AdminNavSection = {
  title: string
  items: AdminNavItem[]
}

const iconMap: Record<AdminNavItem["iconName"], LucideIcon> = {
  bulkRequests: BoxesIcon,
  categories: TagsIcon,
  customRequests: PackagePlusIcon,
  coupons: TagsIcon,
  dashboard: LayoutDashboardIcon,
  deliveries: TruckIcon,
  drops: Layers3Icon,
  orders: ClipboardListIcon,
  payments: WalletCardsIcon,
  refunds: WalletCardsIcon,
  production: FactoryIcon,
  products: ShapesIcon,
  users: UsersIcon,
  variants: PackageIcon,
  reviews: MessageSquareIcon,
  inventory: WarehouseIcon,
  homepage: ImagesIcon,
  settings: Settings2Icon,
  notices: MessageSquareIcon,
}

export function AdminNav({
  collapsed = false,
  onNavigate,
  sections,
}: {
  collapsed?: boolean
  onNavigate?: () => void
  sections: AdminNavSection[]
}) {
  const pathname = usePathname()

  return (
    <nav className="grid gap-4" aria-label="Admin navigation">
      {sections.map((section) => (
        <div key={section.title} className="grid gap-1">
          <p
            className={cn(
              "px-3 text-[10px] font-black uppercase tracking-wider text-muted-foreground/80",
              collapsed && "sr-only"
            )}
          >
            {section.title}
          </p>
          <div className="grid gap-1">
            {section.items.map((item) => {
              const Icon = iconMap[item.iconName]
              const active =
                pathname === item.href ||
                (item.href !== "/admin" && pathname.startsWith(item.href))
              const className = cn(
                "group relative flex h-10 items-center gap-3 rounded-md px-3 text-sm font-medium text-muted-foreground transition-colors",
                "hover:bg-muted/75 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none",
                collapsed && "justify-center px-0",
                active &&
                  "bg-muted text-foreground hover:bg-muted hover:text-foreground font-semibold",
                item.disabled &&
                  "pointer-events-none text-muted-foreground/45 hover:bg-transparent hover:text-muted-foreground/45"
              )

              const children = (
                <>
                  <Icon className="size-4 shrink-0" aria-hidden />
                  <span className={cn("truncate", collapsed && "sr-only")}>
                    {item.label}
                  </span>
                  {active && (
                    <span
                      className={cn(
                        "absolute inset-y-2.5 left-0 w-0.5 rounded-r bg-orange-500",
                        collapsed && "left-1"
                      )}
                      aria-hidden
                    />
                  )}
                </>
              )

              if (item.disabled) {
                return (
                  <span
                    key={item.href}
                    aria-disabled="true"
                    className={className}
                    title={item.label}
                  >
                    {children}
                  </span>
                )
              }

              return (
                <Link
                  key={item.href}
                  href={item.href}
                  aria-current={active ? "page" : undefined}
                  className={className}
                  title={item.label}
                  onClick={onNavigate}
                >
                  {children}
                </Link>
              )
            })}
          </div>
        </div>
      ))}
    </nav>
  )
}
