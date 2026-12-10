package scanner

import (
	"image"
	"image/color"
)

// eanModules returns the 95 bars (true = black) of a 13-digit EAN.
func eanModules(code string) []bool {
	l := []string{"0001101", "0011001", "0010011", "0111101", "0100011", "0110001", "0101111", "0111011", "0110111", "0001011"}
	parity := []string{"LLLLLL", "LLGLGG", "LLGGLG", "LLGGGL", "LGLLGG", "LGGLLG", "LGGGLL", "LGLGLG", "LGLGGL", "LGGLGL"}
	flip := func(s string) string {
		b := []byte(s)
		for i := range b {
			b[i] = '0' + '1' - b[i]
		}
		return string(b)
	}
	reverse := func(s string) string {
		b := []byte(s)
		for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
			b[i], b[j] = b[j], b[i]
		}
		return string(b)
	}
	d := func(i int) int { return int(code[i] - '0') }
	bits := "101"
	for i := 1; i <= 6; i++ {
		if parity[d(0)][i-1] == 'L' {
			bits += l[d(i)]
		} else {
			bits += reverse(flip(l[d(i)]))
		}
	}
	bits += "01010"
	for i := 7; i <= 12; i++ {
		bits += flip(l[d(i)])
	}
	bits += "101"
	out := make([]bool, len(bits))
	for i, b := range bits {
		out[i] = b == '1'
	}
	return out
}

// eanImage draws code as a barcode on a white background, scale px per bar.
func eanImage(code string, scale int) *image.Gray {
	bars := eanModules(code)
	quiet := 12 * scale
	w, h := len(bars)*scale+2*quiet, 60*scale
	img := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := uint8(255)
			if m := (x - quiet) / scale; x >= quiet && m < len(bars) && bars[m] {
				c = 0
			}
			img.SetGray(x, y, color.Gray{Y: c})
		}
	}
	return img
}
