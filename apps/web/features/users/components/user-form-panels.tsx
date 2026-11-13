import type { ReactNode } from "react"

import {
  createUserAction,
  updateUserAction,
  updateUserPasswordAction,
} from "@/features/users/actions/user-actions"
import { PasswordForm } from "@/features/users/components/password-form"
import { UserForm } from "@/features/users/components/user-form"
import type { AdminUser } from "@/lib/domain/users"
import { cn } from "@/lib/utils"

function FormPanel({
  children,
  description,
  title,
}: {
  children: ReactNode
  description?: string
  title: string
}) {
  return (
    <section className="grid gap-4 rounded-md border bg-background p-4">
      <div className="grid gap-1">
        <h2 className="text-sm font-semibold">{title}</h2>
        {description && (
          <p className="text-sm text-muted-foreground">{description}</p>
        )}
      </div>
      {children}
    </section>
  )
}

export function CreateUserPanel({ compact = false }: { compact?: boolean }) {
  return (
    <div className={cn("max-w-2xl", compact && "max-w-none")}>
      <FormPanel
        title="Staff account"
        description="Create an internal user with an admin or manager role."
      >
        <UserForm action={createUserAction} mode="create" />
      </FormPanel>
    </div>
  )
}

export function EditUserPanels({
  compact = false,
  user,
}: {
  compact?: boolean
  user: AdminUser
}) {
  return (
    <div
      className={cn(
        "grid max-w-3xl gap-4",
        compact && "max-w-none lg:grid-cols-[minmax(0,1fr)_minmax(18rem,0.85fr)]"
      )}
    >
      <FormPanel
        title="Staff account"
        description="Update identity, role, and account status."
      >
        <UserForm
          action={updateUserAction.bind(null, user.id)}
          user={user}
          mode="edit"
        />
      </FormPanel>

      <FormPanel
        title="Password"
        description="Set a new password for this staff user."
      >
        <PasswordForm action={updateUserPasswordAction.bind(null, user.id)} />
      </FormPanel>
    </div>
  )
}
