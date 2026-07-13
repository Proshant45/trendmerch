import { Skeleton } from "@/components/ui/skeleton"

export default function InventoryLoading() {
  return (
    <div aria-label="Loading inventory" aria-busy="true">
      <div className="border-b px-4 py-5 sm:px-6">
        <Skeleton className="h-7 w-32" />
        <Skeleton className="mt-2 h-4 w-full max-w-xl" />
      </div>
      <div className="grid gap-5 p-4 sm:p-6">
        <div className="flex gap-6 border-b pb-3">
          <Skeleton className="h-5 w-16" />
          <Skeleton className="h-5 w-24" />
          <Skeleton className="h-5 w-28" />
          <Skeleton className="h-5 w-32" />
        </div>
        <Skeleton className="h-20 w-full rounded-xl" />
        <Skeleton className="h-10 w-40" />
        <Skeleton className="h-80 w-full rounded-xl" />
      </div>
    </div>
  )
}
