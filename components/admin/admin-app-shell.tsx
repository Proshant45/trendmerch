"use client"

import { useMemo, useState } from "react"
import Image from "next/image"
import {
  BellIcon,
  ChevronDownIcon,
  InboxIcon,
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
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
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

function NotificationMenu() {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant="ghost"
            size="icon-lg"
            className="relative rounded-md"
            aria-label="Notifications"
          />
        }
      >
        <BellIcon aria-hidden />
        <span
          className="absolute top-2 right-2 size-2 rounded-full bg-orange-500 ring-2 ring-background"
          aria-hidden
        />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-80 p-2">
        <DropdownMenuLabel className="flex items-center justify-between px-2 py-2">
          <span className="text-sm text-foreground">Notifications</span>
          <span className="text-xs font-normal text-muted-foreground">
            In app
          </span>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <div className="flex items-start gap-3 rounded-md px-2 py-3">
          <div className="flex size-8 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
            <InboxIcon className="size-4" aria-hidden />
          </div>
          <div className="grid gap-0.5">
            <p className="text-sm font-medium">No new notifications</p>
            <p className="text-xs text-muted-foreground">
              Operational alerts will appear here.
            </p>
          </div>
        </div>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

function UserMenu({
  logoutAction,
  user,
}: {
  logoutAction: LogoutAction
  user: AdminUser
}) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant="ghost"
            className="h-9 gap-2 rounded-md px-2"
            aria-label="User menu"
          />
        }
      >
        <span className="flex size-7 items-center justify-center rounded-md bg-secondary text-[0.7rem] font-bold text-foreground border border-border/60">
          {initials(user.name)}
        </span>
        <span className="hidden max-w-28 truncate text-sm font-medium sm:block">
          {user.name}
        </span>
        <ChevronDownIcon className="size-3.5 text-muted-foreground" />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-60 p-2">
        <DropdownMenuLabel className="grid gap-0.5 px-2 py-2">
          <span className="truncate text-sm text-foreground">{user.name}</span>
          <span className="truncate text-xs font-normal text-muted-foreground">
            {user.email}
          </span>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <form action={logoutAction}>
          <Button
            type="submit"
            variant="ghost"
            size="sm"
            className="w-full justify-start text-muted-foreground"
          >
            <LogOutIcon aria-hidden />
            Sign out
          </Button>
        </form>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

function Topbar({
  collapsed,
  onMobileOpen,
  onToggleSidebar,
  logoutAction,
  user,
}: {
  collapsed: boolean
  onMobileOpen: () => void
  onToggleSidebar: () => void
  logoutAction: LogoutAction
  user: AdminUser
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
        <div className="ml-auto flex items-center gap-1.5">
          <NotificationMenu />
          <UserMenu logoutAction={logoutAction} user={user} />
        </div>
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
          logoutAction={logoutAction}
          onMobileOpen={() => setMobileOpen(true)}
          onToggleSidebar={() => setCollapsed((value) => !value)}
          user={user}
        />
        <main className="min-h-[calc(100svh-4rem)]">{children}</main>
      </div>
    </div>
  )
}
