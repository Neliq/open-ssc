const usd = new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" });

/** Formats a price held in cents, e.g. 1325 → "$13.25". */
export function money(cents: number): string {
  return usd.format(cents / 100);
}

export function itemCount(n: number): string {
  return `${n} ${n === 1 ? "item" : "items"}`;
}
