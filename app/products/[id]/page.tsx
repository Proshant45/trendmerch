"use client";

import React, { useState, useMemo } from "react";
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
import { preorders, readyStock } from "@/lib/mock-data";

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
  const [quantity, setQuantity] = useState(1);
  const [activeTab, setActiveTab] = useState("spec"); // spec, delivery, care
  const [isSizeGuideOpen, setIsSizeGuideOpen] = useState(false);

  const [calcHeight, setCalcHeight] = useState("");
  const [calcWeight, setCalcWeight] = useState("");

  const calculatedSize = useMemo(() => {
    const w = parseFloat(calcWeight);
    const h = parseFloat(calcHeight);
    if (isNaN(w) || isNaN(h) || w <= 0 || h <= 0) return null;
    if (w < 62) return "M";
    if (w >= 62 && w < 74) return "L";
    if (w >= 74 && w < 86) return "XL";
    return "XXL";
  }, [calcWeight, calcHeight]);

  // Find product by id
  const product = useMemo(() => {
    return [...preorders, ...readyStock].find((p) => p.id === id);
  }, [id]);

  // Gallery active view (main image vs alternate back hover view)
  const [galleryIndex, setGalleryIndex] = useState(0); // 0 = main, 1 = hoverImage

  // Related products recommendations (3 items)
  const relatedProducts = useMemo(() => {
    if (!product) return [];
    return [...preorders, ...readyStock]
      .filter((p) => p.id !== id && p.category === product.category)
      .slice(0, 3);
  }, [product, id]);

  if (!product) {
    return (
      <div className="py-24 text-center">
        <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl font-black uppercase text-white mb-4">
          Product Not Found
        </h2>
        <Link href="/shop" className="text-xs font-black text-[#8aff00] uppercase tracking-widest hover:underline">
          Go Back To Shop
        </Link>
      </div>
    );
  }

  const isPreorder = product.type === "preorder";
  const images = product.hoverImage ? [product.image, product.hoverImage] : [product.image];

  const handleQuantityChange = (val: number) => {
    if (val < 1) return;
    setQuantity(val);
  };

  const handleAdd = () => {
    addToCart({
      id: product.id,
      name: product.name,
      price: product.price,
      size: selectedSize,
      image: product.image,
      type: product.type,
    }, quantity);
  };

  const handleExpressCheckout = (e: React.MouseEvent) => {
    e.preventDefault();
    addToCart({
      id: product.id,
      name: product.name,
      price: product.price,
      size: selectedSize,
      image: product.image,
      type: product.type,
    }, quantity);
    setIsCartOpen(false);
    router.push("/checkout");
  };

  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-10 flex-1">
      {/* Back link */}
      <Link
        href={isPreorder ? "/drop" : "/shop"}
        className="inline-flex items-center text-xs font-black uppercase tracking-widest text-zinc-500 hover:text-[#8aff00] transition-colors mb-8"
      >
        <ArrowLeft className="mr-2 h-4 w-4" />
        <span>Back to {isPreorder ? "Drop" : "Shop"}</span>
      </Link>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 lg:gap-16 items-start">
        {/* Left Column: Image Gallery */}
        <div className="lg:col-span-6 space-y-4">
          <div className="relative aspect-[3/4] w-full overflow-hidden rounded-2xl border border-white/10 bg-zinc-950">
            <Image
              src={images[galleryIndex]}
              alt={product.name}
              fill
              priority
              className="object-cover"
            />
            {product.badgeText && (
              <span className={`absolute top-4 left-4 z-10 rounded px-2.5 py-1 text-[10px] font-black uppercase tracking-wider ${
                isPreorder ? "bg-[#8aff00] text-black" : "border border-white/20 bg-zinc-900/80 text-white"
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
                    galleryIndex === idx ? "border-[#8aff00]" : "border-white/10 opacity-60 hover:opacity-100"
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
            <span className="text-[10px] font-mono font-black text-zinc-500 tracking-widest block uppercase mb-1">
              Category: {product.category}
            </span>
            <h1 className="font-[family-name:var(--font-space-grotesk)] text-3xl sm:text-4xl font-black uppercase tracking-tight text-white leading-none">
              {product.name}
            </h1>
            <div className="mt-4 flex items-center space-x-4">
              <span className="font-mono text-2xl font-black text-[#8aff00]">
                {product.price.toLocaleString()} BDT
              </span>
              <div className="h-4 w-px bg-white/15" />
              <span className="text-[10px] font-bold uppercase tracking-wider text-zinc-400">
                {isPreorder ? "Estimated Production: 10 days" : "Ready to Dispatch"}
              </span>
            </div>
          </div>

          <p className="text-zinc-400 text-sm font-medium leading-relaxed">
            {product.description || "Premium Bangladesh-crafted streetwear. Features heavyweight fabrics built for structural drapes."}
          </p>

          {/* Dynamic Urgency / Stock Status Indicator */}
          <div className="py-4 px-4.5 rounded-xl border border-white/5 bg-zinc-900/10 text-xs">
            {isPreorder ? (
              <div className="space-y-2">
                <div className="flex justify-between items-center text-[10px] font-bold uppercase tracking-wider">
                  <span className="text-zinc-500">Campaign Status</span>
                  <span className="text-[#8aff00] font-black">82% Slots Booked</span>
                </div>
                <div className="w-full h-1.5 bg-zinc-900 rounded-full overflow-hidden border border-white/5">
                  <div className="h-full bg-[#8aff00] rounded-full animate-pulse shadow-[0_0_10px_rgba(138,255,0,0.5)]" style={{ width: "82%" }} />
                </div>
                <span className="text-[10px] text-zinc-400 leading-normal block">
                  ● 41 out of 50 production preorder slots locked. Next batch starts immediately when campaign closes.
                </span>
              </div>
            ) : product.badgeText === "Limited Stock" ? (
              <div className="flex items-center space-x-2.5 text-amber-400">
                <span className="relative flex h-2 w-2">
                  <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-amber-400 opacity-75"></span>
                  <span className="relative inline-flex rounded-full h-2 w-2 bg-amber-500"></span>
                </span>
                <span className="font-bold uppercase tracking-wider text-[10px]">
                  ⚠️ Low Stock Alert: Only 3 items remaining in Size {selectedSize}!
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
          <div className="space-y-2">
            <div className="flex justify-between text-[10px] font-bold uppercase tracking-wider">
              <span className="text-zinc-400">Select Size</span>
              <button
                onClick={() => setIsSizeGuideOpen(true)}
                type="button"
                className="text-[#8aff00] font-black hover:underline transition-all"
              >
                Size Guide
              </button>
            </div>
            <div className="flex space-x-2">
              {["M", "L", "XL", "XXL"].map((size) => (
                <button
                  key={size}
                  onClick={() => setSelectedSize(size)}
                  className={`h-9 w-9 text-xs font-black rounded flex items-center justify-center transition-all ${
                    selectedSize === size
                      ? isPreorder
                        ? "bg-[#8aff00] text-black"
                        : "bg-white text-black"
                      : "bg-white/10 text-zinc-300 hover:bg-white/20"
                  }`}
                >
                  {size}
                </button>
              ))}
            </div>
          </div>

          {/* Quantity and CTA Container */}
          <div className="flex flex-col sm:flex-row gap-4 border-y border-white/5 py-6">
            {/* Quantity Selector */}
            <div className="flex items-center justify-between border border-white/10 rounded-lg bg-zinc-900/40 px-3.5 py-2 sm:w-32 h-[46px]">
              <button
                onClick={() => handleQuantityChange(quantity - 1)}
                className="text-zinc-400 hover:text-white transition-colors"
                aria-label="Decrease quantity"
              >
                <Minus className="h-4 w-4" />
              </button>
              <span className="font-mono text-sm font-black text-white">{quantity}</span>
              <button
                onClick={() => handleQuantityChange(quantity + 1)}
                className="text-zinc-400 hover:text-white transition-colors"
                aria-label="Increase quantity"
              >
                <Plus className="h-4 w-4" />
              </button>
            </div>

            {/* Action CTA Button */}
            <div className="flex-1 flex gap-3">
              <button
                onClick={handleAdd}
                className={`flex-1 py-3 px-6 rounded-lg font-black text-xs uppercase tracking-widest flex items-center justify-center space-x-2.5 active:scale-[0.98] transition-all h-[46px] ${
                  isPreorder
                    ? "bg-[#8aff00] text-black hover:bg-[#a3ff33]"
                    : "bg-white text-black hover:bg-zinc-200"
                }`}
              >
                <ShoppingCart className="h-4 w-4" />
                <span>{isPreorder ? "Preorder" : "Add to Bag"}</span>
              </button>
              <button
                onClick={handleExpressCheckout}
                type="button"
                className="flex-1 py-3 px-6 rounded-lg font-black text-xs uppercase tracking-widest flex items-center justify-center space-x-2.5 active:scale-[0.98] transition-all h-[46px] border border-white/10 hover:border-white/20 text-white bg-zinc-900/30 cursor-pointer"
              >
                Instant Checkout
              </button>
            </div>
          </div>

          {/* Collapsible details list */}
          <div className="space-y-4 pt-2">
            {/* Spec Panel */}
            <div className="border border-white/5 rounded-xl bg-zinc-900/10 overflow-hidden">
              <button
                onClick={() => setActiveTab(activeTab === "spec" ? "" : "spec")}
                className="w-full px-5 py-4 flex justify-between items-center text-left"
              >
                <span className="font-mono text-xs font-black uppercase text-white tracking-wider">Garment Spec</span>
                <span className="text-zinc-500 font-bold text-xs">{activeTab === "spec" ? "Collapse" : "Expand"}</span>
              </button>
              {activeTab === "spec" && (
                <div className="px-5 pb-5 pt-1 text-xs sm:text-sm text-zinc-400 leading-relaxed font-medium">
                  Crafted with premium heavyweight combed cotton. Sourced locally, preshrunk, and tailored with double-needle stitching to preserve an oversized boxy streetwear drape.
                </div>
              )}
            </div>

            {/* Delivery Panel */}
            <div className="border border-white/5 rounded-xl bg-zinc-900/10 overflow-hidden">
              <button
                onClick={() => setActiveTab(activeTab === "delivery" ? "" : "delivery")}
                className="w-full px-5 py-4 flex justify-between items-center text-left"
              >
                <span className="font-mono text-xs font-black uppercase text-white tracking-wider">Shipping Zones</span>
                <span className="text-zinc-500 font-bold text-xs">{activeTab === "delivery" ? "Collapse" : "Expand"}</span>
              </button>
              {activeTab === "delivery" && (
                <div className="px-5 pb-5 pt-1 text-xs sm:text-sm text-zinc-400 leading-relaxed font-medium">
                  We ship nationwide across Bangladesh. Ready stock variants dispatch in 24 hours. Preorder batches dispatch immediately after custom production finishes. COD is available for all inside/outside Dhaka ready stock items.
                </div>
              )}
            </div>
          </div>
        </div>
      </div>

      {/* Recommended related products */}
      {relatedProducts.length > 0 && (
        <div className="border-t border-white/5 mt-16 pt-16">
          <div className="flex items-center justify-between mb-8">
            <h2 className="font-[family-name:var(--font-space-grotesk)] text-lg sm:text-xl font-black uppercase tracking-tight text-white">
              You May Also Like
            </h2>
            <span className="text-[10px] font-black uppercase text-zinc-500 tracking-widest">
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
        <div className="fixed inset-0 z-50 bg-[#09090b]/90 backdrop-blur-md flex items-center justify-center p-4 overflow-y-auto">
          <div className="w-full max-w-lg bg-zinc-950 border border-white/10 rounded-2xl p-6 relative shadow-2xl">
            {/* Close Button */}
            <button
              onClick={() => setIsSizeGuideOpen(false)}
              className="absolute right-6 top-6 text-zinc-400 hover:text-[#8aff00] active:scale-95 transition-all p-1"
              aria-label="Close size guide"
            >
              <X className="h-5 w-5" />
            </button>

            {/* Title */}
            <div className="mb-6">
              <span className="text-[10px] font-black uppercase tracking-widest text-[#8aff00] block mb-1">
                {"// Sizing Metrics"}
              </span>
              <h2 className="font-[family-name:var(--font-space-grotesk)] text-lg font-black uppercase tracking-tight text-white">
                Streetwear Sizing Guide
              </h2>
              <p className="text-zinc-500 text-xs font-semibold uppercase mt-1">
                Oversized Boxy Fit Specifications
              </p>
            </div>

            {/* Sizing Table */}
            <div className="overflow-x-auto border border-white/5 rounded-xl bg-zinc-900/10 mb-6">
              <table className="w-full text-left border-collapse text-xs">
                <thead>
                  <tr className="border-b border-white/10 bg-zinc-900/30 text-zinc-400 font-bold uppercase tracking-wider">
                    <th className="p-3">Size</th>
                    <th className="p-3">Half Chest (in)</th>
                    <th className="p-3">Length (in)</th>
                    <th className="p-3">Sleeve Length (in)</th>
                  </tr>
                </thead>
                <tbody className="font-mono text-zinc-300 font-bold">
                  <tr className="border-b border-white/5 hover:bg-white/5">
                    <td className="p-3 font-sans text-white font-black">M</td>
                    <td className="p-3">21&quot;</td>
                    <td className="p-3">27.5&quot;</td>
                    <td className="p-3">8.5&quot;</td>
                  </tr>
                  <tr className="border-b border-white/5 hover:bg-white/5">
                    <td className="p-3 font-sans text-white font-black">L</td>
                    <td className="p-3">22&quot;</td>
                    <td className="p-3">28.5&quot;</td>
                    <td className="p-3">9.0&quot;</td>
                  </tr>
                  <tr className="border-b border-white/5 hover:bg-white/5">
                    <td className="p-3 font-sans text-white font-black">XL</td>
                    <td className="p-3">23&quot;</td>
                    <td className="p-3">29.5&quot;</td>
                    <td className="p-3">9.5&quot;</td>
                  </tr>
                  <tr className="hover:bg-white/5">
                    <td className="p-3 font-sans text-white font-black">XXL</td>
                    <td className="p-3">24&quot;</td>
                    <td className="p-3">30.5&quot;</td>
                    <td className="p-3">10.0&quot;</td>
                  </tr>
                </tbody>
              </table>
            </div>

            {/* Recommendations */}
            <div className="p-4 rounded-xl bg-zinc-900/40 border border-white/5 space-y-2 mb-6">
              <span className="text-[10px] font-black text-[#8aff00] uppercase tracking-wider block">
                ● Fit Recommendation
              </span>
              <p className="text-[11px] text-zinc-400 leading-relaxed font-medium">
                Our tees are designed with a **Streetwear Oversized Boxy Fit** (dropped shoulders, wider sleeves, and a shorter body drape). Sizing is standard. Order your normal size for the intended streetwear look, or size down one size for a regular classic fit.
              </p>
            </div>

            {/* Interactive Size Calculator */}
            <div className="p-4 rounded-xl border border-white/10 bg-zinc-900/20 space-y-3.5 mb-6">
              <span className="text-[10px] font-black text-[#8aff00] uppercase tracking-wider block">
                ● Fit Finder Calculator
              </span>
              <div className="grid grid-cols-2 gap-3">
                <div className="flex flex-col space-y-1">
                  <label htmlFor="userHeight" className="text-[9px] font-bold text-zinc-500 uppercase tracking-wide">
                    Height (cm)
                  </label>
                  <input
                    type="number"
                    id="userHeight"
                    placeholder="E.G. 175"
                    value={calcHeight}
                    onChange={(e) => setCalcHeight(e.target.value)}
                    className="rounded bg-zinc-950 border border-white/5 px-2.5 py-1.5 text-xs font-mono font-bold text-white focus:outline-none focus:border-[#8aff00] transition-all"
                  />
                </div>
                <div className="flex flex-col space-y-1">
                  <label htmlFor="userWeight" className="text-[9px] font-bold text-zinc-500 uppercase tracking-wide">
                    Weight (kg)
                  </label>
                  <input
                    type="number"
                    id="userWeight"
                    placeholder="E.G. 70"
                    value={calcWeight}
                    onChange={(e) => setCalcWeight(e.target.value)}
                    className="rounded bg-zinc-950 border border-white/5 px-2.5 py-1.5 text-xs font-mono font-bold text-white focus:outline-none focus:border-[#8aff00] transition-all"
                  />
                </div>
              </div>
              {calculatedSize && (
                <div className="pt-2 flex items-center justify-between border-t border-white/5">
                  <span className="text-[10px] text-zinc-400 font-bold uppercase">Recommended Size:</span>
                  <span className="font-mono text-xs font-black text-[#8aff00] bg-[#8aff00]/10 border border-[#8aff00]/20 px-2 py-0.5 rounded animate-pulse">
                    SIZE {calculatedSize}
                  </span>
                </div>
              )}
            </div>

            {/* Close Action */}
            <button
              onClick={() => setIsSizeGuideOpen(false)}
              className="w-full py-3 bg-white hover:bg-zinc-200 text-black font-black text-xs uppercase tracking-widest rounded transition-all cursor-pointer"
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
        className={`${spaceGrotesk.variable} dark bg-[#09090b] text-white min-h-screen flex flex-col font-sans antialiased`}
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
