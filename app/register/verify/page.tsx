import { AuthShell } from "@/components/auth/auth-shell"
import { OTPVerificationForm, ResendCode } from "@/features/auth/components/customer-auth-forms"
import { resendRegistrationAction } from "@/features/auth/actions/customer-session"
import { getAuthResendAt } from "@/lib/auth/customer-session"
import { validateCustomerReturnTo, withCustomerReturnTo } from "@/lib/auth/return-to"

export default async function RegistrationVerifyPage({ searchParams }: { searchParams: Promise<{ returnTo?: string }> }) {
  const returnTo = validateCustomerReturnTo((await searchParams).returnTo)
  return (
    <AuthShell title="Verify your email" description="Enter the 6-digit code we emailed you. It expires after five minutes." backHref={withCustomerReturnTo("/register", returnTo)} backLabel="Back to account details">
      <OTPVerificationForm kind="registration" />
      <ResendCode availableAt={await getAuthResendAt()} action={resendRegistrationAction} />
    </AuthShell>
  )
}
