import Image from "next/image";

import type { Product } from "@bindings/openssc/checkout";

import { cn } from "@/lib/utils";

// Each category keeps one raw Catppuccin accent as a soft backdrop, which the
// design system reserves for illustrations and tags. The photos are cut out,
// so the tint shows through around them.
const tints: Record<string, string> = {
  bread: "bg-ctp-peach/12",
  pastries: "bg-ctp-yellow/15",
  sweets: "bg-ctp-pink/12",
  drinks: "bg-ctp-teal/12",
};

export function ProductArt({
  product,
  sizes,
  className,
  imageClassName,
}: {
  product: Pick<Product, "image" | "categoryId">;
  /** Rendered width, so the browser can pick a sensible decode size. */
  sizes: string;
  className?: string;
  imageClassName?: string;
}) {
  return (
    <div
      aria-hidden
      className={cn(
        "relative overflow-hidden",
        tints[product.categoryId] ?? "bg-muted",
        className,
      )}
    >
      <Image
        src={product.image}
        alt=""
        fill
        sizes={sizes}
        draggable={false}
        className={cn(
          "object-contain p-3 drop-shadow-[0_6px_8px_rgb(0_0_0/0.22)]",
          imageClassName,
        )}
      />
    </div>
  );
}
