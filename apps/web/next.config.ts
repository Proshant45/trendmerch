import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone",
  distDir: process.env.NEXT_DIST_DIR ?? ".next",
  allowedDevOrigins: ["192.168.0.106"],
  images: {
    // Match the API's R2_PUBLIC_BASE_URL for public storefront media.
    remotePatterns: [
      {
        protocol: "https",
        hostname: "media.trendmerchbd.com",
        port: "",
        pathname: "/**",
        search: "",
      },
    ],
  },
};

export default nextConfig;
