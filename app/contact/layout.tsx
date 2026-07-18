import type { Metadata } from "next"

export const metadata: Metadata = {
  title: "Contact",
  description: "Contact TrendMerch for order, payment, delivery, return, account, or general support in Bangladesh.",
  alternates: { canonical: "/contact" },
}

export default function ContactLayout({ children }: { children: React.ReactNode }) {
  return children
}
