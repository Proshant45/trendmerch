"use client"

import { useTransition } from "react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { retryCustomerNoticeAction } from "@/features/drops/actions/notice-actions"

export function NoticeRetryButton({ id }: { id: string }) {
  const [pending, startTransition] = useTransition()
  return <Button size="sm" variant="outline" disabled={pending} onClick={() => startTransition(async () => {
    const result = await retryCustomerNoticeAction(id)
    if (result.ok) toast.success(result.message)
    else toast.error(result.message)
  })}>{pending ? "Queueing…" : "Retry"}</Button>
}
