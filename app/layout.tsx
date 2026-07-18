import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import { Toaster } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";
import { JsonLd } from "@/components/storefront/json-ld";
import { absoluteUrl, siteUrl } from "@/lib/seo/site";
import "./globals.css";

const geistSans = Geist({
  variable: "--font-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  metadataBase: siteUrl(),
  title: { default: "TrendMerch", template: "%s | TrendMerch" },
  description: "Trend-driven merchandise, limited drops, and custom production for Bangladesh.",
  alternates: { canonical: "/" },
  openGraph: {
    title: "TrendMerch",
    description: "Trend-driven merchandise, limited drops, and custom production for Bangladesh.",
    url: "/",
    siteName: "TrendMerch",
    locale: "en_BD",
    type: "website",
    images: [{ url: "/brand/social/trendmerch-facebook-cover-abstract-v2.png", width: 1640, height: 624, alt: "TrendMerch" }],
  },
  twitter: {
    card: "summary_large_image",
    title: "TrendMerch",
    description: "Trend-driven merchandise, limited drops, and custom production for Bangladesh.",
    images: ["/brand/social/trendmerch-facebook-cover-abstract-v2.png"],
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="en"
      className={`${geistSans.variable} ${geistMono.variable} h-full antialiased`}
    >
      <body className="flex min-h-full flex-col">
        <JsonLd data={{ "@context": "https://schema.org", "@graph": [
          { "@type": "Organization", "@id": `${absoluteUrl("/")}#organization`, name: "TrendMerch", url: absoluteUrl("/"), logo: absoluteUrl("/brand/trendmerch-mark.svg") },
          { "@type": "WebSite", "@id": `${absoluteUrl("/")}#website`, url: absoluteUrl("/"), name: "TrendMerch", publisher: { "@id": `${absoluteUrl("/")}#organization` } },
        ] }} />
        <TooltipProvider>{children}</TooltipProvider>
        <Toaster position="top-right" />
      </body>
    </html>
  );
}
