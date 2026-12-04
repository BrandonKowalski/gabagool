package internal

import (
	"slices"
	"sync"
	"time"

	"github.com/veandco/go-sdl2/img"
	"github.com/veandco/go-sdl2/sdl"
)

const (
	imageRetryAfter = time.Second
	imageFailedMax  = 16
)

var (
	imageCache       = NewTextureCacheWithSize(5)
	imageFailed      = map[string]time.Time{}
	imageFailedOrder []string
	imageLoads       int
	imageInit        sync.Once
	imageNow         = time.Now
)

func SetImageClock(now func() time.Time) (restore func()) {
	prev := imageNow
	imageNow = now
	return func() { imageNow = prev }
}

func recordImageFailure(path string, at time.Time) {
	if _, ok := imageFailed[path]; !ok {
		if len(imageFailedOrder) >= imageFailedMax {
			delete(imageFailed, imageFailedOrder[0])
			imageFailedOrder = imageFailedOrder[1:]
		}
		imageFailedOrder = append(imageFailedOrder, path)
	}
	imageFailed[path] = at
}

func LoadImageCached(renderer *sdl.Renderer, path string) *sdl.Texture {
	if path == "" {
		return nil
	}
	now := imageNow()
	if at, bad := imageFailed[path]; bad && now.Sub(at) < imageRetryAfter {
		return nil
	}
	if tex := imageCache.Get(path); tex != nil {
		if _, _, _, _, err := tex.Query(); err == nil {
			return tex
		}
		imageCache.Remove(path)
	}
	imageInit.Do(func() { img.Init(img.INIT_PNG | img.INIT_JPG) })
	imageLoads++
	tex, err := img.LoadTexture(renderer, path)
	if err != nil || tex == nil {
		recordImageFailure(path, now)
		return nil
	}
	delete(imageFailed, path)
	imageFailedOrder = slices.DeleteFunc(imageFailedOrder, func(p string) bool { return p == path })
	imageCache.Set(path, tex)
	return tex
}

func ImageCacheLen() int { return len(imageCache.textures) }

func ImageLoadCount() int { return imageLoads }

func ResetImageCache() {
	imageCache.Destroy()
	imageFailed = map[string]time.Time{}
	imageFailedOrder = nil
}
