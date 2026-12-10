"use client";

import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import { PlusIcon, SearchIcon, ShapesIcon } from "lucide-react";
import { toast } from "sonner";

import { ProductsChanged } from "@bindings/events";
import type { Category, Product } from "@bindings/openssc/catalog";
import {
  Service as Products,
  type ServerInfo,
} from "@bindings/openssc/dashboard/products";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Toaster } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";
import { cn } from "@/lib/utils";

import { CategoriesDialog } from "./categories-dialog";
import { errorText } from "./format";
import { ProductSheet, type Editing } from "./product-sheet";
import { ProductTable } from "./product-table";
import { ServerStatus } from "./server-status";

export default function ProductsApp() {
  const [categories, setCategories] = useState<Category[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [server, setServer] = useState<ServerInfo | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [filter, setFilter] = useState<string>("all");
  const [query, setQuery] = useState("");
  const [editing, setEditing] = useState<Editing | null>(null);
  const [categoriesOpen, setCategoriesOpen] = useState(false);

  useEffect(() => {
    let live = true;
    const refresh = () =>
      Promise.all([Products.Categories(), Products.Products()])
        .then(([c, p]) => {
          if (!live) return;
          setCategories(c ?? []);
          setProducts(p ?? []);
          setLoaded(true);
        })
        .catch((err) => toast.error(errorText(err)));
    // Subscribe first, so an edit that lands while loading is not missed.
    const off = Events.On(ProductsChanged, refresh);
    refresh();
    Products.ServerInfo().then((info) => live && setServer(info));
    return () => {
      live = false;
      off();
    };
  }, []);

  async function toggleSale(p: Product, on: boolean) {
    try {
      await Products.SetOnSale(p.id, on);
      toast(on ? `${p.name} is on sale` : `${p.name} is hidden on the kiosks`);
    } catch (err) {
      toast.error(errorText(err));
    }
  }

  const counts = new Map<string, number>();
  for (const p of products) counts.set(p.categoryId, (counts.get(p.categoryId) ?? 0) + 1);
  const onSale = products.filter((p) => p.onSale).length;

  const q = query.trim().toLowerCase();
  const shown = products.filter(
    (p) =>
      (filter === "all" || p.categoryId === filter) &&
      (!q ||
        p.name.toLowerCase().includes(q) ||
        p.detail.toLowerCase().includes(q) ||
        p.barcode.includes(q)),
  );

  return (
    <TooltipProvider>
      <main className="flex h-dvh flex-col overflow-hidden">
        <header className="flex flex-wrap items-end justify-between gap-x-6 gap-y-4 border-b px-6 pt-7 pb-5">
          <div className="flex flex-col gap-2">
            <h1 className="text-2xl font-semibold tracking-tight">Products</h1>
            <ServerStatus info={server} />
          </div>
          <div className="flex items-center gap-2">
            <Button variant="outline" size="lg" onClick={() => setCategoriesOpen(true)}>
              <ShapesIcon data-icon="inline-start" />
              Categories
            </Button>
            <Button size="lg" onClick={() => setEditing("new")} disabled={categories.length === 0}>
              <PlusIcon data-icon="inline-start" />
              Add product
            </Button>
          </div>
        </header>

        <div className="flex flex-wrap items-center gap-3 px-6 py-4">
          <nav aria-label="Categories" className="flex flex-wrap gap-1.5">
            {[{ id: "all", name: "All" }, ...categories].map((c) => {
              const n = c.id === "all" ? products.length : (counts.get(c.id) ?? 0);
              const selected = filter === c.id;
              return (
                <button
                  key={c.id}
                  type="button"
                  aria-pressed={selected}
                  onClick={() => setFilter(c.id)}
                  className={cn(
                    "flex h-8 items-center gap-1.5 rounded-full border px-3 text-sm outline-none transition-colors focus-visible:ring-3 focus-visible:ring-ring/50",
                    selected
                      ? "border-foreground bg-foreground text-background"
                      : "border-border text-muted-foreground hover:bg-muted hover:text-foreground",
                  )}
                >
                  {c.name}
                  <span className={cn("tabular-nums", selected ? "opacity-70" : "opacity-60")}>{n}</span>
                </button>
              );
            })}
          </nav>
          <div className="relative ml-auto w-full max-w-64">
            <SearchIcon className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              type="search"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Search name or barcode"
              aria-label="Search products"
              className="pl-8"
            />
          </div>
        </div>

        <div className="min-h-0 flex-1 overflow-y-auto">
          {loaded && shown.length === 0 ? (
            <div className="flex flex-col items-center gap-3 px-6 py-20 text-center">
              <p className="text-base font-medium">
                {products.length === 0 ? "No products yet" : "Nothing matches"}
              </p>
              <p className="max-w-sm text-sm text-muted-foreground">
                {products.length === 0
                  ? "Add the first product and it shows up on the kiosks straight away."
                  : "Try another category or a shorter search."}
              </p>
              {products.length > 0 && (
                <Button
                  variant="outline"
                  onClick={() => {
                    setQuery("");
                    setFilter("all");
                  }}
                >
                  Show all products
                </Button>
              )}
            </div>
          ) : (
            <ProductTable
              products={shown}
              categories={categories}
              onEdit={setEditing}
              onToggleSale={toggleSale}
            />
          )}
        </div>

        <footer className="border-t px-6 py-3 text-xs text-muted-foreground tabular-nums">
          {products.length} products · {onSale} on sale
        </footer>
      </main>

      <ProductSheet
        editing={editing}
        categories={categories}
        onClose={() => setEditing(null)}
        onSaved={(p, isNew) => {
          setEditing(null);
          toast.success(isNew ? `Added ${p.name}` : `Saved ${p.name}`);
        }}
        onDeleted={(p) => {
          setEditing(null);
          toast(`Deleted ${p.name}`);
        }}
      />
      <CategoriesDialog
        open={categoriesOpen}
        onOpenChange={setCategoriesOpen}
        categories={categories}
        productCounts={counts}
      />
      <Toaster position="bottom-right" />
    </TooltipProvider>
  );
}
