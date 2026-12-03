package gabagool

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

func TestToastRectPerPosition(t *testing.T) {
	tk := ui.DefaultTokens()
	for _, size := range [][2]float32{{640, 480}, {1280, 720}} {
		w, h := size[0], size[1]
		boxW, boxH := float32(301), float32(61)
		bottom := toastRect(ToastBottom, w, h, boxW, boxH, tk)
		top := toastRect(ToastTop, w, h, boxW, boxH, tk)
		center := toastRect(ToastCenter, w, h, boxW, boxH, tk)
		for name, r := range map[string]sdl.FRect{"bottom": bottom, "top": top, "center": center} {
			if !isWhole(r) {
				t.Errorf("%vx%v %s rect %+v is not whole", w, h, name, r)
			}
			if d := (w - (r.X*2 + r.W)); d < -1 || d > 1 {
				t.Errorf("%vx%v %s toast off center by %v", w, h, name, d)
			}
		}
		footerTop := h - tk.ScreenMargin - tk.FooterHeight
		if bottom.Y+bottom.H != footerTop-tk.SpaceS {
			t.Errorf("%vx%v bottom edge = %v, want %v", w, h, bottom.Y+bottom.H, footerTop-tk.SpaceS)
		}
		if bottom.Y+bottom.H >= footerTop {
			t.Errorf("%vx%v bottom toast reaches the footer", w, h)
		}
		if top.Y != tk.ScreenMargin+tk.SpaceS {
			t.Errorf("%vx%v top y = %v, want %v", w, h, top.Y, tk.ScreenMargin+tk.SpaceS)
		}
		if d := h - (center.Y*2 + center.H); d < -1 || d > 1 {
			t.Errorf("%vx%v center toast off center by %v", w, h, d)
		}
	}
}

func TestToastSurvivesNestedRun(t *testing.T) {
	useRunWindow(t)
	internal.ClearToasts()
	t.Cleanup(internal.ClearToasts)

	var innerSaw, outerAfter bool
	var pushed sync.WaitGroup
	inner := newProbe(5 * time.Second)
	inner.onTick = func(p *probeScreen) Outcome {
		if _, _, ok := internal.ActiveToast(time.Now()); ok {
			innerSaw = true
			return Outcome{Done: true}
		}
		return Outcome{}
	}
	started := false
	var innerDoneAt time.Time
	outer := newProbe(5 * time.Second)
	outer.onTick = func(p *probeScreen) Outcome {
		if !started {
			started = true
			pushed.Add(1)
			go func() {
				defer pushed.Done()
				time.Sleep(30 * time.Millisecond)
				ShowToast("hello", ToastOptions{Duration: 600 * time.Millisecond})
			}()
			if err := Run(inner); err != nil {
				t.Errorf("inner run: %v", err)
			}
			innerDoneAt = time.Now()
			return Outcome{}
		}
		_, _, ok := internal.ActiveToast(time.Now())
		if time.Since(innerDoneAt) < 300*time.Millisecond {
			if !ok {
				t.Error("toast ended before its time after the inner screen returned")
			}
			outerAfter = outerAfter || ok
			return Outcome{}
		}
		return Outcome{Done: true}
	}
	if err := Run(outer); err != nil {
		t.Fatalf("outer run: %v", err)
	}
	pushed.Wait()
	if !innerSaw {
		t.Error("toast was not active in the inner screen")
	}
	if !outerAfter {
		t.Error("toast was not active in the outer screen")
	}
	time.Sleep(700 * time.Millisecond)
	if _, _, ok := internal.ActiveToast(time.Now()); ok {
		t.Error("toast outlived its duration")
	}
}

func TestToastTextEllipsizesLongMessage(t *testing.T) {
	useTestUI(t)
	font := internal.Fonts.SmallFont
	width := func(s string) int32 {
		w, _, err := font.SizeUTF8(s)
		if err != nil {
			t.Fatal(err)
		}
		return int32(w)
	}
	if got := toastText(font, "Saved", 400); got != "Saved" {
		t.Fatalf("short message became %q", got)
	}
	long := "A toast message that is far too long to fit inside the toast box on this screen"
	got := toastText(font, long, 200)
	if !strings.HasSuffix(got, "…") || len(got) >= len(long) {
		t.Fatalf("long message not ellipsized: %q", got)
	}
	if w := width(got); w > 200 {
		t.Fatalf("ellipsized width %d over 200", w)
	}
}
