# Let the firmware find the official camera modules (v1, v2, v3, HQ, GS) and
# DSI touchscreens by itself, and boot without the rainbow splash.
DISABLE_SPLASH = "1"
RPI_EXTRA_CONFIG:append = "\ncamera_auto_detect=1\ndisplay_auto_detect=1\n"
