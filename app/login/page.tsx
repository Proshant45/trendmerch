import Link from "next/link"
import { MailIcon, PhoneIcon } from "lucide-react"

import { AuthShell } from "@/components/auth/auth-shell"
import { getCustomerAuthCapabilities } from "@/lib/api/customer"
import { validateCustomerReturnTo, withCustomerReturnTo } from "@/lib/auth/return-to"

export default async function LoginPage({ searchParams }: { searchParams: Promise<{ returnTo?: string }> }) {
  const returnTo = validateCustomerReturnTo((await searchParams).returnTo)
  const capabilities = await getCustomerAuthCapabilities().catch(() => ({ email_password_enabled: true, phone_otp_enabled: false }))
  return (
    <AuthShell
      title="Welcome Back"
      footer={<>New to TrendMerch? <Link href={withCustomerReturnTo("/register", returnTo)} className="font-semibold text-brand-accent-ink hover:underline hover:underline-offset-4">Create an account</Link></>}
    >
      <div className="grid gap-3">
        {capabilities.phone_otp_enabled ? (
          <Link href={withCustomerReturnTo("/login/phone", returnTo)} className="group flex min-h-20 items-center gap-4 rounded-xl bg-background px-4 ring-1 ring-foreground/12 transition-colors hover:bg-muted/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink">
            <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-foreground text-background"><PhoneIcon className="size-5" aria-hidden /></span>
            <span className="block text-sm font-semibold text-foreground">Continue with phone</span>
          </Link>
        ) : null}
        <Link href={withCustomerReturnTo("/login/email", returnTo)} className="group flex min-h-20 items-center gap-4 rounded-xl bg-background px-4 ring-1 ring-foreground/12 transition-colors hover:bg-muted/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink">
          <span className={`grid size-10 shrink-0 place-items-center rounded-lg ${capabilities.phone_otp_enabled ? "bg-muted text-foreground" : "bg-foreground text-background"}`}><MailIcon className="size-5" aria-hidden /></span>
          <span className="block text-sm font-semibold text-foreground">Continue with email</span>
        </Link>
      </div>
      <p className="mt-6 text-center text-xs leading-5 text-muted-foreground">By continuing, you agree to the <Link href="/terms" className="font-semibold text-brand-accent-ink hover:underline">Terms of Service</Link>.</p>
    </AuthShell>
  )
}
