<div align="center">

<img src="docs/assets/banner.png" alt="Open SSC — a self-service checkout for bakeries: touchscreen kiosk, product dashboard and webcam barcode scanning" width="100%" />

<h3>A self-service checkout for bakeries. Touchscreen kiosk, product dashboard, webcam scanning.</h3>

<p>
  <a href="https://github.com/Neliq/open-ssc/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/Neliq/open-ssc/ci.yml?branch=master&style=flat-square&label=CI"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-cba6f7?style=flat-square"></a>
  <img alt="Status: early development" src="https://img.shields.io/badge/status-early%20development-f5c2e7?style=flat-square">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26+-00add8?style=flat-square&logo=go&logoColor=white">
  <img alt="Wails 3" src="https://img.shields.io/badge/Wails-3-df0000?style=flat-square">
  <img alt="Next.js" src="https://img.shields.io/badge/Next.js-16-000000?style=flat-square&logo=nextdotjs&logoColor=white">
  <a href="CONTRIBUTING.md"><img alt="PRs welcome" src="https://img.shields.io/badge/PRs-welcome-a6e3a1?style=flat-square"></a>
</p>

<p>
  <a href="#-why">Why</a> ·
  <a href="#-features">Features</a> ·
  <a href="#-quick-start">Quick start</a> ·
  <a href="#-connecting-kiosks-over-the-lan">LAN setup</a> ·
  <a href="#-barcode-scanning">Scanning</a> ·
  <a href="#%EF%B8%8F-roadmap">Roadmap</a> ·
  <a href="#-contributing">Contributing</a>
</p>

<img src="docs/assets/gifs/kiosk-checkout.gif" alt="A checkout on the kiosk: tapping a sourdough loaf, two croissants, a pain au chocolat and a latte into the basket, paying $21.25 and getting the receipt" width="800" />

</div>

---

> [!NOTE]
> **Open SSC is in early development.** The kiosk, the dashboard, LAN sync and webcam scanning work today; payment is simulated until a card reader is connected.
> ⭐ **Star the repo** to follow along.

## 💡 Why

Self-checkout systems are built for supermarkets: expensive hardware, closed software and a subscription. A small bakery only needs a touchscreen, a laptop camera and a way to change today's prices.

**Open SSC** is that, and nothing more:

- 🥐 **Made for a bakery counter** — big photo tiles, a basket you can fix with one tap, prices locked the moment an item goes in.
- 🖥️ **Runs on hardware you already have** — two small desktop apps for Linux, macOS and Windows. No cloud, no account, no monthly fee.
- 🌐 **Lives on your LAN** — the dashboard serves the catalog; every kiosk picks up changes within seconds and keeps selling if the network drops.
- 🔓 **Open source** — MIT licensed, readable Go and TypeScript, easy to fork for your shop.

## ✨ Features

| | |
|---|---|
| 🛒 **Touchscreen kiosk** | Product grid by category, a live basket with quantities, a payment screen and a receipt. Landscape, finger-sized, light and dark. |
| 🗂️ **Product dashboard** | Add and edit products, prices, barcodes and photos (drag and drop); reorder categories; take items off sale with a switch. |
| ⚡ **Live LAN sync** | Kiosks follow the dashboard over server-sent events. A price change reaches every kiosk within a few seconds. |
| 📴 **Works offline** | Each kiosk caches the catalog and photos on disk and keeps selling when the dashboard is closed. |
| 🔒 **Prices locked in the basket** | An item keeps the price the customer saw, even if the dashboard changes it mid-purchase. |
| 📷 **Webcam barcode scanning** | Hold an EAN-8 / EAN-13 barcode up to the camera and it lands in the basket with a *peep*. No video is shown. |
| 🎨 **Catppuccin theme** | Latte in daylight, Mocha after dark, shared by both apps. |

<table>
  <tr>
    <td width="50%"><img src="docs/assets/screenshots/dashboard.png" alt="The dashboard: a table of products with photos, categories, barcodes, prices and on-sale switches" /></td>
    <td width="50%"><img src="docs/assets/screenshots/dashboard-edit.png" alt="Editing the butter croissant in the dashboard: photo, name, detail, category, price and barcode" /></td>
  </tr>
  <tr>
    <td align="center"><b>Dashboard</b>: every product at a glance</td>
    <td align="center"><b>Edit panel</b>: changes reach the kiosks in seconds</td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/assets/screenshots/kiosk-dark.png" alt="The kiosk in the dark Catppuccin Mocha theme" /></td>
    <td width="50%"><img src="docs/assets/screenshots/kiosk-pay.png" alt="The kiosk payment screen asking the customer to tap, insert or swipe their card for $17.25" /></td>
  </tr>
  <tr>
    <td align="center"><b>Kiosk</b> after dark</td>
    <td align="center"><b>Payment</b> (simulated for now)</td>
  </tr>
</table>

## 🧠 How it works

<div align="center">
<img src="docs/assets/gifs/live-sync.gif" alt="Dashboard and kiosk side by side: a croissant goes into the kiosk basket at $3.25; the owner raises its price to $3.60 in the dashboard and the kiosk tile updates within seconds while the basket keeps $3.25; the owner takes pain au chocolat off sale and it disappears from the kiosk" width="100%" />
<p><sub><b>Left:</b> the dashboard. <b>Right:</b> a kiosk on the same network. The new price and the off-sale item reach the kiosk in seconds; the croissant already in the basket keeps the price the customer saw.</sub></p>
</div>

```
 ┌──────────────── dashboard/ ────────────────┐          ┌──────────────── kiosk/ ─────────────────┐
 │ Wails app: manage products, prices, photos │          │ Wails app: touchscreen checkout          │
 │ SQLite + photo files                       │  LAN     │ catalogsync: cache on disk, live updates │
 │ catalog API on :7420  ───────────────────────────────► │ checkout: basket, prices, payment       │
 │   GET /api/v1/catalog          (ETag)      │  SSE     │ scanner: webcam → zbar → basket          │
 └────────────────────────────────────────────┘          └──────────────────────────────────────────┘
                         catalog/ (shared Go types, validation, seed)  ·  shared/theme.css
```

- **The Go side owns the state.** The basket lives in `kiosk/checkout`; taps and camera scans go through the same calls, and the screen renders what Go tells it.
- **The dashboard is the single source of truth.** Kiosks only read the catalog API; they never write.
- **Kiosks degrade gracefully.** No dashboard: sell from cache. No camera: taps only. Neither stops a sale.

## 🚀 Quick start

**Requirements**

- Go 1.26+
- `wails3` CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- [bun](https://bun.sh) (the Taskfile defaults to it; override with `PACKAGE_MANAGER=npm`)
- Linux: GTK4 + WebKitGTK 6 (`wails3 doctor` checks this), and zbar for scanning (`libzbar` / `zbar` package)

**Run it**

```bash
cd dashboard && wails3 dev -config ./build/config.yml -port 9246   # dashboard with hot reload
cd kiosk && wails3 dev                                             # kiosk with hot reload (port 9245)
```

Start the dashboard first; it seeds a sample bakery catalog on first run. The kiosk finds it at `http://localhost:7420`.

**Build and test**

```bash
wails3 task build   # kiosk/bin/open-ssc and dashboard/bin/open-ssc-dashboard
wails3 task test    # Go tests for everything
```

## 🌐 Connecting kiosks over the LAN

The dashboard listens on port **7420** on every network interface and shows the address kiosks should use in its header ("Kiosks connect at …").

On each kiosk, set the dashboard address one of two ways:

- the environment variable `OPEN_SSC_DASHBOARD_URL=http://192.168.1.20:7420`, or
- a file `open-ssc/kiosk.json` in the user config folder (`~/.config` on Linux) containing `{"dashboardUrl": "http://192.168.1.20:7420"}`.

The kiosk keeps a live connection to the dashboard and applies changes within a few seconds. It saves the last catalog and its photos in the user cache folder (`~/.cache/open-ssc/` on Linux), so it keeps selling if the dashboard is closed or the network drops. A brand-new kiosk with no saved catalog shows "Getting the catalog ready" until it reaches the dashboard.

> [!IMPORTANT]
> The catalog API is read-only and has no authentication. Run it on a trusted network.

| Endpoint | Purpose |
|---|---|
| `GET /api/v1/catalog` | Categories and on-sale products, with an `ETag` |
| `GET /api/v1/catalog/events` | Server-sent events: `version` on every change |
| `GET /media/products/<file>` | Product photos (content-addressed, cached forever) |

## 📷 Barcode scanning

The kiosk scans EAN-8 / EAN-13 barcodes, and QR codes containing a product's barcode, with a webcam in the background; no video is shown. Hold a product's barcode up to the camera and it goes into the basket with a *peep* and "Added Butter croissant". Holding it there adds it once; take it away for two seconds and show it again to add another. Scans are ignored while the customer is paying or on the receipt.

- **Try it:** open [docs/test-barcodes.png](docs/test-barcodes.png) on a phone (or print it) and hold it 15–25 cm from the webcam. Barcodes are set per product in the dashboard.
- **Camera:** `/dev/video0`, or set `OPEN_SSC_CAMERA=/dev/videoN`. Without one the kiosk works with taps and retries every 5 s.
- **Platform:** Linux only for now (V4L2 + zbar, cgo); other builds log that scanning is unavailable.

## 🍓 Raspberry Pi kiosk image

[`yocto/`](yocto/README.md) builds a minimal Raspberry Pi 4/5 image with Yocto and kas. It boots straight into the kiosk, full screen under the cage compositor, and scans with the Pi camera module. Set the dashboard address and Wi-Fi in `open-ssc.env` on the SD card's boot partition.

```bash
wails3 task yocto:build                          # Raspberry Pi 5
wails3 task yocto:build MACHINE=raspberrypi4-64  # Raspberry Pi 4
```

## ⚙️ Configuration

| Variable | App | Default |
|---|---|---|
| `OPEN_SSC_DASHBOARD_URL` | kiosk | `http://localhost:7420` |
| `OPEN_SSC_CAMERA` | kiosk | `/dev/video0` |
| `OPEN_SSC_DASHBOARD_PORT` | dashboard | `7420` |
| `OPEN_SSC_DATA_DIR` | dashboard | `~/.local/share/open-ssc` (SQLite database and photos) |

## 🖼️ Product photos

Photos must be PNG or WebP cut-outs with a transparent background, up to 5 MB. The seed photos in `catalog/seed/` are from pngimg.com under **CC BY-NC 4.0** (no commercial use; see `CREDITS.md` there) and are **not** covered by the MIT licence. Replace them with the bakery's own photos in the dashboard before real use.

## 🧰 Tech stack

**Go** · **Wails 3** · **Next.js 16** (static export) · **React 19** · **Tailwind 4** + **shadcn/ui** (Base UI) · **SQLite** (modernc, no cgo) · **zbar** + V4L2 · server-sent events · Catppuccin

<details>
<summary><b>Project layout and implementation notes</b></summary>

```
catalog/      shared Go: catalog types, validation, seed catalog and photos, HTTP client
dashboard/    back-office app: store/ (SQLite), server/ (catalog API), products/ (bound service), frontend/
kiosk/        checkout app: checkout/ (basket), catalogsync/ (cache + live sync), scanner/ (webcam), frontend/
shared/       theme.css used by both frontends
docs/         design notes, plans, test barcodes, README assets
```

- Each app's `next.config.ts` sets `output: "export"` and `distDir: "dist"`, so `next build` writes plain HTML/JS/CSS into `frontend/dist`, which `main.go` embeds. `turbopack.root` points at the repo root so `shared/theme.css` resolves.
- Bindings are generated as JavaScript with JSDoc types (not `-ts`), because Turbopack does not resolve the `.js` import specifiers the TS bindings use. `allowJs` in `tsconfig.json` still gives full typing.
- `src/app/page.tsx` loads each app with `next/dynamic` and `ssr: false`, so the Wails runtime is never imported during the static prerender.
- In `wails3 dev` the page is served from `wails://localhost:<port>`. Next's dev client then opens its hot-reload socket as `wss://`, which the plain-HTTP dev server can't answer, and the page stays blank. A dev-only script in `src/app/layout.tsx` rewrites that socket to `ws://`.
- Stop `wails3 dev` before `wails3 build` for the same app: the dev server writes Next's cache into `frontend/dist`, which the build would try to embed.
- The README banner and social preview are rendered from [`docs/assets/src/banner.html`](docs/assets/src/banner.html).

</details>

## 🗺️ Roadmap

- [x] Touchscreen kiosk with basket and simulated payment
- [x] Product dashboard with photos, categories and barcodes
- [x] Live LAN sync with an offline cache
- [x] Webcam barcode and QR code scanning
- [x] Raspberry Pi kiosk image (Yocto)
- [ ] Real card payments through a payment terminal
- [ ] USB / handheld barcode scanners
- [ ] Printed or emailed receipts
- [ ] Sales history and daily totals in the dashboard
- [ ] Authentication for the catalog API
- [ ] Packaged installers for each platform

Ideas and priorities are open for discussion in [Discussions](../../discussions).

## 🤝 Contributing

Contributions of every size are welcome: code, design, docs, translations or ideas from people who run a shop.

- Read the **[Contributing guide](CONTRIBUTING.md)**
- Report a bug or suggest a feature via **[issues](../../issues/new/choose)**
- Ask questions in **[Discussions](../../discussions)**

## ⭐ Support

If this project is useful to you, **give it a star**. It helps more people find it.

## 📄 License

Code: [MIT](LICENSE) © Jakub Koszyka. Seed product photos: CC BY-NC 4.0, see [Product photos](#%EF%B8%8F-product-photos).
