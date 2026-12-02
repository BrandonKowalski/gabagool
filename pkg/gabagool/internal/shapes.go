package internal

import (
	"image"
	"image/color"
	"unsafe"

	"github.com/srwiley/rasterx"
	"github.com/veandco/go-sdl2/sdl"
)

type ShapeAtlas struct {
	tex    *sdl.Texture
	radius int32
	drawer *Drawer
}

var shapes *ShapeAtlas

func Shapes() *ShapeAtlas {
	return shapes
}

func RasterizeRoundedSquare(size int, radius float64) *image.Alpha {
	rgba := image.NewRGBA(image.Rect(0, 0, size, size))
	scanner := rasterx.NewScannerGV(size, size, rgba, rgba.Bounds())
	filler := rasterx.NewFiller(size, size, scanner)
	filler.SetColor(color.White)
	rasterx.AddRoundRect(0, 0, float64(size), float64(size), radius, radius, 0, rasterx.RoundGap, filler)
	filler.Draw()
	out := image.NewAlpha(rgba.Bounds())
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			out.Pix[y*out.Stride+x] = rgba.Pix[y*rgba.Stride+x*4+3]
		}
	}
	return out
}

func NewShapeAtlas(r *sdl.Renderer, radius int) (*ShapeAtlas, error) {
	size := radius*2 + 2
	mask := RasterizeRoundedSquare(size, float64(radius))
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
	tex, err := r.CreateTexture(uint32(sdl.PIXELFORMAT_RGBA32), sdl.TEXTUREACCESS_STATIC, int32(size), int32(size))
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
	return &ShapeAtlas{tex: tex, radius: int32(radius), drawer: NewDrawer(r)}, nil
}

func (a *ShapeAtlas) Destroy() {
	if a.tex != nil {
		a.tex.Destroy()
		a.tex = nil
	}
}

func (a *ShapeAtlas) DrawRoundedRect(d *Drawer, dst sdl.FRect, radius float32, c sdl.Color) {
	if dst.W <= 0 || dst.H <= 0 || c.A == 0 {
		return
	}
	if limit := min(dst.W, dst.H) / 2; radius > limit {
		radius = limit
	}
	if radius < 0 {
		radius = 0
	}
	_ = a.tex.SetColorMod(c.R, c.G, c.B)
	_ = a.tex.SetAlphaMod(c.A)
	tr := a.radius
	cx := dst.X + radius
	cy := dst.Y + radius
	rx := dst.X + dst.W - radius
	by := dst.Y + dst.H - radius
	mw := dst.W - 2*radius
	mh := dst.H - 2*radius
	if radius > 0 {
		d.Copy(a.tex, &sdl.Rect{X: 0, Y: 0, W: tr, H: tr}, sdl.FRect{X: dst.X, Y: dst.Y, W: radius, H: radius})
		d.Copy(a.tex, &sdl.Rect{X: tr + 2, Y: 0, W: tr, H: tr}, sdl.FRect{X: rx, Y: dst.Y, W: radius, H: radius})
		d.Copy(a.tex, &sdl.Rect{X: 0, Y: tr + 2, W: tr, H: tr}, sdl.FRect{X: dst.X, Y: by, W: radius, H: radius})
		d.Copy(a.tex, &sdl.Rect{X: tr + 2, Y: tr + 2, W: tr, H: tr}, sdl.FRect{X: rx, Y: by, W: radius, H: radius})
		if mw > 0 {
			d.Copy(a.tex, &sdl.Rect{X: tr, Y: 0, W: 2, H: tr}, sdl.FRect{X: cx, Y: dst.Y, W: mw, H: radius})
			d.Copy(a.tex, &sdl.Rect{X: tr, Y: tr + 2, W: 2, H: tr}, sdl.FRect{X: cx, Y: by, W: mw, H: radius})
		}
		if mh > 0 {
			d.Copy(a.tex, &sdl.Rect{X: 0, Y: tr, W: tr, H: 2}, sdl.FRect{X: dst.X, Y: cy, W: radius, H: mh})
			d.Copy(a.tex, &sdl.Rect{X: tr + 2, Y: tr, W: tr, H: 2}, sdl.FRect{X: rx, Y: cy, W: radius, H: mh})
		}
	}
	if mw > 0 && mh > 0 {
		d.Copy(a.tex, &sdl.Rect{X: tr, Y: tr, W: 2, H: 2}, sdl.FRect{X: cx, Y: cy, W: mw, H: mh})
	}
}

func (a *ShapeAtlas) DrawCircle(d *Drawer, cx, cy, radius float32, c sdl.Color) {
	a.DrawRoundedRect(d, sdl.FRect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2}, radius, c)
}
