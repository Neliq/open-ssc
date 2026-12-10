# Raspberry Pi kiosk image (Yocto)

`meta-open-ssc` builds a minimal Linux image for a Raspberry Pi. It boots
straight into the Open SSC kiosk, full screen under the
[cage](https://github.com/cage-kiosk/cage) Wayland compositor. It scans
barcodes and QR codes with the Raspberry Pi camera module and syncs its
catalog from the dashboard over the local network.

The image has no desktop, no X server, no package manager and no SSH. It
holds systemd, cage, WebKitGTK and the kiosk app.

| | |
|---|---|
| Yocto release | 6.0 "wrynose" (LTS), pinned in `kas/open-ssc.lock.yml` |
| Boards | Raspberry Pi 5 (`raspberrypi5`), Raspberry Pi 4 (`raspberrypi4-64`) |
| Layers | openembedded-core, meta-oe, meta-python, meta-multimedia, meta-raspberrypi, meta-wayland (cage) |
| Camera | Camera Module 2, Camera Module 3, HQ Camera (found by `camera_auto_detect`), or a USB webcam |

## Build

You need a Linux host with the [Yocto build host packages](https://docs.yoctoproject.org/6.0/ref-manual/system-requirements.html#required-packages-for-the-build-host),
[kas](https://kas.readthedocs.io) (`pipx install kas`), and the app's usual
tools (Go, bun, `wails3`). Plan for about 100 GB of disk space. The first
build takes a few hours, mostly to compile WebKitGTK.

```bash
wails3 task yocto:build                          # Raspberry Pi 5
wails3 task yocto:build MACHINE=raspberrypi4-64  # Raspberry Pi 4
```

`yocto:build` runs two steps:

1. `yocto:frontend` builds the kiosk's Next.js frontend into
   `kiosk/frontend/dist` on the host. The frontend is the same on every
   architecture, so bitbake doesn't need Node or bun.
2. `kas build yocto/kas/<machine>.yml` fetches the layers into `yocto/work/`
   and builds `open-ssc-kiosk-image`. The kiosk recipe cross-compiles the Go
   app from this checkout, so the image always matches your working tree.
   `do_compile` downloads Go modules (pinned by `go.sum`), so that step needs
   network access.

On a host Yocto doesn't support (Arch, for example), or one without the
build host packages, build in kas's container instead (needs Docker or
Podman). The memory limit keeps a WebKitGTK compile from freezing the
desktop:

```bash
wails3 task yocto:build KAS='kas-container --repo-rw --runtime-args "--memory=24g --memory-swap=24g"'
```

`--repo-rw` is needed because bitbake hashes the checkout with `git add`.
The kas config already runs WebKitGTK with one compile job per 4 GB of RAM.

The image ends up at:

```
yocto/work/build/tmp/deploy/images/<machine>/open-ssc-kiosk-image-<machine>.rootfs.wic.bz2
```

Write it to an SD card with [bmaptool](https://github.com/yoctoproject/bmaptool),
using the `.wic.bmap` file next to it:

```bash
sudo bmaptool copy yocto/work/build/tmp/deploy/images/raspberrypi5/open-ssc-kiosk-image-raspberrypi5.rootfs.wic.bz2 /dev/sdX
```

For bitbake by hand, open a shell with `wails3 task yocto:shell`. To move to
newer layer commits, run `kas lock --update yocto/kas/open-ssc.yml`.

## Set up a kiosk

The SD card's first partition (`boot`, FAT) opens on any computer. Edit
`open-ssc.env` on it:

```sh
# Where the dashboard is: its computer's name with .local, or its IP address.
OPEN_SSC_DASHBOARD_URL=http://bakery-office.local:7420

# Wi-Fi, if the kiosk isn't on Ethernet.
WIFI_SSID=Bakery
WIFI_PASSWORD=change-me
WIFI_COUNTRY=US
```

Settings are plain `KEY=value` lines. Quotes and Windows line endings are
fine. The kiosk reads the file at every boot.

| Setting | Default | |
|---|---|---|
| `OPEN_SSC_DASHBOARD_URL` | `http://open-ssc-dashboard.local:7420` | Dashboard address |
| `OPEN_SSC_CAMERA` | `/dev/video0` | Camera to scan with |
| `OPEN_SSC_LIBCAMERA` | `1` | `0` turns off libcamera's V4L2 layer (USB webcams only) |
| `WIFI_SSID`, `WIFI_PASSWORD`, `WIFI_COUNTRY` | unset | Wi-Fi network. Without `WIFI_SSID` the kiosk uses Ethernet |

Then:

1. Start the dashboard on a computer on the same network. It serves the
   catalog on port 7420.
2. Plug in the camera module and a screen (HDMI or the official DSI
   touchscreen), insert the card and power on. The kiosk boots into the
   checkout.
3. Hold a product's barcode, or a QR code containing it, up to the camera.

Without the dashboard, the kiosk starts from its last synced catalog. It
shows a waiting screen only if it has never synced.

## How the image works

| Piece | Where |
|---|---|
| Distro: systemd, Wayland, PAM, no audio, Bluetooth or X server | `meta-open-ssc/conf/distro/open-ssc.conf` |
| The image | `meta-open-ssc/recipes-core/images/open-ssc-kiosk-image.bb` |
| Kiosk app, cage service, session script | `meta-open-ssc/recipes-open-ssc/open-ssc-kiosk/` |
| DHCP, mDNS, Wi-Fi from `open-ssc.env` | `meta-open-ssc/recipes-open-ssc/open-ssc-network/` |
| `camera_auto_detect=1`, no splash | `meta-open-ssc/recipes-bsp/bootfiles/rpi-config_git.bbappend` |

- **Display:** `open-ssc-kiosk.service` runs `cage` on tty1 as the
  unprivileged `kiosk` user. Its PAM session gets a seat from logind, so
  cage needs no root. Cage shows the app's one window full screen and stops
  VT switching. If the app exits, systemd restarts it.
- **Camera:** Pi camera modules are driven through libcamera, not plain
  V4L2. The session script preloads libcamera's V4L2 compatibility layer
  (`v4l2-compat.so`) into the kiosk, so the scanner opens the module as
  `/dev/video0` with no code of its own for it. The kiosk removes the preload
  at startup so WebKit's helper processes don't load it.
- **Network:** systemd-networkd runs DHCP on Ethernet and Wi-Fi.
  systemd-resolved resolves and announces `.local` names, so the dashboard
  can be found as `<computer>.local`, and the kiosk can be reached as
  `open-ssc-kiosk.local`. The kiosk only reads from the dashboard (the
  catalog API, its live events and photos), on port 7420.
