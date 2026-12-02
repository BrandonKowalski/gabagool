package ui

import (
	"math"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

func px(v float32) float32 {
	if v == Unbounded {
		return v
	}
	return float32(math.Round(float64(v)))
}

func spanRect(x0, y0, x1, y1 float32) sdl.FRect {
	x0, y0, x1, y1 = px(x0), px(y0), px(x1), px(y1)
	return sdl.FRect{X: x0, Y: y0, W: max(x1-x0, 0), H: max(y1-y0, 0)}
}

func snapRect(r sdl.FRect) sdl.FRect {
	return spanRect(r.X, r.Y, r.X+r.W, r.Y+r.H)
}

type Insets struct{ Top, Right, Bottom, Left float32 }

type grown struct{ Component }

type grownInteractive struct{ Interactive }

func Grow(c Component) Component {
	if i, ok := c.(Interactive); ok {
		return grownInteractive{i}
	}
	return grown{c}
}

func isGrown(c Component) bool {
	switch c.(type) {
	case grown, grownInteractive:
		return true
	}
	return false
}

type Stack struct {
	horizontal bool
	gap        float32
	children   []Component
}

func Column(gap float32, children ...Component) *Stack {
	return &Stack{gap: gap, children: children}
}

func Row(gap float32, children ...Component) *Stack {
	return &Stack{horizontal: true, gap: gap, children: children}
}

func (s *Stack) Measure(c Constraints) Size {
	var main, cross float32
	for i, ch := range s.children {
		sz := ch.Measure(c)
		if i > 0 {
			main += s.gap
		}
		if s.horizontal {
			main += sz.W
			cross = max(cross, sz.H)
		} else {
			main += sz.H
			cross = max(cross, sz.W)
		}
	}
	if s.horizontal {
		return Size{W: main, H: cross}
	}
	return Size{W: cross, H: main}
}

func (s *Stack) Layout(r sdl.FRect) {
	n := len(s.children)
	if n == 0 {
		return
	}
	r = snapRect(r)
	avail := r.H
	cc := Constraints{MaxW: r.W, MaxH: Unbounded}
	if s.horizontal {
		avail = r.W
		cc = Constraints{MaxW: Unbounded, MaxH: r.H}
	}
	sizes := make([]float32, n)
	used := s.gap * float32(n-1)
	grow := 0
	for i, ch := range s.children {
		if isGrown(ch) {
			grow++
			continue
		}
		sz := ch.Measure(cc)
		if s.horizontal {
			sizes[i] = sz.W
		} else {
			sizes[i] = sz.H
		}
		used += sizes[i]
	}
	if grow > 0 {
		share := max(avail-used, 0) / float32(grow)
		for i, ch := range s.children {
			if isGrown(ch) {
				sizes[i] = share
			}
		}
	}
	pos, limit := r.X, r.X+r.W
	if !s.horizontal {
		pos, limit = r.Y, r.Y+r.H
	}
	for i, ch := range s.children {
		end := pos + sizes[i]
		if i == n-1 && isGrown(ch) {
			end = max(end, limit)
		}
		if s.horizontal {
			ch.Layout(spanRect(pos, r.Y, end, r.Y+r.H))
		} else {
			ch.Layout(spanRect(r.X, pos, r.X+r.W, end))
		}
		pos = end + s.gap
	}
}

func (s *Stack) Update(dt time.Duration) {
	for _, ch := range s.children {
		ch.Update(dt)
	}
}

func (s *Stack) Draw(d *Drawer) {
	for _, ch := range s.children {
		ch.Draw(d)
	}
}

type SplitBox struct {
	left, right   Component
	rightFraction float32
}

func Split(left, right Component, rightFraction float32) *SplitBox {
	return &SplitBox{left: left, right: right, rightFraction: rightFraction}
}

func (s *SplitBox) Measure(c Constraints) Size {
	l := s.left.Measure(c)
	if s.right == nil {
		return l
	}
	r := s.right.Measure(c)
	w := l.W + r.W
	if c.MaxW != Unbounded {
		w = c.MaxW
	}
	return Size{W: w, H: max(l.H, r.H)}
}

func (s *SplitBox) Layout(r sdl.FRect) {
	if s.right == nil {
		s.left.Layout(r)
		return
	}
	r = snapRect(r)
	edge := r.X + r.W - r.W*s.rightFraction
	s.left.Layout(spanRect(r.X, r.Y, edge, r.Y+r.H))
	s.right.Layout(spanRect(edge, r.Y, r.X+r.W, r.Y+r.H))
}

func (s *SplitBox) Update(dt time.Duration) {
	s.left.Update(dt)
	if s.right != nil {
		s.right.Update(dt)
	}
}

func (s *SplitBox) Draw(d *Drawer) {
	s.left.Draw(d)
	if s.right != nil {
		s.right.Draw(d)
	}
}

type InsetBox struct {
	p     Insets
	child Component
}

func Inset(p Insets, child Component) *InsetBox {
	return &InsetBox{p: p, child: child}
}

func shrink(v, by float32) float32 {
	if v == Unbounded {
		return v
	}
	return max(v-by, 0)
}

func (b *InsetBox) Measure(c Constraints) Size {
	hx := b.p.Left + b.p.Right
	hy := b.p.Top + b.p.Bottom
	sz := b.child.Measure(Constraints{MaxW: shrink(c.MaxW, hx), MaxH: shrink(c.MaxH, hy)})
	return Size{W: sz.W + hx, H: sz.H + hy}
}

func (b *InsetBox) Layout(r sdl.FRect) {
	r = snapRect(r)
	x0, y0 := r.X+b.p.Left, r.Y+b.p.Top
	b.child.Layout(spanRect(x0, y0, max(r.X+r.W-b.p.Right, x0), max(r.Y+r.H-b.p.Bottom, y0)))
}

func (b *InsetBox) Update(dt time.Duration) { b.child.Update(dt) }

func (b *InsetBox) Draw(d *Drawer) { b.child.Draw(d) }

type LayerBox struct {
	children []Component
}

func Layers(children ...Component) *LayerBox {
	return &LayerBox{children: children}
}

func (l *LayerBox) Measure(c Constraints) Size {
	var s Size
	for _, ch := range l.children {
		sz := ch.Measure(c)
		s.W = max(s.W, sz.W)
		s.H = max(s.H, sz.H)
	}
	return s
}

func (l *LayerBox) Layout(r sdl.FRect) {
	r = snapRect(r)
	for _, ch := range l.children {
		ch.Layout(r)
	}
}

func (l *LayerBox) Update(dt time.Duration) {
	for _, ch := range l.children {
		ch.Update(dt)
	}
}

func (l *LayerBox) Draw(d *Drawer) {
	for _, ch := range l.children {
		ch.Draw(d)
	}
}
