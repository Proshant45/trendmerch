import type { Metadata } from "next"

export const metadata: Metadata = { title: "Sign in", description: "Sign in to your TrendMerch account.", robots: { index: false, follow: false, nocache: true } }
export default function LoginLayout({ children }: { children: React.ReactNode }) { return children }
