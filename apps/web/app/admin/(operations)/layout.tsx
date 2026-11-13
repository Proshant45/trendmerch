import { Inter } from "next/font/google"
import { AdminAppShell } from "@/components/admin/admin-app-shell"
import type { AdminNavSection } from "@/components/admin/admin-nav"
import { logoutAdminAction } from "@/features/auth/actions/admin-session"
import { requireAdminUser } from "@/lib/auth/session"

const inter = Inter({
  subsets: ["latin"],
  variable: "--font-sans",
})

const navSections: AdminNavSection[] = [
  {
    title: "Workspace",
    items: [
      {
        href: "/admin",
        label: "Dashboard",
        iconName: "dashboard",
      },
      {
        href: "/admin/orders",
        label: "Orders",
        iconName: "orders",
      },
      {
        href: "/admin/preorders",
        label: "Preorders",
        iconName: "drops",
      },
      {
        href: "/admin/reviews",
        label: "Reviews",
        iconName: "reviews",
      },
      {
        href: "/admin/payments",
        label: "Payments",
        iconName: "payments",
      },
      {
        href: "/admin/refunds",
        label: "Refunds",
        iconName: "refunds",
      },
      {
        href: "/admin/coupons",
        label: "Coupons",
        iconName: "coupons",
      },
      {
        href: "/admin/deliveries",
        label: "Deliveries",
        iconName: "deliveries",
      },
    ],
  },
  {
    title: "Storefront",
    items: [
      { href: "/admin/homepage", label: "Homepage", iconName: "homepage" },
      { href: "/admin/announcements", label: "Announcements", iconName: "settings" },
    ],
  },
  {
    title: "Marketing",
    items: [
      { href: "/admin/subscribers", label: "Email subscriptions", iconName: "notices" },
    ],
  },
  {
    title: "Catalog",
    items: [
      {
        href: "/admin/categories",
        label: "Categories",
        iconName: "categories",
      },
      {
        href: "/admin/products",
        label: "Products",
        iconName: "products",
      },
      {
        href: "/admin/variants",
        label: "Variants",
        iconName: "variants",
      },
      {
        href: "/admin/inventory",
        label: "Inventory",
        iconName: "inventory",
      },
      {
        href: "/admin/drops",
        label: "Drops",
        iconName: "drops",
      },
    ],
  },
  {
    title: "Requests",
    items: [
      {
        href: "/admin/custom-requests",
        label: "Custom requests",
        iconName: "customRequests",
        disabled: true,
      },
      {
        href: "/admin/bulk-requests",
        label: "Bulk requests",
        iconName: "bulkRequests",
        disabled: true,
      },
      {
        href: "/admin/production-batches",
        label: "Production",
        iconName: "production",
      },
      {
        href: "/admin/customer-notices",
        label: "Customer notices",
        iconName: "notices",
      },
      { href: "/admin/support", label: "Support", iconName: "notices" },
    ],
  },
  {
    title: "Admin",
    items: [
      {
        href: "/admin/users",
        label: "Users",
        iconName: "users",
      },
      {
        href: "/admin/customers",
        label: "Customers",
        iconName: "users",
      },
      {
        href: "/admin/settings/business",
        label: "Business profile",
        iconName: "settings",
      },
    ],
  },
]

export default async function AdminOperationsLayout({
  children,
  modal,
}: {
  children: React.ReactNode
  modal: React.ReactNode
}) {
  const user = await requireAdminUser()
  const permissions = new Set(user.permissions ?? [])
  const requiredPermission: Record<string, string> = {
    "/admin/categories": "catalog.manage",
    "/admin/products": "catalog.manage",
    "/admin/variants": "catalog.manage",
    "/admin/inventory": "inventory.adjust",
    "/admin/drops": "drops.manage",
    "/admin/preorders": "orders.manage",
    "/admin/orders": "orders.manage",
    "/admin/payments": "payments.manage",
    "/admin/refunds": "refunds.manage",
    "/admin/coupons": "promotions.manage",
    "/admin/homepage": "promotions.manage",
    "/admin/production-batches": "drops.production.manage",
    "/admin/customer-notices": "orders.manage",
    "/admin/support": "support.manage",
    "/admin/announcements": "promotions.manage",
    "/admin/subscribers": "subscribers.manage",
  }
  const visibleNavSections = navSections.map((section) => ({
    ...section,
    items: section.items.filter(
      (item) =>
        (!requiredPermission[item.href] || permissions.has(requiredPermission[item.href])) &&
        (user.role === "admin" || item.href !== "/admin/settings/business"),
    ),
  }))

  return (
    <div className={`${inter.variable} font-sans`}>
      <AdminAppShell
        logoutAction={logoutAdminAction}
        navSections={visibleNavSections}
        user={user}
      >
        {children}
        {modal}
      </AdminAppShell>
    </div>
  )
}
