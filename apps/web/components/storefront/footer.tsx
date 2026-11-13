"use client";

import React, { useState } from "react";
import Link from "next/link";
import Image from "next/image";
import { CheckCircle2, MapPin } from "lucide-react";
import { subscribeEmail } from "@/lib/api/site-operations";
import { SocialIcon, socialIconLinkClass } from "./social-icon";
import { useStorefrontConfiguration } from "./use-storefront-configuration";
import { useActiveDrop } from "./use-active-drop";

export default function Footer() {
  const configuration = useStorefrontConfiguration();
  const hasActiveDrop = useActiveDrop();
  const profile = configuration?.business_profile;
  const [signupState, setSignupState] = useState<{ status: "success" | "error"; message: string } | null>(null);

  return (
    <footer className="border-t border-border bg-secondary/40 py-12 mt-auto">
      <div className="mx-auto max-w-[1800px] px-4 sm:px-6 lg:px-8">
        <div className="grid grid-cols-1 md:grid-cols-12 gap-8 md:gap-12 pb-8 border-b border-border">
          {/* Branding column */}
          <div className="md:col-span-5 flex flex-col space-y-4">
            <Link href="/" className="w-fit block" aria-label="TrendMerch">
              <Image
                src="/brand/trendmerch-logo.svg"
                alt="TrendMerch"
                width={1350}
                height={320}
                className="h-12 w-auto"
              />
            </Link>
            <p className="text-xs text-muted-foreground max-w-xs leading-relaxed font-medium">
              We turn trends, memes, moods, and everyday chaos into wearable designs. Whether you&apos;re effortlessly cool, chronically online, or just here for the laughs, there&apos;s something for you.
            </p>
            {profile?.address ? <div className="flex items-center space-x-2 text-muted-foreground text-xs font-semibold">
              <MapPin className="h-3.5 w-3.5 text-brand-accent-ink shrink-0" />
              <span>{profile?.address}</span>
            </div> : null}
            <div className="flex flex-wrap items-center gap-1 pt-2" aria-label="TrendMerch social media">
              {profile?.social_links.map((link) => (
                <Link
                  key={link.id}
                  href={link.url}
                  target="_blank"
                  rel="noreferrer"
                  aria-label={`Follow TrendMerch on ${link.platform}`}
                  title={link.platform[0].toUpperCase() + link.platform.slice(1)}
                  className={socialIconLinkClass(link.platform)}
                >
                  <SocialIcon platform={link.platform} />
                </Link>
              ))}
            </div>
            {profile?.trade_license_number ? <p className="text-xs text-muted-foreground">Trade licence: {profile.trade_license_number}</p> : null}
          </div>

          {/* Quick links */}
          <div className="md:col-span-3 flex flex-col space-y-3">
            <span className="font-mono text-xs font-bold uppercase text-muted-foreground tracking-wider">
              Navigation
            </span>
            <Link href="/shop" className="text-xs font-bold text-muted-foreground hover:text-foreground transition-colors w-fit">
              Ready Stock Shop
            </Link>
            {hasActiveDrop ? (
              <Link href="/drop" className="text-xs font-bold text-muted-foreground hover:text-foreground transition-colors w-fit">
                Drop Campaign
              </Link>
            ) : null}
            <Link href="/track-order" className="text-xs font-bold text-muted-foreground hover:text-foreground transition-colors w-fit">
              Track Order
            </Link>
            <Link href="/about" className="text-xs font-bold text-muted-foreground hover:text-foreground transition-colors w-fit">
              About Us
            </Link>
            <Link href="/terms" className="text-xs font-bold text-muted-foreground hover:text-foreground transition-colors w-fit">
              Terms of Service
            </Link>
            <Link href="/contact" className="text-xs font-bold text-muted-foreground hover:text-foreground transition-colors w-fit">
              Contact Support
            </Link>
          </div>

          {/* Newsletter */}
          <div className="md:col-span-4 flex flex-col space-y-3">
            <span className="font-mono text-xs font-bold uppercase text-muted-foreground tracking-wider">
              Stay Notified
            </span>
            <p className="text-xs text-muted-foreground leading-normal font-medium">
              Subscribe to get SMS/Email alerts the second a new preorder drop goes live.
            </p>
            {signupState?.status === "success" ? (
              <div className="mt-2 rounded-lg bg-background p-4" role="status" aria-live="polite">
                <div className="flex items-start gap-2.5">
                  <CheckCircle2 className="mt-0.5 size-4 shrink-0 text-success" aria-hidden />
                  <div>
                    <p className="text-sm font-semibold text-foreground">You’re on the list</p>
                    <p className="mt-1 text-xs leading-5 text-muted-foreground">{signupState.message}</p>
                  </div>
                </div>
                <button type="button" onClick={() => setSignupState(null)} className="mt-3 text-xs font-semibold text-brand-accent-ink underline-offset-4 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink">
                  Subscribe another email
                </button>
              </div>
            ) : <form
              onSubmit={async (e) => {
                e.preventDefault();
                const form = e.currentTarget;
                const email = new FormData(form).get("email")?.toString() ?? "";
                setSignupState(null);
                try { const result = await subscribeEmail(email); setSignupState({ status: "success", message: result.message }); form.reset(); }
                catch { setSignupState({ status: "error", message: "We could not save your subscription. Please try again." }); }
              }}
              className="flex space-x-2 mt-2"
            >
              <label htmlFor="newsletter-email" className="sr-only">
                Email address for preorder drop alerts
              </label>
              <input
                type="email"
                id="newsletter-email"
                name="email"
                placeholder="Email address"
                required
                aria-describedby={signupState?.status === "error" ? "newsletter-error" : undefined}
                className="min-h-11 flex-1 rounded border border-border bg-background px-3 text-sm text-foreground placeholder:text-muted-foreground focus:border-brand-accent-ink focus:outline-none focus:ring-1 focus:ring-brand-accent-ink transition-colors"
              />
              <button
                type="submit"
                className="min-h-11 rounded bg-primary px-4 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90"
              >
                Join
              </button>
            </form>}
            {signupState?.status === "error" ? <p id="newsletter-error" role="alert" className="text-xs font-medium text-destructive">{signupState.message}</p> : null}
          </div>
        </div>

        {/* Bottom block */}
        <div className="pt-6 flex flex-col sm:flex-row items-center justify-between text-xs text-muted-foreground font-semibold">
          <span>© {new Date().getFullYear()} TRENDMERCH. ALL RIGHTS RESERVED.</span>
          <span className="mt-2 sm:mt-0 font-mono">
            MADE IN BANGLADESH {"//"} DHAKA CITY
          </span>
        </div>
      </div>
    </footer>
  );
}
