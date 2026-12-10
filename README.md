# Open SSC — bakery self-service checkout (Wails 3 + Next.js + shadcn/ui)

Two desktop apps that work together on one LAN:

- **Kiosk** (`kiosk/`): the self-service checkout. Customers pick items, adjust
  the basket and pay (payment is simulated for now).
- **Dashboard** (`dashboard/`): the back-office app where the bakery manages
  products, prices, photos and categories. It also serves the catalog to every
  kiosk on the network.

Shared Go code lives in `catalog/` (the catalog types, validation, the seed
catalog and the HTTP client the kiosk uses). Both frontends import the
Catppuccin theme from `shared/theme.css`.

## Requirements

- Go 1.27+
- `wails3` CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- [bun](https://bun.sh) (the Taskfile defaults to it; override with `PACKAGE_MANAGER=npm`)
- Linux: GTK4 + WebKitGTK 6 (`wails3 doctor` checks this)
- Linux kiosk: zbar for barcode scanning (`libzbar` / `zbar` package)

## Commands

```bash
wails3 task build          # build both apps: kiosk/bin/open-ssc, dashboard/bin/open-ssc-dashboard
wails3 task test           # Go tests for everything
cd dashboard && wails3 dev # dashboard with hot reload
cd kiosk && wails3 dev     # kiosk with hot reload
```

To try it on one computer, start the dashboard first, then the kiosk. The
kiosk finds the dashboard at `http://localhost:7420` by default.

## Connecting kiosks over the LAN

The dashboard listens on port **7420** on every network interface and shows
the address kiosks should use in its header ("Kiosks connect at …").

On each kiosk, set the dashboard address one of two ways:

- the environment variable `OPEN_SSC_DASHBOARD_URL=http://192.168.1.20:7420`, or
- a file `open-ssc/kiosk.json` in the user config folder (`~/.config` on Linux) containing
  `{"dashboardUrl": "http://192.168.1.20:7420"}`.

The kiosk keeps a live connection to the dashboard and applies changes within
a few seconds. It saves the last catalog and its photos in
the user cache folder (`~/.cache/open-ssc/` on Linux), so it keeps selling if the dashboard is closed or the
network drops. A brand-new kiosk with no saved catalog shows "Getting the
catalog ready" until it reaches the dashboard. Prices are locked when an item
goes into the basket.

The API is read-only and has no authentication: run it on a trusted network.

| Endpoint | Purpose |
|---|---|
| `GET /api/v1/catalog` | Categories and on-sale products, with an `ETag` |
| `GET /api/v1/catalog/events` | Server-sent events: `version` on every change |
| `GET /media/products/<file>` | Product photos (content-addressed, cached forever) |

### Dashboard settings

| Variable | Default |
|---|---|
| `OPEN_SSC_DASHBOARD_PORT` | `7420` |
| `OPEN_SSC_DATA_DIR` | `~/.local/share/open-ssc` (SQLite database and photos) |

On first start the dashboard seeds a sample bakery catalog.

## Barcode scanning

The kiosk scans EAN-8 / EAN-13 barcodes with a webcam in the background; no
video is shown. Hold a product's barcode up to the camera and it goes into the
basket ("Added Butter croissant"). Holding it there adds it once; take it away
for two seconds and show it again to add another. Scans are ignored while the
customer is paying or on the receipt.

- Camera: `/dev/video0`, or set `OPEN_SSC_CAMERA=/dev/videoN`. Without one the
  kiosk works with taps and retries every 5 s.
- To try it: open [docs/test-barcodes.png](docs/test-barcodes.png) on a phone
  (or print it) and hold it up to the webcam. Barcodes are set per product in
  the dashboard.
- Linux only (V4L2 + zbar, cgo); other builds log that scanning is unavailable.

## Product photos

Photos must be PNG or WebP cut-outs with a transparent background, up to 5 MB.
The seed photos in `catalog/seed/` are from pngimg.com under CC BY-NC 4.0 (no
commercial use; see `CREDITS.md` there). Replace them with the bakery's own
photos in the dashboard before real use.

## How it fits together

- Each app's `next.config.ts` sets `output: "export"` and `distDir: "dist"`, so
  `next build` writes plain HTML/JS/CSS into `frontend/dist`, which `main.go`
  embeds. `turbopack.root` points at the repo root so `shared/theme.css` resolves.
- Bindings are generated as JavaScript with JSDoc types (not `-ts`), because
  Turbopack does not resolve the `.js` import specifiers the TS bindings use.
  `allowJs` in `tsconfig.json` still gives full typing.
- `src/app/page.tsx` loads each app with `next/dynamic` and `ssr: false`, so the
  Wails runtime is never imported during the static prerender.
- In `wails3 dev` the page is served from `wails://localhost:<port>`. Next's dev
  client then opens its hot-reload socket as `wss://`, which the plain-HTTP dev
  server can't answer, and the page stays blank. A dev-only script in
  `src/app/layout.tsx` rewrites that socket to `ws://`.
