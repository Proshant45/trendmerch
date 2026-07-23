import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone",
  distDir: process.env.NEXT_DIST_DIR ?? ".next",
  allowedDevOrigins: ["192.168.0.106"],
  images: {
    // Product images are served from the backend's R2 public bucket
    // (R2_PUBLIC_BASE_URL). Tighten this to that specific CDN hostname once it
    // is known; the wildcard lets next/image render remote product images in
    // the meantime.
    remotePatterns: [
      {
        protocol: "https",
        hostname: "**",
      },
    ],
  },
};

export default nextConfig;
