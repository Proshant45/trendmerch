"use client";

import React, { useState, useEffect } from "react";
import Link from "next/link";
import Image from "next/image";
import { Space_Grotesk } from "next/font/google";
import { CheckCircle2, ShoppingBag, ShieldCheck, Clock } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";
import type { SelectedProductOption } from "@/lib/domain/catalog";

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
});

interface CartItem {
  id: string;
  name: string;
  price: number;
  variantLabel?: string;
  options?: SelectedProductOption[];
  image: string;
  type: "preorder" | "ready_stock";
  quantity: number;
}

interface OrderData {
  orderId: string;
  orderNumber?: string;
  shipping: {
    name: string;
    email: string;
    phone: string;
    address: string;
    district: string;
    zone: string;
  };
  payment: {
    method: "bkash_manual" | "nagad_manual" | "cod";
    sender: string | null;
    txId: string | null;
  };
  items: CartItem[];
  summary: {
    subtotal: number;
    shipping: number;
    discount?: number;
    total: number;
  };
  createdAt: string;
}

function SuccessContent() {
  const [order, setOrder] = useState<OrderData | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    // Read order data from sessionStorage
    const savedOrder = sessionStorage.getItem("trendmerch_last_order");
    if (savedOrder) {
      try {
        // eslint-disable-next-line react-hooks/set-state-in-effect
        setOrder(JSON.parse(savedOrder));
      } catch (e) {
        console.error("Failed to parse success order data", e);
      }
    }
    setLoading(false);
  }, []);

  if (loading) {
    return (
      <div className="mx-auto max-w-xl text-center py-20 px-4">
        <span className="text-muted-foreground text-xs font-bold font-mono tracking-widest uppercase">
          RETRIEVING ORDER LOGS...
        </span>
      </div>
    );
  }

  if (!order) {
    return (
      <div className="mx-auto max-w-xl text-center py-20 px-4">
        <div className="rounded-2xl border border-border bg-card p-8 space-y-6">
          <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl font-black uppercase text-foreground tracking-tight">
            Order Receipt Not Found
          </h2>
          <p className="text-muted-foreground text-xs font-medium">
            If you have recently placed an order, please check your mobile phone for an SMS receipt or email update.
          </p>
          <Link
            href="/shop"
            className="inline-block py-3 px-6 bg-brand-accent hover:bg-brand-accent-hover text-white font-black text-xs uppercase tracking-widest rounded transition-all cursor-pointer"
          >
            Back to Marketplace
          </Link>
        </div>
      </div>
    );
  }

  const isManualPayment = order.payment.method === "bkash_manual" || order.payment.method === "nagad_manual";

  return (
    <div className="mx-auto max-w-3xl px-4 sm:px-6 py-12 flex-1 space-y-8">
      {/* Thank you card banner */}
      <div className="text-center space-y-4 relative py-8">
        <div className="flex justify-center">
          <CheckCircle2 className="h-16 w-16 text-success" />
        </div>
        <div>
          <span className="text-[10px] font-mono font-black text-success block mb-1">
            ● Transaction Successful
          </span>
          <h1 className="font-[family-name:var(--font-space-grotesk)] text-3xl sm:text-4xl font-black uppercase tracking-tight text-foreground leading-none">
            ORDER SECURED
          </h1>
          <p className="mt-2 text-muted-foreground text-xs font-bold tracking-widest font-mono uppercase">
            Order ID: <span className="text-foreground">{order.orderNumber ?? order.orderId}</span>
          </p>
        </div>
      </div>

      {/* Operational status details */}
      {isManualPayment ? (
        <div className="flex items-start space-x-3.5 p-5 rounded-2xl border border-success/20 bg-success/5 text-success shadow-sm">
          <Clock className="h-6 w-6 flex-shrink-0 mt-0.5" />
          <div className="text-xs sm:text-sm space-y-1 font-medium leading-relaxed text-foreground">
            <span className="block font-black uppercase text-success text-xs">Manual Payment Verification Pending</span>
            <p className="text-zinc-600">
              Your payment via bKash/Nagad (Sender: <strong className="text-foreground font-mono">{order.payment.sender}</strong>, txID: <strong className="text-foreground font-mono uppercase">{order.payment.txId}</strong>) has been logged. Our operations dashboard team will verify the logs within <strong className="text-foreground">12-24 hours</strong>. You will receive an automated SMS confirmation once approved.
            </p>
          </div>
        </div>
      ) : (
        <div className="flex items-start space-x-3.5 p-5 rounded-2xl border border-border bg-card text-foreground shadow-sm">
          <ShieldCheck className="h-6 w-6 text-success flex-shrink-0 mt-0.5" />
          <div className="text-xs sm:text-sm space-y-1 font-medium leading-relaxed text-muted-foreground">
            <span className="block font-black uppercase text-foreground text-xs">Ready Stock Confirmed</span>
            <p>
              Your Cash on Delivery order is verified! Handover to Pathao/Redx courier logistics completes inside <strong className="text-foreground">24 hours</strong>. Shipping transit takes 1-2 days for Dhaka and 3-5 days for outside regions.
            </p>
          </div>
        </div>
      )}

      {/* Layout Grid: Left Details & Right summary */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-8 items-start">
        {/* Shipping address details block */}
        <div className="p-6 rounded-2xl border border-border bg-card space-y-4 shadow-sm">
          <h3 className="font-mono text-xs font-black uppercase tracking-wider text-foreground border-b border-border pb-2">
            Delivery Details
          </h3>
          <div className="text-xs space-y-3 font-medium text-muted-foreground">
            <div>
              <span className="block text-[10px] font-black uppercase text-muted-foreground mb-0.5">Customer Name</span>
              <span className="text-foreground uppercase">{order.shipping.name}</span>
            </div>
            <div>
              <span className="block text-[10px] font-black uppercase text-muted-foreground mb-0.5">Mobile Contact</span>
              <span className="text-foreground font-mono">{order.shipping.phone}</span>
            </div>
            <div>
              <span className="block text-[10px] font-black uppercase text-muted-foreground mb-0.5">Address</span>
              <span className="text-foreground uppercase block leading-relaxed">{order.shipping.address}</span>
              <span className="text-muted-foreground font-mono block mt-1 uppercase">
                {order.shipping.district || "DHAKA CITY"} {"//"} {order.shipping.zone === "inside_dhaka" ? "INSIDE DHAKA" : "OUTSIDE DHAKA"}
              </span>
            </div>
          </div>
        </div>

        {/* Invoice total breakdown */}
        <div className="p-6 rounded-2xl border border-border bg-card space-y-4 shadow-sm">
          <h3 className="font-mono text-xs font-black uppercase tracking-wider text-foreground border-b border-border pb-2">
            Invoice Summary
          </h3>
          <div className="text-xs space-y-2.5 font-bold">
            <div className="flex justify-between">
              <span className="text-muted-foreground uppercase">Subtotal</span>
              <span className="font-mono text-foreground">{order.summary.subtotal.toLocaleString()} BDT</span>
            </div>
            {order.summary.discount && order.summary.discount > 0 ? (
              <div className="flex justify-between text-success">
                <span className="uppercase">Discount</span>
                <span className="font-mono">-{order.summary.discount.toLocaleString()} BDT</span>
              </div>
            ) : null}
            <div className="flex justify-between">
              <span className="text-muted-foreground uppercase">Shipping Charge</span>
              <span className="font-mono text-foreground">{order.summary.shipping} BDT</span>
            </div>
            <div className="border-t border-border pt-3 flex justify-between items-baseline font-[family-name:var(--font-space-grotesk)]">
              <span className="text-xs font-black uppercase text-foreground">Grand Total</span>
              <span className="font-mono text-sm font-black text-success">
                {order.summary.total.toLocaleString()} BDT
              </span>
            </div>
          </div>
        </div>
      </div>

      {/* Purchased Items List */}
      <div className="p-6 rounded-2xl border border-border bg-card space-y-4 shadow-sm">
        <h3 className="font-mono text-xs font-black uppercase tracking-wider text-foreground border-b border-border pb-2">
          Purchased Items
        </h3>
        <div className="space-y-4">
          {order.items.map((item) => (
            <div key={`${item.id}-${item.variantLabel ?? "default"}`} className="flex justify-between items-center text-xs pb-1">
              <div className="flex space-x-3">
                <div className="relative h-14 w-10 bg-secondary rounded overflow-hidden flex-shrink-0 border border-border">
                  <Image src={item.image} alt={item.name} fill className="object-cover" />
                </div>
                <div>
                  <span className="font-bold text-foreground block uppercase tracking-wide leading-tight line-clamp-1">
                    {item.name}
                  </span>
                  <span className="text-[10px] font-mono text-muted-foreground block uppercase mt-0.5">
                    {item.variantLabel ? `${item.variantLabel} ` : ""}× {item.quantity}
                  </span>
                  <span className="text-[9px] font-black uppercase rounded bg-muted text-muted-foreground px-1.5 py-0.5 mt-1 inline-block">
                    {item.type === "preorder" ? "Preorder Campaign" : "Ready Stock"}
                  </span>
                </div>
              </div>
              <span className="font-mono text-foreground font-black">
                {(item.price * item.quantity).toLocaleString()} BDT
              </span>
            </div>
          ))}
        </div>
      </div>

      {/* Action triggers */}
      <div className="text-center pt-4">
        <Link
          href="/shop"
          className="inline-flex items-center space-x-2 py-3 px-8 bg-primary hover:bg-primary/90 text-primary-foreground font-black text-xs uppercase tracking-widest rounded transition-all cursor-pointer"
        >
          <ShoppingBag className="h-4 w-4" />
          <span>Return To Shop</span>
        </Link>
      </div>
    </div>
  );
}

export default function Success() {
  return (
    <CartProvider>
      <div
        className={`${spaceGrotesk.variable} bg-background text-foreground min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Success component */}
        <SuccessContent />

        {/* Footer */}
        <Footer />

        {/* Global Cart Sidebar */}
        <CartDrawer />
      </div>
    </CartProvider>
  );
}
