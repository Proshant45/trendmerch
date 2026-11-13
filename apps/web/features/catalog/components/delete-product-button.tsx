"use client"

import { Loader2Icon, TrashIcon } from "lucide-react"
import { useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { deleteProductAction } from "@/features/catalog/actions/catalog-actions"

type DeleteProductButtonProps = {
  productId: string
}

export function DeleteProductButton({ productId }: DeleteProductButtonProps) {
  const [isPending, startTransition] = useTransition()

  const handleDelete = () => {
    if (
      confirm(
        "Are you sure you want to delete this product? This will archive the product in the catalog."
      )
    ) {
      startTransition(async () => {
        try {
          await deleteProductAction(productId)
        } catch (error) {
          toast.error(error instanceof Error ? error.message : "Failed to delete product")
        }
      })
    }
  }

  return (
    <Button variant="destructive" onClick={handleDelete} disabled={isPending}>
      {isPending ? (
        <Loader2Icon className="animate-spin size-3.5" />
      ) : (
        <TrashIcon className="size-3.5" />
      )}
      Delete Product
    </Button>
  )
}
