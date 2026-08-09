import type { NextConfig } from "next";

/** Static export: the site is all client-side, so it deploys as plain files. */
const nextConfig: NextConfig = {
  output: "export",
  images: { unoptimized: true },
};

export default nextConfig;
