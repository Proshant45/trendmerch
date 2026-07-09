import Link from "next/link"
import { ChevronLeftIcon } from "lucide-react"

import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { createDropAction } from "@/features/drops/actions/drops-actions"
import { DropForm } from "@/features/drops/components/drop-form"

export default async function NewDropPage() {
  return (
    <>
      <PageHeader
        title="New Preorder Drop"
        description="Create a new preorder drop campaign. You can attach products to the drop after creating it."
        actions={
          <Button variant="outline" render={<Link href="/admin/drops" />}>
            <ChevronLeftIcon aria-hidden />
            Back to drops
          </Button>
        }
      />

      <div className="mx-auto max-w-3xl p-4 sm:p-6 w-full">
        <Card className="rounded-md">
          <CardContent className="pt-6">
            <DropForm action={createDropAction} mode="create" />
          </CardContent>
        </Card>
      </div>
    </>
  )
}
