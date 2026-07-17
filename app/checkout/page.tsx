"use client";

import React, { useState, useEffect, useMemo } from "react";
import Link from "next/link";
import Image from "next/image";
import { useRouter } from "next/navigation";
import { Space_Grotesk } from "next/font/google";
import { ArrowLeft, Landmark, Truck, Wallet, ShieldAlert, Loader2 as Loader2Icon } from "lucide-react";
import { toast } from "sonner";

import { CartProvider, cartItemVariantLabel, cartKey, useCart } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";
import { ManualPaymentInstructions } from "@/components/storefront/manual-payment-instructions";
import { PreorderPromisePanel } from "@/components/storefront/preorder-promise-panel";
import { checkCustomerAuth } from "@/features/auth/actions/customer-session";
import { checkoutPreorderAction, checkoutReadyStockAction, quotePreorderAction, quoteReadyStockAction, submitPaymentAttemptAction, updateCustomerProfileAction } from "@/features/customer/actions/customer-api";
import { clearCheckoutIdempotencyKey, getCheckoutIdempotencyKey } from "@/lib/idempotency";
import { poishaToTaka } from "@/lib/format/money";
import { listPublicManualPaymentMethods, type ManualPaymentMethodCode, type PublicManualPaymentMethod } from "@/lib/api/payment-methods";

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
});

const CHECKOUT_IDEMPOTENCY_STORAGE_KEY = "trendmerch_checkout_idempotency";
const PAYMENT_IDEMPOTENCY_STORAGE_KEY = "trendmerch_payment_idempotency";

function CheckoutForm() {
  const router = useRouter();
  const { cart, cartTotal, clearCart } = useCart();

  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [isLoadingAuth, setIsLoadingAuth] = useState(true);

  const [couponInput, setCouponInput] = useState("");
  const [appliedCoupon, setAppliedCoupon] = useState<{
    code: string;
    type: "percent" | "flat" | "freeship";
    value: number;
  } | null>(null);

  const [shippingInfo, setShippingInfo] = useState({
    name: "",
    email: "",
    phone: "",
    address: "",
    district: "Dhaka",
    zone: "inside_dhaka", // inside_dhaka or outside_dhaka
  });

  const [paymentMethod, setPaymentMethod] = useState<"manual" | "cod">("cod");
  const [manualPaymentMethod, setManualPaymentMethod] = useState<ManualPaymentMethodCode>("bkash_manual");
  const [manualPaymentMethods, setManualPaymentMethods] = useState<PublicManualPaymentMethod[] | null>(null);
  const [paymentInfo, setPaymentInfo] = useState({
    senderNumber: "",
    txId: "",
  });

  const [isSubmitting, setIsSubmitting] = useState(false);
  const [quote, setQuote] = useState<Awaited<ReturnType<typeof quoteReadyStockAction>> | null>(null);
  const [preorderQuote, setPreorderQuote] = useState<Awaited<ReturnType<typeof quotePreorderAction>> | null>(null);
  const [preorderQuoteError, setPreorderQuoteError] = useState("");
  const [quoteRefresh, setQuoteRefresh] = useState(0);

  // Verify auth on mount
  useEffect(() => {
    async function initAuth() {
      try {
        const auth = await checkCustomerAuth();
        if (auth.authenticated && auth.user) {
          setIsAuthenticated(true);
          setShippingInfo({
            name: auth.user.name || "",
            email: auth.user.email || "",
            phone: auth.user.phone_normalized || "",
            address: auth.user.default_address || "",
            district: auth.user.default_district || "Dhaka",
            zone: auth.user.default_district === "Dhaka" || !auth.user.default_district ? "inside_dhaka" : "outside_dhaka",
          });
        } else {
          toast.error("Authentication Required", {
            description: "Please log in to proceed to checkout.",
          });
          router.push("/login");
        }
      } catch {
        router.push("/login");
      } finally {
        setIsLoadingAuth(false);
      }
    }
    initAuth();
  }, [router]);

  useEffect(() => {
    listPublicManualPaymentMethods()
      .then((methods) => {
        setManualPaymentMethods(methods);
        setManualPaymentMethod((current) =>
          methods.some((method) => method.method === current) || !methods[0]
            ? current
            : methods[0].method,
        );
      })
      .catch(() => setManualPaymentMethods([]));
  }, []);

  // Check if cart has preorder campaign items
  const hasPreorders = useMemo(() => {
    return cart.some((item) => item.type === "preorder");
  }, [cart]);

  // Adjust payment method if COD is locked out by preorder items
  useEffect(() => {
    if (hasPreorders && paymentMethod === "cod") {
      // eslint-disable-next-line react-hooks/set-state-in-effect
      setPaymentMethod("manual");
    }
  }, [hasPreorders, paymentMethod]);

  useEffect(() => {
    if (!isAuthenticated || cart.length === 0 || hasPreorders) return;
    const timer = window.setTimeout(() => {
      quoteReadyStockAction({
        delivery_zone: shippingInfo.zone,
        coupon_code: appliedCoupon?.code,
        items: cart.map((item) => ({ variant_id: item.variantId ?? item.id, quantity: item.quantity })),
      }).then(setQuote).catch((error: unknown) => {
        setQuote(null);
        if (appliedCoupon?.code) {
          setAppliedCoupon(null);
          toast.error("Coupon could not be applied", {
            description: error instanceof Error ? error.message : "The code is invalid or not eligible for this order.",
          });
        }
      });
    }, 250);
    return () => window.clearTimeout(timer);
  }, [isAuthenticated, cart, shippingInfo.zone, appliedCoupon?.code, hasPreorders]);

  useEffect(() => {
    if (!isAuthenticated || cart.length === 0 || !hasPreorders) return;
    const invalid = cart.some((item) => !item.productId || !item.variantId || !item.dropId);
    const timer = window.setTimeout(() => {
      if (invalid || new Set(cart.map((item) => item.dropId)).size !== 1) {
        setPreorderQuote(null);
        setPreorderQuoteError("This preorder cart is outdated. Add the items again from the live drop.");
        return;
      }
      setPreorderQuote(null);
      setPreorderQuoteError("");
      quotePreorderAction({
        customer_name: "",
        delivery_address: "Quote only",
        district: "",
        area: undefined,
        delivery_zone: shippingInfo.zone,
        primary_payment_method: manualPaymentMethod,
        coupon_code: appliedCoupon?.code,
        items: cart.map((item) => ({
          product_id: item.productId!, variant_id: item.variantId!, drop_id: item.dropId!, quantity: item.quantity,
        })),
      }).then(setPreorderQuote).catch((error: unknown) => {
        setPreorderQuote(null);
        setPreorderQuoteError(error instanceof Error ? error.message : "This preorder can no longer be quoted.");
      });
    }, 250);
    return () => window.clearTimeout(timer);
  }, [isAuthenticated, cart, hasPreorders, shippingInfo.zone, manualPaymentMethod, appliedCoupon?.code, quoteRefresh]);

  useEffect(() => {
    if (!preorderQuote) return;
    const delay = Math.max(0, new Date(preorderQuote.expires_at).getTime() - Date.now());
    const timer = window.setTimeout(() => {
      setPreorderQuote(null);
      setQuoteRefresh((value) => value + 1);
    }, delay);
    return () => window.clearTimeout(timer);
  }, [preorderQuote]);

  // Calculate dynamic shipping cost
  const shippingFee = useMemo(() => {
    if (cart.length === 0) return 0;
    return shippingInfo.zone === "inside_dhaka" ? 80 : 130;
  }, [shippingInfo.zone, cart.length]);

  const discountAmount = useMemo(() => {
    if (!appliedCoupon) return 0;
    if (appliedCoupon.type === "percent") {
      return (cartTotal * appliedCoupon.value) / 100;
    }
    if (appliedCoupon.type === "flat") {
      return appliedCoupon.value;
    }
    if (appliedCoupon.type === "freeship") {
      return shippingFee;
    }
    return 0;
  }, [appliedCoupon, cartTotal, shippingFee]);

  const grandTotal = useMemo(() => {
    return Math.max(0, cartTotal + shippingFee - discountAmount);
  }, [cartTotal, shippingFee, discountAmount]);

  const displayedSubtotal = hasPreorders ? (preorderQuote ? poishaToTaka(preorderQuote.subtotal) : 0) : quote ? poishaToTaka(quote.subtotal) : cartTotal;
  const displayedShippingFee = hasPreorders
    ? preorderQuote ? poishaToTaka(preorderQuote.delivery_charge - preorderQuote.coupon_shipping_discount) : 0
    : quote
    ? poishaToTaka(quote.delivery_charge - quote.coupon_shipping_discount)
    : shippingFee;
  const displayedDiscountAmount = hasPreorders ? (preorderQuote ? poishaToTaka(preorderQuote.coupon_discount) : 0) : quote ? poishaToTaka(quote.discount) : discountAmount;
  const displayedGrandTotal = hasPreorders ? (preorderQuote ? poishaToTaka(preorderQuote.total) : 0) : quote ? poishaToTaka(quote.total) : grandTotal;
  const paymentDueNow = hasPreorders
    ? preorderQuote ? poishaToTaka(preorderQuote.amount_due_now) : 0
    : displayedGrandTotal;
  const manualPaymentAvailable = Boolean(
    manualPaymentMethods?.some((method) => method.method === manualPaymentMethod),
  );

  const couponLabel = useMemo(() => {
    if (!appliedCoupon) return "";
    const quoteMatches =
      quote?.coupon_code && quote.coupon_code.toUpperCase() === appliedCoupon.code.toUpperCase();
    if (quoteMatches && quote) {
      if (quote.coupon_type === "percentage") {
        const pct = quote.subtotal > 0 ? Math.round((quote.coupon_discount / quote.subtotal) * 100) : 0;
        return `${pct}% Off Subtotal`;
      }
      if (quote.coupon_type === "fixed") {
        return `${poishaToTaka(quote.coupon_discount)} BDT Off`;
      }
      if (quote.coupon_type === "free_shipping") {
        return "Free Shipping";
      }
    }
    return "Applying coupon…";
  }, [appliedCoupon, quote]);

  const handleApplyCoupon = (e: React.MouseEvent) => {
    e.preventDefault();
    const code = couponInput.trim().toUpperCase();
    if (!code) return;

    setAppliedCoupon({ code, type: "percent", value: 0 });
    setQuote(null);
    toast.info("Checking coupon…");
    setCouponInput("");
  };

  const handleRemoveCoupon = (e: React.MouseEvent) => {
    e.preventDefault();
    setAppliedCoupon(null);
    toast.info("Coupon Removed");
  };

  const handleInputChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>
  ) => {
    const { name, value } = e.target;
    setShippingInfo((prev) => ({ ...prev, [name]: value }));
  };

  const handlePaymentChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setPaymentInfo((prev) => ({ ...prev, [name]: value }));
  };

  const handleZoneChange = (zoneValue: string) => {
    setShippingInfo((prev) => ({
      ...prev,
      zone: zoneValue,
      district: zoneValue === "inside_dhaka" ? "Dhaka" : "",
    }));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    // Standard fields verification
    if (!shippingInfo.name || !shippingInfo.phone || !shippingInfo.address) {
      toast.error("Missing Required Fields", {
        description: "Please fill in all shipping details.",
      });
      return;
    }

    // Phone format verification
    const bdPhoneRegex = /^(?:\+?88)?01[3-9]\d{8}$/;
    if (!bdPhoneRegex.test(shippingInfo.phone.replace(/\s+/g, ""))) {
      toast.error("Invalid Mobile Phone", {
        description: "Please enter a valid 11-digit Bangladeshi mobile number (e.g. 01712345678).",
      });
      return;
    }

    // Payment validation
    if (paymentMethod === "manual") {
      if (!manualPaymentMethods?.some((method) => method.method === manualPaymentMethod)) {
        toast.error("Manual payment is temporarily unavailable.");
        return;
      }
      if (!quote && !hasPreorders) {
        toast.error("Pricing quote is still loading. Please try again.");
        return;
      }
      if (hasPreorders && (!preorderQuote || new Date(preorderQuote.expires_at).getTime() <= Date.now())) {
        toast.error(preorderQuoteError || "The preorder quote is still loading. Please try again.");
        return;
      }
      if (!paymentInfo.senderNumber || !paymentInfo.txId) {
        toast.error("Payment Verification Required", {
          description: "Please enter bKash/Nagad sender wallet number and Transaction ID.",
        });
        return;
      }
      if (!bdPhoneRegex.test(paymentInfo.senderNumber.replace(/\s+/g, ""))) {
        toast.error("Invalid Sender Number", {
          description: "Please enter a valid 11-digit sender phone number.",
        });
        return;
      }
      if (paymentInfo.txId.trim().length < 8) {
        toast.error("Invalid Transaction ID", {
          description: "Transaction ID (txID) must be at least 8 alphanumeric characters.",
        });
        return;
      }
    }

    setIsSubmitting(true);

    const checkoutInput = {
      customer_name: shippingInfo.name,
      customer_phone_raw: shippingInfo.phone,
      customer_email: shippingInfo.email || undefined,
      delivery_address: shippingInfo.address,
      district: shippingInfo.district,
      delivery_zone: shippingInfo.zone,
      coupon_code: appliedCoupon?.code,
      payment: paymentMethod === "manual" ? {
        method: manualPaymentMethod,
        amount: quote?.total ?? 0,
        sender_phone: paymentInfo.senderNumber,
        external_reference: paymentInfo.txId,
      } : undefined,
      notes_customer: shippingInfo.name + (shippingInfo.email ? " (" + shippingInfo.email + ")" : "") + " - " + shippingInfo.phone,
      items: cart.map((item) => ({
        variant_id: item.variantId ?? item.id, // real variant UUID for API products
        quantity: item.quantity,
      })),
    };

    // Sync typed details back to customer profile so it auto-loads next time.
    updateCustomerProfileAction({
      name: shippingInfo.name,
      email: shippingInfo.email,
      default_address: shippingInfo.address,
      default_district: shippingInfo.district,
    }).catch((err) => {
      console.error("Failed to update customer profile during checkout:", err);
    });

    if (hasPreorders) {
      const hasInvalidItem = cart.some(
        (item) =>
          !item.productId ||
          !item.variantId ||
          !item.dropId ||
          item.requiredAdvance === undefined,
      );
      if (hasInvalidItem) {
        toast.error("This preorder cart is outdated. Please remove the items and add them again from the live drop.");
        setIsSubmitting(false);
        return;
      }

      if (new Set(cart.map((item) => item.dropId)).size !== 1) {
        toast.error("Products from different drops need separate checkouts.");
        setIsSubmitting(false);
        return;
      }

      const preorderInput = {
        customer_name: shippingInfo.name,
        customer_email: shippingInfo.email || undefined,
        delivery_address: shippingInfo.address,
        district: shippingInfo.district,
        delivery_zone: shippingInfo.zone,
        primary_payment_method: manualPaymentMethod,
        notes_customer: checkoutInput.notes_customer,
        coupon_code: appliedCoupon?.code,
        items: cart.map((item) => ({
          product_id: item.productId!,
          variant_id: item.variantId!,
          drop_id: item.dropId!,
          quantity: item.quantity,
        })),
      };
      const idempotencyKey = getCheckoutIdempotencyKey(CHECKOUT_IDEMPOTENCY_STORAGE_KEY, {
        operation: "preorder_checkout.create",
        request: preorderInput,
      });

      checkoutPreorderAction(preorderInput, idempotencyKey)
        .then(async (order) => {
          const payment = {
            method: manualPaymentMethod,
            amount: order.advance_required,
            sender_phone: paymentInfo.senderNumber,
            external_reference: paymentInfo.txId,
          };
          const paymentIdempotencyKey = getCheckoutIdempotencyKey(PAYMENT_IDEMPOTENCY_STORAGE_KEY, {
            order_id: order.id,
            request: payment,
          });
          await submitPaymentAttemptAction(
            order.id,
            payment,
            paymentIdempotencyKey,
          );

          clearCheckoutIdempotencyKey(CHECKOUT_IDEMPOTENCY_STORAGE_KEY);
          clearCheckoutIdempotencyKey(PAYMENT_IDEMPOTENCY_STORAGE_KEY);
          clearCart();
          toast.success("Preorder submitted for payment verification.");
          router.push(`/checkout/success?order=${order.id}`);
        })
        .catch((err) => {
          toast.error(err instanceof Error ? err.message : "Failed to submit preorder.");
          setIsSubmitting(false);
        });
      return;
    }

    const idempotencyKey = getCheckoutIdempotencyKey(CHECKOUT_IDEMPOTENCY_STORAGE_KEY, {
      operation: "checkout.create",
      request: checkoutInput,
    });

    checkoutReadyStockAction(checkoutInput, idempotencyKey)
      .then((res) => {
        clearCheckoutIdempotencyKey(CHECKOUT_IDEMPOTENCY_STORAGE_KEY);

        // Reset cart state
        clearCart();

        toast.success("Order received.");
        setIsSubmitting(false);

        // Route to success page
        router.push(`/checkout/success?order=${res.order_id}`);
      })
      .catch((err) => {
        toast.error(err instanceof Error ? err.message : "Failed to place order.");
        setIsSubmitting(false);
      });
  };

  if (isLoadingAuth) {
    return (
      <div className="mx-auto max-w-xl text-center py-20 px-4">
        <Loader2Icon className="animate-spin text-brand-accent-ink h-10 w-10 mx-auto" />
        <p className="text-muted-foreground text-xs font-bold uppercase tracking-widest mt-4">
          Verifying Customer Session...
        </p>
      </div>
    );
  }

  if (cart.length === 0) {
    return (
      <div className="mx-auto max-w-xl text-center py-20 px-4">
        <div className="rounded-2xl border border-border bg-card p-8 space-y-6 shadow-md">
          <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl font-black uppercase text-foreground tracking-tight">
            Your Shopping Bag is Empty
          </h2>
          <p className="text-muted-foreground text-xs font-medium">
            You cannot proceed to checkout without adding products to your cart. Check our latest ready stock or preorders drops collections.
          </p>
          <Link
            href="/shop"
            className="inline-block py-3 px-6 bg-brand-accent hover:bg-brand-accent-hover text-white font-black text-xs uppercase tracking-widest rounded transition-all cursor-pointer"
          >
            Go to Ready Stock Shop
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-10 flex-1">
      <Link
        href="/shop"
        className="inline-flex items-center text-xs font-black uppercase tracking-widest text-muted-foreground hover:text-brand-accent-ink transition-colors mb-8"
      >
        <ArrowLeft className="mr-2 h-4 w-4" />
        <span>Continue Shopping</span>
      </Link>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-start">
        {/* Left Column: Shipping & Payment Form */}
        <form id="checkout-form" onSubmit={handleSubmit} className="lg:col-span-7 space-y-8">
          {/* Shipping Form Card */}
          <div className="p-6 rounded-2xl border border-border bg-card shadow-md space-y-5">
            <div>
              <span className="text-[10px] font-black uppercase tracking-widest text-brand-accent-ink block mb-1">
                {"// Step 1"}
              </span>
              <h2 className="font-[family-name:var(--font-space-grotesk)] text-lg sm:text-xl font-black uppercase text-foreground">
                Shipping Information
              </h2>
            </div>

            {/* Name & Email Fields */}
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
                  value={shippingInfo.name}
                  onChange={handleInputChange}
                  placeholder="YOUR FULL NAME"
                  className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                />
              </div>

              <div className="flex flex-col space-y-1.5">
                <label htmlFor="email" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                  Email Address (Optional)
                </label>
                <input
                  type="email"
                  id="email"
                  name="email"
                  value={shippingInfo.email}
                  onChange={handleInputChange}
                  placeholder="YOUR EMAIL ADDRESS"
                  className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                />
              </div>
            </div>

            {/* Phone & District fields */}
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="flex flex-col space-y-1.5">
                <label htmlFor="phone" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                  Mobile Number (BD Standard)
                </label>
                <input
                  type="tel"
                  id="phone"
                  name="phone"
                  required
                  value={shippingInfo.phone}
                  onChange={handleInputChange}
                  placeholder="E.G. 017XXXXXXXX"
                  className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                />
              </div>

              <div className="flex flex-col space-y-1.5">
                <label htmlFor="district" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                  District / City
                </label>
                <input
                  type="text"
                  id="district"
                  name="district"
                  required
                  disabled={shippingInfo.zone === "inside_dhaka"}
                  value={shippingInfo.district}
                  onChange={handleInputChange}
                  placeholder="E.G. CHITTAGONG, SYLHET"
                  className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all disabled:opacity-50 disabled:cursor-not-allowed"
                />
              </div>
            </div>

            {/* Delivery Zone Toggle */}
            <div className="space-y-2">
              <span className="text-[9px] font-black uppercase tracking-wider text-muted-foreground block">
                Delivery Zone (Courier Rates)
              </span>
              <div className="grid grid-cols-2 gap-3">
                <button
                  type="button"
                  onClick={() => handleZoneChange("inside_dhaka")}
                  className={`p-3 rounded-lg border text-left flex flex-col justify-between transition-all ${
                    shippingInfo.zone === "inside_dhaka"
                      ? "border-brand-accent-ink bg-brand-accent-ink/5 text-foreground"
                      : "border-border bg-muted text-muted-foreground hover:border-brand-accent-ink/30"
                  }`}
                >
                  <span className="text-xs font-black uppercase tracking-wider block">Inside Dhaka</span>
                  <span className="font-mono text-xs font-black mt-2 text-brand-accent-ink">80 BDT</span>
                </button>

                <button
                  type="button"
                  onClick={() => handleZoneChange("outside_dhaka")}
                  className={`p-3 rounded-lg border text-left flex flex-col justify-between transition-all ${
                    shippingInfo.zone === "outside_dhaka"
                      ? "border-brand-accent-ink bg-brand-accent-ink/5 text-foreground"
                      : "border-border bg-muted text-muted-foreground hover:border-brand-accent-ink/30"
                  }`}
                >
                  <span className="text-xs font-black uppercase tracking-wider block">Outside Dhaka</span>
                  <span className="font-mono text-xs font-black mt-2 text-brand-accent-ink">150 BDT</span>
                </button>
              </div>
            </div>

            {/* Address */}
            <div className="flex flex-col space-y-1.5">
              <label htmlFor="address" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                Detailed Delivery Address
              </label>
              <textarea
                id="address"
                name="address"
                required
                rows={3}
                value={shippingInfo.address}
                onChange={handleInputChange}
                placeholder="HOUSE NO., ROAD NO., FLAT NO., AREA / NEIGHBORHOOD DETAILS"
                className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all resize-none"
              />
            </div>
          </div>

          {/* Payment Form Card */}
          <div className="p-6 rounded-2xl border border-border bg-card shadow-md space-y-5">
            <div>
              <span className="text-[10px] font-black uppercase tracking-widest text-brand-accent-ink block mb-1">
                {"// Step 2"}
              </span>
              <h2 className="font-[family-name:var(--font-space-grotesk)] text-lg sm:text-xl font-black uppercase text-foreground">
                Payment Verification
              </h2>
            </div>

            {/* Preorder alert locking COD */}
            {hasPreorders && (
              <div className="flex items-start space-x-3.5 p-5 rounded-xl border border-amber-500/30 bg-amber-500/5 text-amber-400 shadow-sm transition-all">
                <ShieldAlert className="h-5.5 w-5.5 flex-shrink-0 mt-0.5 text-amber-500" />
                <div className="text-xs space-y-1 font-medium leading-relaxed">
                  <span className="block font-black uppercase tracking-wider text-amber-500 text-xs">
                    ⚠️ Cash on Delivery Disabled
                  </span>
                  <p className="text-zinc-600">
                    Your cart contains <strong className="text-foreground">Preorder Drop</strong> items. Because this merchandise is produced as one made-to-order run, we require manual payment confirmation through bKash or Nagad before it enters production. COD is reserved for eligible ready-stock items.
                  </p>
                </div>
              </div>
            )}

            {hasPreorders ? (
              <PreorderPromisePanel
                quote={preorderQuote}
                error={preorderQuoteError}
                recoveryDropSlug={cart.find((item) => item.type === "preorder")?.dropSlug}
                onRemoveStaleItems={clearCart}
              />
            ) : null}

            {/* Payment Method Selector */}
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              {/* bKash/Mobile option */}
              <label
                className={`p-4 rounded-lg border flex items-start space-x-3 transition-all ${
                  !manualPaymentAvailable
                    ? "opacity-40 cursor-not-allowed border-border bg-muted/40 text-muted-foreground/60"
                    : paymentMethod === "manual"
                    ? "border-brand-accent-ink bg-brand-accent-ink/5 text-foreground"
                    : "cursor-pointer border-border bg-muted text-muted-foreground hover:border-brand-accent-ink/30"
                }`}
              >
                <input
                  type="radio"
                  name="paymentMethod"
                  disabled={!manualPaymentAvailable}
                  checked={paymentMethod === "manual"}
                  onChange={() => setPaymentMethod("manual")}
                  className="hidden"
                />
                <Landmark className={`h-5 w-5 flex-shrink-0 ${paymentMethod === "manual" ? "text-brand-accent-ink" : "text-muted-foreground"}`} />
                <div>
                  <span className="text-xs font-black uppercase tracking-wider block">bKash / Nagad</span>
                  <span className="text-[10px] text-muted-foreground block mt-0.5 leading-normal">
                    Send Money and submit manual Transaction ID (txID).
                  </span>
                </div>
              </label>

              {/* COD option */}
              <label
                className={`p-4 rounded-lg border flex items-start space-x-3 transition-all ${
                  hasPreorders
                    ? "opacity-40 cursor-not-allowed border-border bg-muted/40 text-muted-foreground/60"
                    : paymentMethod === "cod"
                    ? "border-brand-accent-ink bg-brand-accent-ink/5 text-foreground cursor-pointer"
                    : "border-border bg-muted text-muted-foreground hover:border-brand-accent-ink/30 cursor-pointer"
                }`}
              >
                <input
                  type="radio"
                  name="paymentMethod"
                  disabled={hasPreorders}
                  checked={paymentMethod === "cod"}
                  onChange={() => setPaymentMethod("cod")}
                  className="hidden"
                />
                <Truck className={`h-5 w-5 flex-shrink-0 ${paymentMethod === "cod" ? "text-brand-accent-ink" : "text-muted-foreground"}`} />
                <div>
                  <span className="text-xs font-black uppercase tracking-wider block">Cash on Delivery</span>
                  <span className="text-[10px] text-muted-foreground block mt-0.5 leading-normal">
                    Pay at your doorstep (Ready Stock items only).
                  </span>
                </div>
              </label>
            </div>

            {/* bKash Payment Instructions and input fields */}
            {paymentMethod === "manual" && (
              <div className="border-t border-border pt-5 space-y-4">
                {!hasPreorders || preorderQuote ? (
                  <ManualPaymentInstructions
                    methods={manualPaymentMethods}
                    selectedMethod={manualPaymentMethod}
                    onMethodChange={setManualPaymentMethod}
                    amountDue={paymentDueNow}
                    remainingAmount={hasPreorders ? displayedGrandTotal - paymentDueNow : 0}
                  />
                ) : (
                  <div className="rounded-xl border border-border bg-muted p-4 text-xs text-muted-foreground">
                    Payment instructions unlock after the live preorder quote is verified.
                  </div>
                )}

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <div className="flex flex-col space-y-1.5">
                    <label htmlFor="senderNumber" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                      Your Wallet Number (Sender)
                    </label>
                    <input
                      type="tel"
                      id="senderNumber"
                      name="senderNumber"
                      required={paymentMethod === "manual"}
                      value={paymentInfo.senderNumber}
                      onChange={handlePaymentChange}
                      placeholder="E.G. 017XXXXXXXX"
                      className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                    />
                  </div>

                  <div className="flex flex-col space-y-1.5">
                    <label htmlFor="txId" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                      Transaction ID (txID)
                    </label>
                    <input
                      type="text"
                      id="txId"
                      name="txId"
                      required={paymentMethod === "manual"}
                      value={paymentInfo.txId}
                      onChange={handlePaymentChange}
                      placeholder="E.G. BKASH12345"
                      className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                    />
                  </div>
                </div>
              </div>
            )}
          </div>
        </form>

        {/* Right Column: Cart / Summary sidebar */}
        <div className="lg:col-span-5 space-y-6">
          <div className="p-6 rounded-2xl border border-border bg-card shadow-md space-y-6">
            <h2 className="font-[family-name:var(--font-space-grotesk)] text-lg font-black uppercase text-foreground">
              Order Summary
            </h2>

            {/* Cart Items List */}
            <div className="space-y-4 max-h-[240px] overflow-y-auto pr-1">
              {cart.map((item) => (
                <div key={cartKey(item)} className="flex justify-between items-start text-xs border-b border-border pb-3">
                  <div className="flex space-x-3">
                    <div className="relative h-12 w-9 bg-secondary border border-border rounded overflow-hidden flex-shrink-0">
                      <Image src={item.image} alt={item.name} fill className="object-cover" />
                    </div>
                    <div>
                      <span className="font-bold text-foreground block uppercase tracking-wide leading-tight line-clamp-1">
                        {item.name}
                      </span>
                      <span className="text-[10px] font-mono text-muted-foreground block uppercase mt-0.5">
                        {cartItemVariantLabel(item) ? `${cartItemVariantLabel(item)} ` : ""}× {item.quantity}
                      </span>
                    </div>
                  </div>
                  <span className="font-mono text-foreground text-[11px] font-black">
                    {(item.price * item.quantity).toLocaleString()} BDT
                  </span>
                </div>
              ))}
            </div>

            {/* Coupon Promo Section */}
            <div className="border-b border-border pb-4">
              <span className="text-[10px] font-bold text-muted-foreground uppercase tracking-widest block mb-2">
                Promo Code
              </span>
              {appliedCoupon ? (
                <div className="flex items-center justify-between bg-brand-accent-ink/10 border border-brand-accent-ink/20 rounded-lg p-2.5">
                  <div className="text-xs">
                     <span className="font-mono font-black text-foreground">{appliedCoupon.code}</span>
                     <span className="text-[10px] text-brand-accent-ink block">
{hasPreorders ? "Eligibility and advance effect checked when you place the preorder" : couponLabel}
                     </span>
                  </div>
                  <button
                    onClick={handleRemoveCoupon}
                    className="text-xs text-red-400 hover:text-red-300 font-bold uppercase tracking-wider transition-all cursor-pointer"
                  >
                    Remove
                  </button>
                </div>
              ) : (
                <div className="flex space-x-2">
                  <input
                    type="text"
                    placeholder="E.G. TREND20"
                    value={couponInput}
                    onChange={(e) => setCouponInput(e.target.value)}
                    className="flex-1 rounded bg-muted border border-border px-3 py-2 text-xs font-bold uppercase tracking-wider text-foreground placeholder-muted-foreground/60 focus:outline-none focus:border-brand-accent-ink transition-all"
                  />
                  <button
                    onClick={handleApplyCoupon}
                    type="button"
                    className="bg-primary hover:bg-primary/90 text-primary-foreground px-3.5 py-2 rounded text-xs font-black uppercase tracking-widest transition-colors cursor-pointer"
                  >
                    Apply
                  </button>
                </div>
              )}
            </div>

            {/* Calculations block */}
            <div className="space-y-2 border-b border-border pb-4 text-xs font-bold">
              <div className="flex justify-between">
                <span className="text-muted-foreground uppercase">Subtotal</span>
                <span className="font-mono text-foreground">{displayedSubtotal.toLocaleString()} BDT</span>
              </div>
              {displayedDiscountAmount > 0 && (
                <div className="flex justify-between text-brand-accent-ink">
                  <span className="uppercase">Discount ({appliedCoupon?.code})</span>
                  <span className="font-mono">-{displayedDiscountAmount.toLocaleString()} BDT</span>
                </div>
              )}
              <div className="flex justify-between">
                <span className="text-muted-foreground uppercase">Shipping Fee</span>
                <span className="font-mono text-foreground">
                  {displayedShippingFee === 0 ? "Free" : `${displayedShippingFee} BDT`}
                </span>
              </div>
            </div>

            {/* Grand Total */}
            <div className="flex justify-between items-baseline font-[family-name:var(--font-space-grotesk)]">
              <span className="text-sm font-black uppercase text-foreground">Grand Total</span>
              <span className="font-mono text-xl font-black text-brand-accent-ink">
                {displayedGrandTotal.toLocaleString()} BDT
              </span>
            </div>
            {hasPreorders && paymentDueNow < displayedGrandTotal && (
              <div className="flex justify-between items-baseline rounded-lg bg-brand-accent-ink/10 px-3 py-2">
                <span className="text-xs font-black uppercase text-foreground">Pay now</span>
                <span className="font-mono text-lg font-black text-brand-accent-ink">
                  {paymentDueNow.toLocaleString()} BDT
                </span>
              </div>
            )}

            {/* Checkout action button */}
            <button
              onClick={() => {
                const form = document.getElementById("checkout-form") as HTMLFormElement | null;
                if (form) {
                  form.requestSubmit();
                }
              }}
              disabled={isSubmitting || (paymentMethod === "manual" && !manualPaymentAvailable) || (hasPreorders && !preorderQuote)}
              className={`w-full py-3.5 rounded font-black text-xs uppercase tracking-widest transition-all active:scale-[0.98] cursor-pointer flex items-center justify-center space-x-2 ${
                hasPreorders
                  ? "bg-brand-accent text-white hover:bg-brand-accent-hover"
                  : "bg-primary text-primary-foreground hover:bg-primary/90"
              }`}
            >
              <Wallet className="h-4 w-4" />
              <span>
                {isSubmitting
                  ? "PROCESSING ORDER..."
                  : hasPreorders
                  ? "LOCK IN PREORDER SLOT"
                  : "PLACE CASH ORDER"}
              </span>
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

export default function Checkout() {
  return (
    <CartProvider>
      <div
        className={`${spaceGrotesk.variable} bg-background text-foreground min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Form component */}
        <CheckoutForm />

        {/* Footer */}
        <Footer />

        {/* Global Cart Sidebar */}
        <CartDrawer />
      </div>
    </CartProvider>
  );
}
