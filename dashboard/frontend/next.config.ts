import path from "node:path";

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
    // The repo root, so the shared design-system CSS in /shared resolves.
    root: path.join(__dirname, "../.."),
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
