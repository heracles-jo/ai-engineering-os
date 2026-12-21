import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // The Control Plane serves the build as static files (D26): there is no
  // Next.js server at request time. Cache Components and Partial
  // Prefetching are not supported with a static export (Next.js 16.5.3,
  // docs/app/guides/static-exports.md).
  output: "export",
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
