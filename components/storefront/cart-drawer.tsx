"use client";

import React from "react";
import Image from "next/image";
import { X, Plus, Minus, Trash2, ShoppingBag, AlertTriangle } from "lucide-react";
import { useRouter } from "next/navigation";
import { cartKey, useCart } from "./cart-context";
import { readyStock } from "@/lib/mock-data";

export default function CartDrawer() {
  const router = useRouter();
  const {
    cart,
    isCartOpen,
    setIsCartOpen,
    updateQuantity,
    removeFromCart,
    addToCart,
    cartTotal,
  } = useCart();

  if (!isCartOpen) return null;

  const hasPreorders = cart.some((item) => item.type === "preorder");

  const handleCheckout = () => {
    setIsCartOpen(false);
    router.push("/checkout");
  };

  return (
    <div className="fixed inset-0 z-50 overflow-hidden font-sans">
      {/* Backdrop */}
      <div
        className="absolute inset-0 bg-black/70 backdrop-blur-sm animate-fade-in"
        onClick={() => setIsCartOpen(false)}
      />

      {/* Drawer panel */}
      <div className="absolute inset-y-0 right-0 pl-10 max-w-full flex">
        <div className="w-screen max-w-md animate-slide-in-right bg-[#09090b] border-l border-white/10 text-white flex flex-col shadow-2xl h-full">
          {/* Header */}
          <div className="px-6 py-5 border-b border-white/5 flex items-center justify-between">
            <div className="flex items-center space-x-2.5">
              <ShoppingBag className="h-5 w-5 text-[#8aff00]" />
              <h2 className="font-mono text-base font-black uppercase tracking-wider">
                Your Bag
              </h2>
            </div>
            <button
              onClick={() => setIsCartOpen(false)}
              className="rounded-full p-1.5 text-zinc-400 hover:text-white hover:bg-white/5 transition-all"
            >
              <X className="h-5 w-5" />
            </button>
          </div>

          {/* Cart Items List */}
          <div className="flex-1 overflow-y-auto px-6 py-4 space-y-4 scrollbar-thin scrollbar-thumb-zinc-800 scrollbar-track-transparent">
            {cart.length === 0 ? (
              <div className="h-full flex flex-col justify-between py-6">
                <div className="flex flex-col items-center justify-center text-center py-12">
                  <ShoppingBag className="h-16 w-16 text-zinc-700 stroke-[1] mb-4" />
                  <p className="font-mono text-sm font-bold text-zinc-400">
                    Your bag is empty.
                  </p>
                  <button
                    onClick={() => setIsCartOpen(false)}
                    className="mt-4 text-xs font-black text-[#8aff00] uppercase tracking-widest hover:underline cursor-pointer"
                  >
                    Start Shopping
                  </button>
                </div>

                {/* Trending Picks suggestions block */}
                <div className="border-t border-white/5 pt-6 mt-auto">
                  <span className="text-[10px] font-black text-zinc-500 uppercase tracking-widest block mb-4">
                    {"// Trending Picks"}
                  </span>
                  <div className="space-y-3">
                    {readyStock.slice(0, 2).map((item) => (
                      <div
                        key={item.id}
                        className="flex items-center justify-between p-3 rounded-xl border border-white/5 bg-zinc-900/10 hover:border-[#8aff00]/25 transition-all"
                      >
                        <div className="flex items-center space-x-3">
                          <div className="relative h-12 w-9 bg-zinc-950 rounded overflow-hidden flex-shrink-0">
                            <Image src={item.image} alt={item.name} fill className="object-cover" />
                          </div>
                          <div className="min-w-0">
                            <span className="block text-[11px] font-bold text-white uppercase tracking-wide truncate max-w-[140px]">
                              {item.name}
                            </span>
                            <span className="text-[10px] font-mono text-[#8aff00] block mt-0.5">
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
                          className="px-3 py-1.5 bg-white hover:bg-zinc-200 text-black text-[9px] font-black uppercase tracking-wider rounded transition-all cursor-pointer active:scale-95"
                        >
                          Copped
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
                  className="flex items-start py-4 border-b border-white/5 last:border-b-0"
                >
                  {/* Thumbnail */}
                  <div className="relative h-20 w-15 rounded-lg overflow-hidden bg-zinc-950 flex-shrink-0 border border-white/5">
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
                        <h4 className="font-mono text-xs font-black text-white uppercase">
                          {item.name}
                        </h4>
                        <p className="text-[10px] text-zinc-500 font-bold mt-0.5">
                          Size: {item.size}
                          {item.color ? ` / ${item.color}` : ""} |{" "}
                          {item.type === "preorder" ? (
                            <span className="text-[#8aff00] font-black uppercase">
                              Preorder
                            </span>
                          ) : (
                            <span className="text-zinc-400 font-bold uppercase">
                              Ready Stock
                            </span>
                          )}
                        </p>
                      </div>
                      <span className="font-mono text-xs font-black text-white">
                        {(item.price * item.quantity).toLocaleString()} BDT
                      </span>
                    </div>

                    {/* Quantity Controls & Delete */}
                    <div className="flex items-center justify-between mt-3">
                      <div className="flex items-center border border-white/10 rounded-md bg-zinc-900/50">
                        <button
                          onClick={() =>
                            updateQuantity(cartKey(item), item.quantity - 1)
                          }
                          className="p-1 px-2 text-zinc-400 hover:text-white transition-colors"
                        >
                          <Minus className="h-3 w-3" />
                        </button>
                        <span className="px-2.5 font-mono text-xs font-black text-white">
                          {item.quantity}
                        </span>
                        <button
                          onClick={() =>
                            updateQuantity(cartKey(item), item.quantity + 1)
                          }
                          className="p-1 px-2 text-zinc-400 hover:text-white transition-colors"
                        >
                          <Plus className="h-3 w-3" />
                        </button>
                      </div>

                      <button
                        onClick={() => removeFromCart(cartKey(item))}
                        className="text-zinc-500 hover:text-red-500 transition-colors p-1"
                        aria-label="Remove item"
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
            <div className="border-t border-white/5 bg-zinc-950 p-6 space-y-4">
              {/* Preorders Alert */}
              {hasPreorders && (
                <div className="rounded-lg bg-zinc-900/50 border border-yellow-500/20 p-3 flex items-start space-x-2.5">
                  <AlertTriangle className="h-4 w-4 text-yellow-500 flex-shrink-0 mt-0.5" />
                  <p className="text-[10px] text-zinc-400 font-bold leading-normal">
                    <span className="text-yellow-500 uppercase font-black block mb-0.5">
                      Preorder Policy
                    </span>
                    This order includes preorders. Production begins after the drop closes. Preorders require a manual bKash/Nagad advance payment verification.
                  </p>
                </div>
              )}

              {/* Pricing */}
              <div className="flex justify-between items-center">
                <span className="font-mono text-xs font-bold text-zinc-400 uppercase tracking-widest">
                  Total
                </span>
                <span className="font-mono text-lg font-black text-[#8aff00]">
                  {cartTotal.toLocaleString()} BDT
                </span>
              </div>

              {/* Checkout Button */}
              <button
                onClick={handleCheckout}
                className="w-full py-3.5 bg-[#8aff00] text-black font-black text-xs uppercase tracking-widest rounded-lg hover:bg-[#a3ff33] active:scale-[0.98] transition-all flex items-center justify-center space-x-2"
              >
                <span>Proceed to Checkout</span>
              </button>

              <p className="text-[9px] text-center text-zinc-600 font-bold">
                Tax and delivery calculated at checkout • COD available for Ready Stock.
              </p>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
