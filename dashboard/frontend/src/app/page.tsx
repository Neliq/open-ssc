"use client";

import dynamic from "next/dynamic";

// The Wails runtime talks to the native host, so the dashboard only ever
// renders in the webview, never during the static export.
const ProductsApp = dynamic(() => import("@/components/products/products-app"), {
  ssr: false,
  loading: () => null,
});

export default function Page() {
  return <ProductsApp />;
}
