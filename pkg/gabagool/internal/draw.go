package internal

import (
	"fmt"
	"math"

	"github.com/veandco/go-sdl2/sdl"
)

var (
	floatFallbackLogged bool
	logFloatFallback    = func(err error) {
		GetInternalLogger().Warn("Float rendering failed, falling back to integer drawing", "error", err)
	}
)

type Drawer struct {
	renderer  *sdl.Renderer
	floatOK   bool
	clips     []sdl.Rect
	copyF     func(*sdl.Texture, *sdl.Rect, *sdl.FRect) error
	fillRectF func(*sdl.FRect) error
}

func NewDrawer(r *sdl.Renderer) *Drawer {
	return &Drawer{
		renderer:  r,
		floatOK:   linkedAtLeast(2, 0, 10),
		copyF:     r.CopyF,
		fillRectF: r.FillRectF,
	}
}

func RendererOf(d *Drawer) *sdl.Renderer {
	return d.renderer
}

func RoundFRect(r sdl.FRect) sdl.Rect {
	x := int32(math.Round(float64(r.X)))
	y := int32(math.Round(float64(r.Y)))
	right := int32(math.Round(float64(r.X + r.W)))
	bottom := int32(math.Round(float64(r.Y + r.H)))
	return sdl.Rect{X: x, Y: y, W: right - x, H: bottom - y}
}

func (d *Drawer) clipEmpty() bool {
	if len(d.clips) == 0 {
		return false
	}
	top := d.clips[len(d.clips)-1]
	return top.W <= 0 || top.H <= 0
}

func (d *Drawer) Copy(tex *sdl.Texture, src *sdl.Rect, dst sdl.FRect) {
	if d.clipEmpty() {
		return
	}
	if unscaled(tex, src, dst) {
		dst.X = float32(math.Round(float64(dst.X)))
		dst.Y = float32(math.Round(float64(dst.Y)))
	}
	if d.floatOK {
		err := d.copyF(tex, src, &dst)
		if err == nil {
			return
		}
		d.disableFloat(err)
	}
	rect := RoundFRect(dst)
	_ = d.renderer.Copy(tex, src, &rect)
}

func unscaled(tex *sdl.Texture, src *sdl.Rect, dst sdl.FRect) bool {
	var w, h int32
	if src != nil {
		w, h = src.W, src.H
	} else {
		_, _, tw, th, err := tex.Query()
		if err != nil {
			return false
		}
		w, h = tw, th
	}
	return dst.W == float32(w) && dst.H == float32(h)
}

func (d *Drawer) FillRect(dst sdl.FRect, c sdl.Color) {
	if d.clipEmpty() {
		return
	}
	_ = d.renderer.SetDrawColor(c.R, c.G, c.B, c.A)
	if d.floatOK {
		err := d.fillRectF(&dst)
		if err == nil {
			return
		}
		d.disableFloat(err)
	}
	rect := RoundFRect(dst)
	_ = d.renderer.FillRect(&rect)
}

func (d *Drawer) disableFloat(err error) {
	d.floatOK = false
	if !floatFallbackLogged {
		floatFallbackLogged = true
		logFloatFallback(err)
	}
}

func (d *Drawer) PushClip(r sdl.FRect) {
	left := int32(math.Floor(float64(r.X)))
	top := int32(math.Floor(float64(r.Y)))
	right := int32(math.Ceil(float64(r.X + r.W)))
	bottom := int32(math.Ceil(float64(r.Y + r.H)))
	next := sdl.Rect{X: left, Y: top, W: right - left, H: bottom - top}
	if len(d.clips) > 0 {
		cur := d.clips[len(d.clips)-1]
		if cur.W <= 0 || cur.H <= 0 {
			next = sdl.Rect{}
		} else if inter, ok := next.Intersect(&cur); ok {
			next = inter
		} else {
			next = sdl.Rect{}
		}
	}
	if next.W < 0 || next.H < 0 {
		next = sdl.Rect{}
	}
	d.clips = append(d.clips, next)
	if next.W > 0 && next.H > 0 {
		_ = d.renderer.SetClipRect(&next)
	}
}

func (d *Drawer) PopClip() {
	if len(d.clips) == 0 {
		return
	}
	d.clips = d.clips[:len(d.clips)-1]
	if len(d.clips) == 0 {
		_ = d.renderer.SetClipRect(nil)
		return
	}
	top := d.clips[len(d.clips)-1]
	if top.W > 0 && top.H > 0 {
		_ = d.renderer.SetClipRect(&top)
	}
}

func LogSDLInfo(r *sdl.Renderer) {
	var linked sdl.Version
	compiled := sdl.Version{Major: sdl.MAJOR_VERSION, Minor: sdl.MINOR_VERSION, Patch: sdl.PATCHLEVEL}
	sdl.GetVersion(&linked)
	name := ""
	vsync := false
	if r != nil {
		if info, err := r.GetInfo(); err == nil {
			name = info.Name
			vsync = info.Flags&sdl.RENDERER_PRESENTVSYNC != 0
		}
	}
	GetInternalLogger().Info("SDL info",
		"sdl_compiled", versionString(compiled),
		"sdl_linked", versionString(linked),
		"renderer", name,
		"vsync", vsync,
	)
}

func versionString(v sdl.Version) string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

func linkedAtLeast(major, minor, patch int) bool {
	var v sdl.Version
	sdl.GetVersion(&v)
	return sdl.VERSIONNUM(int(v.Major), int(v.Minor), int(v.Patch)) >= sdl.VERSIONNUM(major, minor, patch)
}
