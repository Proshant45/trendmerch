"use client";

import React, { useEffect, useRef } from "react";
import Image from "next/image";
import { X, Plus, Minus, Trash2, ShoppingCart, AlertTriangle } from "lucide-react";
import { useRouter } from "next/navigation";
import { cartItemVariantLabel, cartKey, useCart } from "./cart-context";
import { readyStock } from "@/lib/mock-data";

export default function CartDrawer() {
  const router = useRouter();
  const dialogRef = useRef<HTMLDivElement>(null);
  const closeButtonRef = useRef<HTMLButtonElement>(null);
  const {
    cart,
    isCartOpen,
    setIsCartOpen,
    updateQuantity,
    removeFromCart,
    addToCart,
    cartTotal,
  } = useCart();

  useEffect(() => {
    if (!isCartOpen) return;

    const previouslyFocused = document.activeElement as HTMLElement | null;
    const closeOnEscape = (event: KeyboardEvent) => {
      if (event.key === "Escape") setIsCartOpen(false);
    };

    document.addEventListener("keydown", closeOnEscape);
    requestAnimationFrame(() => closeButtonRef.current?.focus());

    return () => {
      document.removeEventListener("keydown", closeOnEscape);
      previouslyFocused?.focus();
    };
  }, [isCartOpen, setIsCartOpen]);

  if (!isCartOpen) return null;

  const hasPreorders = cart.some((item) => item.type === "preorder");

  const handleCheckout = () => {
    setIsCartOpen(false);
    router.push("/checkout");
  };

  return (
    <div className="fixed inset-0 z-50 overflow-hidden font-sans">
      {/* Backdrop */}
      <button
        type="button"
        aria-label="Close shopping cart"
        className="absolute inset-0 bg-black/70 backdrop-blur-sm animate-fade-in"
        onClick={() => setIsCartOpen(false)}
      />

      {/* Drawer panel */}
      <div className="absolute inset-y-0 right-0 pl-10 max-w-full flex">
        <div
          ref={dialogRef}
          role="dialog"
          aria-modal="true"
          aria-labelledby="cart-drawer-title"
          className="w-screen max-w-md animate-slide-in-right bg-card border-l border-border text-foreground flex flex-col shadow-2xl h-full"
        >
          {/* Header */}
          <div className="px-6 py-5 border-b border-border flex items-center justify-between">
            <div className="flex items-center space-x-2.5">
              <ShoppingCart className="h-5 w-5 text-brand-accent-ink" aria-hidden />
              <h2 id="cart-drawer-title" className="text-base font-semibold tracking-tight text-foreground">
                Your cart
              </h2>
            </div>
            <button
              ref={closeButtonRef}
              onClick={() => setIsCartOpen(false)}
              aria-label="Close shopping cart"
              className="flex min-h-11 min-w-11 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
            >
              <X className="h-5 w-5" />
            </button>
          </div>

          {/* Cart Items List */}
          <div className="flex-1 overflow-y-auto px-6 py-4 space-y-4 scrollbar-thin scrollbar-thumb-zinc-200 scrollbar-track-transparent">
            {cart.length === 0 ? (
              <div className="h-full flex flex-col justify-between py-6">
                <div className="flex flex-col items-center justify-center text-center py-12">
                  <ShoppingCart className="h-16 w-16 text-muted-foreground/30 stroke-[1] mb-4" aria-hidden />
                  <p className="text-sm font-medium text-muted-foreground">
                    Your cart is empty.
                  </p>
                  <button
                    onClick={() => setIsCartOpen(false)}
                    className="mt-4 text-xs font-semibold text-brand-accent-ink uppercase tracking-[0.14em] hover:underline cursor-pointer"
                  >
                    Start shopping
                  </button>
                </div>

                {/* Trending picks suggestions */}
                <div className="border-t border-border pt-6 mt-auto">
                  <span className="mb-4 block text-xs font-semibold uppercase tracking-[0.14em] text-muted-foreground">
                    Popular now
                  </span>
                  <div className="space-y-3">
                    {readyStock.slice(0, 2).map((item) => (
                      <div
                        key={item.id}
                        className="flex items-center justify-between p-3 rounded-xl border border-border bg-muted/20 hover:border-brand-accent-ink/25 transition-all"
                      >
                        <div className="flex items-center space-x-3">
                          <div className="relative h-12 w-9 bg-secondary rounded overflow-hidden flex-shrink-0">
                            <Image src={item.image} alt={item.name} fill className="object-cover" />
                          </div>
                          <div className="min-w-0">
                            <span className="block max-w-36 truncate text-xs font-semibold text-foreground">
                              {item.name}
                            </span>
                            <span className="mt-0.5 block font-mono text-xs tabular-nums text-brand-accent-ink">
                              {item.price.toLocaleString()} BDT
                            </span>
                          </div>
                        </div>
                        <button
                          onClick={() => {
                            addToCart({
                              id: item.id,
                              name: item.name,
                              price: item.price,
                              image: item.image,
                              type: item.type,
                            });
                          }}
                          className="min-h-11 rounded bg-primary px-3 text-xs font-semibold text-primary-foreground transition-colors hover:bg-primary/90"
                        >
                          Add to cart
                        </button>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            ) : (
              cart.map((item) => (
                <div
                  key={cartKey(item)}
                  className="flex items-start py-4 border-b border-border last:border-b-0"
                >
                  {/* Thumbnail */}
                  <div className="relative h-20 w-15 rounded-lg overflow-hidden bg-secondary flex-shrink-0 border border-border">
                    <Image
                      src={item.image}
                      alt={item.name}
                      fill
                      className="object-cover"
                    />
                  </div>

                  {/* Item Info */}
                  <div className="ml-4 flex-1">
                    <div className="flex justify-between gap-3">
                      <div className="min-w-0">
                        <h4 className="text-xs font-semibold text-foreground">
                          {item.name}
                        </h4>
                        <p className="mt-0.5 text-xs font-medium text-muted-foreground">
                          {cartItemVariantLabel(item) ? `${cartItemVariantLabel(item)} · ` : ""}
                          {item.type === "preorder" ? (
                            <span className="text-brand-accent-ink font-semibold uppercase tracking-[0.12em]">
                              Preorder
                            </span>
                          ) : (
                            <span className="text-muted-foreground font-medium uppercase tracking-[0.12em]">
                              Ready stock
                            </span>
                          )}
                        </p>
                      </div>
                      <span className="shrink-0 font-mono text-xs font-bold tabular-nums text-foreground">
                        {(item.price * item.quantity).toLocaleString()} BDT
                      </span>
                    </div>

                    {/* Quantity Controls & Delete */}
                    <div className="flex items-center justify-between mt-3">
                      <div className="flex items-center rounded-md bg-muted/50 ring-1 ring-border">
                        <button
                          onClick={() =>
                            updateQuantity(cartKey(item), item.quantity - 1)
                          }
                          className="flex min-h-11 min-w-11 items-center justify-center text-muted-foreground transition-colors hover:text-foreground"
                          aria-label={`Decrease quantity of ${item.name}`}
                        >
                          <Minus className="h-3 w-3" />
                        </button>
                        <span className="px-2 font-mono text-xs font-bold tabular-nums text-foreground">
                          {item.quantity}
                        </span>
                        <button
                          onClick={() =>
                            updateQuantity(cartKey(item), item.quantity + 1)
                          }
                          className="flex min-h-11 min-w-11 items-center justify-center text-muted-foreground transition-colors hover:text-foreground"
                          aria-label={`Increase quantity of ${item.name}`}
                        >
                          <Plus className="h-3 w-3" />
                        </button>
                      </div>

                      <button
                        onClick={() => removeFromCart(cartKey(item))}
                        className="flex min-h-11 min-w-11 items-center justify-center text-muted-foreground transition-colors hover:text-destructive"
                        aria-label={`Remove ${item.name} from shopping cart`}
                      >
                        <Trash2 className="h-4 w-4" />
                      </button>
                    </div>
                  </div>
                </div>
              ))
            )}
          </div>

          {/* Footer (Total and Checkout) */}
          {cart.length > 0 && (
            <div className="border-t border-border bg-secondary/50 p-6 space-y-4">
              {/* Preorders Alert */}
              {hasPreorders && (
                <div className="rounded-lg bg-muted border border-border p-3 flex items-start space-x-2.5">
                  <AlertTriangle className="h-4 w-4 text-foreground flex-shrink-0 mt-0.5" aria-hidden />
                  <p className="text-pretty text-xs font-medium leading-relaxed text-muted-foreground">
                    <span className="text-foreground font-semibold block mb-0.5">
                      Preorder policy
                    </span>
                    This order includes preorders. Production begins after the drop closes. Preorders require manual bKash/Nagad advance payment verification before production.
                  </p>
                </div>
              )}

              {/* Pricing */}
              <div className="flex justify-between items-center">
                <span className="text-xs font-semibold text-muted-foreground">
                  Total
                </span>
                <span className="font-mono text-lg font-bold tabular-nums text-brand-accent-ink">
                  {cartTotal.toLocaleString()} BDT
                </span>
              </div>

              {/* Checkout Button */}
              <button
                onClick={handleCheckout}
                className="w-full py-3.5 bg-brand-accent text-white font-semibold text-xs uppercase tracking-[0.14em] rounded-lg hover:bg-brand-accent-hover active:scale-[0.98] transition-all flex items-center justify-center space-x-2"
              >
                <span>Proceed to checkout</span>
              </button>

              <p className="text-pretty text-center text-xs font-medium text-muted-foreground">
                Tax and delivery calculated at checkout · Cash on delivery available for ready stock.
              </p>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
