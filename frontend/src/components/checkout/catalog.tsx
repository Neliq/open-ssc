"use client";

import { useState } from "react";
import { PlusIcon } from "lucide-react";

import type { Category, Product } from "@bindings/openssc/checkout";
import { cn } from "@/lib/utils";
import { money } from "./format";
import { ProductArt } from "./product-art";

const ALL = "all";

export function Catalog({
  categories,
  products,
  quantities,
  onAdd,
}: {
  categories: Category[];
  products: Product[];
  quantities: Map<string, number>;
  onAdd: (product: Product) => void;
}) {
  const [active, setActive] = useState(ALL);
  const visible =
    active === ALL ? products : products.filter((p) => p.categoryId === active);
  const tabs = [{ id: ALL, name: "All" }, ...categories];

  return (
    <section className="flex min-h-0 flex-col" aria-labelledby="catalog-title">
      <header className="flex items-end justify-between gap-6 px-8 pt-8 pb-6">
        <div className="flex flex-col gap-1">
          <h1 id="catalog-title" className="text-2xl font-semibold text-balance">
            Choose your items
          </h1>
          <p className="text-base text-muted-foreground">
            Tap an item to add it to your basket.
          </p>
        </div>
      </header>

      <nav
        aria-label="Categories"
        className="flex gap-2 overflow-x-auto px-8 pb-6"
      >
        {tabs.map((tab) => {
          const selected = tab.id === active;
          return (
            <button
              key={tab.id}
              type="button"
              aria-pressed={selected}
              onClick={() => setActive(tab.id)}
              className={cn(
                "h-12 shrink-0 rounded-full border px-6 text-base font-medium transition-colors duration-150 outline-none focus-visible:ring-3 focus-visible:ring-ring/50",
                selected
                  ? "border-foreground bg-foreground text-background"
                  : "border-input bg-background text-foreground active:bg-accent",
              )}
            >
              {tab.name}
            </button>
          );
        })}
      </nav>

      <div className="min-h-0 flex-1 overflow-y-auto px-8 pb-8">
        <ul className="grid grid-cols-[repeat(auto-fill,minmax(11rem,1fr))] gap-4">
          {visible.map((product) => (
            <li key={product.id}>
              <ProductTile
                product={product}
                quantity={quantities.get(product.id) ?? 0}
                onAdd={() => onAdd(product)}
              />
            </li>
          ))}
        </ul>
      </div>
    </section>
  );
}

function ProductTile({
  product,
  quantity,
  onAdd,
}: {
  product: Product;
  quantity: number;
  onAdd: () => void;
}) {
  return (
    <button
      type="button"
      onClick={onAdd}
      aria-label={`Add ${product.name}, ${money(product.priceCents)}${
        quantity ? `, ${quantity} in basket` : ""
      }`}
      className={cn(
        "group relative flex h-full w-full flex-col overflow-hidden rounded-xl border bg-card text-left outline-none",
        "transition-[transform,border-color] duration-150 ease-out motion-safe:active:scale-[0.97]",
        "focus-visible:ring-3 focus-visible:ring-ring/50",
        quantity > 0 ? "border-primary" : "border-border",
      )}
    >
      <ProductArt
        product={product}
        sizes="(min-width: 1280px) 15rem, 12rem"
        className="h-36 w-full"
        imageClassName="p-4 transition-transform duration-200 ease-out motion-safe:group-active:scale-95"
      />

      {quantity > 0 && (
        <span
          key={quantity}
          className="absolute top-3 right-3 grid h-8 min-w-8 place-items-center rounded-full bg-primary px-2.5 text-sm font-semibold text-primary-foreground tabular-nums motion-safe:animate-in motion-safe:zoom-in-75 motion-safe:duration-200"
        >
          {quantity}
          <span className="sr-only"> in basket</span>
        </span>
      )}

      <div className="flex flex-1 flex-col gap-1 p-4">
        <span className="text-base font-medium leading-snug">{product.name}</span>
        <span className="text-sm text-muted-foreground">{product.detail}</span>
        <span className="mt-auto flex items-center justify-between pt-3">
          <span className="text-base font-semibold tabular-nums">
            {money(product.priceCents)}
          </span>
          <span className="grid size-10 place-items-center rounded-full bg-secondary text-secondary-foreground transition-colors duration-150 group-active:bg-primary group-active:text-primary-foreground">
            <PlusIcon className="size-5" />
          </span>
        </span>
      </div>
    </button>
  );
}
