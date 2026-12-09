"use client";

import dynamic from "next/dynamic";

// The Wails runtime talks to the native host, so the checkout only ever
// renders in the webview, never during the static export.
const CheckoutApp = dynamic(() => import("@/components/checkout/checkout-app"), {
  ssr: false,
  loading: () => null,
});

export default function Page() {
  return <CheckoutApp />;
}
