import { ShieldAlertIcon } from "lucide-react"

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"

export function AccessDenied({
  title = "Admin role required",
  description = "This page is limited to staff users with the admin role.",
}: {
  title?: string
  description?: string
}) {
  return (
    <div className="p-4 sm:p-6">
      <Card className="max-w-xl rounded-md">
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <ShieldAlertIcon className="size-5 text-amber-600" aria-hidden />
            {title}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-sm text-muted-foreground">{description}</p>
        </CardContent>
      </Card>
    </div>
  )
}
