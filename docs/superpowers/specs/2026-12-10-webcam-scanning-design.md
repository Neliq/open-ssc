# Webcam barcode scanning — design (short)

**Intent.** The kiosk scans product barcodes with the laptop webcam for now. No
video is shown anywhere; a barcode held up to the camera adds that product to
the basket, the same as a tap.

**Approaches.**
- *In the webview (`getUserMedia` + JS decoder):* rejected. Wails v3 on Linux
  never answers WebKitGTK's camera permission request, so the camera is
  refused; fixing that means patching Wails internals.
- *In Go (chosen, approved):* read the camera directly (V4L2) and decode with
  zbar; the frontend only hears about results. Also the path a hardware
  scanner can feed later.

**Design.**
- `kiosk/scanner`: V4L2 capture of `/dev/video0` (override `OPEN_SSC_CAMERA`),
  YUYV 640x480, luma only, every frame decoded with zbar (30 fps; the camera is kept at 30 fps in dim light),
  EAN-8 / EAN-13 only. cgo on Linux; other builds get a stub that logs.
- A gate turns frame reads into scans: a code must be read in 2 frames before
  it counts (fewer misreads), counts once while it stays in view, and counts
  again only after it was out of view for 2 s (was 1 s; raised after review
  because zbar can miss a moving code for over a second).
- No camera, or the camera goes away: the kiosk works as before, logs it, and
  retries every 5 s.
- `checkout.Service.Scan(code)` calls `AddByBarcode` and emits `scan:result`
  (product id/name, or the error text). `SetScanning(bool)` lets the screen
  turn scans off during payment and the thank-you screen; ignored scans do
  nothing.
- Screen: a hit flashes the basket line (as a tap does) and shows
  "Added <name>" for 2 s; a miss shows the error in the basket footer.

**Left to the builder.** zbar config details, frame throttling, test barcode
sheet for trying it out.
