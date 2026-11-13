import { AuthShell } from "@/components/auth/auth-shell"
import { OTPVerificationForm, ResendCode } from "@/features/auth/components/customer-auth-forms"
import { resendPasswordResetAction } from "@/features/auth/actions/customer-session"
import { getAuthResendAt } from "@/lib/auth/customer-session"
import { validateCustomerReturnTo, withCustomerReturnTo } from "@/lib/auth/return-to"

export default async function PasswordResetVerifyPage({ searchParams }: { searchParams: Promise<{ returnTo?: string }> }) {
  const returnTo = validateCustomerReturnTo((await searchParams).returnTo)
  return (
    <AuthShell title="Check your email" description="Enter the 6-digit recovery code. For your security, it expires after five minutes." backHref={withCustomerReturnTo("/forgot-password", returnTo)} backLabel="Change email address">
      <OTPVerificationForm kind="reset" />
      <ResendCode availableAt={await getAuthResendAt()} action={resendPasswordResetAction} />
    </AuthShell>
  )
}
