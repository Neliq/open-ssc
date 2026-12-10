SUMMARY = "Open SSC kiosk: the bakery self-service checkout, full screen under cage"
DESCRIPTION = "Builds the kiosk app (kiosk/) from the Open SSC checkout this \
layer lives in, and starts it at boot in the cage Wayland kiosk compositor, \
scanning with the camera and syncing the catalog from the dashboard."
HOMEPAGE = "https://github.com/Neliq/open-ssc"
LICENSE = "MIT"
LIC_FILES_CHKSUM = "file://LICENSE;md5=227d3a517590c3fadcd31fd1bdc1051a"

# Build from the working tree of this repository, so an image always carries
# the code next to it. Point OPEN_SSC_SRCDIR elsewhere to build another tree.
inherit externalsrc
EXTERNALSRC = "${OPEN_SSC_SRCDIR}"
EXTERNALSRC_BUILD = "${WORKDIR}/build"
# Leave the checkout untouched (no oe-workdir/oe-logs links in it).
EXTERNALSRC_SYMLINKS = ""

SRC_URI = " \
    file://open-ssc-kiosk.service \
    file://open-ssc-session \
    file://open-ssc.env \
    file://open-ssc-kiosk.pam \
"

inherit go pkgconfig systemd useradd deploy

GO_IMPORT = "openssc"

# Wails (GTK 4 + WebKitGTK 6.0, libX11 for its global shortcuts) and zbar
# for the barcode/QR decoder.
DEPENDS += "gtk4 webkitgtk virtual/libx11 zbar"

# Go modules come from the module proxy (go.sum pins every one of them).
do_compile[network] = "1"
export GOMODCACHE = "${B}/pkg/mod"
export GOFLAGS = "-modcacherw -buildvcs=false"

do_configure[noexec] = "1"

do_compile() {
    # The Next.js static export is embedded into the binary. It is the same
    # on every architecture, so it is built on the host beforehand (see
    # yocto/README.md); bitbake only cross-compiles the Go side.
    if [ ! -f ${S}/kiosk/frontend/dist/index.html ]; then
        bbfatal "kiosk/frontend/dist is missing. Build the frontend on the host first: 'task yocto:frontend' in the repository root."
    fi
    export TMPDIR="${GOTMPDIR}"
    cd ${S}
    ${GO} build ${GOBUILDFLAGS} -tags production -o ${B}/open-ssc ./kiosk
}
do_compile[dirs] += "${B}"
# Rebuild when the prebuilt frontend changes (it is git-ignored, so
# externalsrc's tree hash doesn't see it).
do_compile[file-checksums] += "${@' '.join('%s:True' % f for f in [os.path.join(d.getVar('OPEN_SSC_SRCDIR'), 'kiosk/frontend/dist/index.html')] if os.path.exists(f))}"

do_install() {
    install -D -m 0755 ${B}/open-ssc ${D}${bindir}/open-ssc
    install -D -m 0755 ${UNPACKDIR}/open-ssc-session ${D}${bindir}/open-ssc-session
    install -D -m 0644 ${UNPACKDIR}/open-ssc-kiosk.service ${D}${systemd_system_unitdir}/open-ssc-kiosk.service
    install -D -m 0644 ${UNPACKDIR}/open-ssc-kiosk.pam ${D}${sysconfdir}/pam.d/open-ssc-kiosk
    # The settings people edit live on the FAT boot partition (readable from
    # any computer); this is the template the image starts with.
    install -D -m 0644 ${UNPACKDIR}/open-ssc.env ${D}${datadir}/open-ssc/open-ssc.env
}

# The settings template also goes on the boot partition, as open-ssc.env
# (the image adds it to IMAGE_BOOT_FILES).
do_deploy() {
    install -D -m 0644 ${UNPACKDIR}/open-ssc.env ${DEPLOYDIR}/open-ssc.env
}
addtask deploy after do_install before do_build

SYSTEMD_SERVICE:${PN} = "open-ssc-kiosk.service"
SYSTEMD_AUTO_ENABLE:${PN} = "enable"

# The kiosk runs as an unprivileged user with access to the camera, the GPU
# and the touchscreen.
USERADD_PACKAGES = "${PN}"
GROUPADD_PARAM:${PN} = "-r video; -r input; -r render"
USERADD_PARAM:${PN} = "--system --create-home --home-dir /home/kiosk \
                       --shell /bin/sh --groups video,input,render kiosk"

FILES:${PN} += "${datadir}/open-ssc"

RDEPENDS:${PN} += " \
    cage-0.2 \
    dbus \
    libcamera \
    libpam-runtime \
    xkeyboard-config \
    fontconfig \
    liberation-fonts \
"
