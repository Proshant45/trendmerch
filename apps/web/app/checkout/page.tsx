"use client";

import { useReadyStockQuote } from "./use-ready-stock-quote";
import React, { useState, useEffect, useMemo, useRef } from "react";
import Link from "next/link";
import Image from "next/image";
import { ArrowLeft, Landmark, Truck, Wallet, ShieldAlert, UserRound, Loader2 as Loader2Icon } from "lucide-react";
import { toast } from "sonner";

import { CartProvider, cartItemVariantLabel, cartKey, useCart } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";
import { ManualPaymentInstructions } from "@/components/storefront/manual-payment-instructions";
import { PreorderPromisePanel } from "@/components/storefront/preorder-promise-panel";
import { checkCustomerAuth } from "@/features/auth/actions/customer-session";
import { checkoutPreorderAction, checkoutReadyStockAction, quotePreorderAction, submitPaymentAttemptAction, updateCustomerProfileAction } from "@/features/customer/actions/customer-api";
import { clearCheckoutIdempotencyKey, getCheckoutIdempotencyKey } from "@/lib/idempotency";
import { poishaToTaka } from "@/lib/format/money";
import { isValidBangladeshiPhone } from "@/lib/format/phone";
import { listPublicManualPaymentMethods, type ManualPaymentMethodCode, type PublicManualPaymentMethod } from "@/lib/api/payment-methods";

const CHECKOUT_IDEMPOTENCY_STORAGE_KEY = "trendmerch_checkout_idempotency";
const PAYMENT_IDEMPOTENCY_STORAGE_KEY = "trendmerch_payment_idempotency";
const ESTIMATED_DELIVERY_FEES = {
  inside_dhaka: 80,
  outside_dhaka: 130,
} as const;

const labelClass =
  "text-xs font-semibold uppercase tracking-[0.02em] text-muted-foreground";
const inputClass =
  "min-h-11 w-full rounded-md border border-border bg-background px-3 text-sm text-foreground placeholder:text-muted-foreground focus:border-brand-accent-ink focus:outline-none focus:ring-1 focus:ring-brand-accent-ink transition-colors";

// Begin a fresh request with the confirmation cookie. A pending checkout
// action must not restore the now-empty checkout over the confirmation.
function showConfirmation(orderId: string) {
  window.location.replace(`/checkout/success?order=${encodeURIComponent(orderId)}`);
}

function CheckoutForm() {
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
  const [formError, setFormError] = useState("");
  const formErrorRef = useRef<HTMLDivElement>(null);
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
          setIsAuthenticated(false);
        }
      } catch {
        setIsAuthenticated(false);
      } finally {
        setIsLoadingAuth(false);
      }
    }
    initAuth();
  }, []);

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

  const quoteRequest = useMemo(() => cart.length === 0 || hasPreorders ? null : ({
    delivery_zone: shippingInfo.zone,
    coupon_code: appliedCoupon?.code,
    items: cart.map((item) => ({ variant_id: item.variantId ?? item.id, quantity: item.quantity })),
  }), [cart, shippingInfo.zone, appliedCoupon?.code, hasPreorders]);
  const { quote, failed: quoteFailed, retry: retryQuote } = useReadyStockQuote(quoteRequest);

  useEffect(() => {
    if (cart.length === 0 || !hasPreorders) return;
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
  }, [cart, hasPreorders, shippingInfo.zone, manualPaymentMethod, appliedCoupon?.code, quoteRefresh]);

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
    return ESTIMATED_DELIVERY_FEES[
      shippingInfo.zone as keyof typeof ESTIMATED_DELIVERY_FEES
    ];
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

  const pricing = hasPreorders ? preorderQuote : quote;
  const displayedSubtotal = pricing ? pricing.subtotal / 100 : hasPreorders ? 0 : cartTotal;
  const displayedShippingFee = pricing
    ? (pricing.delivery_charge - pricing.coupon_shipping_discount) / 100
    : hasPreorders ? 0 : shippingFee;
  const displayedDiscountAmount = pricing ? (pricing.discount + pricing.coupon_discount) / 100 : hasPreorders ? 0 : discountAmount;
  const displayedGrandTotal = pricing ? pricing.total / 100 : hasPreorders ? 0 : grandTotal;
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

  const showFormError = (message: string) => {
    setFormError(message);
    window.requestAnimationFrame(() => formErrorRef.current?.focus());
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setFormError("");

    if (hasPreorders && !isAuthenticated) {
      showFormError("Preorder drop items require an account. Please sign in or register to place your preorder.");
      return;
    }

    // Standard fields verification
    if (!shippingInfo.name || !shippingInfo.phone || !shippingInfo.address) {
      showFormError("Please complete your name, mobile number, and delivery address.");
      return;
    }

    if (shippingInfo.zone === "outside_dhaka" && !shippingInfo.district.trim()) {
      showFormError("Enter the destination district for delivery outside Dhaka.");
      return;
    }

    if (shippingInfo.email && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(shippingInfo.email.trim())) {
      showFormError("Enter a valid email address or leave the email field empty.");
      return;
    }

    // Phone format verification
    if (!isValidBangladeshiPhone(shippingInfo.phone)) {
      showFormError("Enter a valid 11-digit Bangladeshi mobile number, such as 01712345678.");
      return;
    }

    // Payment validation
    if (paymentMethod === "manual") {
      if (!manualPaymentMethods?.some((method) => method.method === manualPaymentMethod)) {
        showFormError("Manual payment is temporarily unavailable. Choose another method or try again shortly.");
        return;
      }
      if (!hasPreorders && (!quote || !(Date.parse(quote.expires_at) > Date.now()))) {
        showFormError("Your pricing quote is still loading. Please try again shortly.");
        return;
      }
      if (hasPreorders && (!preorderQuote || new Date(preorderQuote.expires_at).getTime() <= Date.now())) {
        showFormError(preorderQuoteError || "The preorder quote is still loading. Please try again shortly.");
        return;
      }
      if (!paymentInfo.senderNumber || !paymentInfo.txId) {
        showFormError("Enter the bKash or Nagad sender wallet number and transaction ID.");
        return;
      }
      if (!isValidBangladeshiPhone(paymentInfo.senderNumber)) {
        showFormError("Enter a valid 11-digit sender wallet number.");
        return;
      }
      if (paymentInfo.txId.trim().length < 8) {
        showFormError("Transaction ID must contain at least 8 characters.");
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

    if (isAuthenticated) {
      // Sync typed details back to customer profile so it auto-loads next time.
      updateCustomerProfileAction({
        name: shippingInfo.name,
        default_address: shippingInfo.address,
        default_district: shippingInfo.district,
      }).catch((err) => {
        console.error("Failed to update customer profile during checkout:", err);
      });
    }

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
        customer_phone_raw: shippingInfo.phone,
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
          showConfirmation(order.id);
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
        showConfirmation(res.order_id);
      })
      .catch((err) => {
        toast.error(err instanceof Error ? err.message : "Failed to place order.");
        setIsSubmitting(false);
      });
  };

  if (isLoadingAuth) {
    return (
      <div className="mx-auto max-w-xl text-center py-20 px-4">
        <Loader2Icon className="animate-spin text-muted-foreground h-10 w-10 mx-auto" />
        <p className="text-muted-foreground text-sm mt-4">
          Verifying your session…
        </p>
      </div>
    );
  }

  if (cart.length === 0 && isSubmitting) {
    return <p role="status" className="py-20 text-center">Order received. Loading your confirmation…</p>;
  }

  if (cart.length === 0) {
    return (
      <div className="mx-auto max-w-xl text-center py-20 px-4">
        <div className="rounded-xl border border-border bg-card p-8 space-y-5">
          <h1 className="text-2xl font-bold tracking-[-0.025em] text-foreground">
            Your shopping bag is empty
          </h1>
          <p className="text-sm leading-6 text-muted-foreground">
            You cannot proceed to checkout without adding products to your cart. Check our latest ready stock or preorder drop collections.
          </p>
          <Link
            href="/shop"
            className="inline-flex min-h-11 items-center rounded-lg bg-primary px-6 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90"
          >
            Go to ready stock shop
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-10 flex-1">
      <Link
        href="/shop"
        className="inline-flex min-h-11 items-center text-sm font-semibold text-muted-foreground transition-colors hover:text-foreground mb-6"
      >
        <ArrowLeft className="mr-2 h-4 w-4" />
        <span>Continue shopping</span>
      </Link>

      <h1 className="mb-8 text-balance text-3xl font-bold tracking-[-0.03em] sm:text-4xl">Checkout</h1>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-start">
        {/* Left Column: Shipping & Payment Form */}
        <form id="checkout-form" noValidate onSubmit={handleSubmit} className="lg:col-span-7 space-y-8">
          {formError ? (
            <div
              ref={formErrorRef}
              tabIndex={-1}
              role="alert"
              className="rounded-lg border border-destructive/35 bg-destructive/5 px-4 py-3 text-sm font-medium text-destructive outline-none focus-visible:ring-2 focus-visible:ring-destructive/30"
            >
              {formError}
            </div>
          ) : null}

          {/* Authentication status banner */}
          {!isAuthenticated ? (
            <div className="rounded-xl border border-border bg-card p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3 shadow-xs">
              <div className="flex items-center gap-3">
                <div className="size-9 rounded-full bg-muted flex items-center justify-center text-muted-foreground shrink-0">
                  <UserRound className="size-4.5" />
                </div>
                <div>
                  <span className="text-sm font-semibold block text-foreground">Guest Checkout</span>
                  <span className="text-xs text-muted-foreground block">
                    No account required for ready-stock items.
                  </span>
                </div>
              </div>
              <Link
                href={`/login?returnTo=${encodeURIComponent("/checkout")}`}
                className="inline-flex min-h-9 items-center justify-center rounded-md border border-border bg-background px-3.5 text-xs font-semibold text-foreground hover:bg-muted transition-colors shrink-0"
              >
                Sign in for saved details &rarr;
              </Link>
            </div>
          ) : (
            <div className="rounded-xl border border-primary/20 bg-primary/5 p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3 shadow-xs">
              <div className="flex items-center gap-3">
                <div className="size-9 rounded-full bg-primary/10 flex items-center justify-center text-primary shrink-0">
                  <UserRound className="size-4.5" />
                </div>
                <div>
                  <span className="text-sm font-semibold block text-foreground">
                    Logged in as {shippingInfo.name || "Customer"}
                  </span>
                  <span className="text-xs text-muted-foreground block">
                    {shippingInfo.email || shippingInfo.phone}
                  </span>
                </div>
              </div>
              <Link
                href="/account"
                className="inline-flex min-h-9 items-center justify-center rounded-md border border-border bg-background px-3.5 text-xs font-semibold text-foreground hover:bg-muted transition-colors shrink-0"
              >
                My Account
              </Link>
            </div>
          )}

          {/* Preorder Account Requirement Notice for unauthenticated users */}
          {hasPreorders && !isAuthenticated && (
            <div className="rounded-xl border border-amber-500/40 bg-amber-500/10 p-5 space-y-3">
              <div className="flex items-start gap-3">
                <ShieldAlert className="size-5 text-amber-600 dark:text-amber-400 shrink-0 mt-0.5" />
                <div className="space-y-1">
                  <h3 className="text-sm font-semibold text-amber-900 dark:text-amber-200">
                    Preorder drops require an account
                  </h3>
                  <p className="text-xs leading-relaxed text-amber-800/90 dark:text-amber-300/90">
                    Your cart contains made-to-order preorder drop items. Because preorders involve custom production and advance verification, an account is required before placing the order.
                  </p>
                </div>
              </div>
              <div className="flex flex-wrap gap-2.5 pt-1 pl-8">
                <Link
                  href={`/login?returnTo=${encodeURIComponent("/checkout")}`}
                  className="inline-flex min-h-8 items-center rounded-md bg-primary px-3.5 text-xs font-semibold text-primary-foreground hover:bg-primary/90 transition-colors"
                >
                  Log In to Continue
                </Link>
                <Link
                  href={`/register?returnTo=${encodeURIComponent("/checkout")}`}
                  className="inline-flex min-h-8 items-center rounded-md border border-border bg-background px-3.5 text-xs font-semibold text-foreground hover:bg-muted transition-colors"
                >
                  Create Account
                </Link>
              </div>
            </div>
          )}

          {/* Shipping Form Card */}
          <div className="p-6 rounded-xl border border-border bg-card space-y-5">
            <div>
              <span className="text-xs font-semibold uppercase tracking-[0.08em] text-muted-foreground block mb-1">
                Step 1
              </span>
              <h2 className="text-lg font-semibold tracking-[-0.02em] text-foreground">
                Shipping information
              </h2>
            </div>

            {/* Name & Email Fields */}
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="flex flex-col space-y-1.5">
                <label htmlFor="name" className={labelClass}>
                  Full Name
                </label>
                <input
                  type="text"
                  id="name"
                  name="name"
                  required
                  value={shippingInfo.name}
                  onChange={handleInputChange}
                  placeholder="Your full name"
                  className={inputClass}
                />
              </div>

              <div className="flex flex-col space-y-1.5">
                <label htmlFor="email" className={labelClass}>
                  Email Address (Optional)
                </label>
                <input
                  type="email"
                  id="email"
                  name="email"
                  value={shippingInfo.email}
                  onChange={handleInputChange}
                  placeholder="you@example.com"
                  className={inputClass}
                />
              </div>
            </div>

            {/* Phone & District fields */}
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="flex flex-col space-y-1.5">
                <label htmlFor="phone" className={labelClass}>
                  Mobile Number (BD Standard)
                </label>
                <input
                  type="tel"
                  id="phone"
                  name="phone"
                  required
                  value={shippingInfo.phone}
                  onChange={handleInputChange}
                  placeholder="017XXXXXXXX"
                  className={inputClass}
                />
              </div>

              <div className="flex flex-col space-y-1.5">
                <label htmlFor="district" className={labelClass}>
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
                  placeholder="Chattogram, Sylhet"
                  className={`${inputClass} disabled:opacity-50 disabled:cursor-not-allowed`}
                />
              </div>
            </div>

            {/* Delivery Zone Toggle */}
            <fieldset className="space-y-2">
              <legend className="block text-xs font-semibold uppercase tracking-[0.02em] text-muted-foreground">
                Delivery zone (courier rates)
              </legend>
              <div className="grid grid-cols-2 gap-3">
                <label
                  className={`relative flex min-h-20 cursor-pointer flex-col justify-between rounded-lg border p-3 text-left transition-[border-color,background-color,color] focus-within:ring-2 focus-within:ring-brand-accent-ink focus-within:ring-offset-2 ${
                    shippingInfo.zone === "inside_dhaka"
                      ? "border-brand-accent-ink bg-brand-accent-ink/5 text-foreground"
                      : "border-border bg-muted text-muted-foreground hover:border-brand-accent-ink/30"
                  }`}
                >
                  <input className="sr-only" type="radio" name="deliveryZone" value="inside_dhaka" checked={shippingInfo.zone === "inside_dhaka"} onChange={() => handleZoneChange("inside_dhaka")} />
                  <span className="text-sm font-semibold block">Inside Dhaka</span>
                  <span className="font-mono text-xs font-semibold mt-2 text-foreground">
                    {ESTIMATED_DELIVERY_FEES.inside_dhaka} BDT
                  </span>
                </label>

                <label
                  className={`relative flex min-h-20 cursor-pointer flex-col justify-between rounded-lg border p-3 text-left transition-[border-color,background-color,color] focus-within:ring-2 focus-within:ring-brand-accent-ink focus-within:ring-offset-2 ${
                    shippingInfo.zone === "outside_dhaka"
                      ? "border-brand-accent-ink bg-brand-accent-ink/5 text-foreground"
                      : "border-border bg-muted text-muted-foreground hover:border-brand-accent-ink/30"
                  }`}
                >
                  <input className="sr-only" type="radio" name="deliveryZone" value="outside_dhaka" checked={shippingInfo.zone === "outside_dhaka"} onChange={() => handleZoneChange("outside_dhaka")} />
                  <span className="text-sm font-semibold block">Outside Dhaka</span>
                  <span className="font-mono text-xs font-semibold mt-2 text-foreground">
                    {ESTIMATED_DELIVERY_FEES.outside_dhaka} BDT
                  </span>
                </label>
              </div>
            </fieldset>

            {/* Address */}
            <div className="flex flex-col space-y-1.5">
              <label htmlFor="address" className={labelClass}>
                Detailed Delivery Address
              </label>
              <textarea
                id="address"
                name="address"
                required
                rows={3}
                value={shippingInfo.address}
                onChange={handleInputChange}
                placeholder="House no., road no., flat no., area / neighborhood details"
                className={`${inputClass} resize-none py-2.5`}
              />
            </div>
          </div>

          {/* Payment Form Card */}
          <div className="p-6 rounded-xl border border-border bg-card space-y-5">
            <div>
              <span className="text-xs font-semibold uppercase tracking-[0.08em] text-muted-foreground block mb-1">
                Step 2
              </span>
              <h2 className="text-lg font-semibold tracking-[-0.02em] text-foreground">
                Payment verification
              </h2>
            </div>

            {/* Preorder alert locking COD */}
            {hasPreorders && (
              <div className="flex items-start space-x-3.5 p-4 rounded-lg border border-amber-500/30 bg-amber-500/5">
                <ShieldAlert className="h-5 w-5 flex-shrink-0 mt-0.5 text-amber-600" aria-hidden />
                <div className="text-sm space-y-1 leading-6">
                  <span className="block font-semibold text-amber-700">
                    Cash on delivery is disabled for preorders
                  </span>
                  <p className="text-muted-foreground">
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
            <fieldset>
              <legend className="sr-only">Payment method</legend>
              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              {/* bKash/Mobile option */}
              <label
                className={`rounded-lg border p-4 flex items-start space-x-3 transition-[border-color,background-color,color,opacity] focus-within:ring-2 focus-within:ring-brand-accent-ink focus-within:ring-offset-2 ${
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
                  className="sr-only"
                />
                <Landmark className={`h-5 w-5 flex-shrink-0 ${paymentMethod === "manual" ? "text-brand-accent-ink" : "text-muted-foreground"}`} />
                <div>
                  <span className="text-sm font-semibold block">bKash / Nagad</span>
                  <span className="text-xs text-muted-foreground block mt-0.5 leading-normal">
                    Send Money and submit manual Transaction ID (txID).
                  </span>
                </div>
              </label>

              {/* COD option */}
              <label
                className={`rounded-lg border p-4 flex items-start space-x-3 transition-[border-color,background-color,color,opacity] focus-within:ring-2 focus-within:ring-brand-accent-ink focus-within:ring-offset-2 ${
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
                  className="sr-only"
                />
                <Truck className={`h-5 w-5 flex-shrink-0 ${paymentMethod === "cod" ? "text-brand-accent-ink" : "text-muted-foreground"}`} />
                <div>
                  <span className="text-sm font-semibold block">Cash on Delivery</span>
                  <span className="text-xs text-muted-foreground block mt-0.5 leading-normal">
                    Pay at your doorstep (Ready Stock items only).
                  </span>
                </div>
              </label>
              </div>
            </fieldset>

            {quoteFailed && (
              <p role="alert" className="text-sm text-destructive">
                Could not verify the price. {appliedCoupon && "Check or remove your coupon. "}
                <button type="button" className="underline" onClick={retryQuote}>Retry quote</button>
              </p>
            )}
            {/* bKash Payment Instructions and input fields */}
            {paymentMethod === "manual" && (
              <div className="border-t border-border pt-5 space-y-4">
                {(hasPreorders ? preorderQuote : quote) ? (
                  <ManualPaymentInstructions
                    methods={manualPaymentMethods}
                    selectedMethod={manualPaymentMethod}
                    onMethodChange={setManualPaymentMethod}
                    amountDue={paymentDueNow}
                    remainingAmount={hasPreorders ? displayedGrandTotal - paymentDueNow : 0}
                  />
                ) : (
                  <div className="rounded-xl border border-border bg-muted p-4 text-xs text-muted-foreground">
                    Payment instructions unlock after the live quote is verified.
                  </div>
                )}

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <div className="flex flex-col space-y-1.5">
                    <label htmlFor="senderNumber" className={labelClass}>
                      Your Wallet Number (Sender)
                    </label>
                    <input
                      type="tel"
                      id="senderNumber"
                      name="senderNumber"
                      required={paymentMethod === "manual"}
                      value={paymentInfo.senderNumber}
                      onChange={handlePaymentChange}
                      placeholder="017XXXXXXXX"
                      className={inputClass}
                    />
                  </div>

                  <div className="flex flex-col space-y-1.5">
                    <label htmlFor="txId" className={labelClass}>
                      Transaction ID (txID)
                    </label>
                    <input
                      type="text"
                      id="txId"
                      name="txId"
                      required={paymentMethod === "manual"}
                      value={paymentInfo.txId}
                      onChange={handlePaymentChange}
                      placeholder="BKASH12345"
                      className={inputClass}
                    />
                  </div>
                </div>
              </div>
            )}
          </div>
        </form>

        {/* Right Column: Cart / Summary sidebar */}
        <div className="space-y-6 lg:sticky lg:top-28 lg:col-span-5">
          <div className="p-6 rounded-xl border border-border bg-card space-y-6">
            <h2 className="text-lg font-semibold tracking-[-0.02em] text-foreground">
              Order summary
            </h2>

            {/* Cart Items List */}
            <div className="space-y-4 max-h-[240px] overflow-y-auto pr-1">
              {cart.map((item) => (
                <div key={cartKey(item)} className="flex justify-between items-start text-xs border-b border-border pb-3">
                  <div className="flex space-x-3">
                    <div className="relative h-12 w-9 bg-secondary border border-border rounded overflow-hidden flex-shrink-0">
                      <Image src={item.image} alt={item.name} fill sizes="36px" className="object-cover" />
                    </div>
                    <div>
                      <span className="font-semibold text-foreground block leading-tight line-clamp-1">
                        {item.name}
                      </span>
                      <span className="text-xs font-mono text-muted-foreground block mt-0.5">
                        {cartItemVariantLabel(item) ? `${cartItemVariantLabel(item)} ` : ""}× {item.quantity}
                      </span>
                    </div>
                  </div>
                  <span className="font-mono text-foreground text-xs font-semibold">
                    {(item.price * item.quantity).toLocaleString()} BDT
                  </span>
                </div>
              ))}
            </div>

            {/* Coupon Promo Section */}
            <div className="border-b border-border pb-4">
              <span className="text-xs font-semibold uppercase tracking-[0.02em] text-muted-foreground block mb-2">
                Promo code
              </span>
              {appliedCoupon ? (
                <div className="flex items-center justify-between bg-secondary border border-border rounded-lg p-2.5">
                  <div className="text-xs">
                     <span className="font-mono font-semibold text-foreground">{appliedCoupon.code}</span>
                     <span className="text-xs text-muted-foreground block">
{hasPreorders ? "Eligibility and advance effect checked when you place the preorder" : couponLabel}
                     </span>
                  </div>
                  <button
                    type="button"
                    onClick={handleRemoveCoupon}
                    aria-label={`Remove applied coupon ${appliedCoupon.code}`}
                    className="text-xs text-destructive hover:underline font-semibold transition-colors cursor-pointer"
                  >
                    Remove
                  </button>
                </div>
              ) : (
                <div className="flex space-x-2">
                  <label htmlFor="checkout-coupon" className="sr-only">
                    Coupon or promo code
                  </label>
                  <input
                    id="checkout-coupon"
                    type="text"
                    placeholder="TREND20"
                    aria-label="Coupon or promo code"
                    value={couponInput}
                    onChange={(e) => setCouponInput(e.target.value)}
                    className="min-h-11 flex-1 rounded-md border border-border bg-background px-3 text-sm text-foreground placeholder:text-muted-foreground focus:border-brand-accent-ink focus:outline-none focus:ring-1 focus:ring-brand-accent-ink transition-colors"
                  />
                  <button
                    onClick={handleApplyCoupon}
                    type="button"
                    className="bg-primary hover:bg-primary/90 text-primary-foreground px-4 rounded-md text-sm font-semibold transition-colors cursor-pointer"
                  >
                    Apply
                  </button>
                </div>
              )}
            </div>

            {/* Calculations block */}
            <div className="space-y-2 border-b border-border pb-4 text-sm">
              <div className="flex justify-between">
                <span className="text-muted-foreground">Subtotal</span>
                <span className="font-mono text-foreground">{displayedSubtotal.toLocaleString()} BDT</span>
              </div>
              {displayedDiscountAmount > 0 && (
                <div className="flex justify-between text-success">
                  <span>Discount ({appliedCoupon?.code})</span>
                  <span className="font-mono">-{displayedDiscountAmount.toLocaleString()} BDT</span>
                </div>
              )}
              <div className="flex justify-between">
                <span className="text-muted-foreground">Shipping fee</span>
                <span className="font-mono text-foreground">
                  {displayedShippingFee === 0 ? "Free" : `${displayedShippingFee} BDT`}
                </span>
              </div>
              {!!pricing?.rounding_adjustment && (
                <div className="flex justify-between">
                  <span className="text-muted-foreground">Rounding</span>
                  <span className="font-mono">{(pricing.rounding_adjustment / 100).toFixed(2)} BDT</span>
                </div>
              )}
            </div>

            {/* Grand Total */}
            <div className="flex justify-between items-baseline">
              <span className="text-sm font-semibold text-foreground">Grand total</span>
              <span className="font-mono text-xl font-bold text-foreground">
                {displayedGrandTotal.toLocaleString()} BDT
              </span>
            </div>
            {hasPreorders && paymentDueNow < displayedGrandTotal && (
              <div className="flex justify-between items-baseline rounded-lg bg-secondary px-3 py-2">
                <span className="text-xs font-semibold text-foreground">Pay now</span>
                <span className="font-mono text-lg font-bold text-foreground">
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
              disabled={isSubmitting || (paymentMethod === "manual" && (!manualPaymentAvailable || (!hasPreorders && !quote))) || (hasPreorders && !preorderQuote)}
              aria-busy={isSubmitting}
              className="w-full min-h-11 rounded-lg bg-primary text-primary-foreground hover:bg-primary/90 font-semibold text-sm transition-colors cursor-pointer flex items-center justify-center space-x-2 disabled:cursor-not-allowed disabled:opacity-45"
            >
              <Wallet className="h-4 w-4" aria-hidden />
              <span>
                {isSubmitting
                  ? "Processing order…"
                  : hasPreorders
                  ? "Lock in preorder slot"
                  : paymentMethod === "manual"
                  ? "Submit payment for verification"
                  : "Place cash order"}
              </span>
            </button>
            <span className="sr-only" role="status" aria-live="polite">
              {isSubmitting ? "Processing your order. Please wait." : ""}
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}

export default function Checkout() {
  return (
    <CartProvider>
      <div className="bg-background text-foreground min-h-screen flex flex-col font-sans antialiased">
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
