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
        className={`${spaceGrotesk.variable} dark bg-[#09090b] text-white min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Contact Hero Section */}
        <section className="relative overflow-hidden border-b border-white/5 py-12 md:py-16">
          {/* Cyberpunk Grid Background */}
          <div className="absolute inset-0 -z-20 cyber-grid opacity-50 [mask-image:radial-gradient(ellipse_at_center,transparent_20%,black_80%)] pointer-events-none" />
          <div className="absolute inset-0 -z-10 bg-gradient-to-b from-transparent via-[#09090b]/40 to-[#09090b] pointer-events-none" />

          {/* Ambient Glows */}
          <div className="absolute right-[-10%] top-[10%] -z-10 h-[300px] w-[300px] rounded-full bg-[#8aff00]/5 blur-[120px] pointer-events-none" />
          <div className="absolute left-[-10%] bottom-[10%] -z-10 h-[250px] w-[250px] rounded-full bg-purple-500/5 blur-[90px] pointer-events-none" />

          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <span className="text-[10px] font-black uppercase tracking-widest text-[#8aff00] block mb-2">
              ● Operations & Customer Support
            </span>
            <h1 className="font-[family-name:var(--font-space-grotesk)] text-3xl sm:text-4xl md:text-5xl font-black uppercase tracking-tight text-white">
              Get in Touch
            </h1>
            <p className="mt-2 text-zinc-400 text-xs sm:text-sm max-w-xl font-medium leading-relaxed">
              Have an issue with your order, payment verification, or looking to submit a custom/bulk streetwear design request? Reach out to our Dhaka support team.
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
                  <span className="text-[10px] font-black uppercase tracking-widest text-[#8aff00] block mb-2">
                    {"// Direct Channels"}
                  </span>
                  <h2 className="font-[family-name:var(--font-space-grotesk)] text-xl sm:text-2xl font-black uppercase tracking-tight text-white">
                    Official Support
                  </h2>
                </div>

                <div className="space-y-4">
                  {/* Channel 1: Email */}
                  <div className="flex items-start space-x-4 p-4 rounded-xl border border-white/5 bg-zinc-900/20">
                    <div className="rounded-lg p-2 bg-zinc-800/80 text-[#8aff00] flex-shrink-0">
                      <Mail className="h-5 w-5" />
                    </div>
                    <div>
                      <span className="block text-xs font-black uppercase text-white">Email Us</span>
                      <span className="text-xs text-zinc-400 font-bold block mt-0.5">support@trendmerch.com</span>
                    </div>
                  </div>

                  {/* Channel 2: Hotline */}
                  <div className="flex items-start space-x-4 p-4 rounded-xl border border-white/5 bg-zinc-900/20">
                    <div className="rounded-lg p-2 bg-zinc-800/80 text-[#8aff00] flex-shrink-0">
                      <Phone className="h-5 w-5" />
                    </div>
                    <div>
                      <span className="block text-xs font-black uppercase text-white">Direct Line / WhatsApp</span>
                      <span className="text-xs text-zinc-400 font-bold block mt-0.5">+880 1700-000000</span>
                    </div>
                  </div>

                  {/* Channel 3: Social Leads */}
                  <div className="flex items-start space-x-4 p-4 rounded-xl border border-white/5 bg-zinc-900/20">
                    <div className="rounded-lg p-2 bg-zinc-800/80 text-[#8aff00] flex-shrink-0">
                      <MessageSquare className="h-5 w-5" />
                    </div>
                    <div>
                      <span className="block text-xs font-black uppercase text-white">Social Leads</span>
                      <span className="text-xs text-zinc-400 font-medium block mt-0.5">
                        Shoot a DM to our{" "}
                        <Link href="https://facebook.com" target="_blank" className="text-[#8aff00] font-bold hover:underline">
                          Facebook Page
                        </Link>{" "}
                        or{" "}
                        <Link href="https://instagram.com" target="_blank" className="text-[#8aff00] font-bold hover:underline">
                          Instagram DMs
                        </Link>{" "}
                        for quick assistance.
                      </span>
                    </div>
                  </div>

                  {/* Channel 4: Support Hours */}
                  <div className="flex items-start space-x-4 p-4 rounded-xl border border-white/5 bg-zinc-900/20">
                    <div className="rounded-lg p-2 bg-zinc-800/80 text-[#8aff00] flex-shrink-0">
                      <Clock className="h-5 w-5" />
                    </div>
                    <div>
                      <span className="block text-xs font-black uppercase text-white">Operational Hours</span>
                      <span className="text-xs text-zinc-400 font-bold block mt-0.5">Everyday: 10:00 AM - 08:00 PM</span>
                    </div>
                  </div>
                </div>
              </div>

              {/* Right Column: Contact Form */}
              <div className="lg:col-span-7">
                <div className="p-6 sm:p-8 rounded-2xl border border-white/10 bg-zinc-900/40 shadow-2xl">
                  <span className="text-[10px] font-black uppercase tracking-widest text-[#8aff00] block mb-4">
                    {"// Submit a Ticket"}
                  </span>

                  <form onSubmit={handleSubmit} className="space-y-4">
                    {/* Name & Email Group */}
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="name" className="text-[9px] font-black uppercase tracking-wider text-zinc-400">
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
                          className="rounded bg-zinc-900 border border-white/10 px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-white placeholder-zinc-600 focus:outline-none focus:border-[#8aff00] focus:ring-1 focus:ring-[#8aff00] transition-all"
                        />
                      </div>

                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="email" className="text-[9px] font-black uppercase tracking-wider text-zinc-400">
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
                          className="rounded bg-zinc-900 border border-white/10 px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-white placeholder-zinc-600 focus:outline-none focus:border-[#8aff00] focus:ring-1 focus:ring-[#8aff00] transition-all"
                        />
                      </div>
                    </div>

                    {/* Phone & Subject Group */}
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="phone" className="text-[9px] font-black uppercase tracking-wider text-zinc-400">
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
                          className="rounded bg-zinc-900 border border-white/10 px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-white placeholder-zinc-600 focus:outline-none focus:border-[#8aff00] focus:ring-1 focus:ring-[#8aff00] transition-all"
                        />
                      </div>

                      <div className="flex flex-col space-y-1.5">
                        <label htmlFor="subject" className="text-[9px] font-black uppercase tracking-wider text-zinc-400">
                          Inquiry Subject
                        </label>
                        <select
                          id="subject"
                          name="subject"
                          value={formData.subject}
                          onChange={handleChange}
                          className="rounded bg-zinc-900 border border-white/10 px-3 py-[9px] text-xs font-bold uppercase tracking-wider text-white focus:outline-none focus:border-[#8aff00] focus:ring-1 focus:ring-[#8aff00] transition-all h-[38px] cursor-pointer"
                        >
                          <option value="general">GENERAL SUPPORT</option>
                          <option value="order">ORDER / SHIPMENT QUERY</option>
                          <option value="payment">MANUAL PAYMENT VERIFICATION HELP</option>
                          <option value="custom_bulk">CUSTOM OR BULK DESIGN REQUEST</option>
                        </select>
                      </div>
                    </div>

                    {/* Message */}
                    <div className="flex flex-col space-y-1.5">
                      <label htmlFor="message" className="text-[9px] font-black uppercase tracking-wider text-zinc-400">
                        Inquiry Details
                      </label>
                      <textarea
                        id="message"
                        name="message"
                        required
                        rows={5}
                        value={formData.message}
                        onChange={handleChange}
                        placeholder="PROVIDE ALL DETAILS (E.G. ORDER ID, BKASH TRANSACTION ID, COURIER CODE)"
                        className="rounded bg-zinc-900 border border-white/10 px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-white placeholder-zinc-600 focus:outline-none focus:border-[#8aff00] focus:ring-1 focus:ring-[#8aff00] transition-all resize-none"
                      />
                    </div>

                    {/* Submit Button */}
                    <button
                      type="submit"
                      disabled={isSubmitting}
                      className="w-full py-3 bg-[#8aff00] hover:bg-[#a3ff33] disabled:bg-zinc-800 text-black disabled:text-zinc-600 font-black text-xs uppercase tracking-widest rounded transition-all active:scale-[0.98] cursor-pointer flex items-center justify-center space-x-2"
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
