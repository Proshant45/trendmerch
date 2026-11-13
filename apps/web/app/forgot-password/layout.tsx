import type { Metadata } from "next"

export const metadata: Metadata = { title: "Reset password", description: "Recover your TrendMerch customer account.", robots: { index: false, follow: false, nocache: true } }
export default function ForgotPasswordLayout({ children }: { children: React.ReactNode }) { return children }
