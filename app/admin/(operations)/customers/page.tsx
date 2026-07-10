import {
  PencilIcon,
  RotateCcwIcon,
  UserXIcon,
  SearchIcon,
} from "lucide-react"
import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { deleteCustomerAction } from "@/features/customers/actions/customer-actions"
import { listCustomers } from "@/lib/api/admin"
import { requireAdminToken } from "@/lib/auth/session"
import { formatDateTime } from "@/lib/format/date"

type CustomersPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>
}

function firstParam(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

const inputClassName =
  "h-8 rounded-lg border border-input bg-background px-3 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 w-full sm:w-64"

export default async function AdminCustomersPage({
  searchParams,
}: CustomersPageProps) {
  const params = await searchParams
  const search = firstParam(params.search) || ""
  const pageStr = firstParam(params.page) || "1"
  const page = parseInt(pageStr, 10) || 1

  const token = await requireAdminToken()
  const { customers } = await listCustomers(token, {
    search,
    page,
    limit: 20,
  })

  return (
    <>
      <PageHeader
        title="Customers"
        description="View and update registered customer profiles, defaults, and transaction history."
      />

      <div className="grid gap-4 p-4 sm:p-6">
        <form className="flex flex-wrap items-end gap-3" action="/admin/customers">
          <div className="relative flex items-center">
            <SearchIcon className="absolute left-2.5 h-4 w-4 text-muted-foreground pointer-events-none" />
            <input
              type="text"
              name="search"
              placeholder="Search customers..."
              defaultValue={search}
              className={`${inputClassName} pl-9`}
            />
          </div>
          <Button type="submit">Search</Button>
          <Button variant="ghost" render={<Link href="/admin/customers" />}>
            <RotateCcwIcon aria-hidden />
            Reset
          </Button>
        </form>

        <div className="overflow-hidden rounded-xl border border-border/60 shadow-sm bg-card">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Customer</TableHead>
                <TableHead>Phone</TableHead>
                <TableHead>Email</TableHead>
                <TableHead>Location</TableHead>
                <TableHead className="text-center">Orders (Success/Fail)</TableHead>
                <TableHead>Joined</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {customers.map((cust) => (
                <TableRow key={cust.id}>
                  <TableCell className="font-bold">{cust.name || "N/A"}</TableCell>
                  <TableCell className="font-mono">{cust.phone_normalized}</TableCell>
                  <TableCell>{cust.email || "N/A"}</TableCell>
                  <TableCell>
                    {cust.default_district ? (
                      <span className="uppercase">
                        {cust.default_area ? `${cust.default_area}, ` : ""}{cust.default_district}
                      </span>
                    ) : (
                      <span className="text-muted-foreground">Not set</span>
                    )}
                  </TableCell>
                  <TableCell className="text-center font-mono font-medium">
                    <span className="text-emerald-600">{cust.successful_order_count}</span>
                    <span className="text-muted-foreground mx-1">/</span>
                    <span className="text-red-600">{cust.failed_delivery_count}</span>
                  </TableCell>
                  <TableCell>{formatDateTime(cust.created_at)}</TableCell>
                  <TableCell>
                    <div className="flex justify-end gap-2">
                      <Button
                        variant="outline"
                        size="sm"
                        render={<Link href={`/admin/customers/${cust.id}/edit`} />}
                      >
                        <PencilIcon aria-hidden />
                        Edit
                      </Button>
                      <form action={deleteCustomerAction.bind(null, cust.id)}>
                        <Button
                          type="submit"
                          variant="destructive"
                          size="sm"
                        >
                          <UserXIcon aria-hidden />
                          Delete
                        </Button>
                      </form>
                    </div>
                  </TableCell>
                </TableRow>
              ))}

              {customers.length === 0 && (
                <TableRow>
                  <TableCell
                    colSpan={7}
                    className="h-24 text-center text-muted-foreground"
                  >
                    No customers match the current search.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </div>
      </div>
    </>
  )
}
