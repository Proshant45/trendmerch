"use client"

import { useTransition, useState } from "react"
import { toast } from "sonner"
import { Loader2Icon, RefreshCwIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import type { DropStatus } from "@/lib/domain/drops"
import {
  dropStatusLabels,
  allowedTransitions,
  terminalStatuses,
} from "@/lib/domain/drops"
import { updateDropStatusAction } from "@/features/drops/actions/drops-actions"

type DropStatusManagerProps = {
  dropId: string
  currentStatus: DropStatus
}

const selectClassName =
  "h-9 rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"

export function DropStatusManager({
  dropId,
  currentStatus,
}: DropStatusManagerProps) {
  const [isPending, startTransition] = useTransition()
  const nextOptions = allowedTransitions[currentStatus] || []
  const [selectedStatus, setSelectedStatus] = useState("")

  const handleTransition = () => {
    if (!selectedStatus) {
      toast.error("Please select a status to transition to.")
      return
    }

    startTransition(async () => {
      const res = await updateDropStatusAction(dropId, selectedStatus)
      if (res.ok) {
        toast.success(res.message)
        setSelectedStatus("")
      } else {
        toast.error(res.message)
      }
    })
  }

  const isTerminal = terminalStatuses.includes(currentStatus)

  return (
    <div className="flex flex-wrap items-center justify-between gap-4">
      <div className="grid gap-0.5">
        <span className="text-xs font-medium text-muted-foreground">Current Status</span>
        <span className="text-sm font-semibold capitalize text-foreground">
          {dropStatusLabels[currentStatus]}
        </span>
      </div>

      {!isTerminal && nextOptions.length > 0 && (
        <div className="flex items-center gap-2">
          <select
            value={selectedStatus}
            onChange={(e) => setSelectedStatus(e.target.value)}
            disabled={isPending}
            className={selectClassName}
          >
            <option value="">Move status to...</option>
            {nextOptions.map((opt) => (
              <option key={opt} value={opt}>
                {dropStatusLabels[opt]}
              </option>
            ))}
          </select>
          <Button
            onClick={handleTransition}
            disabled={isPending || !selectedStatus}
            size="sm"
            className="h-9"
          >
            {isPending ? (
              <Loader2Icon className="size-4 animate-spin mr-1" />
            ) : (
              <RefreshCwIcon className="size-4 mr-1" />
            )}
            Update Status
          </Button>
        </div>
      )}

      {isTerminal && (
        <span className="text-xs text-muted-foreground italic border rounded px-2.5 py-1 bg-muted/30">
          This drop is in a terminal status ({dropStatusLabels[currentStatus]}).
        </span>
      )}
    </div>
  )
}
