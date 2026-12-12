package gabagool

import (
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

func pastIndicatorDelay(l *ImageLoad) {
	l.started = time.Now().Add(-ImageLoadIndicatorDelay)
}

func buildLoadingSection(t *testing.T, loadingText string, l *ImageLoad) *loadingImageSection {
	t.Helper()
	sec := NewLoadingImageSection("Cover", loadingText, l, 400, 400, constants.TextAlignCenter)
	s, ok := buildSection(sec, DefaultInfoScreenOptions(), 320, 240).(*loadingImageSection)
	if !ok {
		t.Fatal("loading image section not built")
	}
	t.Cleanup(s.Close)
	return s
}

func drawsNothing(t *testing.T, c ui.Component, r sdl.FRect) bool {
	t.Helper()
	renderer := internal.GetWindow().Renderer
	_ = renderer.SetDrawColor(0, 0, 0, 255)
	_ = renderer.Clear()
	c.Layout(r)
	c.Draw(internal.NewDrawer(renderer))
	area := sdl.Rect{X: int32(r.X), Y: int32(r.Y), W: int32(r.W), H: int32(r.H)}
	pix := make([]byte, 4*area.W*area.H)
	if err := renderer.ReadPixels(&area, uint32(sdl.PIXELFORMAT_ABGR8888), unsafe.Pointer(&pix[0]), int(4*area.W)); err != nil {
		t.Fatalf("no pixel read: %v", err)
	}
	for i := 0; i < len(pix); i += 4 {
		if pix[i] != 0 || pix[i+1] != 0 || pix[i+2] != 0 {
			return false
		}
	}
	return true
}

func TestLoadingImageHiddenBeforeDelay(t *testing.T) {
	useRunWindow(t)
	l := NewImageLoad()
	l.SetProgress(0.4)
	s := buildLoadingSection(t, "Loading", l)
	s.Update(0)
	if h := sectionHeight(s, 600); h != 0 {
		t.Fatalf("height %v before the delay", h)
	}
	if !drawsNothing(t, s, sdl.FRect{X: 20, Y: 10, W: 600, H: 200}) {
		t.Fatal("drew before the delay")
	}
}

func TestLoadingImageShowsProgressAfterDelay(t *testing.T) {
	useRunWindow(t)
	l := NewImageLoad()
	pastIndicatorDelay(l)
	l.SetProgress(0.4)
	s := buildLoadingSection(t, "Loading", l)
	h := sectionHeight(s, 600)
	if h <= 0 {
		t.Fatalf("height %v after the delay", h)
	}
	if s.text != "Loading 40%" {
		t.Fatalf("label %q", s.text)
	}
	if drawsNothing(t, s, sdl.FRect{X: 20, Y: 10, W: 600, H: h}) {
		t.Fatal("progress drew nothing")
	}
	if b := s.barRect; b.W <= 0 || b.H <= 0 || !isWhole(b) {
		t.Fatalf("bar %+v", b)
	}
	l.SetProgress(0.75)
	s.Update(0)
	s.Layout(sdl.FRect{X: 20, Y: 10, W: 600, H: h})
	if s.label.Text != "Loading 75%" {
		t.Fatalf("label after progress %q", s.label.Text)
	}

	bare := NewImageLoad()
	pastIndicatorDelay(bare)
	bare.SetProgress(0.4)
	if got := buildLoadingSection(t, "", bare).text; got != "40%" {
		t.Fatalf("label without loading text %q", got)
	}
}

func TestLoadingImageShowsReadyImage(t *testing.T) {
	useRunWindow(t)
	path := writeTestPNG(t, 800, 400)
	l := NewImageLoad()
	pastIndicatorDelay(l)
	s := buildLoadingSection(t, "Loading", l)
	l.Ready(path)
	s.Update(0)
	plain := buildSection(NewImageSection("Cover", path, 400, 400, constants.TextAlignCenter), DefaultInfoScreenOptions(), 320, 240).(*imageSection)
	defer plain.Close()
	h := sectionHeight(s, 600)
	if want := sectionHeight(plain, 600); h != want {
		t.Fatalf("ready height %v, want %v", h, want)
	}
	s.Layout(sdl.FRect{X: 20, Y: 15, W: 600, H: h})
	r := s.image.view.rect
	if r.W != 400 || r.H != 200 || r.X != 20+100 || !isWhole(r) {
		t.Fatalf("ready image laid out %+v", r)
	}
	s.Draw(internal.NewDrawer(internal.GetWindow().Renderer))
	s.Update(0)
	if s.loads != 1 {
		t.Fatalf("image loaded %d times", s.loads)
	}

	missing := NewImageLoad()
	m := buildLoadingSection(t, "Loading", missing)
	missing.Ready(filepath.Join(t.TempDir(), "none.png"))
	m.Update(0)
	if h := sectionHeight(m, 600); h != 0 {
		t.Fatalf("unreadable image height %v", h)
	}
}

func TestLoadingImageHiddenWhenFailed(t *testing.T) {
	useRunWindow(t)
	l := NewImageLoad()
	pastIndicatorDelay(l)
	s := buildLoadingSection(t, "Loading", l)
	if sectionHeight(s, 600) <= 0 {
		t.Fatal("progress not shown")
	}
	l.Fail()
	s.Update(0)
	if h := sectionHeight(s, 600); h != 0 {
		t.Fatalf("failed height %v", h)
	}
	if !drawsNothing(t, s, sdl.FRect{X: 20, Y: 10, W: 600, H: 200}) {
		t.Fatal("failed section drew")
	}
}

func TestDetailLoadingImagePushesDescriptionDown(t *testing.T) {
	useRunWindow(t)
	path := writeTestPNG(t, 200, 100)
	l := NewImageLoad()
	h := newDetailHarness(t, detailOptions(
		NewInfoSection("Info", []MetadataItem{{Label: "Name", Value: "Game"}}),
		NewLoadingImageSection("Cover", "Loading", l, 0, 0, constants.TextAlignCenter),
		NewDescriptionSection("About", detailLongText()),
	))
	h.frame()
	h.frame()
	info, img, desc := h.s.slots[0].rect, h.s.slots[1].rect, h.s.slots[2].rect
	if img.H != 0 {
		t.Fatalf("hidden image slot %+v", img)
	}
	if want := info.Y + info.H + ui.T().SpaceL; desc.Y != want {
		t.Fatalf("description at %v with the image hidden, want %v", desc.Y, want)
	}
	maxBefore := h.s.scroll.MaxOffset()
	l.Ready(path)
	h.frame()
	h.frame()
	img, after := h.s.slots[1].rect, h.s.slots[2].rect
	if img.H <= 0 || img.Y != info.Y+info.H+ui.T().SpaceL {
		t.Fatalf("ready image slot %+v after info %+v", img, info)
	}
	if after.Y <= desc.Y || after.Y != img.Y+img.H+ui.T().SpaceL || !isWhole(after) {
		t.Fatalf("description moved from %v to %+v", desc.Y, after)
	}
	if got := h.s.scroll.MaxOffset(); got <= maxBefore {
		t.Fatalf("max offset %v, was %v", got, maxBefore)
	}
	tops := h.s.sectionTops()
	if tops[2] != after.Y-h.s.content.rect.Y {
		t.Fatalf("tops %v, description at %v", tops, after.Y)
	}
	h.press(constants.VirtualButtonRight)
	h.press(constants.VirtualButtonRight)
	if got := h.s.scroll.Target(); got != min(tops[2], h.s.scroll.MaxOffset()) {
		t.Fatalf("second Right gave %v, tops %v", got, tops)
	}
}

func TestDetailFailedImageClampsScroll(t *testing.T) {
	useRunWindow(t)
	l := NewImageLoad()
	pastIndicatorDelay(l)
	h := newDetailHarness(t, detailOptions(
		NewDescriptionSection("About", detailLongText()),
		NewLoadingImageSection("Cover", "Loading", l, 0, 0, constants.TextAlignCenter),
	))
	h.frame()
	shownMax := h.s.scroll.MaxOffset()
	if shownMax <= 0 || h.s.slots[1].rect.H <= 0 {
		t.Fatalf("max %v, progress slot %+v", shownMax, h.s.slots[1].rect)
	}
	h.s.scroll.ScrollTo(ui.Unbounded)
	h.frame()
	h.settle()
	l.Fail()
	h.frame()
	h.frame()
	got := h.s.scroll.MaxOffset()
	if got >= shownMax || h.s.slots[1].rect.H != 0 {
		t.Fatalf("max %v after fail, was %v, slot %+v", got, shownMax, h.s.slots[1].rect)
	}
	if h.s.scroll.Target() != got || h.s.scroll.Offset() > got {
		t.Fatalf("target %v offset %v past max %v", h.s.scroll.Target(), h.s.scroll.Offset(), got)
	}
	first := h.s.slots[0].rect
	if tops := h.s.sectionTops(); tops[1] != first.Y+first.H-h.s.content.rect.Y {
		t.Fatalf("hidden top %v, first section %+v", tops[1], first)
	}
}

func TestLoadingImageLabelWiderThanBox(t *testing.T) {
	useRunWindow(t)
	l := NewImageLoad()
	pastIndicatorDelay(l)
	l.SetProgress(0.45)
	for _, align := range []constants.TextAlign{constants.TextAlignLeft, constants.TextAlignCenter, constants.TextAlignRight} {
		sec := NewLoadingImageSection("Cover", "Downloading", l, 40, 40, align)
		s := buildSection(sec, DefaultInfoScreenOptions(), 320, 240).(*loadingImageSection)
		r := sdl.FRect{X: 20, Y: 10, W: 600, H: sectionHeight(s, 600)}
		s.Layout(r)
		textW := s.label.Measure(ui.Constraints{MaxW: ui.Unbounded, MaxH: ui.Unbounded}).W
		if textW <= 40 {
			t.Fatalf("label %q only %v wide", s.label.Text, textW)
		}
		lr, b := s.labelRect, s.barRect
		if lr.W < textW || lr.X < r.X || lr.X+lr.W > r.X+r.W || !isWhole(lr) {
			t.Fatalf("align %d label %+v for text %v in %+v", align, lr, textW, r)
		}
		want := min(max(b.X+b.W/2-lr.W/2, r.X), r.X+r.W-lr.W)
		if d := lr.X - want; d < -1 || d > 1 {
			t.Fatalf("align %d label %+v, want X near %v for bar %+v", align, lr, want, b)
		}
		s.Close()
	}
}
