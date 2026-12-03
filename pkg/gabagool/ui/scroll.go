package ui

import (
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

type Scroll struct {
	Content       Component
	ShowScrollbar bool
	Step          float32

	rect      sdl.FRect
	laidOut   bool
	offset    float32
	target    float32
	contentH  float32
	maxOffset float32
	placedY   float32
}

func scrollGutter() float32 {
	t := T()
	return t.SpaceS + t.SpaceM
}

func (s *Scroll) gutter() float32 {
	if !s.ShowScrollbar {
		return 0
	}
	return scrollGutter()
}

func (s *Scroll) Measure(c Constraints) Size {
	size := Size{W: c.MaxW, H: c.MaxH}
	if c.MaxW != Unbounded && c.MaxH != Unbounded {
		return size
	}
	var inner Size
	if s.Content != nil {
		inner = s.Content.Measure(Constraints{MaxW: shrink(c.MaxW, s.gutter()), MaxH: Unbounded})
	}
	if c.MaxW == Unbounded {
		size.W = px(inner.W + s.gutter())
	}
	if c.MaxH == Unbounded {
		size.H = px(inner.H)
	}
	return size
}

func (s *Scroll) Layout(r sdl.FRect) {
	s.rect = snapRect(r)
	s.laidOut = true
	if s.Content == nil {
		s.contentH, s.maxOffset = 0, 0
		s.clamp()
		return
	}
	sz := s.Content.Measure(Constraints{MaxW: s.contentW(), MaxH: Unbounded})
	s.contentH = ceil32(sz.H)
	s.maxOffset = max(s.contentH-s.rect.H, 0)
	s.clamp()
	s.placeContent()
}

func (s *Scroll) contentW() float32 {
	return max(s.rect.W-s.gutter(), 0)
}

func (s *Scroll) clamp() {
	s.target = min(max(s.target, 0), s.maxOffset)
	s.offset = min(max(s.offset, 0), s.maxOffset)
}

func (s *Scroll) placeContent() {
	s.placedY = s.rect.Y - px(s.offset)
	s.Content.Layout(sdl.FRect{X: s.rect.X, Y: s.placedY, W: s.contentW(), H: s.contentH})
}

func (s *Scroll) Update(dt time.Duration) {
	s.offset = Follow(s.offset, s.target, T().FollowHalfLife, dt)
	if s.Content == nil {
		return
	}
	if s.laidOut && s.rect.Y-px(s.offset) != s.placedY {
		s.placeContent()
	}
	s.Content.Update(dt)
}

func (s *Scroll) Draw(d *Drawer) {
	if s.rect.W <= 0 || s.rect.H <= 0 {
		return
	}
	if s.Content != nil {
		d.PushClip(s.rect)
		s.Content.Draw(d)
		d.PopClip()
	}
	if !s.ShowScrollbar || s.maxOffset <= 0 {
		return
	}
	t := T()
	theme := internal.GetTheme()
	trackW := t.SpaceS
	radius := px(trackW / 2)
	track := sdl.FRect{X: s.rect.X + s.rect.W - trackW, Y: s.rect.Y, W: trackW, H: s.rect.H}
	trackColor := theme.TextColor
	trackColor.A = 40
	fillRounded(d, track, radius, trackColor)
	thumbH := px(min(max(t.RowHeight/2, track.H*s.rect.H/s.contentH), track.H))
	thumbY := track.Y + px((track.H-thumbH)*s.offset/s.maxOffset)
	thumbColor := theme.TextColor
	thumbColor.A = 140
	fillRounded(d, sdl.FRect{X: track.X, Y: thumbY, W: trackW, H: thumbH}, radius, thumbColor)
}

func (s *Scroll) step() float32 {
	if s.Step == 0 {
		return T().RowHeight
	}
	return s.Step
}

func (s *Scroll) HandleInput(ev Event) bool {
	if !ev.Pressed {
		return false
	}
	switch ev.Button {
	case constants.VirtualButtonUp:
		s.move(-s.step())
	case constants.VirtualButtonDown:
		s.move(s.step())
	default:
		return false
	}
	return true
}

func (s *Scroll) move(by float32) {
	s.target = max(s.target+by, 0)
	if s.laidOut {
		s.target = min(s.target, s.maxOffset)
	}
}

func (s *Scroll) ScrollTo(y float32) {
	s.target = y
}

func (s *Scroll) Offset() float32 {
	return s.offset
}

func (s *Scroll) Target() float32 {
	return s.target
}

func (s *Scroll) MaxOffset() float32 {
	return s.maxOffset
}
