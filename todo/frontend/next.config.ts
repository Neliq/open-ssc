import type { NextConfig } from "next";

// Wails embeds a static bundle, so the app is exported as plain HTML/JS/CSS
// into ./dist (which main.go embeds). Cache Components and Partial Prefetching
// are not supported with static exports, so they stay off.
const nextConfig: NextConfig = {
  output: "export",
  distDir: "dist",
  images: { unoptimized: true },
  reactCompiler: true,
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
