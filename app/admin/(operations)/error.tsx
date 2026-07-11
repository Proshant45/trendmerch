"use client"

import { AlertTriangleIcon } from "lucide-react"
import { useEffect } from "react"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"

export default function AdminOperationsError({
  error,
  reset,
}: {
  error: Error & { digest?: string }
  reset: () => void
}) {
  useEffect(() => {
    console.error("Admin operation failed", error)
  }, [error])

  return (
    <div className="p-4 sm:p-6">
      <Card className="max-w-xl rounded-md border-destructive/30">
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base">
            <AlertTriangleIcon className="size-5 text-destructive" aria-hidden="true" />
            This Admin View Could Not Be Loaded
          </CardTitle>
        </CardHeader>
        <CardContent className="grid gap-4 text-sm text-muted-foreground">
          <p>The API may be unavailable or your session may have expired. Retry first; sign in again if the problem continues.</p>
          {error.digest && <p className="font-mono text-xs" translate="no">Reference: {error.digest}</p>}
          <Button className="w-fit" onClick={reset}>Retry</Button>
        </CardContent>
      </Card>
    </div>
  )
}
