import type { Metadata } from "next";
import { Scale, Info, Truck, Landmark } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";

export const metadata: Metadata = {
  title: "Terms of Service",
  description:
    "Operational guidelines governing preorder drop campaigns, manual payments, and deliveries across Bangladesh.",
  alternates: { canonical: "/terms" },
};

const sections = [
  {
    icon: Info,
    title: "1. Preorder campaigns & sustainable sourcing",
    body: [
      "TrendMerch operates dynamic preorder drops. By purchasing a preorder variant, you agree that your merchandise is produced as part of a batch after the drop close date.",
      "Materials, decoration methods, and production time vary by merchandise type and are shown on the relevant product or drop page. The stated delivery window governs that run. Preorder sales cannot be modified after the drop close date.",
    ],
  },
  {
    icon: Landmark,
    title: "2. Manual payment verification policy",
    body: [
      "We accept manual mobile banking payments via bKash and Nagad. When checking out a preorder product, you are required to submit the transaction ID (txID) and sender mobile number.",
      "Our operators verify submissions on the operations dashboard within 12-24 hours. Unverified transaction records or non-payments will result in automatic order cancellation. COD (Cash on Delivery) is strictly reserved for Ready Stock products.",
    ],
  },
  {
    icon: Truck,
    title: "3. Shipping rates & delivery zones",
    body: [
      "All ready stock orders are booked and shipped within 24 hours of admin confirmation. Preorders ship in batches immediately when custom manufacturing finishes.",
    ],
    list: [
      "Inside Dhaka City: 80 BDT flat rate (24-48 hrs delivery for Ready Stock)",
      "Outside Dhaka: 150 BDT flat rate (3-5 days delivery for Ready Stock)",
    ],
  },
  {
    icon: Scale,
    title: "4. Returns, exchanges, & defect policies",
    body: [
      "We offer free returns or exchanges when merchandise has a manufacturing defect, damaged materials or decoration, or an incorrect variant dispatch. You must report issues to our support channels within 48 hours of delivery.",
      "For option-selection exchanges, the product must be unused, unworn where applicable, with original tags and packaging, and reported within 3 days. Return shipping courier fees inside or outside Dhaka must be paid by the customer.",
    ],
  },
];

export default function Terms() {
  return (
    <CartProvider>
      <div className="bg-background text-foreground min-h-screen flex flex-col font-sans antialiased">
        <Navbar />

        {/* Terms Hero Section */}
        <section className="border-b border-border py-12 sm:py-16">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <p className="text-xs font-semibold uppercase tracking-[0.08em] text-muted-foreground">
              Storefront agreement & policies
            </p>
            <h1 className="mt-3 text-balance text-4xl font-bold tracking-[-0.035em] text-foreground sm:text-5xl">
              Terms of Service
            </h1>
            <p className="mt-3 max-w-xl text-pretty text-sm leading-6 text-muted-foreground sm:text-base">
              Last updated: July 2026. Please review our operational guidelines governing preorder drop campaigns, bKash payments, and deliveries across Bangladesh.
            </p>
          </div>
        </section>

        {/* Policies Content Section */}
        <section className="py-12 md:py-16 flex-1">
          <div className="mx-auto max-w-3xl px-4 sm:px-6 lg:px-8">
            <div className="space-y-10">
              {sections.map((section) => (
                <div key={section.title} className="flex gap-4 md:gap-5 items-start">
                  <div className="rounded-lg bg-secondary p-2 text-foreground shrink-0 mt-0.5">
                    <section.icon className="h-5 w-5" aria-hidden />
                  </div>
                  <div>
                    <h2 className="text-base font-semibold text-foreground">{section.title}</h2>
                    <div className="mt-2 space-y-2 text-sm leading-6 text-muted-foreground">
                      {section.body.map((paragraph) => (
                        <p key={paragraph}>{paragraph}</p>
                      ))}
                      {section.list ? (
                        <ul className="list-disc space-y-1 pl-5 text-foreground">
                          {section.list.map((item) => (
                            <li key={item}>{item}</li>
                          ))}
                        </ul>
                      ) : null}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </section>

        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  );
}
