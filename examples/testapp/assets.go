package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sync"
)

var (
	assetOnce  sync.Once
	assetPath  string
	assetBytes []byte
)

func testImage() (string, []byte) {
	assetOnce.Do(func() {
		const w, h = 320, 200
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				c := color.NRGBA{R: uint8(x * 255 / w), G: uint8(y * 255 / h), B: 160, A: 255}
				if (x/40+y/40)%2 == 0 {
					c.B = 60
				}
				img.Set(x, y, c)
			}
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return
		}
		assetBytes = buf.Bytes()
		p := filepath.Join(os.TempDir(), "gabagool-test.png")
		if err := os.WriteFile(p, assetBytes, 0o644); err == nil {
			assetPath = p
		}
	})
	return assetPath, assetBytes
}
