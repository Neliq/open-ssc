# Control Dashboard Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A second Wails app, the control dashboard, where the owner manages products, and which serves the catalog and photos over HTTP to kiosks that cache it and update live.

**Architecture:** One Go module at the root. `catalog/` holds the shared contract (types, validation, seed, HTTP client). `dashboard/` is a Wails app with a SQLite store, bound service and a read-only HTTP server on port 7420 (JSON + SSE + photos). `kiosk/` (moved from the root) syncs the catalog into a disk cache and feeds `checkout.Service`.

**Tech Stack:** Go 1.27, Wails v3.1.0, `modernc.org/sqlite`, Next.js 16 static export, Tailwind 4, shadcn base-nova, bun.

**Spec:** `docs/superpowers/specs/2026-12-10-control-dashboard-design.md`

## Global Constraints

- Money is integer cents end to end; max price `999_999` cents ($9,999.99), min 1.
- Network API is read-only: `GET /api/v1/catalog`, `GET /api/v1/catalog/events`, `GET /media/products/<file>`. No write endpoints.
- Default dashboard port `7420`, listening on all interfaces.
- Kiosk dashboard address: `OPEN_SSC_DASHBOARD_URL`, else `$XDG_CONFIG_HOME/open-ssc/kiosk.json` `{"dashboardUrl": "..."}`, else `http://localhost:7420`.
- Dashboard data dir: `$XDG_DATA_HOME/open-ssc/` (fallback `~/.local/share/open-ssc/` on Linux, `os.UserConfigDir()/open-ssc` elsewhere), holding `dashboard.db` and `products/`. Env `OPEN_SSC_DATA_DIR` overrides (used by tests and side-by-side runs).
- Kiosk cache: `os.UserCacheDir()/open-ssc/` (`catalog.json` + `products/`).
- Photos: PNG or WebP, ≤ 5 MB, must have an alpha channel; stored content-addressed (`<sha256 first 16 hex>.<ext>`).
- Barcodes optional; when set, digits only, EAN-8 or EAN-13 with valid check digit, unique.
- UI copy: sentence case, no exclamation marks, Catppuccin shadcn design system, one primary button per view.
- Do not commit unless the user asks; the user reviews uncommitted changes.

## Review Focus

- Kiosk first start with no cache and dashboard down → "Getting the catalog ready" screen, then the catalog appears by itself once the dashboard starts (Task 6 test `TestSyncStartsEmptyThenLoads`).
- A photo download fails mid-sync → kiosk keeps the previous catalog, no broken images (Task 5 test `TestSyncKeepsOldCatalogWhenPhotoFails`).
- Price changes while the item is in a basket → line keeps the old price and the total matches the lines (Task 6 test `TestBasketKeepsPriceAfterCatalogChange`).
- Corrupt or half-written `catalog.json` in the cache → ignored like no cache, not a crash (Task 5 test `TestLoadCacheIgnoresCorruptFile`).
- Owner uploads a JPEG or a PNG without transparency → refused with a clear message (Task 3 test `TestPutPhotoRejectsOpaque`).

---

### Task 1: Move the kiosk into `kiosk/` and share the theme

**Files:**
- Move: everything app-specific at the root (`main.go`, `checkout/`, `build/`, `frontend/`, `Taskfile.yml`, `PRODUCT.md`, `bin/`) → `kiosk/`
- Create: `shared/theme.css` (the Catppuccin `:root`/`.dark`/`@theme inline`/base layer from `kiosk/frontend/src/app/globals.css`)
- Modify: `kiosk/frontend/src/app/globals.css` → keeps only `@import "tailwindcss"`, tw-animate, shadcn imports, `@import "../../../../shared/theme.css";`, and app-specific rules
- Create: root `Taskfile.yml` with `dev:kiosk`, `dev:dashboard`, `build` (both), `test` (`go test ./...`)
- Modify: `README.md` (layout section), `.gitignore`
- Keep: `go.mod` at the root (module `openssc`); `kiosk/main.go` imports `openssc/kiosk/checkout`

- [ ] **Step 1:** Move files; fix import path `openssc/checkout` → `openssc/kiosk/checkout`; regenerate bindings from `kiosk/` (`wails3 generate bindings -clean=true -i`), bindings path becomes `@bindings/openssc/kiosk/checkout` — update imports.
- [ ] **Step 2:** Extract the theme to `shared/theme.css`; Tailwind 4 needs `@source` only for class names, not for imported CSS, so no extra config.
- [ ] **Step 3:** Verify: `go test ./...` passes; `cd kiosk && wails3 build` succeeds; `bunx tsc --noEmit && bun run lint` in `kiosk/frontend` pass; `kiosk/bin/open-ssc` renders identically (screenshot).

### Task 2: Shared catalog contract (`catalog/`)

**Files:**
- Create: `catalog/catalog.go`, `catalog/validate.go`, `catalog/seed.go`, `catalog/seed/` (19 WebP photos + `CREDITS.md` moved from `kiosk/frontend/public/products/`), `catalog/client.go`
- Test: `catalog/validate_test.go`, `catalog/seed_test.go`, `catalog/client_test.go`

**Interfaces:**
- Produces:
  ```go
  type Category struct { ID string `json:"id"`; Name string `json:"name"`; Position int `json:"position"` }
  type Product struct {
      ID, Name, Detail, CategoryID string // json: id, name, detail, categoryId
      PriceCents int64 `json:"priceCents"`
      Barcode    string `json:"barcode"`
      Image      string `json:"image"`   // "/media/products/<file>"
      OnSale     bool   `json:"onSale"`
      Position   int    `json:"position"`
  }
  type Catalog struct { Version int64 `json:"version"`; Categories []Category `json:"categories"`; Products []Product `json:"products"` }
  const DefaultPort = 7420
  const MaxPriceCents int64 = 999_999
  const MediaPrefix = "/media/products/"
  type ValidationError struct { Field, Message string } // implements error
  func ValidBarcode(code string) bool
  func ValidateProduct(p Product, categories []Category) error // *ValidationError or nil; uniqueness is the store's job
  func Seed() (Catalog, map[string][]byte)  // Image fields use seed file names; map key = file name
  type Client struct{...}
  func NewClient(baseURL string, hc *http.Client) *Client
  func (c *Client) Fetch(ctx context.Context, etag string) (cat Catalog, newETag string, notModified bool, err error)
  func (c *Client) FetchPhoto(ctx context.Context, image string) ([]byte, error)
  func (c *Client) Watch(ctx context.Context) (<-chan int64, error) // SSE "version" events; channel closes on disconnect
  ```

- [ ] **Step 1: Tests.** `TestValidBarcode`: `"2000000000015"`, `"96385074"` true; `"2000000000016"`, `"12ab"`, `"123"` false. `TestValidateProduct`: empty name → Field `"name"`; price 0 and 1_000_000 → Field `"priceCents"`; unknown category → `"categoryId"`; bad barcode → `"barcode"`; empty barcode OK. `TestSeed`: 4 categories, 19 products, every `Image` key present in the photo map, every barcode valid and unique, every product `OnSale`. `TestClientFetch` against `httptest.Server`: returns catalog + ETag; with matching `If-None-Match` server returns 304 → `notModified == true`. `TestClientWatch`: server writes `event: version\ndata: 7\n\n` → channel yields `7`; closing server closes channel.
- [ ] **Step 2:** Run `go test ./catalog/...` → FAIL (undefined).
- [ ] **Step 3:** Implement. Seed data copied from `kiosk/checkout/catalog.go` (Fresh milk entry included), photos embedded via `//go:embed seed/*.webp`. SSE parsing: `bufio.Scanner`, lines `event:`/`data:`, blank line dispatches; ignore comment lines (`:`).
- [ ] **Step 4:** `go test ./catalog/...` → PASS.

### Task 3: Dashboard store (`dashboard/store/`)

**Files:**
- Create: `dashboard/store/store.go`, `dashboard/store/schema.sql`, `dashboard/store/photos.go`
- Test: `dashboard/store/store_test.go`

**Interfaces:**
- Consumes: `catalog.*` from Task 2.
- Produces:
  ```go
  func Open(dir string) (*Store, error)        // creates dir, db, products/; seeds when empty
  func (s *Store) Close() error
  func (s *Store) Catalog(onlyOnSale bool) (catalog.Catalog, error)
  func (s *Store) SaveProduct(p catalog.Product) (catalog.Product, error) // ID "" → new (slug of name, de-duplicated); validates; unique barcode
  func (s *Store) DeleteProduct(id string) error
  func (s *Store) SetOnSale(id string, on bool) error
  func (s *Store) PutPhoto(data []byte) (image string, err error) // returns "/media/products/<hash>.<ext>"
  func (s *Store) PhotoDir() string
  func (s *Store) SaveCategory(c catalog.Category) (catalog.Category, error)
  func (s *Store) DeleteCategory(id string) error // ErrCategoryInUse when products reference it
  func (s *Store) Version() int64
  func (s *Store) OnChange(func(version int64))  // called after each committed write
  var ErrNotFound, ErrCategoryInUse, ErrDuplicateBarcode error
  ```
  Schema: `categories(id PK, name, position)`, `products(id PK, name, detail, category_id FK, price_cents, barcode UNIQUE NULL, image, on_sale, position)`, `meta(key PK, value)` holding `version`.

- [ ] **Step 1: Tests.** `TestOpenSeedsOnce` (19 products; reopening doesn't duplicate). `TestSaveProductBumpsVersionAndNotifies`. `TestSaveProductRejectsDuplicateBarcode` → `ErrDuplicateBarcode`. `TestNewProductGetsUniqueID` ("Baguette" twice → `baguette`, `baguette-2`). `TestCatalogOnlyOnSale` (after `SetOnSale(id,false)` it's absent from `Catalog(true)`, present in `Catalog(false)`). `TestDeleteCategoryInUse`. `TestPutPhotoRejectsOpaque`: JPEG bytes and an opaque PNG → `*catalog.ValidationError{Field:"image"}`; 6 MB → same; valid alpha PNG → file exists in `PhotoDir()`, same bytes twice → same name.
- [ ] **Step 2:** `go test ./dashboard/store/...` → FAIL.
- [ ] **Step 3:** Implement with `database/sql` + `modernc.org/sqlite` (`go get modernc.org/sqlite`). Alpha check: PNG via `image/png` decode, color model has alpha and at least one pixel with A < 255; WebP via `golang.org/x/image/webp` same check. Writes run in a transaction that also bumps `meta.version`.
- [ ] **Step 4:** `go test ./dashboard/store/...` → PASS.

### Task 4: Dashboard HTTP server (`dashboard/server/`)

**Files:**
- Create: `dashboard/server/server.go`
- Test: `dashboard/server/server_test.go`

**Interfaces:**
- Consumes: `Store.Catalog`, `Store.Version`, `Store.OnChange`, `Store.PhotoDir` (via a small interface `Source`).
- Produces:
  ```go
  func New(src Source) *Server
  func (s *Server) Handler() http.Handler   // the three read-only routes; everything else 404; non-GET 405
  func (s *Server) Notify(version int64)     // fan out to SSE subscribers
  func (s *Server) ListenAndServe(addr string) error
  func LANAddresses(port int) []string       // "http://<ipv4>:<port>" for non-loopback up interfaces, then localhost
  ```

- [ ] **Step 1: Tests.** `TestCatalogJSON` (only on-sale products, `ETag: "<version>"`); `TestCatalogNotModified` (304); `TestEventsStream` (subscribe, `Notify(9)` → reads `event: version` / `data: 9`); `TestMediaServesPhotoAndRejectsTraversal` (`/media/products/../store.db` → 404); `TestWritesRejected` (POST → 405).
- [ ] **Step 2:** FAIL → **Step 3:** implement (SSE keep-alive comment every 20 s; `Cache-Control: public, max-age=31536000, immutable` on media) → **Step 4:** `go test ./dashboard/server/...` PASS.

### Task 5: Kiosk catalog sync (`kiosk/catalogsync/`)

**Files:**
- Create: `kiosk/catalogsync/sync.go`, `kiosk/catalogsync/config.go`, `kiosk/catalogsync/cache.go`
- Test: `kiosk/catalogsync/sync_test.go`

**Interfaces:**
- Consumes: `catalog.Client` (Task 2).
- Produces:
  ```go
  func DashboardURL() string // env → kiosk.json → "http://localhost:7420"
  type Status struct { Connected bool `json:"connected"`; DashboardURL string `json:"dashboardUrl"`; HasCatalog bool `json:"hasCatalog"` }
  func New(baseURL, cacheDir string, apply func(catalog.Catalog), status func(Status)) *Syncer
  func (s *Syncer) Run(ctx context.Context)        // load cache → apply; then fetch/watch loop with backoff 1s→30s
  func (s *Syncer) PhotoHandler() http.Handler     // serves cacheDir/products under MediaPrefix
  func LoadCache(cacheDir string) (catalog.Catalog, bool)
  ```

- [ ] **Step 1: Tests** (all against `httptest.Server` serving a fake dashboard). `TestSyncAppliesCacheThenRemote`. `TestSyncKeepsOldCatalogWhenPhotoFails` (photo route 500 → `apply` not called with new version, cache unchanged). `TestSyncRefetchesOnEvent`. `TestSyncOfflineUsesCache` (server closed → `apply` called once with cache, status `Connected:false`). `TestLoadCacheIgnoresCorruptFile` (truncated JSON → `ok == false`). `TestDashboardURLPrecedence`.
- [ ] **Step 2:** FAIL → **Step 3:** implement; cache writes go to a temp file then `os.Rename`; photos downloaded before `apply` and before writing `catalog.json` → **Step 4:** `go test ./kiosk/catalogsync/...` PASS.

### Task 6: Kiosk checkout on the synced catalog

**Files:**
- Modify: `kiosk/checkout/service.go`, `kiosk/checkout/service_test.go`
- Delete: `kiosk/checkout/catalog.go`, `kiosk/frontend/public/products/`
- Modify: `kiosk/main.go` (create Syncer, `AssetOptions.Middleware` routes `MediaPrefix` to `PhotoHandler()`, run `Syncer.Run` on app start, cancel on shutdown)
- Modify: `kiosk/frontend/src/components/checkout/checkout-app.tsx`, new `catalog-waiting.tsx`, `product-art.tsx` (type import from new bindings)

**Interfaces:**
- Consumes: `catalog.Catalog`, `catalogsync.Status`, `Syncer`.
- Produces (Go, bound): `func NewService() *Service`; `func (s *Service) SetCatalog(c catalog.Catalog)`; `func (s *Service) SetStatus(st catalogsync.Status)`; `Categories()`, `Products()` now return `catalog.Category`/`catalog.Product`; `func (s *Service) Status() catalogsync.Status`. Events: `catalog:changed` (payload `CatalogView{Categories, Products}`), `sync:status` (payload `Status`). Basket lines store a `catalog.Product` snapshot. New error `ErrNotAvailable = errors.New("that item isn't available right now")`.

- [ ] **Step 1: Tests.** Port existing tests onto `SetCatalog(seed)`. `TestBasketKeepsPriceAfterCatalogChange` (add croissant at 325, catalog changes it to 400 → line 325, total 325). `TestRemovedProductStaysInBasket` (product dropped from catalog → line remains, `Add` returns `ErrNotAvailable`, `SetQuantity` up still works on the snapshot). `TestAddByBarcodeNotAvailable`. `TestSyncStartsEmptyThenLoads` (no catalog → `Products()` empty and `Status().HasCatalog == false`; after `SetCatalog` → 19).
- [ ] **Step 2:** FAIL → **Step 3:** implement; regenerate kiosk bindings; frontend listens to `catalog:changed` and `sync:status`, shows `CatalogWaiting` ("Getting the catalog ready", small line "Connecting to <dashboardUrl>") when `!hasCatalog`.
- [ ] **Step 4:** `go test ./...` PASS; `tsc`/lint pass in `kiosk/frontend`.

### Task 7: Dashboard Wails app and bound service

**Files:**
- Create: `dashboard/` via `wails3 init` template copied from the kiosk's structure (`main.go`, `build/` with `config.yml` productName "Open SSC Dashboard", identifier `dev.openssc.dashboard`, APP_NAME `open-ssc-dashboard`, dev port 9246), `dashboard/products/service.go`
- Test: `dashboard/products/service_test.go`

**Interfaces:**
- Consumes: `store.Store`, `server.Server`.
- Produces (bound to frontend): `Categories() ([]catalog.Category, error)`, `Products() ([]catalog.Product, error)` (all, including off sale), `SaveProduct(p catalog.Product) (catalog.Product, error)`, `DeleteProduct(id string) error`, `SetOnSale(id string, on bool) error`, `UploadPhoto(data []byte) (string, error)`, `SaveCategory(c catalog.Category) (catalog.Category, error)`, `DeleteCategory(id string) error`, `ServerInfo() ServerInfo` where `ServerInfo{Addresses []string; Port int; Error string}`. Event `products:changed` after each write. Errors from validation surface as `field: message` so the form can place them.
- `main.go`: data dir per Global Constraints; open store; start server on `:7420` (env `OPEN_SSC_DASHBOARD_PORT` overrides) in a goroutine — a bind error is stored in `ServerInfo.Error`, not fatal; `store.OnChange` → `server.Notify` + emit `products:changed`; asset middleware serves `MediaPrefix` from `store.PhotoDir()`. Window "Open SSC Dashboard", 1280×800, no min size.

- [ ] **Step 1: Test** `TestServerInfoReportsBindError` (occupy a port, start → `ServerInfo().Error` non-empty) and `TestSaveProductReturnsFieldError`.
- [ ] **Step 2:** FAIL → **Step 3:** implement → **Step 4:** `go test ./...` PASS; `cd dashboard && wails3 build` succeeds.

### Task 8: Dashboard screen

**Files:**
- Create: `dashboard/frontend/` (Next 16 static export setup copied from kiosk: `next.config.ts`, tsconfig `@bindings/*`, eslint ignores, layout with theme script and dev socket fix, `globals.css` importing `shared/theme.css`); components in `dashboard/frontend/src/components/products/`: `products-app.tsx`, `product-table.tsx`, `product-sheet.tsx`, `photo-drop.tsx`, `categories-dialog.tsx`, `server-status.tsx`
- shadcn components: `table`, `sheet`, `dialog`, `input`, `select`, `switch`, `alert-dialog`, `badge`, `sonner`

- [ ] **Step 1:** Build the view as specced: header + `ServerStatus` ("Serving the catalog at http://…:7420" or the bind error in destructive text), category filter chips + search, table (thumbnail on the category tint, name/detail, category, price, barcode, on-sale `Switch`), "Add product" primary button → `ProductSheet` (fields, price as dollars `0.00` converted to cents, photo drop/picker reading `File` → `Uint8Array` → `UploadPhoto`, preview on the kiosk tint, field errors inline), row click edits, delete via `AlertDialog`, "Categories" secondary button → `CategoriesDialog` (add, rename, move up/down, delete disabled with tooltip when in use). Refresh on `products:changed`.
- [ ] **Step 2:** Verify: `tsc`/lint pass; impeccable detector clean; server-mode screenshot (`wails3 task build:server` in `dashboard/`) in light and dark.

### Task 9: End to end and docs

- [ ] **Step 1:** Run both natively on one machine. Change the croissant price in the dashboard → kiosk shows it within 5 s. Add a product with a new photo → appears on kiosk with photo. Toggle off sale → disappears. Close dashboard, restart kiosk → catalog from cache. Delete kiosk cache with dashboard closed → waiting screen; start dashboard → catalog appears.
- [ ] **Step 2:** Update `README.md` (two apps, how to run both, `OPEN_SSC_DASHBOARD_URL`, port 7420, photo licence note), `kiosk/PRODUCT.md` (catalog comes from the dashboard), project memory note.
