"use client";

import React, { useEffect, useRef } from "react";
import Image from "next/image";
import { X, Plus, Minus, Trash2, ShoppingBag, AlertTriangle } from "lucide-react";
import { useRouter } from "next/navigation";
import { cartKey, useCart } from "./cart-context";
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
        aria-label="Close shopping bag"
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
              <ShoppingBag className="h-5 w-5 text-brand-accent-ink" aria-hidden />
              <h2 id="cart-drawer-title" className="text-base font-semibold tracking-tight text-foreground">
                Your bag
              </h2>
            </div>
            <button
              ref={closeButtonRef}
              onClick={() => setIsCartOpen(false)}
              aria-label="Close shopping bag"
              className="rounded-full p-1.5 text-muted-foreground hover:text-foreground hover:bg-accent transition-all"
            >
              <X className="h-5 w-5" />
            </button>
          </div>

          {/* Cart Items List */}
          <div className="flex-1 overflow-y-auto px-6 py-4 space-y-4 scrollbar-thin scrollbar-thumb-zinc-200 scrollbar-track-transparent">
            {cart.length === 0 ? (
              <div className="h-full flex flex-col justify-between py-6">
                <div className="flex flex-col items-center justify-center text-center py-12">
                  <ShoppingBag className="h-16 w-16 text-muted-foreground/30 stroke-[1] mb-4" aria-hidden />
                  <p className="text-sm font-medium text-muted-foreground">
                    Your bag is empty.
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
                  <span className="text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.14em] block mb-4">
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
                            <span className="block text-[11px] font-semibold text-foreground truncate max-w-[140px]">
                              {item.name}
                            </span>
                            <span className="text-[10px] font-mono tabular-nums text-brand-accent-ink block mt-0.5">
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
                              size: "L",
                              image: item.image,
                              type: item.type,
                            });
                          }}
                          className="px-3 py-1.5 bg-primary hover:bg-primary/90 text-primary-foreground text-[10px] font-semibold uppercase tracking-[0.12em] rounded transition-all cursor-pointer active:scale-95"
                        >
                          Add to bag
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
                    <div className="flex justify-between">
                      <div>
                        <h4 className="text-xs font-semibold text-foreground">
                          {item.name}
                        </h4>
                        <p className="text-[10px] text-muted-foreground font-medium mt-0.5">
                          {item.size ? `Size: ${item.size}` : ""}
                          {item.color ? ` / ${item.color}` : ""}
                          {(item.size || item.color) ? " · " : ""}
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
                      <span className="font-mono text-xs font-bold tabular-nums text-foreground">
                        {(item.price * item.quantity).toLocaleString()} BDT
                      </span>
                    </div>

                    {/* Quantity Controls & Delete */}
                    <div className="flex items-center justify-between mt-3">
                      <div className="flex items-center border border-border rounded-md bg-muted/50">
                        <button
                          onClick={() =>
                            updateQuantity(cartKey(item), item.quantity - 1)
                          }
                          className="p-1 px-2 text-muted-foreground hover:text-foreground transition-colors"
                          aria-label={`Decrease quantity of ${item.name}`}
                        >
                          <Minus className="h-3 w-3" />
                        </button>
                        <span className="px-2.5 font-mono text-xs font-bold tabular-nums text-foreground">
                          {item.quantity}
                        </span>
                        <button
                          onClick={() =>
                            updateQuantity(cartKey(item), item.quantity + 1)
                          }
                          className="p-1 px-2 text-muted-foreground hover:text-foreground transition-colors"
                          aria-label={`Increase quantity of ${item.name}`}
                        >
                          <Plus className="h-3 w-3" />
                        </button>
                      </div>

                      <button
                        onClick={() => removeFromCart(cartKey(item))}
                        className="text-muted-foreground hover:text-destructive transition-colors p-1"
                        aria-label={`Remove ${item.name} from shopping bag`}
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
                  <p className="text-[11px] text-muted-foreground font-medium leading-relaxed text-pretty">
                    <span className="text-foreground font-semibold block mb-0.5">
                      Preorder policy
                    </span>
                    This order includes preorders. Production begins after the drop closes. Preorders require manual bKash/Nagad advance payment verification before production.
                  </p>
                </div>
              )}

              {/* Pricing */}
              <div className="flex justify-between items-center">
                <span className="text-[10px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">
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

              <p className="text-[10px] text-center text-muted-foreground font-medium text-pretty">
                Tax and delivery calculated at checkout · Cash on delivery available for ready stock.
              </p>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
