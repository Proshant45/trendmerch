"use client";

import React, { useState, useMemo, useEffect } from "react";
import Link from "next/link";
import Image from "next/image";
import { Space_Grotesk } from "next/font/google";
import { useRouter } from "next/navigation";
import { ArrowLeft, ShoppingCart, Plus, Minus, X } from "lucide-react";

import { CartProvider, useCart } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";
import ProductCard from "@/components/storefront/product-card";
import {
  getPublicProductBySlug,
  listPublicProducts,
  orderedImageUrls,
  toStorefrontProduct,
  type PublicProduct,
  type StorefrontProduct,
} from "@/lib/api/public-catalog";

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
});

interface DetailsProps {
  params: Promise<{ id: string }>;
}

function ProductDetails({ id }: { id: string }) {
  const router = useRouter();
  const { addToCart, setIsCartOpen } = useCart();
  const [selectedSize, setSelectedSize] = useState("L");
  const [selectedColor, setSelectedColor] = useState("");
  const [quantity, setQuantity] = useState(1);
  const [activeTab, setActiveTab] = useState("spec"); // spec, delivery, care
  const [isSizeGuideOpen, setIsSizeGuideOpen] = useState(false);

  const [calcHeight, setCalcHeight] = useState("");
  const [calcWeight, setCalcWeight] = useState("");

  // `id` is the public product slug. Public catalog products are ready-stock.
  const [publicProduct, setPublicProduct] = useState<PublicProduct | null>(null);
  const [relatedProducts, setRelatedProducts] = useState<StorefrontProduct[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  // Gallery active view (main image vs alternate back hover view)
  const [galleryIndex, setGalleryIndex] = useState(0); // 0 = main, 1 = hoverImage

  const calculatedSize = useMemo(() => {
    const w = parseFloat(calcWeight);
    const h = parseFloat(calcHeight);
    if (isNaN(w) || isNaN(h) || w <= 0 || h <= 0) return null;
    if (w < 62) return "M";
    if (w >= 62 && w < 74) return "L";
    if (w >= 74 && w < 86) return "XL";
    return "XXL";
  }, [calcWeight, calcHeight]);

  useEffect(() => {
    let cancelled = false;

    async function loadProduct() {
      setIsLoading(true);
      setLoadError(null);
      setGalleryIndex(0);

      try {
        const data = await getPublicProductBySlug(id);
        if (cancelled) return;
        setPublicProduct(data);
        // Seed size + color from the first in-stock variant (or first variant).
        const seed =
          data.variants?.find((v) => v.available_stock > 0) ?? data.variants?.[0];
        if (seed) {
          setSelectedSize(seed.size);
          setSelectedColor(seed.color_name);
        }
      } catch (err) {
        if (cancelled) return;
        setPublicProduct(null);
        setLoadError(
          err instanceof Error ? err.message : "Could not load this product."
        );
      } finally {
        if (!cancelled) setIsLoading(false);
      }
    }

    async function loadRelated() {
      // Pull a few other products for the "You may also like" rail.
      try {
        const res = await listPublicProducts({ sort: "newest", limit: 8 });
        if (cancelled) return;
        setRelatedProducts(
          res.data
            .filter((p) => p.slug !== id)
            .slice(0, 3)
            .map(toStorefrontProduct)
        );
      } catch {
        if (!cancelled) setRelatedProducts([]);
      }
    }

    loadProduct();
    loadRelated();

    return () => {
      cancelled = true;
    };
  }, [id]);

  const product = useMemo(
    () => (publicProduct ? toStorefrontProduct(publicProduct) : null),
    [publicProduct]
  );

  const variants = useMemo(
    () => product?.variants ?? [],
    [product]
  );
  const hasVariants = variants.length > 0;

  // Unique sizes derived from real variants (fallback keeps the UI usable if a
  // product has no variants yet).
  const sizeOptions = useMemo(() => {
    const unique = Array.from(new Set(variants.map((v) => v.size).filter((s) => s !== "")));
    if (unique.length === 0 && variants.length === 0) {
      return ["M", "L", "XL", "XXL"];
    }
    return unique;
  }, [variants]);

  // Colors available for the currently selected size, de-duplicated by name.
  const colorOptions = useMemo(() => {
    const seen = new Map<string, { name: string; hex?: string; inStock: boolean }>();
    for (const v of variants) {
      if (v.size !== selectedSize) continue;
      if (v.colorName === "") continue;
      const existing = seen.get(v.colorName);
      if (existing) {
        existing.inStock = existing.inStock || v.availableStock > 0;
      } else {
        seen.set(v.colorName, {
          name: v.colorName,
          hex: v.colorHex,
          inStock: v.availableStock > 0,
        });
      }
    }
    return Array.from(seen.values());
  }, [variants, selectedSize]);

  // The concrete variant the current size + color resolves to.
  const selectedVariant = useMemo(
    () =>
      variants.find(
        (v) => v.size === selectedSize && v.colorName === selectedColor
      ) ?? null,
    [variants, selectedSize, selectedColor]
  );

  const hasSelectableOptions = useMemo(() => {
    return sizeOptions.length > 0 || colorOptions.length > 0;
  }, [sizeOptions, colorOptions]);

  // Picking a size may invalidate the chosen color; snap to the first color
  // (preferring an in-stock one) available for that size.
  const handleSelectSize = (size: string) => {
    setSelectedSize(size);
    if (!hasVariants) return;
    const colorsForSize = variants.filter((v) => v.size === size);
    const nextColor =
      colorsForSize.find((v) => v.availableStock > 0) ?? colorsForSize[0];
    if (nextColor) setSelectedColor(nextColor.colorName);
  };

  if (isLoading) {
    return (
      <div className="py-24 text-center">
        <p className="font-mono text-sm font-bold text-muted-foreground animate-pulse uppercase tracking-widest">
          Loading Product...
        </p>
      </div>
    );
  }

  if (!product || loadError) {
    return (
      <div className="py-24 text-center">
        <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl font-black uppercase text-foreground mb-4">
          Product Not Found
        </h2>
        <Link href="/shop" className="text-xs font-black text-brand-green-text uppercase tracking-widest hover:underline">
          Go Back To Shop
        </Link>
      </div>
    );
  }

  const isPreorder = false;
  const galleryUrls = orderedImageUrls(publicProduct!);
  const images = galleryUrls.length > 0 ? galleryUrls : [product.image];

  // Price reflects the resolved variant; fall back to the product's min price.
  const displayPrice = selectedVariant?.price ?? product.price;
  const selectedStock = selectedVariant?.availableStock ?? 0;
  // Only block purchase when we actually have variants to reason about.
  const canPurchase = variants.length === 0 || (!!selectedVariant && selectedStock > 0);

  const handleQuantityChange = (val: number) => {
    if (val < 1) return;
    setQuantity(val);
  };

  const buildCartItem = () => ({
    id: product.id,
    variantId: selectedVariant?.id,
    name: product.name,
    price: displayPrice,
    size: selectedSize,
    color: selectedVariant?.colorName ?? (selectedColor || undefined),
    image: product.image,
    type: product.type,
  });

  const handleAdd = () => {
    addToCart(buildCartItem(), quantity);
  };

  const handleExpressCheckout = (e: React.MouseEvent) => {
    e.preventDefault();
    addToCart(buildCartItem(), quantity);
    setIsCartOpen(false);
    router.push("/checkout");
  };

  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-10 flex-1">
      {/* Back link */}
      <Link
        href={isPreorder ? "/drop" : "/shop"}
        className="inline-flex items-center text-xs font-black uppercase tracking-widest text-muted-foreground hover:text-brand-green-text transition-colors mb-8"
      >
        <ArrowLeft className="mr-2 h-4 w-4" />
        <span>Back to {isPreorder ? "Drop" : "Shop"}</span>
      </Link>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 lg:gap-16 items-start">
        {/* Left Column: Image Gallery */}
        <div className="lg:col-span-6 space-y-4">
          <div className="relative aspect-[3/4] w-full overflow-hidden rounded-2xl border border-border bg-muted/10">
            <Image
              src={images[galleryIndex]}
              alt={product.name}
              fill
              priority
              className="object-cover"
            />
            {product.badgeText && (
              <span className={`absolute top-4 left-4 z-10 rounded px-2.5 py-1 text-[10px] font-black uppercase tracking-wider ${
                isPreorder ? "bg-[#8aff00] text-black" : "border border-border bg-card text-foreground"
              }`}>
                {product.badgeText}
              </span>
            )}
          </div>

          {/* Gallery Thumbnails (Only show if hover/back view image exists) */}
          {images.length > 1 && (
            <div className="flex space-x-3">
              {images.map((img, idx) => (
                <button
                  key={idx}
                  onClick={() => setGalleryIndex(idx)}
                  className={`relative h-20 w-15 rounded-lg overflow-hidden border transition-all ${
                    galleryIndex === idx ? "border-brand-green-text" : "border-border opacity-60 hover:opacity-100"
                  }`}
                >
                  <Image src={img} alt={`Thumbnail ${idx + 1}`} fill className="object-cover" />
                </button>
              ))}
            </div>
          )}
        </div>

        {/* Right Column: Purchasing Details */}
        <div className="lg:col-span-6 flex flex-col space-y-6 md:space-y-8">
          <div>
            <span className="text-[10px] font-mono font-black text-muted-foreground tracking-widest block uppercase mb-1">
              {publicProduct!.availability.available
                ? "Ready Stock // In Inventory"
                : "Currently Sold Out"}
            </span>
            <h1 className="font-[family-name:var(--font-space-grotesk)] text-3xl sm:text-4xl font-black uppercase tracking-tight text-foreground leading-none">
              {product.name}
            </h1>
            <div className="mt-4 flex items-center space-x-4">
              <span className="font-mono text-2xl font-black text-brand-green-text">
                {displayPrice.toLocaleString()} BDT
              </span>
              <div className="h-4 w-px bg-border" />
              <span className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                {canPurchase ? "Ready to Dispatch" : "Sold Out"}
              </span>
            </div>
          </div>

          <p className="text-muted-foreground text-sm font-medium leading-relaxed">
            {product.description || "Premium Bangladesh-crafted streetwear. Features heavyweight fabrics built for structural drapes."}
          </p>

          {/* Dynamic Urgency / Stock Status Indicator */}
          <div className="py-4 px-4.5 rounded-xl border border-border bg-muted/20 text-xs">
            {isPreorder ? (
              <div className="space-y-2">
                <div className="flex justify-between items-center text-[10px] font-bold uppercase tracking-wider">
                  <span className="text-muted-foreground">Campaign Status</span>
                  <span className="text-brand-green-text font-black">82% Slots Booked</span>
                </div>
                <div className="w-full h-1.5 bg-secondary rounded-full overflow-hidden border border-border">
                  <div className="h-full bg-[#8aff00] rounded-full animate-pulse shadow-[0_0_10px_rgba(138,255,0,0.5)]" style={{ width: "82%" }} />
                </div>
                <span className="text-[10px] text-muted-foreground leading-normal block">
                  ● 41 out of 50 production preorder slots locked. Next batch starts immediately when campaign closes.
                </span>
              </div>
            ) : !canPurchase ? (
              <div className="flex items-center space-x-2.5 text-red-400">
                <span className="relative flex h-2 w-2">
                  <span className="relative inline-flex rounded-full h-2 w-2 bg-red-500"></span>
                </span>
                <span className="font-bold uppercase tracking-wider text-[10px]">
                  ✕ Sold Out{hasSelectableOptions ? ` in ${selectedSize}${selectedColor ? ` / ${selectedColor}` : ""}` : ""}. Try another size or color.
                </span>
              </div>
            ) : variants.length > 0 && selectedStock <= 5 ? (
              <div className="flex items-center space-x-2.5 text-amber-400">
                <span className="relative flex h-2 w-2">
                  <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-amber-400 opacity-75"></span>
                  <span className="relative inline-flex rounded-full h-2 w-2 bg-amber-500"></span>
                </span>
                <span className="font-bold uppercase tracking-wider text-[10px]">
                  ⚠️ Low Stock Alert: Only {selectedStock} left{hasSelectableOptions ? ` in ${selectedSize}${selectedColor ? ` / ${selectedColor}` : ""}` : ""}!
                </span>
              </div>
            ) : (
              <div className="flex items-center space-x-2.5 text-emerald-400">
                <span className="relative flex h-2 w-2">
                  <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
                  <span className="relative inline-flex rounded-full h-2 w-2 bg-emerald-500"></span>
                </span>
                <span className="font-bold uppercase tracking-wider text-[10px]">
                  ✓ In Stock: Ready to dispatch from Dhaka warehouse in 24 hours.
                </span>
              </div>
            )}
          </div>

          {/* Size Selector */}
          {sizeOptions.length > 0 && (
            <div className="space-y-2">
              <div className="flex justify-between text-[10px] font-bold uppercase tracking-wider">
                <span className="text-muted-foreground">Select Size</span>
                <button
                  onClick={() => setIsSizeGuideOpen(true)}
                  type="button"
                  className="text-brand-green-text font-black hover:underline transition-all"
                >
                  Size Guide
                </button>
              </div>
              <div className="flex flex-wrap gap-2">
                {sizeOptions.map((size) => (
                  <button
                    key={size}
                    onClick={() => handleSelectSize(size)}
                    className={`h-9 min-w-9 px-2 text-xs font-black rounded flex items-center justify-center transition-all ${
                      selectedSize === size
                        ? "bg-primary text-primary-foreground"
                        : "bg-muted text-muted-foreground hover:bg-muted/80 border border-border"
                    }`}
                  >
                    {size}
                  </button>
                ))}
              </div>
            </div>
          )}

          {/* Color Selector (from variants) */}
          {hasVariants && colorOptions.length > 0 && (
            <div className="space-y-2">
              <div className="flex justify-between text-[10px] font-bold uppercase tracking-wider">
                <span className="text-muted-foreground">Select Color</span>
                <span className="text-muted-foreground font-mono">{selectedColor}</span>
              </div>
              <div className="flex flex-wrap gap-2.5">
                {colorOptions.map((color) => (
                  <button
                    key={color.name}
                    onClick={() => setSelectedColor(color.name)}
                    disabled={!color.inStock}
                    title={color.inStock ? color.name : `${color.name} (Sold Out)`}
                    className={`relative h-9 w-9 rounded-full border-2 transition-all flex items-center justify-center ${
                      selectedColor === color.name
                        ? "border-brand-green-text ring-2 ring-brand-green-text/30"
                        : "border-border hover:border-muted-foreground"
                    } ${!color.inStock ? "opacity-40 cursor-not-allowed" : ""}`}
                  >
                    <span
                      className="h-6 w-6 rounded-full border border-border"
                      style={{ backgroundColor: color.hex || "#3f3f46" }}
                    />
                    {!color.inStock && (
                      <span className="absolute inset-0 flex items-center justify-center text-[8px] font-black text-foreground">
                        ✕
                      </span>
                    )}
                  </button>
                ))}
              </div>
            </div>
          )}

          {/* Quantity and CTA Container */}
          <div className="flex flex-col sm:flex-row gap-4 border-y border-border py-6">
            {/* Quantity Selector */}
            <div className="flex items-center justify-between border border-border rounded-lg bg-muted px-3.5 py-2 sm:w-32 h-[46px]">
              <button
                onClick={() => handleQuantityChange(quantity - 1)}
                className="text-muted-foreground hover:text-foreground transition-colors"
                aria-label="Decrease quantity"
              >
                <Minus className="h-4 w-4" />
              </button>
              <span className="font-mono text-sm font-black text-foreground">{quantity}</span>
              <button
                onClick={() => handleQuantityChange(quantity + 1)}
                className="text-muted-foreground hover:text-foreground transition-colors"
                aria-label="Increase quantity"
              >
                <Plus className="h-4 w-4" />
              </button>
            </div>

            {/* Action CTA Button */}
            <div className="flex-1 flex gap-3">
              <button
                onClick={handleAdd}
                disabled={!canPurchase}
                className={`flex-1 py-3 px-6 rounded-lg font-black text-xs uppercase tracking-widest flex items-center justify-center space-x-2.5 active:scale-[0.98] transition-all h-[46px] bg-primary text-primary-foreground hover:bg-primary/90 disabled:opacity-40 disabled:cursor-not-allowed disabled:hover:bg-white`}
              >
                <ShoppingCart className="h-4 w-4" />
                <span>{canPurchase ? "Add to Bag" : "Sold Out"}</span>
              </button>
              <button
                onClick={handleExpressCheckout}
                type="button"
                disabled={!canPurchase}
                className="flex-1 py-3 px-6 rounded-lg font-black text-xs uppercase tracking-widest flex items-center justify-center space-x-2.5 active:scale-[0.98] transition-all h-[46px] border border-border hover:bg-muted text-foreground bg-card cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
              >
                Instant Checkout
              </button>
            </div>
          </div>

          {/* Collapsible details list */}
          <div className="space-y-4 pt-2">
            {/* Spec Panel */}
            <div className="border border-border rounded-xl bg-card shadow-sm overflow-hidden">
              <button
                onClick={() => setActiveTab(activeTab === "spec" ? "" : "spec")}
                className="w-full px-5 py-4 flex justify-between items-center text-left"
              >
                <span className="font-mono text-xs font-black uppercase text-foreground tracking-wider">Garment Spec</span>
                <span className="text-muted-foreground font-bold text-xs">{activeTab === "spec" ? "Collapse" : "Expand"}</span>
              </button>
              {activeTab === "spec" && (
                <div className="px-5 pb-5 pt-1 text-xs sm:text-sm text-muted-foreground leading-relaxed font-medium">
                  Crafted with premium heavyweight combed cotton. Sourced locally, preshrunk, and tailored with double-needle stitching to preserve an oversized boxy streetwear drape.
                </div>
              )}
            </div>

            {/* Delivery Panel */}
            <div className="border border-border rounded-xl bg-card shadow-sm overflow-hidden">
              <button
                onClick={() => setActiveTab(activeTab === "delivery" ? "" : "delivery")}
                className="w-full px-5 py-4 flex justify-between items-center text-left"
              >
                <span className="font-mono text-xs font-black uppercase text-foreground tracking-wider">Shipping Zones</span>
                <span className="text-muted-foreground font-bold text-xs">{activeTab === "delivery" ? "Collapse" : "Expand"}</span>
              </button>
              {activeTab === "delivery" && (
                <div className="px-5 pb-5 pt-1 text-xs sm:text-sm text-muted-foreground leading-relaxed font-medium">
                  We ship nationwide across Bangladesh. Ready stock variants dispatch in 24 hours. Preorder batches dispatch immediately after custom production finishes. COD is available for all inside/outside Dhaka ready stock items.
                </div>
              )}
            </div>
          </div>
        </div>
      </div>

      {/* Recommended related products */}
      {relatedProducts.length > 0 && (
        <div className="border-t border-border mt-16 pt-16">
          <div className="flex items-center justify-between mb-8">
            <h2 className="font-[family-name:var(--font-space-grotesk)] text-lg sm:text-xl font-black uppercase tracking-tight text-foreground">
              You May Also Like
            </h2>
            <span className="text-[10px] font-black uppercase text-muted-foreground tracking-widest">
              More from collection
            </span>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6 md:gap-8">
            {relatedProducts.map((p) => (
              <ProductCard key={p.id} {...p} />
            ))}
          </div>
        </div>
      )}

      {/* Size Guide Modal */}
      {isSizeGuideOpen && (
        <div className="fixed inset-0 z-50 bg-background/90 backdrop-blur-md flex items-center justify-center p-4 overflow-y-auto">
          <div className="w-full max-w-lg bg-card border border-border rounded-2xl p-6 relative shadow-2xl">
            {/* Close Button */}
            <button
              onClick={() => setIsSizeGuideOpen(false)}
              className="absolute right-6 top-6 text-muted-foreground hover:text-brand-green-text active:scale-95 transition-all p-1"
              aria-label="Close size guide"
            >
              <X className="h-5 w-5" />
            </button>

            {/* Title */}
            <div className="mb-6">
              <span className="text-[10px] font-black uppercase tracking-widest text-brand-green-text block mb-1">
                {"// Sizing Metrics"}
              </span>
              <h2 className="font-[family-name:var(--font-space-grotesk)] text-lg font-black uppercase tracking-tight text-foreground">
                Streetwear Sizing Guide
              </h2>
              <p className="text-muted-foreground text-xs font-semibold uppercase mt-1">
                Oversized Boxy Fit Specifications
              </p>
            </div>

            {/* Sizing Table */}
            <div className="overflow-x-auto border border-border rounded-xl bg-muted/10 mb-6">
              <table className="w-full text-left border-collapse text-xs">
                <thead>
                  <tr className="border-b border-border bg-muted text-muted-foreground font-bold uppercase tracking-wider">
                    <th className="p-3">Size</th>
                    <th className="p-3">Half Chest (in)</th>
                    <th className="p-3">Length (in)</th>
                    <th className="p-3">Sleeve Length (in)</th>
                  </tr>
                </thead>
                <tbody className="font-mono text-muted-foreground font-bold">
                  <tr className="border-b border-border hover:bg-muted">
                    <td className="p-3 font-sans text-foreground font-black">M</td>
                    <td className="p-3">21&quot;</td>
                    <td className="p-3">27.5&quot;</td>
                    <td className="p-3">8.5&quot;</td>
                  </tr>
                  <tr className="border-b border-border hover:bg-muted">
                    <td className="p-3 font-sans text-foreground font-black">L</td>
                    <td className="p-3">22&quot;</td>
                    <td className="p-3">28.5&quot;</td>
                    <td className="p-3">9.0&quot;</td>
                  </tr>
                  <tr className="border-b border-border hover:bg-muted">
                    <td className="p-3 font-sans text-foreground font-black">XL</td>
                    <td className="p-3">23&quot;</td>
                    <td className="p-3">29.5&quot;</td>
                    <td className="p-3">9.5&quot;</td>
                  </tr>
                  <tr className="hover:bg-muted">
                    <td className="p-3 font-sans text-foreground font-black">XXL</td>
                    <td className="p-3">24&quot;</td>
                    <td className="p-3">30.5&quot;</td>
                    <td className="p-3">10.0&quot;</td>
                  </tr>
                </tbody>
              </table>
            </div>

            {/* Recommendations */}
            <div className="p-4 rounded-xl bg-muted border border-border space-y-2 mb-6">
              <span className="text-[10px] font-black text-brand-green-text uppercase tracking-wider block">
                ● Fit Recommendation
              </span>
              <p className="text-[11px] text-muted-foreground leading-relaxed font-medium">
                Our tees are designed with a **Streetwear Oversized Boxy Fit** (dropped shoulders, wider sleeves, and a shorter body drape). Sizing is standard. Order your normal size for the intended streetwear look, or size down one size for a regular classic fit.
              </p>
            </div>

            {/* Interactive Size Calculator */}
            <div className="p-4 rounded-xl border border-border bg-card space-y-3.5 mb-6">
              <span className="text-[10px] font-black text-brand-green-text uppercase tracking-wider block">
                ● Fit Finder Calculator
              </span>
              <div className="grid grid-cols-2 gap-3">
                <div className="flex flex-col space-y-1">
                  <label htmlFor="userHeight" className="text-[9px] font-bold text-muted-foreground uppercase tracking-wide">
                    Height (cm)
                  </label>
                  <input
                    type="number"
                    id="userHeight"
                    placeholder="E.G. 175"
                    value={calcHeight}
                    onChange={(e) => setCalcHeight(e.target.value)}
                    className="rounded bg-muted border border-border px-2.5 py-1.5 text-xs font-mono font-bold text-foreground focus:outline-none focus:border-brand-green-text transition-all"
                  />
                </div>
                <div className="flex flex-col space-y-1">
                  <label htmlFor="userWeight" className="text-[9px] font-bold text-muted-foreground uppercase tracking-wide">
                    Weight (kg)
                  </label>
                  <input
                    type="number"
                    id="userWeight"
                    placeholder="E.G. 70"
                    value={calcWeight}
                    onChange={(e) => setCalcWeight(e.target.value)}
                    className="rounded bg-muted border border-border px-2.5 py-1.5 text-xs font-mono font-bold text-foreground focus:outline-none focus:border-brand-green-text transition-all"
                  />
                </div>
              </div>
              {calculatedSize && (
                <div className="pt-2 flex items-center justify-between border-t border-border">
                  <span className="text-[10px] text-muted-foreground font-bold uppercase">Recommended Size:</span>
                  <span className="font-mono text-xs font-black text-brand-green-text bg-brand-green-text/10 border border-brand-green-text/20 px-2 py-0.5 rounded animate-pulse">
                    SIZE {calculatedSize}
                  </span>
                </div>
              )}
            </div>

            {/* Close Action */}
            <button
              onClick={() => setIsSizeGuideOpen(false)}
              className="w-full py-3 bg-primary hover:bg-primary/90 text-primary-foreground font-black text-xs uppercase tracking-widest rounded transition-all cursor-pointer"
            >
              Close Guide
            </button>
          </div>
        </div>
      )}
    </div>
  );
}

export default function ProductDetailsPage({ params }: DetailsProps) {
  const { id } = React.use(params);

  return (
    <CartProvider>
      <div
        className={`${spaceGrotesk.variable} bg-background text-foreground min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Product Component */}
        <ProductDetails id={id} />

        {/* Footer */}
        <Footer />

        {/* Global Cart Sidebar */}
        <CartDrawer />
      </div>
    </CartProvider>
  );
}
