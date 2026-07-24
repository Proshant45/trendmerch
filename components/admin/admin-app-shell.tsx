"use client"

import { useMemo, useState } from "react"
import Image from "next/image"
import {
  LogOutIcon,
  MenuIcon,
  PanelLeftCloseIcon,
  PanelLeftOpenIcon,
} from "lucide-react"

import {
  AdminNav,
  type AdminNavSection,
} from "@/components/admin/admin-nav"
import { Button } from "@/components/ui/button"
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import type { AdminUser } from "@/lib/domain/users"
import { cn } from "@/lib/utils"

type LogoutAction = () => Promise<void>

function initials(name: string) {
  return name
    .split(" ")
    .map((part) => part.at(0))
    .join("")
    .slice(0, 2)
    .toUpperCase()
}

function SidebarBrand({ collapsed = false }: { collapsed?: boolean }) {
  return (
    <div
      className={cn(
        "flex h-16 items-center border-b px-4",
        collapsed && "justify-center px-0"
      )}
    >
      {collapsed ? (
        <Image
          src="/brand/trendmerch-mark.svg"
          alt="TrendMerch"
          width={32}
          height={32}
          priority
        />
      ) : (
        <Image
          src="/brand/trendmerch-logo.svg"
          alt="TrendMerch"
          width={169}
          height={40}
          priority
        />
      )}
    </div>
  )
}

function SidebarFooter({
  collapsed = false,
  logoutAction,
  user,
}: {
  collapsed?: boolean
  logoutAction: LogoutAction
  user: AdminUser
}) {
  return (
    <div className="border-t p-3">
      <div
        className={cn(
          "flex items-center gap-3 rounded-md bg-muted/60 p-2",
          collapsed && "justify-center bg-transparent p-0"
        )}
      >
        <div
          className="flex size-9 shrink-0 items-center justify-center rounded-md bg-secondary text-xs font-bold text-foreground border border-border/60"
          title={user.name}
        >
          {initials(user.name)}
        </div>
        {!collapsed && (
          <div className="min-w-0 flex-1">
            <p className="truncate text-sm font-medium">{user.name}</p>
            <p className="truncate text-xs text-muted-foreground">
              {user.email}
            </p>
          </div>
        )}
      </div>
      {!collapsed && (
        <form action={logoutAction} className="mt-3">
          <Button type="submit" variant="outline" size="sm" className="w-full">
            <LogOutIcon aria-hidden />
            Sign out
          </Button>
        </form>
      )}
    </div>
  )
}

function SidebarBody({
  collapsed = false,
  logoutAction,
  navSections,
  onNavigate,
  user,
}: {
  collapsed?: boolean
  logoutAction: LogoutAction
  navSections: AdminNavSection[]
  onNavigate?: () => void
  user: AdminUser
}) {
  return (
    <div className="flex h-full min-h-0 flex-col bg-background">
      <SidebarBrand collapsed={collapsed} />
      <div className="min-h-0 flex-1 overflow-y-auto px-3 py-4">
        <AdminNav
          collapsed={collapsed}
          onNavigate={onNavigate}
          sections={navSections}
        />
      </div>
      <SidebarFooter
        collapsed={collapsed}
        logoutAction={logoutAction}
        user={user}
      />
    </div>
  )
}

function Topbar({
  collapsed,
  onMobileOpen,
  onToggleSidebar,
}: {
  collapsed: boolean
  onMobileOpen: () => void
  onToggleSidebar: () => void
}) {
  const SidebarToggleIcon = collapsed ? PanelLeftOpenIcon : PanelLeftCloseIcon

  return (
    <header className="sticky top-0 z-20 flex h-16 items-center border-b bg-background/90 backdrop-blur supports-[backdrop-filter]:bg-background/75">
      <div className="flex h-full min-w-0 flex-1 items-center gap-3 px-4 sm:px-6">
        <Button
          variant="ghost"
          size="icon-lg"
          className="lg:hidden"
          onClick={onMobileOpen}
          aria-label="Open navigation"
        >
          <MenuIcon aria-hidden />
        </Button>
        <Button
          variant="ghost"
          size="icon-lg"
          className="hidden lg:inline-flex"
          onClick={onToggleSidebar}
          aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
        >
          <SidebarToggleIcon aria-hidden />
        </Button>
        <Image
          src="/brand/trendmerch-logo.svg"
          alt="TrendMerch"
          width={152}
          height={36}
          className="lg:hidden"
          priority
        />
      </div>
    </header>
  )
}

export function AdminAppShell({
  children,
  logoutAction,
  navSections,
  user,
}: {
  children: React.ReactNode
  logoutAction: LogoutAction
  navSections: AdminNavSection[]
  user: AdminUser
}) {
  const [collapsed, setCollapsed] = useState(false)
  const [mobileOpen, setMobileOpen] = useState(false)
  const sidebarWidth = collapsed ? "lg:pl-[76px]" : "lg:pl-72"
  const sidebarClassName = collapsed ? "w-[76px]" : "w-72"

  const filteredNavSections = useMemo(
    () =>
      navSections
        .map((section) => ({
          ...section,
          items: section.items.filter(
            (item) => item.href !== "/admin/users" || user.role === "admin"
          ),
        }))
        .filter((section) => section.items.length > 0),
    [navSections, user.role]
  )

  return (
    <div className="min-h-svh bg-muted/15 text-foreground">
      <aside
        className={cn(
          "fixed inset-y-0 left-0 z-30 hidden border-r bg-background transition-[width] duration-200 ease-out lg:flex lg:flex-col",
          sidebarClassName
        )}
      >
        <SidebarBody
          collapsed={collapsed}
          logoutAction={logoutAction}
          navSections={filteredNavSections}
          user={user}
        />
      </aside>

      <Sheet open={mobileOpen} onOpenChange={setMobileOpen}>
        <SheetContent
          side="left"
          className="w-[19rem] max-w-[88vw] gap-0 p-0"
          showCloseButton={false}
        >
          <SheetHeader className="sr-only">
            <SheetTitle>Navigation</SheetTitle>
            <SheetDescription>TrendMerch admin navigation</SheetDescription>
          </SheetHeader>
          <SidebarBody
            logoutAction={logoutAction}
            navSections={filteredNavSections}
            onNavigate={() => setMobileOpen(false)}
            user={user}
          />
        </SheetContent>
      </Sheet>

      <div
        className={cn(
          "min-w-0 transition-[padding-left] duration-200 ease-out",
          sidebarWidth
        )}
      >
        <Topbar
          collapsed={collapsed}
          onMobileOpen={() => setMobileOpen(true)}
          onToggleSidebar={() => setCollapsed((value) => !value)}
        />
        <main className="min-h-[calc(100svh-4rem)]">{children}</main>
      </div>
    </div>
  )
}
