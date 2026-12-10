import type { Category, Product } from "@bindings/openssc/catalog";

import { Switch } from "@/components/ui/switch";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { cn } from "@/lib/utils";

import { money, tintFor } from "./format";

export function ProductTable({
  products,
  categories,
  onEdit,
  onToggleSale,
}: {
  products: Product[];
  categories: Category[];
  onEdit: (p: Product) => void;
  onToggleSale: (p: Product, on: boolean) => void;
}) {
  const categoryName = new Map(categories.map((c) => [c.id, c.name]));

  return (
    <Table className="text-sm">
      <TableHeader className="sticky top-0 z-10 bg-background">
        <TableRow className="hover:bg-transparent">
          <TableHead className="w-16 pl-6">
            <span className="sr-only">Photo</span>
          </TableHead>
          <TableHead>Product</TableHead>
          <TableHead>Category</TableHead>
          <TableHead>Barcode</TableHead>
          <TableHead className="text-right">Price</TableHead>
          <TableHead className="w-28 pr-6 text-right">On sale</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {products.map((p) => (
          <TableRow
            key={p.id}
            onClick={() => onEdit(p)}
            className="cursor-pointer"
          >
            <TableCell className="py-2 pl-6">
              <div
                className={cn(
                  "size-12 overflow-hidden rounded-md",
                  tintFor(p.categoryId),
                  !p.onSale && "opacity-50",
                )}
              >
                {p.image && (
                  // eslint-disable-next-line @next/next/no-img-element -- local file served by the Go side
                  <img
                    src={p.image}
                    alt=""
                    draggable={false}
                    className="size-full object-contain p-1 drop-shadow-[0_2px_3px_rgb(0_0_0/0.2)]"
                  />
                )}
              </div>
            </TableCell>
            <TableCell className="whitespace-normal">
              {/* The name is the row's keyboard target; the row click mirrors it. */}
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation();
                  onEdit(p);
                }}
                className="rounded-sm text-left font-medium outline-none hover:underline hover:underline-offset-4 focus-visible:ring-3 focus-visible:ring-ring/50"
              >
                {p.name}
              </button>
              {p.detail && (
                <div className="text-muted-foreground">{p.detail}</div>
              )}
            </TableCell>
            <TableCell className="text-muted-foreground">
              {categoryName.get(p.categoryId) ?? p.categoryId}
            </TableCell>
            <TableCell className="font-mono text-xs tabular-nums text-muted-foreground">
              {p.barcode || "—"}
            </TableCell>
            <TableCell className="text-right font-medium tabular-nums">
              {money(p.priceCents)}
            </TableCell>
            <TableCell
              className="pr-6 text-right"
              onClick={(e) => e.stopPropagation()}
            >
              <Switch
                checked={p.onSale}
                onCheckedChange={(on) => onToggleSale(p, on)}
                aria-label={`${p.name} on sale`}
              />
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
