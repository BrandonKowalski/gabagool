package main

import (
	"bytes"
	"fmt"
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

var (
	variantMu    sync.Mutex
	variantPaths = map[int]string{}
)

func variantImage(n int) string {
	variantMu.Lock()
	defer variantMu.Unlock()
	if p, ok := variantPaths[n]; ok {
		return p
	}
	const w, h = 480, 270
	tints := []color.NRGBA{{R: 200, G: 70, B: 70, A: 255}, {R: 70, G: 170, B: 90, A: 255}, {R: 70, G: 110, B: 210, A: 255}, {R: 210, G: 170, B: 60, A: 255}}
	tint := tints[n%len(tints)]
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := tint
			if (x/30+y/30)%2 == 0 {
				c.R, c.G, c.B = c.R/2, c.G/2, c.B/2
			}
			if x >= w/2-20 && x < w/2+20 && y >= h/2-20*(n+1)/2 && y < h/2+20*(n+1)/2 {
				c = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return ""
	}
	p := filepath.Join(os.TempDir(), fmt.Sprintf("gabagool-test-%d.png", n))
	if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
		return ""
	}
	variantPaths[n] = p
	return p
}
