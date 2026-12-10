package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"image"
	_ "image/png" // registers the PNG decoder
	"os"
	"path/filepath"

	_ "golang.org/x/image/webp" // registers the WebP decoder

	"openssc/catalog"
)

func photoError(msg string) error { return &catalog.ValidationError{Field: "image", Message: msg} }

// photoExt identifies PNG and WebP by their magic bytes.
func photoExt(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return ".png"
	case len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return ".webp"
	}
	return ""
}

// hasTransparency reports whether any pixel is not fully opaque.
func hasTransparency(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a < 0xffff {
				return true
			}
		}
	}
	return false
}

// PutPhoto checks a product photo and stores it under a name derived from
// its content, so a changed photo always gets a new path and kiosks never
// show a stale cached copy. It returns the photo's Image path.
func (s *Store) PutPhoto(data []byte) (string, error) {
	if len(data) > catalog.MaxPhotoBytes {
		return "", photoError("Use a photo under 5 MB")
	}
	ext := photoExt(data)
	if ext == "" {
		return "", photoError("Use a PNG or WebP photo")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", photoError("This photo could not be read")
	}
	if !hasTransparency(img) {
		return "", photoError("Use a cut-out photo with a transparent background")
	}
	sum := sha256.Sum256(data)
	name := hex.EncodeToString(sum[:8]) + ext
	path := filepath.Join(s.photoDir, name)
	if _, err := os.Stat(path); err == nil {
		return catalog.MediaPrefix + name, nil
	}
	tmp, err := os.CreateTemp(s.photoDir, ".upload-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", err
	}
	return catalog.MediaPrefix + name, nil
}

// PhotoDir is the folder photos are stored in, served under MediaPrefix.
func (s *Store) PhotoDir() string { return s.photoDir }
