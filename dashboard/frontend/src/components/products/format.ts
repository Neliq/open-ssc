const usd = new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" });

export function money(cents: number) {
  return usd.format(cents / 100);
}

/** "3.25" → 325. Returns null for anything that isn't a price. */
export function parsePrice(text: string): number | null {
  const m = /^\s*\$?\s*(\d{1,4})(?:\.(\d{1,2}))?\s*$/.exec(text);
  if (!m) return null;
  return Number(m[1]) * 100 + Number((m[2] ?? "0").padEnd(2, "0"));
}

export function priceText(cents: number) {
  return (cents / 100).toFixed(2);
}

/**
 * Go validation errors arrive as "field: message". Returns the field and
 * the message, or null for other errors.
 */
export function fieldError(err: unknown): { field: string; message: string } | null {
  const text = errorText(err);
  const m = /^(name|detail|categoryId|priceCents|barcode|image): (.+)$/.exec(text);
  return m ? { field: m[1], message: m[2] } : null;
}

export function errorText(err: unknown) {
  if (err instanceof Error) return err.message;
  if (typeof err === "object" && err && "message" in err) return String(err.message);
  return String(err);
}

// The kiosk shows each photo on its category's soft Catppuccin tint; the
// dashboard previews them the same way. Keep in step with the kiosk's
// product-art.tsx.
const tints: Record<string, string> = {
  bread: "bg-ctp-peach/12",
  pastries: "bg-ctp-yellow/15",
  sweets: "bg-ctp-pink/12",
  drinks: "bg-ctp-teal/12",
};

export function tintFor(categoryId: string) {
  return tints[categoryId] ?? "bg-muted";
}

/** Reads a file as base64, the shape Wails expects for a Go []byte. */
export function fileToBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onerror = () => reject(reader.error);
    reader.onload = () => {
      const url = String(reader.result);
      resolve(url.slice(url.indexOf(",") + 1));
    };
    reader.readAsDataURL(file);
  });
}
