import type { Metadata } from "next"

export const metadata: Metadata = {
  title: "About",
  description: "Learn how TrendMerch turns rights-reviewed, Bangladesh-relevant cultural ideas into merchandise worth keeping.",
  alternates: { canonical: "/about" },
}

export default function AboutLayout({ children }: { children: React.ReactNode }) {
  return children
}
