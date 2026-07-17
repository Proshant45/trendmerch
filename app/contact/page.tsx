"use client";

import React, { useState } from "react";
import Link from "next/link";
import { Mail, MessageSquare, Clock, Phone } from "lucide-react";
import { toast } from "sonner";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";

const inputClass =
  "min-h-11 w-full rounded-md border border-border bg-background px-3 text-sm text-foreground placeholder:text-muted-foreground focus:border-brand-accent-ink focus:outline-none focus:ring-1 focus:ring-brand-accent-ink transition-colors";
const labelClass =
  "text-xs font-semibold uppercase tracking-[0.02em] text-muted-foreground";

export default function Contact() {
  const [formData, setFormData] = useState({
    name: "",
    email: "",
    phone: "",
    subject: "general",
    message: "",
  });
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>
  ) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    // Bangladesh phone number regex validation
    const bdPhoneRegex = /^(?:\+?88)?01[3-9]\d{8}$/;
    if (!bdPhoneRegex.test(formData.phone.replace(/\s+/g, ""))) {
      toast.error("Invalid phone number", {
        description: "Please enter a valid 11-digit Bangladeshi mobile number (e.g., 01712345678).",
      });
      return;
    }

    setIsSubmitting(true);

    // Simulate API request
    setTimeout(() => {
      toast.success("Message sent successfully", {
        description: `Thanks ${formData.name}. We will get back to you within 24 hours.`,
      });
      setFormData({
        name: "",
        email: "",
        phone: "",
        subject: "general",
        message: "",
      });
      setIsSubmitting(false);
    }, 1200);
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
                      <span className="mt-0.5 block text-sm text-muted-foreground">support@trendmerch.com</span>
                    </div>
                  </div>

                  {/* Channel 2: Hotline */}
                  <div className="flex items-start gap-4 rounded-xl border border-border bg-card p-4">
                    <div className="rounded-lg bg-secondary p-2 text-foreground shrink-0">
                      <Phone className="h-5 w-5" aria-hidden />
                    </div>
                    <div>
                      <span className="block text-sm font-semibold text-foreground">Direct line / WhatsApp</span>
                      <span className="mt-0.5 block font-mono text-sm text-muted-foreground">+880 1700-000000</span>
                    </div>
                  </div>

                  {/* Channel 3: Social Leads */}
                  <div className="flex items-start gap-4 rounded-xl border border-border bg-card p-4">
                    <div className="rounded-lg bg-secondary p-2 text-foreground shrink-0">
                      <MessageSquare className="h-5 w-5" aria-hidden />
                    </div>
                    <div>
                      <span className="block text-sm font-semibold text-foreground">Social leads</span>
                      <span className="mt-0.5 block text-sm leading-6 text-muted-foreground">
                        Shoot a DM to our{" "}
                        <Link href="https://facebook.com" target="_blank" className="font-medium text-brand-accent-ink hover:underline">
                          Facebook Page
                        </Link>{" "}
                        or{" "}
                        <Link href="https://instagram.com" target="_blank" className="font-medium text-brand-accent-ink hover:underline">
                          Instagram DMs
                        </Link>{" "}
                        for quick assistance.
                      </span>
                    </div>
                  </div>

                  {/* Channel 4: Support Hours */}
                  <div className="flex items-start gap-4 rounded-xl border border-border bg-card p-4">
                    <div className="rounded-lg bg-secondary p-2 text-foreground shrink-0">
                      <Clock className="h-5 w-5" aria-hidden />
                    </div>
                    <div>
                      <span className="block text-sm font-semibold text-foreground">Operational hours</span>
                      <span className="mt-0.5 block text-sm text-muted-foreground">Everyday: 10:00 AM – 08:00 PM</span>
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

                  <form onSubmit={handleSubmit} className="mt-6 space-y-5">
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
                          <option value="custom">Custom merchandise request</option>
                          <option value="bulk">Bulk / team merchandise request</option>
                        </select>
                      </div>
                    </div>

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
                  </form>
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
