export interface Product {
  id: string;
  name: string;
  price: number;
  image: string;
  hoverImage?: string;
  type: "preorder" | "ready_stock";
  badgeText?: string;
  description?: string;
  category: string;
  merchandiseType: string;
  inspiration?: string;
  specifications?: Record<string, string>;
}

// Mock campaign deadline. Replace with the admin-managed drop close timestamp
// when the public drops endpoint is connected.
export const DROP_01_CLOSES_AT = "2026-07-18T23:59:59+06:00";

export const preorders: Product[] = [
  {
    id: "pre_01",
    name: "Neon Rickshaw Graphic Tee",
    price: 1200,
    image: "/images/neon_rickshaw_tee.jpg",
    hoverImage: "/images/neon_rickshaw_back.jpg",
    type: "preorder",
    badgeText: "Preorder · Drop 01",
    description: "240 GSM heavy combed cotton. Features custom neon Bangladeshi rickshaw art on chest and schematics outline on back.",
    category: "Cyberpunk",
    merchandiseType: "T-shirt",
    inspiration: "Dhaka street culture",
    specifications: { Material: "Combed cotton", Weight: "240 GSM", Fit: "Oversized" },
  },
  {
    id: "pre_02",
    name: "Bengali Script Oversized Tee",
    price: 1200,
    image: "/images/bengali_script_tee.jpg",
    type: "preorder",
    badgeText: "Preorder · Drop 01",
    description: "Premium acid-wash grey cotton tee featuring minimal, clean white Bengali script 'Nirbhik' embroidery on front chest.",
    category: "Minimalist",
    merchandiseType: "T-shirt",
    inspiration: "Bangla typography",
    specifications: { Material: "Combed cotton", Finish: "Acid wash", Fit: "Oversized" },
  },
];

export const readyStock: Product[] = [
  {
    id: "stock_01",
    name: "Chaos Dhaka Typo Tee",
    price: 950,
    image: "/images/chaos_dhaka_tee.jpg",
    type: "ready_stock",
    badgeText: "Ready Stock",
    description: "200 GSM 100% cotton tee featuring bold, chaotic, distorted Dhaka typography paint-splash graphic on front chest.",
    category: "Cyberpunk",
    merchandiseType: "T-shirt",
    inspiration: "Dhaka after dark",
    specifications: { Material: "Cotton", Weight: "200 GSM", Print: "Screen print" },
  },
  {
    id: "stock_02",
    name: "Cha-Stall Minimal Tee",
    price: 950,
    image: "/images/cha_stall_tee.jpg",
    type: "ready_stock",
    badgeText: "Ready Stock",
    description: "Olive green minimal streetwear tee featuring small white line art cup of hot tea (cha-stall style) on center chest.",
    category: "Minimalist",
    merchandiseType: "T-shirt",
    inspiration: "Tea-stall culture",
    specifications: { Material: "Cotton", Fit: "Regular", Print: "Screen print" },
  },
  {
    id: "stock_03",
    name: "Rickshaw Art Canvas Tee",
    price: 980,
    image: "/images/neon_rickshaw_tee.jpg",
    type: "ready_stock",
    badgeText: "Best Seller",
    description: "200 GSM combed cotton. Artistic silk-screen print representing Bangladesh's rich street canvas heritage.",
    category: "Culture",
    merchandiseType: "T-shirt",
    inspiration: "Rickshaw art",
    specifications: { Material: "Combed cotton", Weight: "200 GSM", Print: "Screen print" },
  },
  {
    id: "stock_04",
    name: "Nirbhik Bangla Typo Tee",
    price: 900,
    image: "/images/bengali_script_tee.jpg",
    type: "ready_stock",
    badgeText: "Ready Stock",
    description: "180 GSM premium white cotton tee featuring bold red Bengali wordmark 'Nirbhik' (Fearless) on chest.",
    category: "Minimalist",
    merchandiseType: "T-shirt",
    inspiration: "Bangla typography",
    specifications: { Material: "Cotton", Weight: "180 GSM", Fit: "Regular" },
  },
  {
    id: "stock_05",
    name: "Cyber Dhaka Utility Tee",
    price: 1100,
    image: "/images/chaos_dhaka_tee.jpg",
    type: "ready_stock",
    badgeText: "Limited Stock",
    description: "220 GSM heavyweight combed cotton tee with dynamic neon schematics styling inspired by cyberpunk aesthetics.",
    category: "Cyberpunk",
    merchandiseType: "T-shirt",
    inspiration: "Dhaka after dark",
    specifications: { Material: "Combed cotton", Weight: "220 GSM", Fit: "Relaxed" },
  },
];
