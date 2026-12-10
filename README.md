# Open SSC — self-service checkout (Wails 3 + Next.js + shadcn/ui)

A bakery self-service checkout kiosk. Customers pick items from an on-screen
catalog, adjust the basket and pay (payment is simulated for now).

- **Backend:** Go 1.27 + Wails v3.1. `checkout/` owns the catalog (sample
  data in `catalog.go`) and the basket, and emits `basket:changed` on every
  change. `AddByBarcode` is ready for when a scanner is wired in.
- **Frontend:** Next.js 16 (App Router, static export) + Tailwind 4 + shadcn/ui
  (`frontend/`), themed with the Catppuccin shadcn design system (Latte light,
  Mocha dark, following the OS). Screens live in `src/components/checkout/`.
- **Product photos:** `frontend/public/products/`, cut-outs from pngimg.com under
  CC BY-NC 4.0 (no commercial use; see `CREDITS.md` there). Swap in the bakery's
  own photos, same file names, before real use. The Go methods are called through bindings that Wails generates
  into `frontend/bindings/`.

## Requirements

- Go 1.27+
- `wails3` CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- [bun](https://bun.sh) (the Taskfile defaults to it; override with `PACKAGE_MANAGER=npm`)
- Linux: GTK4 + WebKitGTK 6 (`wails3 doctor` checks this)

## Commands

```bash
wails3 dev      # hot reload: Next dev server + Go rebuild on change
wails3 build    # production binary in bin/open-ssc
go test ./...   # backend tests
```

## How it fits together

- `next.config.ts` sets `output: "export"` and `distDir: "dist"`, so `next build`
  writes plain HTML/JS/CSS into `frontend/dist`, which `main.go` embeds.
- Bindings are generated as JavaScript with JSDoc types (not `-ts`), because
  Turbopack does not resolve the `.js` import specifiers that the TS bindings use.
  `allowJs` in `tsconfig.json` still gives full typing. Import them as
  `@bindings/openssc/checkout`.
- `src/app/page.tsx` loads the app with `next/dynamic` and `ssr: false`, so the
  Wails runtime is never imported during the static prerender.
- In `wails3 dev` the page is served from `wails://localhost:<port>`. Next's dev
  client then opens its hot-reload socket as `wss://`, which the plain-HTTP dev
  server can't answer, and the page stays blank. A dev-only script in
  `src/app/layout.tsx` rewrites that socket to `ws://`.
