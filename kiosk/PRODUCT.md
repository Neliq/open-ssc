# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Bakery customers checking out on their own at a counter kiosk, usually in a
hurry, often holding bags or a tray with one hand, sometimes first-time users.
A staff member may step in to help.

## Product Purpose

Open SSC is a self-service checkout. The customer builds a basket of bakery
items and pays without queueing for a cashier. Success is a correct basket and
a completed payment in under a minute, with no staff help.

## Operating Context

- Landscape touchscreen kiosk (roughly 15–24"), fingers only, no hover, no keyboard.
- Desktop app built with Wails 3 (Go backend) and Next.js + shadcn/ui frontend.
- Items are picked from an on-screen catalog for now. Barcode scanning will be
  added later and must fit into the same basket flow.

## Capabilities and Constraints

- Catalog of bakery items with prices and photos, managed in the Open SSC
  Dashboard and fetched over the LAN. The kiosk keeps the last catalog on disk
  and works offline from it; a price is locked when an item enters the basket.
- Basket: add, change quantity, remove, see the running total.
- Pay step: simulated payment (no real payment provider yet), then a thank-you
  with a receipt summary, then the kiosk resets for the next customer.
- Currency USD, UI language English.
- Undecided: real payment integration, tax handling, loyalty.

## Brand Commitments

- Visual system is fixed: the user's "Catppuccin shadcn Design System"
  (Catppuccin Latte light / Mocha dark, mauve primary, lavender focus ring,
  Geist, shadcn type scale, 4px spacing grid, 10px card radius).
- Copy: short, plain, sentence case, active verbs, no exclamation marks.

## Evidence on Hand

No real product photos, prices, or bakery name yet. The dashboard seeds a
placeholder catalog with pngimg.com cut-outs (CC BY-NC 4.0, demo only).

## Product Principles

1. Every action is one tap, reachable with a thumb, and undoable.
2. The total is always visible and always right.
3. The basket flow stays the same whether an item was tapped or scanned.
4. Nothing on screen needs reading twice: big names, big prices, plain words.

## Accessibility & Inclusion

Touch targets at least 48px. Text contrast at least 4.5:1 in both themes. Do
not rely on colour alone for state.
