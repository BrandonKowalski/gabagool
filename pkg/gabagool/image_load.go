package gabagool

import (
	"sync"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
)

type ImageLoadState int

const (
	ImageLoading ImageLoadState = iota
	ImageReady
	ImageFailed
)

const ImageLoadIndicatorDelay = 500 * time.Millisecond

type ImageLoad struct {
	mu       sync.Mutex
	state    ImageLoadState
	progress float64
	path     string
	started  time.Time
}

func NewImageLoad() *ImageLoad {
	return &ImageLoad{started: time.Now()}
}

func (l *ImageLoad) indicatorShown(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state == ImageLoading && now.Sub(l.started) >= ImageLoadIndicatorDelay
}

func (l *ImageLoad) SetProgress(fraction float64) {
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.state == ImageLoading {
		l.progress = fraction
	}
}

func (l *ImageLoad) Ready(path string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.state == ImageLoading {
		l.state = ImageReady
		l.path = path
		l.progress = 1
	}
}

func (l *ImageLoad) Fail() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.state == ImageLoading {
		l.state = ImageFailed
	}
}

func (l *ImageLoad) Snapshot() (ImageLoadState, float64, string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state, l.progress, l.path
}

func NewLoadingImageSection(title, loadingText string, load *ImageLoad, maxWidth, maxHeight int32, alignment constants.TextAlign) Section {
	return Section{
		Type:        SectionTypeImage,
		Title:       title,
		ImageLoad:   load,
		LoadingText: loadingText,
		MaxWidth:    maxWidth,
		MaxHeight:   maxHeight,
		Alignment:   int(alignment),
	}
}
