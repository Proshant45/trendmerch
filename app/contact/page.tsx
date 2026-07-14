"use client";

import React, { useState } from "react";
import Link from "next/link";
import { Space_Grotesk } from "next/font/google";
import { Mail, MessageSquare, Clock, Phone } from "lucide-react";
import { toast } from "sonner";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
});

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
      toast.error("Invalid Phone Number", {
        description: "Please enter a valid 11-digit Bangladeshi mobile number (e.g., 01712345678).",
      });
      return;
    }

    setIsSubmitting(true);

    // Simulate API request
    setTimeout(() => {
      toast.success("Message Sent Successfully!", {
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
      <div
        className={`${spaceGrotesk.variable} bg-background text-foreground min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Contact Hero Section */}
        <section className="relative overflow-hidden border-b border-border bg-muted/20 py-12 md:py-16">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <span className="text-[10px] font-black uppercase tracking-widest text-brand-accent-ink block mb-2">
              ● Operations & Customer Support
            </span>
            <h1 className="font-[family-name:var(--font-space-grotesk)] text-3xl sm:text-4xl md:text-5xl font-black uppercase tracking-tight text-foreground">
              Get in Touch
            </h1>
            <p className="mt-2 text-muted-foreground text-xs sm:text-sm max-w-xl font-medium leading-relaxed">
              Ask about an order or start a custom or bulk merchandise request. For production work, include the product type, artwork or reference, quantity, deadline, and delivery location.
            </p>
          </div>
        </section>

        {/* Form and Details Section */}
        <section className="py-12 md:py-16 flex-1">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 items-start">
              {/* Left Column: Support Channels */}
              <div className="lg:col-span-5 space-y-8">
                <div>
                  <span className="text-[10px] font-black uppercase tracking-widest text-brand-accent-ink block mb-2">
                    {"// Direct Channels"}
                  </span>
                  <h2 className="font-[family-name:var(--font-space-grotesk)] text-xl sm:text-2xl font-black uppercase tracking-tight text-foreground">
                    Official Support
                  </h2>
                </div>

                <div className="space-y-4">
                  {/* Channel 1: Email */}
                  <div className="flex items-start space-x-4 p-4 rounded-xl border border-border bg-card shadow-sm">
                    <div className="rounded-lg p-2 bg-muted text-brand-accent-ink flex-shrink-0">
                      <Mail className="h-5 w-5" />
                    </div>
                    <div>
                      <span className="block text-xs font-black uppercase text-foreground">Email Us</span>
                      <span className="text-xs text-muted-foreground font-bold block mt-0.5">support@trendmerch.com</span>
                    </div>
                  </div>

                  {/* Channel 2: Hotline */}
                  <div className="flex items-start space-x-4 p-4 rounded-xl border border-border bg-card shadow-sm">
                    <div className="rounded-lg p-2 bg-muted text-brand-accent-ink flex-shrink-0">
                      <Phone className="h-5 w-5" />
                    </div>
                    <div>
                      <span className="block text-xs font-black uppercase text-foreground">Direct Line / WhatsApp</span>
                      <span className="text-xs text-muted-foreground font-bold block mt-0.5">+880 1700-000000</span>
                    </div>
                  </div>

                  {/* Channel 3: Social Leads */}
                  <div className="flex items-start space-x-4 p-4 rounded-xl border border-border bg-card shadow-sm">
                    <div className="rounded-lg p-2 bg-muted text-brand-accent-ink flex-shrink-0">
                      <MessageSquare className="h-5 w-5" />
                    </div>
                    <div>
                      <span className="block text-xs font-black uppercase text-foreground">Social Leads</span>
                      <span className="text-xs text-muted-foreground font-medium block mt-0.5">
                        Shoot a DM to our{" "}
                        <Link href="https://facebook.com" target="_blank" className="text-brand-accent-ink font-bold hover:underline">
                          Facebook Page
                        </Link>{" "}
                        or{" "}
                        <Link href="https://instagram.com" target="_blank" className="text-brand-accent-ink font-bold hover:underline">
                          Instagram DMs
                        </Link>{" "}
                        for quick assistance.
                      </span>
                    </div>
                  </div>

                  {/* Channel 4: Support Hours */}
                  <div className="flex items-start space-x-4 p-4 rounded-xl border border-border bg-card shadow-sm">
                    <div className="rounded-lg p-2 bg-muted text-brand-accent-ink flex-shrink-0">
                      <Clock className="h-5 w-5" />
                    </div>
                    <div>
                      <span className="block text-xs font-black uppercase text-foreground">Operational Hours</span>
                      <span className="text-xs text-muted-foreground font-bold block mt-0.5">Everyday: 10:00 AM - 08:00 PM</span>
                    </div>
                  </div>
                </div>
              </div>

              {/* Right Column: Contact Form */}
              <div className="lg:col-span-7">
                <div className="p-6 sm:p-8 rounded-2xl border border-border bg-card shadow-md">
                  <span className="text-[10px] font-black uppercase tracking-widest text-brand-accent-ink block mb-4">
                    {"// Submit a Ticket"}
                  </span>

                  <form onSubmit={handleSubmit} className="space-y-4">
                    {/* Name & Email Group */}
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="name" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                          Full Name
                        </label>
                        <input
                          type="text"
                          id="name"
                          name="name"
                          required
                          value={formData.name}
                          onChange={handleChange}
                          placeholder="YOUR NAME"
                          className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground placeholder-muted-foreground/60 focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                        />
                      </div>

                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="email" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                          Email Address
                        </label>
                        <input
                          type="email"
                          id="email"
                          name="email"
                          required
                          value={formData.email}
                          onChange={handleChange}
                          placeholder="YOUR EMAIL"
                          className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground placeholder-muted-foreground/60 focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                        />
                      </div>
                    </div>

                    {/* Phone & Subject Group */}
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="phone" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                          Phone Number Identity
                        </label>
                        <input
                          type="tel"
                          id="phone"
                          name="phone"
                          required
                          value={formData.phone}
                          onChange={handleChange}
                          placeholder="E.G., 017XXXXXXXX"
                          className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground placeholder-muted-foreground/60 focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                        />
                      </div>

                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="subject" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                          Inquiry Subject
                        </label>
                        <select
                          id="subject"
                          name="subject"
                          value={formData.subject}
                          onChange={handleChange}
                          className="rounded bg-muted border border-border px-3 py-[9px] text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all h-[38px] cursor-pointer"
                        >
                          <option value="general">GENERAL SUPPORT</option>
                          <option value="order">ORDER / SHIPMENT QUERY</option>
                          <option value="payment">MANUAL PAYMENT VERIFICATION HELP</option>
                          <option value="custom">CUSTOM MERCHANDISE REQUEST</option>
                          <option value="bulk">BULK / TEAM MERCHANDISE REQUEST</option>
                        </select>
                      </div>
                    </div>

                    {/* Message */}
                    <div className="flex flex-col space-y-1.5">
                      <label htmlFor="message" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                        Inquiry Details
                      </label>
                      <textarea
                        id="message"
                        name="message"
                        required
                        rows={5}
                        value={formData.message}
                        onChange={handleChange}
                        placeholder="FOR CUSTOM WORK: PRODUCT TYPE, ARTWORK OR REFERENCE, QUANTITY, DEADLINE, BUDGET, AND DELIVERY LOCATION"
                        className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground placeholder-muted-foreground/60 focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all resize-none"
                      />
                    </div>

                    {/* Submit Button */}
                    <button
                      type="submit"
                      disabled={isSubmitting}
                      className="w-full py-3 bg-brand-accent hover:bg-brand-accent-hover disabled:bg-muted text-white disabled:text-muted-foreground font-black text-xs uppercase tracking-widest rounded transition-all active:scale-[0.98] cursor-pointer flex items-center justify-center space-x-2"
                    >
                      {isSubmitting ? (
                        <span>SENDING...</span>
                      ) : (
                        <span>SUBMIT SUPPORT TICKET</span>
                      )}
                    </button>
                  </form>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Footer */}
        <Footer />

        {/* Global Cart Sidebar */}
        <CartDrawer />
      </div>
    </CartProvider>
  );
}
