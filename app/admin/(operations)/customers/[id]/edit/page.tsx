import { notFound } from "next/navigation"
import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { CustomerEditForm } from "@/features/customers/components/customer-edit-form"
import { ApiError } from "@/lib/api/client"
import { getCustomer } from "@/lib/api/admin"
import { requireAdminToken } from "@/lib/auth/session"

type EditCustomerPageProps = {
  params: Promise<{ id: string }>
}

export default async function EditAdminCustomerPage({ params }: EditCustomerPageProps) {
  const { id } = await params
  const token = await requireAdminToken()
  let customer

  try {
    customer = await getCustomer(token, id)
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      notFound()
    }
    throw error
  }

  return (
    <>
      <PageHeader
        title="Edit customer"
        description="Update customer preferences, addresses, and staff observations."
        actions={
          <Button variant="outline" render={<Link href="/admin/customers" />}>
            Back to customers
          </Button>
        }
      />
      <div className="p-4 sm:p-6">
        <CustomerEditForm customer={customer} />
      </div>
    </>
  )
}
