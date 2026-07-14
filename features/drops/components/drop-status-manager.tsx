"use client"

import { useTransition } from "react"
import { toast } from "sonner"
import { ArrowRightIcon, Loader2Icon, XCircleIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import type { DropStatus } from "@/lib/domain/drops"
import {
  dropStatusLabels,
  dropTransitionLabels,
  allowedTransitions,
  terminalStatuses,
} from "@/lib/domain/drops"
import { updateDropStatusAction } from "@/features/drops/actions/drops-actions"

type DropStatusManagerProps = {
  dropId: string
  currentStatus: DropStatus
}

export function DropStatusManager({
  dropId,
  currentStatus,
}: DropStatusManagerProps) {
  const [isPending, startTransition] = useTransition()
  const nextOptions = allowedTransitions[currentStatus] || []
  const forwardOptions = nextOptions.filter((status) => status !== "cancelled")
  const canCancel = nextOptions.includes("cancelled")

  const handleTransition = (status: DropStatus) => {
    if (
      status === "cancelled" &&
      !confirm("Cancel this drop? A cancelled campaign cannot return to the lifecycle.")
    ) {
      return
    }

    startTransition(async () => {
      const res = await updateDropStatusAction(dropId, status)
      if (res.ok) {
        toast.success(res.message)
      } else {
        toast.error(res.message)
      }
    })
  }

  const isTerminal = terminalStatuses.includes(currentStatus)

  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <div>
        <p className="text-sm font-semibold text-foreground">Next lifecycle action</p>
        <p className="mt-0.5 text-xs text-muted-foreground">
          Transitions are one-way and validated by the backend.
        </p>
      </div>

      {!isTerminal && forwardOptions.length > 0 && (
        <div className="flex flex-wrap items-center gap-2">
          {forwardOptions.map((status, index) => (
            <Button
              key={status}
              onClick={() => handleTransition(status)}
              disabled={isPending}
              size="sm"
              variant={index === 0 ? "default" : "outline"}
            >
              {isPending ? (
                <Loader2Icon className="size-4 animate-spin" aria-hidden />
              ) : (
                <ArrowRightIcon className="size-4" aria-hidden />
              )}
              {dropTransitionLabels[status] ?? `Move to ${dropStatusLabels[status]}`}
            </Button>
          ))}
          {canCancel && (
            <Button
              onClick={() => handleTransition("cancelled")}
              disabled={isPending}
              size="sm"
              variant="ghost"
              className="text-destructive hover:text-destructive"
            >
              <XCircleIcon className="size-4" aria-hidden />
              Cancel drop
            </Button>
          )}
        </div>
      )}

      {isTerminal && (
        <p className="text-xs text-muted-foreground">
          {dropStatusLabels[currentStatus]} is terminal. No further transitions are available.
        </p>
      )}
    </div>
  )
}
