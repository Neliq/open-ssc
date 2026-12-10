# Control dashboard: products managed in one place, served to the kiosks

Date: 2026-12-10
Status: draft, awaiting approval

## Intent

Open SSC is a self-service checkout for a bakery. Today each kiosk carries its
own catalog: products, prices and photos are written into the kiosk's code
(`checkout/catalog.go`, `frontend/public/products`). Changing a price means
rebuilding every kiosk.

The company control dashboard is a second app, run by the bakery owner, that
becomes the single place where products are managed. Kiosks on the shop's
network (or the same machine, for testing) fetch their catalog from it.

For now the dashboard does one job: **manage products**. More may come later
(watching kiosks, sales), but it is not part of this work.

## Goals

- The owner can add, edit and remove products from the dashboard: name, short
  detail, category, price, barcode, photo, and whether it is on sale.
- Kiosks get their categories, products, prices and photos from the
  dashboard over HTTP on the LAN; `localhost` works for testing.
- A change in the dashboard shows up on running kiosks within a few seconds,
  with no restart.
- A kiosk keeps working when the dashboard is closed or unreachable, using the
  last catalog and photos it fetched.
- The 19 sample products and their photos move from the kiosk into the
  dashboard as its starting data.

## Non-goals (for now)

- Sales, receipts or reports in the dashboard; kiosks send nothing back.
- Seeing or controlling kiosks from the dashboard (status, remote restart).
- Several shops, stock counts, discounts, tax rules, price schedules.
- Automatic discovery of the dashboard on the network (mDNS); kiosks are told
  its address.
- User accounts or a login on the dashboard.

## Anti-goals (would make this a failure even if it works)

- A kiosk showing an empty or broken screen because the office PC is off.
- Anyone on the network being able to change products or prices. The network
  API is read-only; edits only happen inside the dashboard window.
- A customer's basket changing price under them mid-purchase.
- Two copies of the design system drifting apart between the two apps.

## Constraints

- Same stack as the kiosk: Wails v3.1, Go 1.27, Next.js 16 static export,
  Tailwind 4, shadcn (base-nova), bun, Catppuccin shadcn design system.
- Money stays in integer cents end to end.
- Product photos are cut-outs on a transparent background (PNG or WebP). The
  current sample photos are CC BY-NC 4.0 from pngimg.com: fine for the demo,
  not for a real shop; `CREDITS.md` moves with them.

## Approaches considered

- **A. Desktop app that is also the catalog server (chosen).** A Wails app the
  owner runs on the office PC. While open, it serves the catalog and photos
  to kiosks over HTTP. Trade-off: kiosks only receive updates while it runs;
  acceptable because kiosks cache the last catalog.
- **B. Always-on headless server with a browser dashboard.** Manageable from
  any device and always reachable, but needs a login much sooner and has no
  window of its own. Wails' server mode builds the same code this way, so A
  leaves B open later.
- Rejected: one kiosk acting as the master for the others (couples
  shopping to administration); a shared network folder or database file
  (fragile locking, no live updates).

## Design

### Repository layout (builder's call, proposed)

One Go module (`openssc`) at the root, two Wails apps beside each other:

```
open-ssc/
  go.mod                  module openssc
  catalog/                shared: types, JSON contract, HTTP client, seed data
  kiosk/                  the checkout app (moved from the root)
    main.go  checkout/  build/  frontend/  Taskfile.yml
  dashboard/              the new app
    main.go  store/  server/  build/  frontend/  Taskfile.yml
  shared/theme.css        Catppuccin tokens + shadcn roles, imported by both
  Taskfile.yml            root tasks: dev/build both apps, test everything
```

The design-system CSS (`globals.css` today) moves to one shared file that both
frontends import, so the theme cannot drift. shadcn components stay per app.

The two apps need different dev ports (Next dev server, Wails dev) so they
can run side by side with `wails3 dev`.

### Shared catalog contract (`catalog/`)

```go
type Category struct { ID, Name string; Position int }
type Product struct {
    ID, Name, Detail, CategoryID string
    PriceCents int64
    Barcode    string // optional; unique when set
    Image      string // path relative to the server, e.g. /media/products/<id>-<hash>.webp
    OnSale     bool
    Position   int
}
type Catalog struct {
    Version    int64      // bumped on every change
    Categories []Category
    Products   []Product  // only OnSale products are sent to kiosks
}
```

Plus an HTTP client used by the kiosk, and the seed (the 19 sample products
and photos, embedded in the dashboard binary).

### Dashboard app

**Storage.** SQLite via a pure-Go driver (`modernc.org/sqlite`) in the user's
data directory (`$XDG_DATA_HOME/open-ssc/dashboard.db`, platform equivalent
elsewhere), photos beside it in `products/`. First start with no database
creates it and loads the seed.

**Bound service (window only).** `Categories()`, `Products()`,
`SaveProduct(p)`, `DeleteProduct(id)`, `SetOnSale(id, bool)`,
`SetProductPhoto(id, file)`, `SaveCategory(c)`, `DeleteCategory(id)`
(refused while it has products), `ServerInfo()` (addresses kiosks can use).
Every write bumps the catalog version.

**Validation.** Name required; price > 0 and at most $9,999.99; category must
exist; barcode optional, digits only, EAN-8 or EAN-13 with a valid check
digit, unique across products. Photo: PNG or WebP, at most 5 MB, must have an
alpha channel (the kiosk look depends on cut-outs); stored as uploaded under
a content-hashed file name so kiosks never show a stale cached copy.

**Network server.** Started with the app, listening on all interfaces, port
`7420` by default (configurable). Read-only:

- `GET /api/v1/catalog`: the `Catalog` JSON; supports `ETag` /
  `If-None-Match` on the version.
- `GET /api/v1/catalog/events`: Server-Sent Events; sends the new version
  whenever the catalog changes, plus a keep-alive.
- `GET /media/products/<file>`: photos, long-lived cache headers.

No write endpoints. If the port is taken, the window says so plainly. The
dashboard's own window loads photos through its Wails asset handler at the
same `/media/products/...` paths, not through the network port. Photos reach
the bound service as bytes from the form's file picker or drop zone.

**Screen.** One main view, operate-mode, Catppuccin like the kiosk:

- Header with the app name and a status line kiosks can be configured from:
  "Serving the catalog at http://192.168.1.20:7420".
- Category filter and a search box above a product table: photo thumbnail,
  name and detail, category, price, barcode, on-sale switch.
- "Add product" opens a side sheet with the form (fields above, photo drop
  zone with a preview on the tint the kiosk uses); the same sheet edits.
- Delete asks for confirmation. Categories are managed in a small dialog
  (add, rename, reorder, delete when empty).

### Kiosk changes

**Configuration.** The dashboard address comes from `OPEN_SSC_DASHBOARD_URL`,
else a config file (`$XDG_CONFIG_HOME/open-ssc/kiosk.json`,
`{"dashboardUrl": "..."}`), else `http://localhost:7420`.

**Sync.** On start the kiosk loads its cached catalog from disk
(`$XDG_CACHE_HOME/open-ssc/`), then fetches from the dashboard, downloads any
photos it lacks into the cache, writes the cache, and listens on the events
stream. On a new version it refetches. When the dashboard is unreachable it
retries with backoff and keeps serving the cache. The catalog is swapped
in only once its photos are downloaded, so customers never see broken images.

**Serving photos.** The kiosk's Go side serves cached photos to its own
frontend at `/media/products/...` (Wails asset middleware), so the screen
works offline and never loads from the LAN directly.

**Checkout service.** `checkout.Service` takes the catalog from the sync
instead of `sampleProducts`, and emits a new `catalog:changed` event with
categories and products so the screen updates live. The built-in catalog,
`frontend/public/products` and the icon fallbacks are removed from the kiosk.

**Baskets during a change.** A basket line keeps the product as it was when
added (name, price, photo): the customer pays what they saw. A product taken
off sale or deleted stays in the current basket but can't be added again;
scanning it says it is not available.

**No catalog at all** (first start, dashboard unreachable, no cache): the
kiosk shows a calm full-screen "Getting the catalog ready" state and keeps
retrying. Staff-facing detail (the address it is trying) is shown small.

## Testing

- Go unit tests: store (CRUD, validation, version bumps, seed), HTTP server
  (catalog JSON, ETag, SSE notification, media), kiosk sync (cache load,
  offline start, swap after photos, refetch on event) against an
  `httptest.Server`, and the existing checkout tests ported.
- Manual end to end on one machine: dashboard and kiosk both running; change
  a price, see it on the kiosk; close the dashboard, restart the kiosk, it
  still works from cache.

## Left to the builder

Exact package and file names, SSE keep-alive and backoff timings, table and
form component details within the design system, how root tasks orchestrate
both apps, and whether `catalog/` exposes the client or `kiosk/` owns it.
