import {
  CakeSlice,
  Coffee,
  Cookie,
  Croissant,
  CupSoda,
  Dessert,
  Donut,
  Milk,
  Sandwich,
  Wheat,
  type LucideIcon,
} from "lucide-react";

import { cn } from "@/lib/utils";

// Stand-in illustrations until the catalog has product photos. Each category
// takes one raw Catppuccin accent, which the design system reserves for
// illustrations and tags.
const icons: Record<string, LucideIcon> = {
  wheat: Wheat,
  sandwich: Sandwich,
  croissant: Croissant,
  dessert: Dessert,
  donut: Donut,
  cookie: Cookie,
  "cake-slice": CakeSlice,
  coffee: Coffee,
  milk: Milk,
  "cup-soda": CupSoda,
};

const tints: Record<string, string> = {
  bread: "bg-ctp-peach/15 text-ctp-peach",
  pastries: "bg-ctp-yellow/20 text-ctp-yellow",
  sweets: "bg-ctp-pink/15 text-ctp-pink",
  drinks: "bg-ctp-teal/15 text-ctp-teal",
};

export function ProductArt({
  icon,
  categoryId,
  className,
  iconClassName,
}: {
  icon: string;
  categoryId: string;
  className?: string;
  iconClassName?: string;
}) {
  const Icon = icons[icon] ?? Wheat;
  return (
    <div
      aria-hidden
      className={cn(
        "grid place-items-center",
        tints[categoryId] ?? "bg-muted text-muted-foreground",
        className,
      )}
    >
      <Icon strokeWidth={1.5} className={cn("size-12", iconClassName)} />
    </div>
  );
}
