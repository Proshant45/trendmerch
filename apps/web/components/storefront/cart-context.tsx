"use client";

import React, { createContext, useContext, useState, useEffect } from "react";
import { toast } from "sonner";
import type { SelectedProductOption } from "@/lib/domain/catalog";

export interface CartItem {
  id: string;
  /** Real backend variant UUID for ready-stock API products (checkout needs it). */
  variantId?: string;
  /** Drop UUID for preorder lines; omitted for ready-stock items. */
  dropId?: string;
  /** Public campaign slug used to recover an expired preorder cart. */
  dropSlug?: string;
  /** Backend product UUID required for preorder validation. */
  productId?: string;
  paymentRule?: "full_payment" | "advance_required" | "cod_remaining_allowed";
  requiredAdvance?: number;
  name: string;
  price: number;
  variantLabel?: string;
  options?: SelectedProductOption[];
  /** Legacy cart fields retained only while old localStorage carts age out. */
  size?: string;
  color?: string;
  image: string;
  type: "preorder" | "ready_stock";
  /** Latest storefront availability; advisory only, checkout remains authoritative. */
  availableStock?: number;
  quantity: number;
}

/**
 * A backend variant UUID is the canonical cart-line identity. The generic
 * variant label fallback supports development-preview items without UUIDs;
 * `size` remains only to read carts saved before the generic option migration.
 */
export function cartKey(item: Pick<CartItem, "id" | "variantId" | "variantLabel" | "size">): string {
  return item.variantId ?? `${item.id}::${item.variantLabel ?? item.size ?? "default"}`;
}

export function cartItemVariantLabel(item: Pick<CartItem, "variantLabel" | "options" | "size" | "color">): string {
  if (item.variantLabel) return item.variantLabel
  if (item.options?.length) return item.options.map((option) => option.value).join(" / ")
  return [item.size, item.color].filter(Boolean).join(" / ")
}

interface CartContextType {
  cart: CartItem[];
  addToCart: (item: Omit<CartItem, "quantity">, quantity?: number) => void;
  removeFromCart: (key: string) => void;
  updateQuantity: (key: string, quantity: number) => void;
  clearCart: () => void;
  isCartOpen: boolean;
  setIsCartOpen: (isOpen: boolean) => void;
  cartTotal: number;
  cartCount: number;
}

const CartContext = createContext<CartContextType | undefined>(undefined);

export function CartProvider({ children }: { children: React.ReactNode }) {
  const [cart, setCart] = useState<CartItem[]>([]);
  const [isCartOpen, setIsCartOpen] = useState(false);
  const [isInitialized, setIsInitialized] = useState(false);

  // Load cart from localStorage on mount
  useEffect(() => {
    const savedCart = localStorage.getItem("trendmerch_cart");
    if (savedCart) {
      try {
        // eslint-disable-next-line react-hooks/set-state-in-effect
        setCart(JSON.parse(savedCart));
      } catch (e) {
        console.error("Failed to parse cart", e);
      }
    }
    setIsInitialized(true);
  }, []);

  // Save cart to localStorage on changes
  useEffect(() => {
    if (isInitialized) {
      localStorage.setItem("trendmerch_cart", JSON.stringify(cart));
    }
  }, [cart, isInitialized]);

  const addToCart = (item: Omit<CartItem, "quantity">, quantity: number = 1) => {
    if (cart.some((existing) => existing.type !== item.type)) {
      toast.error("Ready stock and preorders need separate checkouts.");
      return;
    }
    if (
      item.type === "preorder" &&
      cart.some((existing) => existing.type === "preorder" && existing.dropId !== item.dropId)
    ) {
      toast.error("Products from different drops need separate checkouts.");
      return;
    }
    const key = cartKey(item);
    const label = cartItemVariantLabel(item);
    const alreadyInCart = cart.some((i) => cartKey(i) === key);
    const existingQuantity = cart.find((i) => cartKey(i) === key)?.quantity ?? 0;
    const requestedQuantity = existingQuantity + quantity;
    const cappedQuantity = item.type === "ready_stock" && item.availableStock !== undefined
      ? Math.min(requestedQuantity, Math.max(0, item.availableStock))
      : requestedQuantity;
    if (cappedQuantity <= existingQuantity) {
      toast.error("No more stock is currently available for this option.");
      return;
    }
    toast.success(
      alreadyInCart
        ? `Increased ${item.name}${label ? ` (${label})` : ""} quantity in cart`
        : `Added ${item.name}${label ? ` (${label})` : ""} to cart`
    );
    setCart((prevCart) => {
      const existingItemIndex = prevCart.findIndex((i) => cartKey(i) === key);

      if (existingItemIndex > -1) {
        const newCart = [...prevCart];
        newCart[existingItemIndex] = {
          ...newCart[existingItemIndex],
          availableStock: item.availableStock,
          quantity: cappedQuantity,
        };
        return newCart;
      }
      return [...prevCart, { ...item, quantity: cappedQuantity }];
    });
    setIsCartOpen(true);
  };

  const removeFromCart = (key: string) => {
    setCart((prevCart) => prevCart.filter((i) => cartKey(i) !== key));
    toast.info("Removed item from cart");
  };

  const updateQuantity = (key: string, quantity: number) => {
    if (quantity <= 0) {
      removeFromCart(key);
      return;
    }
    setCart((prevCart) => prevCart.map((item) => {
      if (cartKey(item) !== key) return item;
      if (item.type === "ready_stock" && item.availableStock !== undefined && quantity > item.availableStock) {
        toast.error("No more stock is currently available for this option.");
        return item;
      }
      return { ...item, quantity };
    }));
  };

  const clearCart = () => {
    setCart([]);
    localStorage.removeItem("trendmerch_cart");
  };

  const cartTotal = cart.reduce((total, item) => total + item.price * item.quantity, 0);
  const cartCount = cart.reduce((count, item) => count + item.quantity, 0);

  return (
    <CartContext.Provider
      value={{
        cart,
        addToCart,
        removeFromCart,
        updateQuantity,
        clearCart,
        isCartOpen,
        setIsCartOpen,
        cartTotal,
        cartCount,
      }}
    >
      {children}
    </CartContext.Provider>
  );
}

export function useCart() {
  const context = useContext(CartContext);
  if (context === undefined) {
    throw new Error("useCart must be used within a CartProvider");
  }
  return context;
}
