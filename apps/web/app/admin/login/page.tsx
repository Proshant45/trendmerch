import type { Metadata } from "next"
import Image from "next/image"
import { Inter } from "next/font/google"

import { AdminLoginForm } from "@/features/auth/components/admin-login-form"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"

const inter = Inter({
  subsets: ["latin"],
  variable: "--font-sans",
})

export const metadata: Metadata = {
  title: "Admin Login | TrendMerch",
  description: "Staff sign in for TrendMerch operations.",
  robots: { index: false, follow: false, nocache: true },
}

export default function AdminLoginPage() {
  return (
    <main className={`${inter.variable} font-sans flex min-h-svh items-center justify-center bg-muted/30 px-4 py-10`}>
      <section className="grid w-full max-w-sm gap-6">
        <div className="flex items-center justify-center">
          <Image
            src="/brand/trendmerch-logo.svg"
            alt="TrendMerch"
            width={270}
            height={64}
            priority
          />
        </div>

        <Card className="rounded-md shadow-sm">
          <CardHeader>
            <CardTitle>Admin sign in</CardTitle>
            <CardDescription>Use an admin or manager account.</CardDescription>
          </CardHeader>
          <CardContent>
            <AdminLoginForm />
          </CardContent>
        </Card>
      </section>
    </main>
  )
}
