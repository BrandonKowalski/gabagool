package internal

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestImageSuccessClearsFailureOrder(t *testing.T) {
	r := newTestRenderer(t, 8, 8)
	t.Cleanup(ResetImageCache)
	ResetImageCache()
	now := time.Unix(1000, 0)
	restore := SetImageClock(func() time.Time { return now })
	t.Cleanup(restore)

	path := filepath.Join(t.TempDir(), "late.png")
	if LoadImageCached(r, path) != nil {
		t.Fatal("missing file loaded")
	}
	if !slices.Contains(imageFailedOrder, path) {
		t.Fatal("failure not recorded")
	}

	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	now = now.Add(2 * time.Second)
	if LoadImageCached(r, path) == nil {
		t.Fatal("image did not load after the retry window")
	}
	if slices.Contains(imageFailedOrder, path) {
		t.Fatal("path still in the failure order after a successful load")
	}
}
