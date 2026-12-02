package internal

import (
	"sync"

	"github.com/veandco/go-sdl2/img"
	"github.com/veandco/go-sdl2/sdl"
)

var (
	imageCache  = NewTextureCacheWithSize(5)
	imageFailed = map[string]struct{}{}
	imageLoads  int
	imageInit   sync.Once
)

func LoadImageCached(renderer *sdl.Renderer, path string) *sdl.Texture {
	if path == "" {
		return nil
	}
	if _, bad := imageFailed[path]; bad {
		return nil
	}
	if tex := imageCache.Get(path); tex != nil {
		return tex
	}
	imageInit.Do(func() { img.Init(img.INIT_PNG | img.INIT_JPG) })
	imageLoads++
	tex, err := img.LoadTexture(renderer, path)
	if err != nil || tex == nil {
		imageFailed[path] = struct{}{}
		return nil
	}
	imageCache.Set(path, tex)
	return tex
}

func ImageCacheLen() int { return len(imageCache.textures) }

func ImageLoadCount() int { return imageLoads }

func ResetImageCache() {
	imageCache.Destroy()
	imageFailed = map[string]struct{}{}
}
