import {
  LogOutIcon,
} from "lucide-react"
import Image from "next/image"

import {
  AdminNav,
  type AdminNavItem,
} from "@/components/admin/admin-nav"
import { Button } from "@/components/ui/button"
import { logoutAdminAction } from "@/features/auth/actions/admin-session"
import { requireAdminUser } from "@/lib/auth/session"

const baseNavItems: AdminNavItem[] = [
  {
    href: "/admin",
    label: "Dashboard",
    iconName: "dashboard",
  },
  {
    href: "/admin/users",
    label: "Users",
    iconName: "users",
  },
]

export default async function AdminOperationsLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const user = await requireAdminUser()
  const navItems = baseNavItems.filter(
    (item) => item.href !== "/admin/users" || user.role === "admin"
  )

  return (
    <div className="min-h-svh bg-muted/30 text-foreground">
      <aside className="fixed inset-y-0 left-0 hidden w-64 border-r bg-background lg:flex lg:flex-col">
        <div className="flex h-16 items-center border-b px-5">
          <Image
            src="/logo.svg"
            alt="TrendMerch"
            width={160}
            height={60}
            priority
          />
        </div>
        <div className="flex-1 px-3 py-4">
          <AdminNav items={navItems} />
        </div>
        <div className="border-t p-4">
          <div className="mb-3 grid gap-0.5">
            <p className="text-sm font-medium">{user.name}</p>
            <p className="text-xs text-muted-foreground">{user.email}</p>
          </div>
          <form action={logoutAdminAction}>
            <Button type="submit" variant="outline" size="sm" className="w-full">
              <LogOutIcon aria-hidden />
              Sign out
            </Button>
          </form>
        </div>
      </aside>

      <div className="lg:pl-64">
        <header className="sticky top-0 z-20 flex min-h-14 items-center justify-between border-b bg-background/95 px-4 backdrop-blur lg:hidden">
          <Image src="/logo.svg" alt="TrendMerch" width={132} height={50} />
          <form action={logoutAdminAction}>
            <Button type="submit" variant="outline" size="sm">
              <LogOutIcon aria-hidden />
              Sign out
            </Button>
          </form>
        </header>
        <div className="border-b bg-background px-4 py-2 lg:hidden">
          <AdminNav items={navItems} />
        </div>
        <main>{children}</main>
      </div>
    </div>
  )
}
