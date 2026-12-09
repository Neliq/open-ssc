"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";

import { BasketChanged } from "@bindings/events";
import {
  Service as Checkout,
  type Basket,
  type Category,
  type Product,
  type Receipt,
} from "@bindings/openssc/checkout";
import { BasketPanel } from "./basket-panel";
import { Catalog } from "./catalog";
import { PaymentScreen, ThankYouScreen } from "./payment-screens";

type Step =
  | { kind: "shopping" }
  | { kind: "paying"; processing: boolean }
  | { kind: "paid"; receipt: Receipt };

const emptyBasket: Basket = { lines: [], itemCount: 0, totalCents: 0 };

export default function CheckoutApp() {
  const [categories, setCategories] = useState<Category[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [basket, setBasket] = useState<Basket>(emptyBasket);
  const [step, setStep] = useState<Step>({ kind: "shopping" });
  const [error, setError] = useState<string | null>(null);
  const [highlightId, setHighlightId] = useState<string | null>(null);
  const highlightTimer = useRef<ReturnType<typeof setTimeout>>(undefined);

  useEffect(() => {
    Promise.all([Checkout.Categories(), Checkout.Products(), Checkout.Basket()])
      .then(([c, p, b]) => {
        setCategories(c ?? []);
        setProducts(p ?? []);
        setBasket(b);
      })
      .catch(report);
    // The Go side announces every basket change, including ones that did not
    // start on this screen (a barcode scanner, later).
    return Events.On(BasketChanged, (event) => setBasket(event.data));
  }, []);

  function report(err: unknown) {
    setError(err instanceof Error ? err.message : String(err));
  }

  function flash(productId: string) {
    setHighlightId(productId);
    clearTimeout(highlightTimer.current);
    highlightTimer.current = setTimeout(() => setHighlightId(null), 600);
  }

  async function run(action: Promise<Basket>, productId?: string) {
    try {
      setBasket(await action);
      setError(null);
      if (productId) flash(productId);
    } catch (err) {
      report(err);
    }
  }

  async function pay() {
    setStep({ kind: "paying", processing: true });
    // Simulated card reader: give the customer a beat of "processing".
    await new Promise((r) => setTimeout(r, 1200));
    try {
      const receipt = await Checkout.Pay();
      setStep({ kind: "paid", receipt });
      setError(null);
    } catch (err) {
      report(err);
      setStep({ kind: "shopping" });
    }
  }

  const nextCustomer = useCallback(() => setStep({ kind: "shopping" }), []);

  const quantities = new Map(
    (basket.lines ?? []).map((l) => [l.product.id, l.quantity] as const),
  );

  return (
    <main className="relative grid h-dvh grid-cols-[minmax(0,1fr)_clamp(20rem,36vw,26rem)] overflow-hidden">
      <Catalog
        categories={categories}
        products={products}
        quantities={quantities}
        onAdd={(p) => run(Checkout.Add(p.id), p.id)}
      />
      <BasketPanel
        basket={basket}
        highlightId={highlightId}
        error={error}
        onSetQuantity={(id, q) => run(Checkout.SetQuantity(id, q), id)}
        onClear={() => run(Checkout.Clear())}
        onPay={() => setStep({ kind: "paying", processing: false })}
      />

      {step.kind === "paying" && (
        <PaymentScreen
          basket={basket}
          processing={step.processing}
          onPay={pay}
          onBack={() => setStep({ kind: "shopping" })}
        />
      )}
      {step.kind === "paid" && (
        <ThankYouScreen receipt={step.receipt} onDone={nextCustomer} />
      )}
    </main>
  );
}
