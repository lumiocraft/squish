//go:build windows

package overlay

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

// writeSnapshot saves what the real layered window shows right now, taken from
// the pixel buffer that is handed to Windows. It runs only when the
// LUMIO_SNAPSHOT environment variable names a file (CI uses it to record the
// README picture). The transparent window is placed on a plain dark backdrop.
func writeSnapshot(a *app) error {
	path := os.Getenv("LUMIO_SNAPSHOT")
	if path == "" {
		return nil
	}
	w, h := a.w, a.h
	if len(a.bits) < w*h*4 {
		return fmt.Errorf("snapshot: buffer too small")
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	bg := [3]uint32{24, 26, 38}
	for i := 0; i < w*h; i++ {
		b, g, r, al := uint32(a.bits[i*4]), uint32(a.bits[i*4+1]), uint32(a.bits[i*4+2]), uint32(a.bits[i*4+3])
		// bits are premultiplied BGRA; composite over the backdrop
		img.SetNRGBA(i%w, i/w, color.NRGBA{
			R: uint8(min(255, r+bg[0]*(255-al)/255)),
			G: uint8(min(255, g+bg[1]*(255-al)/255)),
			B: uint8(min(255, b+bg[2]*(255-al)/255)),
			A: 255})
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
