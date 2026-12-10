SUMMARY = "Open SSC kiosk networking: DHCP, mDNS and Wi-Fi from the boot partition"
DESCRIPTION = "Brings up Ethernet and Wi-Fi with systemd-networkd, resolves \
.local names with systemd-resolved so the kiosk can find the dashboard by \
name, and joins the Wi-Fi network set in /boot/open-ssc.env."
LICENSE = "MIT"
LIC_FILES_CHKSUM = "file://${COMMON_LICENSE_DIR}/MIT;md5=0835ade698e0bcf8506ecda2f7b4f302"

SRC_URI = " \
    file://20-wired.network \
    file://25-wireless.network \
    file://open-ssc-mdns.conf \
    file://open-ssc-wifi \
    file://open-ssc-wifi.service \
"

inherit systemd allarch

do_install() {
    install -D -m 0644 ${UNPACKDIR}/20-wired.network ${D}${systemd_unitdir}/network/20-wired.network
    install -D -m 0644 ${UNPACKDIR}/25-wireless.network ${D}${systemd_unitdir}/network/25-wireless.network
    install -D -m 0644 ${UNPACKDIR}/open-ssc-mdns.conf ${D}${sysconfdir}/systemd/resolved.conf.d/open-ssc-mdns.conf
    install -D -m 0755 ${UNPACKDIR}/open-ssc-wifi ${D}${sbindir}/open-ssc-wifi
    install -D -m 0644 ${UNPACKDIR}/open-ssc-wifi.service ${D}${systemd_system_unitdir}/open-ssc-wifi.service
}

SYSTEMD_SERVICE:${PN} = "open-ssc-wifi.service"

FILES:${PN} += "${systemd_unitdir}/network"

RDEPENDS:${PN} = " \
    systemd \
    libnss-resolve \
    wpa-supplicant \
    wpa-supplicant-passphrase \
"
