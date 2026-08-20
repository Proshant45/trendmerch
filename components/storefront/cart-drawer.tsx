"use client";

import React from "react";
import Image from "next/image";
import { Dialog } from "@base-ui/react/dialog";
import { X, Plus, Minus, Trash2, ShoppingCart, AlertTriangle } from "lucide-react";
import { useRouter } from "next/navigation";
import { cartItemVariantLabel, cartKey, useCart } from "./cart-context";

export default function CartDrawer() {
  const router = useRouter();

  const {
    cart,
    isCartOpen,
    setIsCartOpen,
    updateQuantity,
    removeFromCart,
    cartTotal,
  } = useCart();

  const hasPreorders = cart.some((item) => item.type === "preorder");

  const handleCheckout = () => {
    setIsCartOpen(false);
    router.push("/checkout");
  };

  return (
    <Dialog.Root open={isCartOpen} onOpenChange={setIsCartOpen}>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-50 min-h-dvh bg-black/70 backdrop-blur-sm transition-opacity duration-200 data-ending-style:opacity-0 data-starting-style:opacity-0 motion-reduce:transition-none supports-[-webkit-touch-callout:none]:absolute" />
        <Dialog.Popup className="fixed inset-y-0 right-0 z-50 flex h-dvh w-full max-w-md flex-col border-l border-border bg-card font-sans text-foreground shadow-2xl outline-none transition-[transform,opacity] duration-200 ease-out data-ending-style:translate-x-full data-ending-style:opacity-0 data-starting-style:translate-x-full data-starting-style:opacity-0 motion-reduce:transition-none">
          {/* Header */}
          <div className="px-6 py-5 border-b border-border flex items-center justify-between">
            <div className="flex items-center space-x-2.5">
              <ShoppingCart className="h-5 w-5 text-brand-accent-ink" aria-hidden />
              <Dialog.Title className="text-base font-semibold tracking-tight text-foreground">
                Your cart
              </Dialog.Title>
            </div>
            <Dialog.Close
              aria-label="Close shopping cart"
              className="flex min-h-11 min-w-11 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
            >
              <X className="h-5 w-5" />
            </Dialog.Close>
          </div>

          {/* Cart Items List */}
          <div className="flex-1 overflow-y-auto px-6 py-4 space-y-4 scrollbar-thin scrollbar-thumb-zinc-200 scrollbar-track-transparent">
            {cart.length === 0 ? (
              <div className="flex h-full flex-col items-center justify-center py-12 text-center">
                <ShoppingCart className="mb-4 h-16 w-16 stroke-[1] text-muted-foreground/30" aria-hidden />
                <p className="text-sm font-medium text-muted-foreground">
                  Your cart is empty.
                </p>
                <button
                  type="button"
                  onClick={() => setIsCartOpen(false)}
                  className="mt-4 cursor-pointer text-sm font-semibold text-brand-accent-ink hover:underline"
                >
                  Start shopping
                </button>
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
                      sizes="60px"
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
                          disabled={item.quantity <= 1}
                          className="flex min-h-11 min-w-11 items-center justify-center text-muted-foreground transition-colors hover:text-foreground disabled:cursor-not-allowed disabled:opacity-35 disabled:hover:text-muted-foreground"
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
                          disabled={item.type === "ready_stock" && item.availableStock !== undefined && item.quantity >= item.availableStock}
                          className="flex min-h-11 min-w-11 items-center justify-center text-muted-foreground transition-colors hover:text-foreground disabled:cursor-not-allowed disabled:opacity-35 disabled:hover:text-muted-foreground"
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
                <span className="text-sm font-semibold text-muted-foreground">
                  Total
                </span>
                <span className="font-mono text-lg font-bold tabular-nums text-foreground">
                  {cartTotal.toLocaleString()} BDT
                </span>
              </div>

              {/* Checkout Button */}
              <button
                type="button"
                onClick={handleCheckout}
                className="flex min-h-11 w-full items-center justify-center space-x-2 rounded-lg bg-primary text-sm font-semibold text-primary-foreground transition-[background-color,transform] hover:bg-primary/90 active:scale-[0.98] motion-reduce:transition-none"
              >
                <span>Proceed to checkout</span>
              </button>

              <p className="text-pretty text-center text-xs font-medium text-muted-foreground">
                Tax and delivery calculated at checkout · Cash on delivery available for ready stock.
              </p>
            </div>
          )}
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
