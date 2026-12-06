package gabagool

import (
	"sync"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
)

func TestImageLoadStartsLoading(t *testing.T) {
	state, progress, path := NewImageLoad().Snapshot()
	if state != ImageLoading || progress != 0 || path != "" {
		t.Fatalf("new load = %v %v %q", state, progress, path)
	}
}

func TestImageLoadProgressClamps(t *testing.T) {
	l := NewImageLoad()
	l.SetProgress(-1)
	if _, p, _ := l.Snapshot(); p != 0 {
		t.Errorf("progress -1 stored as %v", p)
	}
	l.SetProgress(0.4)
	if _, p, _ := l.Snapshot(); p != 0.4 {
		t.Errorf("progress 0.4 stored as %v", p)
	}
	l.SetProgress(3)
	if _, p, _ := l.Snapshot(); p != 1 {
		t.Errorf("progress 3 stored as %v", p)
	}
}

func TestImageLoadReadyKeepsPath(t *testing.T) {
	l := NewImageLoad()
	l.SetProgress(0.2)
	l.Ready("/covers/1.png")
	state, progress, path := l.Snapshot()
	if state != ImageReady || progress != 1 || path != "/covers/1.png" {
		t.Fatalf("ready load = %v %v %q", state, progress, path)
	}
}

func TestImageLoadSettlesOnce(t *testing.T) {
	l := NewImageLoad()
	l.Fail()
	l.Ready("/covers/1.png")
	l.SetProgress(0.5)
	state, progress, path := l.Snapshot()
	if state != ImageFailed || progress != 0 || path != "" {
		t.Fatalf("failed then ready = %v %v %q", state, progress, path)
	}

	r := NewImageLoad()
	r.Ready("/covers/2.png")
	r.Fail()
	r.SetProgress(0.1)
	if state, progress, _ := r.Snapshot(); state != ImageReady || progress != 1 {
		t.Fatalf("ready then failed = %v %v", state, progress)
	}
}

func TestImageLoadIsSafeAcrossGoroutines(t *testing.T) {
	l := NewImageLoad()
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			l.SetProgress(float64(i) / 8)
		}()
		go func() {
			defer wg.Done()
			l.Snapshot()
		}()
	}
	wg.Wait()
	l.Ready("/covers/3.png")
	if state, _, _ := l.Snapshot(); state != ImageReady {
		t.Fatalf("state = %v", state)
	}
}

func TestNewLoadingImageSection(t *testing.T) {
	l := NewImageLoad()
	s := NewLoadingImageSection("Cover", "Downloading", l, 640, 480, constants.TextAlignCenter)
	if s.Type != SectionTypeImage || s.ImageLoad != l || s.Title != "Cover" || s.LoadingText != "Downloading" || s.MaxWidth != 640 || s.MaxHeight != 480 || s.Alignment != int(constants.TextAlignCenter) {
		t.Fatalf("section = %+v", s)
	}
	if len(s.ImagePaths) != 0 {
		t.Fatalf("image paths = %v", s.ImagePaths)
	}
}

func TestImageLoadIndicatorWaitsForDelay(t *testing.T) {
	l := NewImageLoad()
	start := l.started
	if l.indicatorShown(start) {
		t.Error("indicator shown at once")
	}
	if l.indicatorShown(start.Add(ImageLoadIndicatorDelay - time.Millisecond)) {
		t.Error("indicator shown before the delay")
	}
	if !l.indicatorShown(start.Add(ImageLoadIndicatorDelay)) {
		t.Error("indicator hidden after the delay")
	}
	l.Ready("/covers/1.png")
	if l.indicatorShown(start.Add(time.Hour)) {
		t.Error("indicator shown after the image was ready")
	}
}
