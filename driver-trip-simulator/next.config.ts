import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  reactStrictMode: false, // Disable to prevent Leaflet map reinitialization issues
};

export default nextConfig;
