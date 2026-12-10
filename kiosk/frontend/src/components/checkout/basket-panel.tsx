"use client";

import { useEffect, useRef, useState } from "react";
import {
  CircleAlertIcon,
  CreditCardIcon,
  MinusIcon,
  PlusIcon,
  ScanBarcodeIcon,
  ShoppingBasketIcon,
  Trash2Icon,
} from "lucide-react";

import type { Basket, Line } from "@bindings/openssc/kiosk/checkout";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { itemCount, money } from "./format";
import { ProductArt } from "./product-art";

export function BasketPanel({
  basket,
  highlightId,
  error,
  notice,
  onSetQuantity,
  onClear,
  onPay,
}: {
  basket: Basket;
  highlightId: string | null;
  error: string | null;
  notice: string | null;
  onSetQuantity: (productId: string, quantity: number) => void;
  onClear: () => void;
  onPay: () => void;
}) {
  const lines = basket.lines ?? [];
  const empty = lines.length === 0;

  return (
    <aside
      aria-labelledby="basket-title"
      className="flex min-h-0 flex-col border-l bg-card"
    >
      <header className="flex items-center justify-between gap-4 px-6 pt-8 pb-4">
        <div className="flex flex-col">
          <h2 id="basket-title" className="text-xl font-semibold">
            Your basket
          </h2>
          <p className="text-sm text-muted-foreground" aria-live="polite">
            {empty ? "No items yet" : itemCount(basket.itemCount)}
          </p>
        </div>
        {!empty && <StartOver onConfirm={onClear} />}
      </header>

      {empty ? (
        <EmptyBasket />
      ) : (
        <ul className="min-h-0 flex-1 overflow-y-auto px-3">
          {lines.map((line) => (
            <BasketLine
              key={line.product.id}
              line={line}
              highlighted={line.product.id === highlightId}
              onSetQuantity={(q) => onSetQuantity(line.product.id, q)}
            />
          ))}
        </ul>
      )}

      <footer className="flex flex-col gap-4 border-t px-6 pt-5 pb-6">
        {notice && !error && (
          <p role="status" className="flex items-center gap-2 text-sm text-muted-foreground">
            <ScanBarcodeIcon className="size-4 shrink-0" />
            {notice}
          </p>
        )}
        {error && (
          <p role="alert" className="flex items-center gap-2 text-sm text-destructive">
            <CircleAlertIcon className="size-4 shrink-0" />
            {error}
          </p>
        )}
        <div className="flex items-baseline justify-between">
          <span className="text-lg font-semibold">Total</span>
          <span className="text-4xl font-bold tracking-tight tabular-nums">
            {money(basket.totalCents)}
          </span>
        </div>
        <Button
          size="lg"
          disabled={empty}
          onClick={onPay}
          className="h-16 rounded-xl text-lg font-semibold [&_svg:not([class*='size-'])]:size-6"
        >
          <CreditCardIcon data-icon="inline-start" />
          {empty ? "Pay" : `Pay ${money(basket.totalCents)}`}
        </Button>
      </footer>
    </aside>
  );
}

function BasketLine({
  line,
  highlighted,
  onSetQuantity,
}: {
  line: Line;
  highlighted: boolean;
  onSetQuantity: (quantity: number) => void;
}) {
  const ref = useRef<HTMLLIElement>(null);
  const { product, quantity } = line;

  useEffect(() => {
    if (highlighted) ref.current?.scrollIntoView({ block: "nearest", behavior: "smooth" });
  }, [highlighted, quantity]);

  return (
    <li
      ref={ref}
      className={cn(
        "flex gap-3 rounded-lg px-3 py-3 transition-colors duration-700 ease-out",
        highlighted ? "bg-primary/10 duration-100" : "bg-transparent",
      )}
    >
      <ProductArt
        product={product}
        sizes="3.5rem"
        className="size-14 shrink-0 self-start rounded-md"
        imageClassName="p-1.5 drop-shadow-[0_2px_3px_rgb(0_0_0/0.2)]"
      />
      <div className="flex min-w-0 flex-1 flex-col gap-2">
        <div className="flex items-baseline justify-between gap-3">
          <span className="text-base font-medium leading-snug">{product.name}</span>
          <span className="text-base font-semibold tabular-nums">
            {money(line.totalCents)}
          </span>
        </div>
        <div className="flex items-center justify-between gap-3">
          <span className="text-sm text-muted-foreground tabular-nums">
            {money(product.priceCents)} each
          </span>
          <div className="flex items-center gap-1" role="group" aria-label={`Quantity of ${product.name}`}>
            <Button
              variant="outline"
              size="icon-lg"
              className="size-12 rounded-lg"
              onClick={() => onSetQuantity(quantity - 1)}
              aria-label={quantity === 1 ? `Remove ${product.name}` : `One less ${product.name}`}
            >
              {quantity === 1 ? <Trash2Icon /> : <MinusIcon />}
            </Button>
            <span className="w-9 text-center text-base font-semibold tabular-nums" aria-live="polite">
              {quantity}
            </span>
            <Button
              variant="outline"
              size="icon-lg"
              className="size-12 rounded-lg"
              onClick={() => onSetQuantity(quantity + 1)}
              aria-label={`One more ${product.name}`}
            >
              <PlusIcon />
            </Button>
          </div>
        </div>
      </div>
    </li>
  );
}

function EmptyBasket() {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 px-10 text-center">
      <span className="grid size-16 place-items-center rounded-full bg-muted text-muted-foreground">
        <ShoppingBasketIcon className="size-8" strokeWidth={1.5} />
      </span>
      <p className="text-base font-medium">Your basket is empty</p>
      <p className="text-sm text-muted-foreground">
        Tap an item on the left and it shows up here.
      </p>
    </div>
  );
}

// Clearing the basket can't be undone, so it takes a second tap to confirm.
function StartOver({ onConfirm }: { onConfirm: () => void }) {
  const [armed, setArmed] = useState(false);

  useEffect(() => {
    if (!armed) return;
    const t = setTimeout(() => setArmed(false), 4000);
    return () => clearTimeout(t);
  }, [armed]);

  return (
    <Button
      variant={armed ? "destructive" : "ghost"}
      className="h-12 rounded-lg px-4 text-base"
      onClick={() => {
        if (armed) {
          setArmed(false);
          onConfirm();
        } else {
          setArmed(true);
        }
      }}
    >
      {armed ? "Tap again to clear" : "Start over"}
    </Button>
  );
}
