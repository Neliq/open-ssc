"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";

import {
  BasketChanged,
  CatalogChanged,
  ScanResult as ScanResultEvent,
  SyncStatus,
} from "@bindings/events";
import type { Category, Product } from "@bindings/openssc/catalog";
import type { Status } from "@bindings/openssc/kiosk/catalogsync";
import {
  Service as Checkout,
  type Basket,
  type Receipt,
} from "@bindings/openssc/kiosk/checkout";
import { BasketPanel } from "./basket-panel";
import { Catalog } from "./catalog";
import { CatalogWaiting } from "./catalog-waiting";
import { PaymentScreen, ThankYouScreen } from "./payment-screens";
import { buzz, peep } from "@/lib/peep";

type Step =
  | { kind: "shopping" }
  | { kind: "paying"; processing: boolean }
  | { kind: "paid"; receipt: Receipt };

const emptyBasket: Basket = { lines: [], itemCount: 0, totalCents: 0 };

export default function CheckoutApp() {
  const [categories, setCategories] = useState<Category[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [basket, setBasket] = useState<Basket>(emptyBasket);
  const [status, setStatus] = useState<Status | null>(null);
  const [step, setStep] = useState<Step>({ kind: "shopping" });
  const [error, setError] = useState<string | null>(null);
  const [highlightId, setHighlightId] = useState<string | null>(null);
  const highlightTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const [notice, setNotice] = useState<string | null>(null);
  const noticeTimer = useRef<ReturnType<typeof setTimeout>>(undefined);

  useEffect(() => {
    // Subscribe before loading, so a change that lands in between is not
    // missed. The Go side announces every basket change (taps, a scanner
    // later) and every catalog update from the dashboard.
    const offs = [
      Events.On(BasketChanged, (event) => setBasket(event.data)),
      Events.On(CatalogChanged, (event) => {
        setCategories(event.data.categories ?? []);
        setProducts(event.data.products ?? []);
      }),
      Events.On(SyncStatus, (event) => setStatus(event.data)),
      // The webcam scans in the background; only its result reaches the
      // screen. The basket itself updates through BasketChanged.
      Events.On(ScanResultEvent, (event) => {
        const scan = event.data;
        clearTimeout(noticeTimer.current);
        if (scan.error || !scan.productId) {
          buzz();
          setNotice(null);
          setError(scan.error ?? "That barcode didn't scan, try again");
          // A scan error clears itself: the customer may just walk away.
          noticeTimer.current = setTimeout(() => setError(null), 4000);
          return;
        }
        peep();
        setError(null);
        setNotice(`Added ${scan.productName}`);
        noticeTimer.current = setTimeout(() => setNotice(null), 2000);
        flash(scan.productId);
      }),
    ];
    Promise.all([
      Checkout.Categories(),
      Checkout.Products(),
      Checkout.Basket(),
      Checkout.Status(),
    ])
      .then(([c, p, b, st]) => {
        setCategories(c ?? []);
        setProducts(p ?? []);
        setBasket(b);
        setStatus(st);
      })
      .catch(report);
    return () => {
      offs.forEach((off) => off());
      clearTimeout(noticeTimer.current);
      clearTimeout(highlightTimer.current);
    };
  }, []);

  // Scans only count while the customer is shopping, never while paying or
  // on the receipt.
  const shopping = step.kind === "shopping";
  useEffect(() => {
    Checkout.SetScanning(shopping).catch(() => {});
  }, [shopping]);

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

  if (status && !status.hasCatalog) {
    return <CatalogWaiting dashboardUrl={status.dashboardUrl} />;
  }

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
        notice={notice}
        onSetQuantity={(id, q) => run(Checkout.SetQuantity(id, q), id)}
        onClear={() => run(Checkout.Clear())}
        onPay={() => {
          // Pause scans before the payment screen shows, not after its
          // first render, so nothing slips into the basket being paid.
          Checkout.SetScanning(false).catch(() => {});
          setStep({ kind: "paying", processing: false });
        }}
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
