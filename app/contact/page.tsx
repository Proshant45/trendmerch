"use client";

import React, { useState } from "react";
import Link from "next/link";
import { CheckCircle2, Mail, MessageSquare, Phone } from "lucide-react";
import { submitSupportRequestAction } from "@/features/site-operations/public-actions";
import { useStorefrontConfiguration } from "@/components/storefront/use-storefront-configuration";
import { SocialIcon, socialIconLinkClass } from "@/components/storefront/social-icon";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";

const inputClass =
  "min-h-11 w-full rounded-md border border-border bg-background px-3 text-sm text-foreground placeholder:text-muted-foreground focus:border-brand-accent-ink focus:outline-none focus:ring-1 focus:ring-brand-accent-ink transition-colors";
const labelClass =
  "text-xs font-semibold uppercase tracking-[0.02em] text-muted-foreground";

export default function Contact() {
  const profile = useStorefrontConfiguration()?.business_profile;
  const [formData, setFormData] = useState({
    name: "",
    email: "",
    phone: "",
    subject: "general",
    claimed_order_number: "",
    message: "",
  });
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [submissionReference, setSubmissionReference] = useState<string | null>(null);
  const [submissionError, setSubmissionError] = useState<string | null>(null);

  const handleChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>
  ) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    // Bangladesh phone number regex validation
    const bdPhoneRegex = /^(?:\+?88)?01[3-9]\d{8}$/;
    if (!bdPhoneRegex.test(formData.phone.replace(/\s+/g, ""))) {
      setSubmissionError("Enter a valid 11-digit Bangladeshi mobile number, for example 01712345678.");
      return;
    }

    setIsSubmitting(true);
    setSubmissionError(null);

    try {
      const result = await submitSupportRequestAction({ name: formData.name, email: formData.email, phone: formData.phone, category: formData.subject, message: formData.message, claimed_order_number: formData.claimed_order_number || undefined });
      setSubmissionReference(result.reference_number);
      setFormData({
        name: "",
        email: "",
        phone: "",
        subject: "general",
        claimed_order_number: "",
        message: "",
      });
    } catch (error) {
      setSubmissionError(error instanceof Error ? error.message : "We could not submit your support request. Please try again.");
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <CartProvider>
      <div className="bg-background text-foreground min-h-screen flex flex-col font-sans antialiased">
        <Navbar />

        {/* Contact Hero Section */}
        <section className="border-b border-border py-12 sm:py-16">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <p className="text-xs font-semibold uppercase tracking-[0.08em] text-muted-foreground">
              Operations & customer support
            </p>
            <h1 className="mt-3 text-balance text-4xl font-bold tracking-[-0.035em] text-foreground sm:text-5xl">
              Get in touch
            </h1>
            <p className="mt-3 max-w-xl text-pretty text-sm leading-6 text-muted-foreground sm:text-base">
              Ask about an order or start a custom or bulk merchandise request. For production work, include the product type, artwork or reference, quantity, deadline, and delivery location.
            </p>
          </div>
        </section>

        {/* Form and Details Section */}
        <section className="py-12 md:py-16 flex-1">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 items-start">
              {/* Left Column: Support Channels */}
              <div className="lg:col-span-5 space-y-6">
                <h2 className="text-xl font-semibold tracking-[-0.02em] text-foreground">
                  Official support
                </h2>

                <div className="space-y-3">
                  {/* Channel 1: Email */}
                  <div className="flex items-start gap-4 rounded-xl border border-border bg-card p-4">
                    <div className="rounded-lg bg-secondary p-2 text-foreground shrink-0">
                      <Mail className="h-5 w-5" aria-hidden />
                    </div>
                    <div>
                      <span className="block text-sm font-semibold text-foreground">Email us</span>
                      <span className="mt-0.5 block text-sm text-muted-foreground">{profile?.email ?? "Email unavailable"}</span>
                    </div>
                  </div>

                  {/* Channel 2: Hotline */}
                  <div className="flex items-start gap-4 rounded-xl border border-border bg-card p-4">
                    <div className="rounded-lg bg-secondary p-2 text-foreground shrink-0">
                      <Phone className="h-5 w-5" aria-hidden />
                    </div>
                    <div>
                      <span className="block text-sm font-semibold text-foreground">Business phone</span>
                      <span className="mt-0.5 block font-mono text-sm text-muted-foreground">{profile?.phone ?? "Phone unavailable"}</span>
                    </div>
                  </div>

                  {/* Channel 3: Social Leads */}
                  <div className="flex items-start gap-4 rounded-xl border border-border bg-card p-4">
                    <div className="rounded-lg bg-secondary p-2 text-foreground shrink-0">
                      <MessageSquare className="h-5 w-5" aria-hidden />
                    </div>
                    <div>
                      <span className="block text-sm font-semibold text-foreground">Social channels</span>
                      {profile?.social_links.length ? (
                        <div className="mt-1 flex flex-wrap items-center gap-1" aria-label="TrendMerch social media">
                          {profile.social_links.map((social) => (
                            <Link
                              key={social.id}
                              href={social.url}
                              target="_blank"
                              rel="noreferrer"
                              aria-label={`Follow TrendMerch on ${social.platform}`}
                              title={social.platform[0].toUpperCase() + social.platform.slice(1)}
                              className={socialIconLinkClass(social.platform)}
                            >
                              <SocialIcon platform={social.platform} />
                            </Link>
                          ))}
                        </div>
                      ) : <span className="mt-0.5 block text-sm text-muted-foreground">Social channels unavailable</span>}
                    </div>
                  </div>

                </div>
              </div>

              {/* Right Column: Contact Form */}
              <div className="lg:col-span-7">
                <div className="rounded-xl border border-border bg-card p-6 sm:p-8">
                  <h2 className="text-xl font-semibold tracking-[-0.02em] text-foreground">
                    Submit a ticket
                  </h2>

                  {submissionReference ? (
                    <div className="mt-6 rounded-lg bg-secondary p-5" role="status" aria-live="polite">
                      <div className="flex items-start gap-3">
                        <CheckCircle2 className="mt-0.5 size-5 shrink-0 text-success" aria-hidden />
                        <div>
                          <h3 className="font-semibold text-foreground">Your support ticket is confirmed</h3>
                          <p className="mt-1 text-sm leading-6 text-muted-foreground">Keep this reference number. Our support team will use it when following up with you.</p>
                          <p className="mt-4 text-xs font-semibold text-muted-foreground">SUPPORT REFERENCE</p>
                          <p className="mt-1 font-mono text-lg font-bold tracking-wide text-foreground">{submissionReference}</p>
                        </div>
                      </div>
                      <button
                        type="button"
                        onClick={() => setSubmissionReference(null)}
                        className="mt-5 min-h-10 rounded-md border border-border bg-background px-4 text-sm font-semibold text-foreground transition-colors hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2"
                      >
                        Submit another ticket
                      </button>
                    </div>
                  ) : <form onSubmit={handleSubmit} className="mt-6 space-y-5">
                    {/* Name & Email Group */}
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="name" className={labelClass}>
                          Full name
                        </label>
                        <input
                          type="text"
                          id="name"
                          name="name"
                          required
                          value={formData.name}
                          onChange={handleChange}
                          placeholder="Your name"
                          className={inputClass}
                        />
                      </div>

                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="email" className={labelClass}>
                          Email address
                        </label>
                        <input
                          type="email"
                          id="email"
                          name="email"
                          required
                          value={formData.email}
                          onChange={handleChange}
                          placeholder="you@example.com"
                          className={inputClass}
                        />
                      </div>
                    </div>

                    {submissionError ? <p className="rounded-md bg-destructive/10 px-3 py-2.5 text-sm font-medium text-destructive" role="alert">{submissionError}</p> : null}

                    {/* Phone & Subject Group */}
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="phone" className={labelClass}>
                          Phone number
                        </label>
                        <input
                          type="tel"
                          id="phone"
                          name="phone"
                          required
                          value={formData.phone}
                          onChange={handleChange}
                          placeholder="017XXXXXXXX"
                          className={inputClass}
                        />
                      </div>

                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="subject" className={labelClass}>
                          Inquiry subject
                        </label>
                        <select
                          id="subject"
                          name="subject"
                          value={formData.subject}
                          onChange={handleChange}
                          className={`${inputClass} cursor-pointer`}
                        >
                          <option value="general">General support</option>
                          <option value="order">Order / shipment query</option>
                          <option value="payment">Manual payment verification help</option>
                          <option value="account">Account help</option>
                          <option value="delivery">Delivery query</option>
                          <option value="return">Return help</option>
                        </select>
                      </div>
                    </div>

                    {(["order", "payment", "delivery", "return"].includes(formData.subject)) ? <div className="flex flex-col space-y-1.5"><label htmlFor="claimed_order_number" className={labelClass}>Order number</label><input id="claimed_order_number" name="claimed_order_number" value={formData.claimed_order_number} onChange={handleChange} placeholder="TM-…" className={inputClass} /></div> : null}

                    {/* Message */}
                    <div className="flex flex-col space-y-1.5">
                      <label htmlFor="message" className={labelClass}>
                        Inquiry details
                      </label>
                      <textarea
                        id="message"
                        name="message"
                        required
                        rows={5}
                        value={formData.message}
                        onChange={handleChange}
                        placeholder="For custom work: product type, artwork or reference, quantity, deadline, budget, and delivery location"
                        className={`${inputClass} resize-none py-2.5`}
                      />
                    </div>

                    {/* Submit Button */}
                    <button
                      type="submit"
                      disabled={isSubmitting}
                      className="flex min-h-11 w-full items-center justify-center rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 disabled:cursor-not-allowed disabled:opacity-45"
                    >
                      {isSubmitting ? "Sending…" : "Submit support ticket"}
                    </button>
                  </form>}
                </div>
              </div>
            </div>
          </div>
        </section>

        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  );
}
