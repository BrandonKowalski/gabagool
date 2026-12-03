package internal

import (
	"image"
	"image/color"
	"math"
	"unsafe"

	"github.com/srwiley/rasterx"
	"github.com/veandco/go-sdl2/sdl"
)

const shapeCacheCap = 16

type cornerTile struct {
	tex  *sdl.Texture
	size int32
}

type ShapeAtlas struct {
	renderer *sdl.Renderer
	tiles    map[int32]*cornerTile
	order    []int32
	drawer   *Drawer
}

var shapes *ShapeAtlas

func Shapes() *ShapeAtlas {
	return shapes
}

func RasterizeRoundedRect(w, h int, radius float64) *image.Alpha {
	out := image.NewAlpha(image.Rect(0, 0, w, h))
	if radius <= 0 {
		for i := range out.Pix {
			out.Pix[i] = 255
		}
		return out
	}
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, rgba, rgba.Bounds())
	filler := rasterx.NewFiller(w, h, scanner)
	filler.SetColor(color.White)
	rasterx.AddRoundRect(0, 0, float64(w), float64(h), radius, radius, 0, rasterx.RoundGap, filler)
	filler.Draw()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out.Pix[y*out.Stride+x] = rgba.Pix[y*rgba.Stride+x*4+3]
		}
	}
	return out
}

func NewShapeAtlas(r *sdl.Renderer) (*ShapeAtlas, error) {
	a := &ShapeAtlas{renderer: r, tiles: map[int32]*cornerTile{}, drawer: NewDrawer(r)}
	if _, err := a.tile(0); err != nil {
		return nil, err
	}
	return a, nil
}

func quantizeRadius(radius, limit float32) int32 {
	q := int32(math.Round(float64(radius) * 4))
	if lim := int32(math.Floor(float64(limit) * 4)); q > lim {
		q = lim
	}
	return max(q, 0)
}

func (a *ShapeAtlas) tile(key int32) (*cornerTile, error) {
	if t, ok := a.tiles[key]; ok {
		return t, nil
	}
	radius := float64(key) / 4
	c := int(math.Ceil(radius))
	size := 2*c + 3
	mask := RasterizeRoundedRect(size, size, radius)
	pix := make([]byte, size*size*4)
	for i := 0; i < size*size; i++ {
		pix[i*4] = 255
		pix[i*4+1] = 255
		pix[i*4+2] = 255
		pix[i*4+3] = mask.Pix[(i/size)*mask.Stride+i%size]
	}
	prev := sdl.GetHint(sdl.HINT_RENDER_SCALE_QUALITY)
	sdl.SetHint(sdl.HINT_RENDER_SCALE_QUALITY, "1")
	defer sdl.SetHint(sdl.HINT_RENDER_SCALE_QUALITY, prev)
	tex, err := a.renderer.CreateTexture(uint32(sdl.PIXELFORMAT_RGBA32), sdl.TEXTUREACCESS_STATIC, int32(size), int32(size))
	if err != nil {
		return nil, err
	}
	if err := tex.Update(nil, unsafe.Pointer(&pix[0]), size*4); err != nil {
		tex.Destroy()
		return nil, err
	}
	if err := tex.SetBlendMode(sdl.BLENDMODE_BLEND); err != nil {
		tex.Destroy()
		return nil, err
	}
	if len(a.order) >= shapeCacheCap {
		oldest := a.order[0]
		a.order = a.order[1:]
		if t := a.tiles[oldest]; t != nil {
			t.tex.Destroy()
		}
		delete(a.tiles, oldest)
	}
	t := &cornerTile{tex: tex, size: int32(c)}
	a.tiles[key] = t
	a.order = append(a.order, key)
	return t, nil
}

func (a *ShapeAtlas) Destroy() {
	for _, t := range a.tiles {
		t.tex.Destroy()
	}
	a.tiles = map[int32]*cornerTile{}
	a.order = nil
}

func splitSpan(length float32, c int32) (int32, float32, int32) {
	if length >= float32(2*c) {
		return c, float32(c), c
	}
	near := min(c, int32(math.Ceil(float64(length)/2)))
	far := length - float32(near)
	return near, far, min(c, max(int32(math.Round(float64(far))), 0))
}

func (a *ShapeAtlas) DrawRoundedRect(d *Drawer, dst sdl.FRect, radius float32, c sdl.Color) {
	if dst.W <= 0 || dst.H <= 0 || c.A == 0 {
		return
	}
	snapped := RoundFRect(dst)
	if snapped.W <= 0 || snapped.H <= 0 {
		return
	}
	dst = sdl.FRect{X: float32(snapped.X), Y: float32(snapped.Y), W: float32(snapped.W), H: float32(snapped.H)}
	t, err := a.tile(quantizeRadius(radius, min(dst.W, dst.H)/2))
	if err != nil {
		return
	}
	_ = t.tex.SetColorMod(c.R, c.G, c.B)
	_ = t.tex.SetAlphaMod(c.A)
	k := t.size
	mid := k + 1
	far0 := k + 3
	lw, rw, rs := splitSpan(dst.W, k)
	th, bh, bs := splitSpan(dst.H, k)
	lwf, thf := float32(lw), float32(th)
	rx := dst.X + dst.W - rw
	by := dst.Y + dst.H - bh
	mw := dst.W - lwf - rw
	mh := dst.H - thf - bh
	srx := far0 + k - rs
	if k > 0 {
		d.Copy(t.tex, &sdl.Rect{X: 0, Y: 0, W: lw, H: th}, sdl.FRect{X: dst.X, Y: dst.Y, W: lwf, H: thf})
		d.Copy(t.tex, &sdl.Rect{X: srx, Y: 0, W: rs, H: th}, sdl.FRect{X: rx, Y: dst.Y, W: rw, H: thf})
		d.Copy(t.tex, &sdl.Rect{X: 0, Y: far0 + k - bs, W: lw, H: bs}, sdl.FRect{X: dst.X, Y: by, W: lwf, H: bh})
		d.Copy(t.tex, &sdl.Rect{X: srx, Y: far0 + k - bs, W: rs, H: bs}, sdl.FRect{X: rx, Y: by, W: rw, H: bh})
		if mw > 0 {
			d.Copy(t.tex, &sdl.Rect{X: mid, Y: 0, W: 1, H: th}, sdl.FRect{X: dst.X + lwf, Y: dst.Y, W: mw, H: thf})
			d.Copy(t.tex, &sdl.Rect{X: mid, Y: far0 + k - bs, W: 1, H: bs}, sdl.FRect{X: dst.X + lwf, Y: by, W: mw, H: bh})
		}
		if mh > 0 {
			d.Copy(t.tex, &sdl.Rect{X: 0, Y: mid, W: lw, H: 1}, sdl.FRect{X: dst.X, Y: dst.Y + thf, W: lwf, H: mh})
			d.Copy(t.tex, &sdl.Rect{X: srx, Y: mid, W: rs, H: 1}, sdl.FRect{X: rx, Y: dst.Y + thf, W: rw, H: mh})
		}
	}
	if mw > 0 && mh > 0 {
		d.Copy(t.tex, &sdl.Rect{X: mid, Y: mid, W: 1, H: 1}, sdl.FRect{X: dst.X + lwf, Y: dst.Y + thf, W: mw, H: mh})
	}
}

func (a *ShapeAtlas) DrawCircle(d *Drawer, cx, cy, radius float32, c sdl.Color) {
	a.DrawRoundedRect(d, sdl.FRect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2}, radius, c)
}

func FillRounded(d *Drawer, r sdl.FRect, radius float32, c sdl.Color) {
	if atlas := Shapes(); atlas != nil {
		atlas.DrawRoundedRect(d, r, radius, c)
		return
	}
	if r.W <= 0 || r.H <= 0 || c.A == 0 {
		return
	}
	d.FillRect(r, c)
}
