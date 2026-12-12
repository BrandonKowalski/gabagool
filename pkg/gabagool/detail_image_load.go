package gabagool

import (
	"fmt"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type loadingImageView int

const (
	loadingImageHidden loadingImageView = iota
	loadingImageProgress
	loadingImageShown
)

type loadingImageSection struct {
	sec       Section
	opts      DetailScreenOptions
	load      *ImageLoad
	maxW      int32
	maxH      int32
	align     constants.TextAlign
	view      loadingImageView
	laid      loadingImageView
	progress  float64
	text      string
	loads     int
	label     *ui.Label
	bar       *ui.ProgressBar
	barRect   sdl.FRect
	labelRect sdl.FRect
	frame     *sectionFrame
	image     *imageSection
}

func newLoadingImageSection(sec Section, opts DetailScreenOptions, maxW, maxH int32) *loadingImageSection {
	s := &loadingImageSection{
		sec:   sec,
		opts:  opts,
		load:  sec.ImageLoad,
		maxW:  maxW,
		maxH:  maxH,
		align: constants.TextAlign(sec.Alignment),
		label: ui.NewLabel("", internal.Fonts.SmallFont, opts.MetadataColor),
	}
	s.label.Align = constants.TextAlignCenter
	s.bar = &ui.ProgressBar{Value: func() float64 { return s.progress }}
	s.frame = newSectionFrame(sec.Title, opts, &sectionBody{measure: s.measureProgress, layout: s.layoutProgress, draw: s.drawProgress})
	s.sync()
	return s
}

func loadingImageText(loadingText string, progress float64) string {
	text := fmt.Sprintf("%.0f%%", progress*100)
	if loadingText != "" {
		text = loadingText + " " + text
	}
	return text
}

func (s *loadingImageSection) sync() {
	state, progress, path := s.load.Snapshot()
	switch state {
	case ImageLoading:
		s.view = loadingImageHidden
		if time.Since(s.load.started) >= ImageLoadIndicatorDelay {
			s.view = loadingImageProgress
		}
		s.progress = progress
		s.text = loadingImageText(s.sec.LoadingText, progress)
	case ImageReady:
		if s.loads == 0 {
			s.loads++
			if v := loadDetailImage(path, s.maxW, s.maxH); v != nil {
				s.image = newImageSection(s.sec, s.opts, v)
			}
		}
		s.view = loadingImageHidden
		if s.image != nil {
			s.view = loadingImageShown
		}
	default:
		s.view = loadingImageHidden
	}
}

func (s *loadingImageSection) current(v loadingImageView) ui.Component {
	switch v {
	case loadingImageProgress:
		return s.frame
	case loadingImageShown:
		return s.image
	}
	return nil
}

func (s *loadingImageSection) Measure(c ui.Constraints) ui.Size {
	if cur := s.current(s.view); cur != nil {
		return cur.Measure(c)
	}
	return ui.Size{}
}

func (s *loadingImageSection) Layout(r sdl.FRect) {
	s.laid = s.view
	if cur := s.current(s.laid); cur != nil {
		cur.Layout(r)
	}
}

func (s *loadingImageSection) Update(dt time.Duration) {
	if cur := s.current(s.laid); cur != nil {
		cur.Update(dt)
	}
	s.sync()
}

func (s *loadingImageSection) Draw(d *ui.Drawer) {
	if cur := s.current(s.laid); cur != nil {
		cur.Draw(d)
	}
}

func (s *loadingImageSection) Close() {
	if s.image != nil {
		s.image.Close()
	}
}

func (s *loadingImageSection) boxWidth(w float32) float32 {
	if w == ui.Unbounded {
		return float32(s.maxW)
	}
	return min(float32(s.maxW), w)
}

func (s *loadingImageSection) measureProgress(c ui.Constraints) ui.Size {
	t := ui.T()
	labelH := s.label.Measure(ui.Constraints{MaxW: ui.Unbounded, MaxH: ui.Unbounded}).H
	return ui.Size{W: s.boxWidth(c.MaxW), H: labelH + t.SpaceS + t.SpaceM}
}

func (s *loadingImageSection) layoutProgress(r sdl.FRect) {
	t := ui.T()
	boxW := s.boxWidth(r.W)
	x := r.X + round32((r.W-boxW)/2)
	switch s.align {
	case constants.TextAlignLeft:
		x = r.X
	case constants.TextAlignRight:
		x = r.X + r.W - boxW
	}
	s.label.Text = s.text
	label := s.label.Measure(ui.Constraints{MaxW: ui.Unbounded, MaxH: ui.Unbounded})
	labelH := label.H
	labelW := min(max(label.W, boxW), r.W)
	labelX := min(max(x+round32((boxW-labelW)/2), r.X), r.X+r.W-labelW)
	s.labelRect = roundRect(sdl.FRect{X: labelX, Y: r.Y, W: labelW, H: labelH})
	s.label.Layout(s.labelRect)
	barW := round32(boxW * 3 / 4)
	s.barRect = roundRect(sdl.FRect{X: x + round32((boxW-barW)/2), Y: r.Y + labelH + t.SpaceS, W: barW, H: t.SpaceM})
	s.bar.Layout(s.barRect)
}

func (s *loadingImageSection) drawProgress(d *ui.Drawer) {
	s.label.Draw(d)
	s.bar.Draw(d)
}
