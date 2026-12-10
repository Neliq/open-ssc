SUMMARY = "Open SSC kiosk image for the Raspberry Pi"
DESCRIPTION = "Boots straight into the Open SSC checkout, full screen under \
cage, scanning barcodes and QR codes with the camera module and syncing the \
catalog from the dashboard over the local network."
LICENSE = "MIT"

inherit core-image

# Only what the kiosk needs: no package manager, no SSH, no X server.
IMAGE_FEATURES = ""
IMAGE_INSTALL = " \
    packagegroup-core-boot \
    ${CORE_IMAGE_EXTRA_INSTALL} \
    open-ssc-kiosk \
    open-ssc-network \
    kernel-modules \
    ${MACHINE_EXTRA_RDEPENDS} \
    ${MACHINE_EXTRA_RRECOMMENDS} \
"
IMAGE_LINGUAS = ""

# Boot to the kiosk, not to a login prompt.
SYSTEMD_DEFAULT_TARGET = "graphical.target"

# The settings file people edit sits on the FAT boot partition.
IMAGE_BOOT_FILES:append = " open-ssc.env"
do_image_wic[depends] += "open-ssc-kiosk:do_deploy"

# Room for the kiosk's catalog cache and photos on first boot.
IMAGE_ROOTFS_EXTRA_SPACE = "524288"
