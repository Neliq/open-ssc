"use client";

import { useEffect, useState } from "react";
import { ArrowLeftIcon, CircleCheckIcon, NfcIcon } from "lucide-react";

import type { Basket, Receipt } from "@bindings/openssc/kiosk/checkout";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { itemCount, money } from "./format";

/** Full-screen step shown while the customer pays. */
export function PaymentScreen({
  basket,
  processing,
  onPay,
  onBack,
}: {
  basket: Basket;
  processing: boolean;
  onPay: () => void;
  onBack: () => void;
}) {
  return (
    <section
      aria-labelledby="pay-title"
      className="absolute inset-0 grid grid-rows-[auto_1fr] bg-background"
    >
      <div className="px-8 pt-8">
        <Button
          variant="ghost"
          className="h-12 rounded-lg px-4 text-base"
          disabled={processing}
          onClick={onBack}
        >
          <ArrowLeftIcon data-icon="inline-start" />
          Back to basket
        </Button>
      </div>

      <div className="flex flex-col items-center justify-center gap-8 px-8 pb-16 text-center motion-safe:animate-in motion-safe:fade-in motion-safe:slide-in-from-bottom-2 motion-safe:duration-200">
        <div className="flex flex-col items-center gap-2">
          <p className="text-lg text-muted-foreground">
            {itemCount(basket.itemCount)} to pay
          </p>
          <h1 id="pay-title" className="text-7xl font-bold tracking-tight tabular-nums">
            {money(basket.totalCents)}
          </h1>
        </div>

        <div className="flex flex-col items-center gap-5">
          <span className="relative grid size-32 place-items-center rounded-full bg-primary/10 text-primary">
            <span className="absolute inset-0 rounded-full border-2 border-primary/40 motion-safe:animate-ping motion-safe:[animation-duration:2s]" />
            <NfcIcon className="size-14" strokeWidth={1.5} />
          </span>
          <p className="max-w-md text-2xl font-semibold text-balance">
            Tap, insert or swipe your card on the reader
          </p>
          <p className="text-base text-muted-foreground">
            No card reader is connected yet, so this payment is simulated.
          </p>
        </div>

        <Button
          size="lg"
          disabled={processing}
          onClick={onPay}
          className="h-16 min-w-80 rounded-xl px-8 text-lg font-semibold"
        >
          {processing ? (
            <>
              <Spinner data-icon="inline-start" className="size-5" />
              Processing payment
            </>
          ) : (
            "Simulate card payment"
          )}
        </Button>
      </div>
    </section>
  );
}

const RESET_SECONDS = 15;

/** Thank-you screen with the receipt; resets itself for the next customer. */
export function ThankYouScreen({
  receipt,
  onDone,
}: {
  receipt: Receipt;
  onDone: () => void;
}) {
  const [secondsLeft, setSecondsLeft] = useState(RESET_SECONDS);

  useEffect(() => {
    if (secondsLeft <= 0) {
      onDone();
      return;
    }
    const t = setTimeout(() => setSecondsLeft((s) => s - 1), 1000);
    return () => clearTimeout(t);
  }, [secondsLeft, onDone]);

  const lines = receipt.basket.lines ?? [];
  const paidAt = new Date(receipt.paidAt).toLocaleTimeString("en-US", {
    hour: "numeric",
    minute: "2-digit",
  });

  return (
    <section
      aria-labelledby="thanks-title"
      className="absolute inset-0 bg-background"
    >
      <div className="grid h-full grid-cols-[1fr_minmax(22rem,28rem)] items-center gap-12 px-16 motion-safe:animate-in motion-safe:fade-in motion-safe:slide-in-from-bottom-2 motion-safe:duration-300"
    >
      <div className="flex flex-col items-start gap-6">
        <CircleCheckIcon
          className="size-20 text-success motion-safe:animate-in motion-safe:zoom-in-50 motion-safe:duration-500"
          strokeWidth={1.5}
        />
        <div className="flex flex-col gap-3">
          <h1 id="thanks-title" className="text-4xl font-extrabold tracking-tight">
            Payment complete. Thank you.
          </h1>
          <p className="text-lg text-muted-foreground">
            Take your items and your receipt. Enjoy your bakes.
          </p>
        </div>
        <div className="flex items-center gap-4">
          <Button size="lg" onClick={onDone} className="h-16 rounded-xl px-10 text-lg font-semibold">
            Done
          </Button>
          <span className="text-base text-muted-foreground tabular-nums" aria-live="off">
            Next customer in {secondsLeft} s
          </span>
        </div>
      </div>

      <div className="flex flex-col rounded-xl border bg-card">
        <div className="flex items-baseline justify-between border-b px-6 py-4">
          <h2 className="text-lg font-semibold">Receipt {receipt.number}</h2>
          <span className="text-sm text-muted-foreground tabular-nums">{paidAt}</span>
        </div>
        <ul className="flex max-h-80 flex-col overflow-y-auto px-6 py-3">
          {lines.map((line) => (
            <li key={line.product.id} className="flex justify-between gap-4 py-1.5 text-sm">
              <span className="min-w-0 truncate">
                <span className="text-muted-foreground tabular-nums">{line.quantity} × </span>
                {line.product.name}
              </span>
              <span className="tabular-nums">{money(line.totalCents)}</span>
            </li>
          ))}
        </ul>
        <div className="flex items-baseline justify-between border-t px-6 py-4">
          <span className="text-sm text-muted-foreground">
            Paid by card · {itemCount(receipt.basket.itemCount)}
          </span>
          <span className="text-lg font-semibold tabular-nums">
            {money(receipt.basket.totalCents)}
          </span>
        </div>
      </div>
      </div>
    </section>
  );
}
