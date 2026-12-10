# Webcam Barcode Scanning Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A barcode held up to the webcam adds that product to the kiosk basket, with no video shown.

**Architecture:** `kiosk/scanner` reads V4L2 YUYV frames and decodes them with zbar (cgo, Linux), through a gate that turns frame reads into scans. `checkout.Service.Scan` adds the product and emits `scan:result`; the screen shows feedback and turns scanning off while paying.

**Tech Stack:** Go 1.27 cgo, linux/videodev2.h, libzbar, Wails v3 events, Next.js frontend.

**Spec:** docs/superpowers/specs/2026-12-10-webcam-scanning-design.md

## Global Constraints

- No video is shown anywhere.
- EAN-8 / EAN-13 only. Device `/dev/video0`, overridable with `OPEN_SSC_CAMERA`.
- A code counts after 2 frame reads; once while in view; again after 1 s out of view.
- Missing camera never stops the kiosk: log, retry every 5 s.
- Scans are ignored during payment and on the thank-you screen.

## Review Focus

- Same code read in many consecutive frames → exactly one add (Task 1 test).
- A single misread frame → no add (Task 1 test).
- Scan while paying → basket unchanged (Task 3 test).
- Barcode of a product taken off sale → "isn't available" message, not "unknown" (Task 3 test).
- Camera unplugged mid-run → loop reopens, no crash (manual check, Task 4).

---

### Task 1: Scan gate

**Files:** Create `kiosk/scanner/gate.go`, `kiosk/scanner/gate_test.go`

**Interfaces:** Produces `type Gate`, `NewGate(gap time.Duration) *Gate`, `(*Gate) Frame(codes []string, now time.Time) []string` (codes that just became scans).

- [ ] Tests: `TestGateNeedsTwoReads`, `TestGateOncePerVisit` (30 frames → 1 scan), `TestGateRescanAfterGap` (out of view 1.1 s → second scan; 0.5 s → none), `TestGateIgnoresSingleMisread`.
- [ ] Run, see FAIL; implement; run, see PASS.

### Task 2: zbar decoder + V4L2 camera

**Files:** Create `kiosk/scanner/zbar_linux.go`, `kiosk/scanner/camera_linux.go` (+ `camera.c`/`camera.h`), `kiosk/scanner/run_linux.go`, `kiosk/scanner/run_other.go`, `kiosk/scanner/zbar_linux_test.go`

**Interfaces:** `NewDecoder() *Decoder`, `(*Decoder) Decode(img *image.Gray) []string`, `(*Decoder) Close()`; `OpenCamera(path string, w, h int) (*Camera, error)`, `(*Camera) Next() (*image.Gray, error)`, `(*Camera) Close()`; `Run(ctx context.Context, device string, onScan func(code string))`; `Device() string`.

- [ ] Test `TestDecodeEAN13`: render EAN-13 `2000000000060` as bars in an `image.Gray`, `Decode` returns `["2000000000060"]`; blank image returns none. FAIL → implement → PASS.
- [ ] Camera has no unit test (hardware); verified in Task 4.

### Task 3: Checkout scan entry point

**Files:** Modify `kiosk/checkout/service.go`, `kiosk/checkout/service_test.go`

**Interfaces:** Consumes Task 2 `Run`. Produces `ScanResult` event `"scan:result"` with `{barcode, productId, productName, error}`; `(*Service) Scan(code string)`; `(*Service) SetScanning(on bool)`.

- [ ] Tests: `TestScanAddsAndAnnounces`, `TestScanUnknownAnnouncesError`, `TestScanIgnoredWhilePaused`, `TestScanNotAvailable`. FAIL → implement → PASS.
- [ ] Wire in `kiosk/main.go`: `go scanner.Run(ctx, scanner.Device(), checkoutService.Scan)`.

### Task 4: Screen feedback + end-to-end

**Files:** Modify `kiosk/frontend/src/components/checkout/checkout-app.tsx`, `basket-panel.tsx`; regenerate bindings; README.

- [ ] Listen to `ScanResult`: hit → `flash(id)` + notice "Added <name>" for 2 s; miss → error. Call `SetScanning(step.kind === "shopping")` on step change.
- [ ] Typecheck + lint; run kiosk with dashboard, scan a test barcode from a phone/screen, check the basket.
