package scanner

import "os"

// Device is the camera to scan with: OPEN_SSC_CAMERA, or /dev/video0.
func Device() string {
	if d := os.Getenv("OPEN_SSC_CAMERA"); d != "" {
		return d
	}
	return "/dev/video0"
}
