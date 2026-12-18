package gabagool

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"github.com/veandco/go-sdl2/img"
	"github.com/veandco/go-sdl2/sdl"
	"go.uber.org/atomic"
)

type ProcessMessageOptions struct {
	Image               string // Deprecated: Use ImageBytes instead. File path to image (PNG, JPEG, or SVG)
	ImageBytes          []byte // Image data loaded from embedded resources (supports PNG, JPEG, and SVG)
	ImageWidth          int32  // Desired width for rendering (required for SVG, optional for raster images)
	ImageHeight         int32  // Desired height for rendering (required for SVG, optional for raster images)
	ShowThemeBackground bool
	BackgroundColor     sdl.Color
	ShowProgressBar     bool
	Progress            *atomic.Float64
	ProcessInput        bool
	CancelButton        constants.VirtualButton // If set, pressing this button exits with ErrCancelled
	FooterHelpItems     []FooterHelpItem        // Button hints shown in footer
}

// ProcessMessage displays a message while executing a function asynchronously.
// The function is generic and returns the typed result of the function.
//
// Supports displaying images in PNG, JPEG, and SVG formats via ImageBytes or Image (legacy).
// For SVG images, ImageWidth and ImageHeight should be specified for optimal rendering quality.
func ProcessMessage[T any](message string, options ProcessMessageOptions, fn func() (T, error)) (T, error) {
	s := NewProcessScreen(message, options, fn)
	defer s.Close()
	return s.finish(Run(s))
}

// isSVG checks if the data is SVG format
func isSVG(data []byte) bool {
	// Check for SVG header
	return bytes.Contains(data[:min(len(data), 512)], []byte("<svg")) ||
		bytes.Contains(data[:min(len(data), 512)], []byte("<?xml"))
}

// loadImageTexture loads an image (PNG, JPEG, or SVG) from bytes and creates an SDL texture.
// The image is scaled down to the target width/height before creating the GPU texture
// to avoid exhausting VRAM on devices with limited GPU memory.
func loadImageTexture(renderer *sdl.Renderer, imageData []byte, width, height int32) (*sdl.Texture, error) {
	if isSVG(imageData) {
		return loadSVGTexture(renderer, imageData, width, height)
	}
	return loadRasterTexture(renderer, imageData, width, height)
}

// loadRasterTexture loads a raster image (PNG, JPEG, etc.) from bytes.
// It writes the bytes to a temporary file, loads as a CPU-side surface,
// scales the surface down to the target dimensions, then creates the
// GPU texture. This avoids exhausting GPU texture memory on devices
// with limited VRAM (e.g. ARM7).
func loadRasterTexture(renderer *sdl.Renderer, imageData []byte, maxWidth, maxHeight int32) (*sdl.Texture, error) {
	img.Init(img.INIT_PNG | img.INIT_JPG)

	ext := ".png"
	if len(imageData) >= 2 && imageData[0] == 0xFF && imageData[1] == 0xD8 {
		ext = ".jpg"
	}
	tmpFile, err := os.CreateTemp("", "gabagool-img-*"+ext)
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpFile.Write(imageData); err != nil {
		tmpFile.Close()
		return nil, fmt.Errorf("failed to write image to temp file: %w", err)
	}
	tmpFile.Close()

	surface, err := img.Load(tmpPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load surface from temp file: %w", err)
	}
	defer surface.Free()

	// Scale the surface down before creating the GPU texture to avoid
	// exhausting GPU texture memory on devices with limited VRAM (e.g. ARM7).
	textureSurface := surface
	if maxWidth > 0 && maxHeight > 0 {
		imageW, imageH := surface.W, surface.H
		if imageW > maxWidth {
			ratio := float32(maxWidth) / float32(imageW)
			imageW = maxWidth
			imageH = int32(float32(imageH) * ratio)
		}
		if imageH > maxHeight {
			ratio := float32(maxHeight) / float32(imageH)
			imageH = maxHeight
			imageW = int32(float32(imageW) * ratio)
		}
		if imageW < surface.W || imageH < surface.H {
			scaled, err := sdl.CreateRGBSurfaceWithFormat(0, imageW, imageH, 32, surface.Format.Format)
			if err == nil {
				dstRect := sdl.Rect{X: 0, Y: 0, W: imageW, H: imageH}
				if err := surface.BlitScaled(nil, scaled, &dstRect); err == nil {
					textureSurface = scaled
					defer scaled.Free()
				} else {
					scaled.Free()
				}
			}
		}
	}

	texture, err := renderer.CreateTextureFromSurface(textureSurface)
	if err != nil {
		return nil, fmt.Errorf("failed to create texture from surface: %w", err)
	}
	return texture, nil
}

// loadSVGTexture rasterizes an SVG and creates an SDL texture
func loadSVGTexture(renderer *sdl.Renderer, svgData []byte, width, height int32) (*sdl.Texture, error) {
	// Parse SVG
	icon, err := oksvg.ReadIconStream(bytes.NewReader(svgData))
	if err != nil {
		return nil, fmt.Errorf("failed to parse SVG: %w", err)
	}

	// Determine dimensions
	svgWidth := int(icon.ViewBox.W)
	svgHeight := int(icon.ViewBox.H)

	// Use provided dimensions, or default to SVG viewBox
	if width == 0 || height == 0 {
		width = int32(svgWidth)
		height = int32(svgHeight)
	}

	// Create image to render SVG into
	img := image.NewRGBA(image.Rect(0, 0, int(width), int(height)))

	// Create rasterizer
	scanner := rasterx.NewScannerGV(int(width), int(height), img, img.Bounds())
	raster := rasterx.NewDasher(int(width), int(height), scanner)

	// Set the icon to the target size
	icon.SetTarget(0, 0, float64(width), float64(height))

	// Draw SVG
	icon.Draw(raster, 1.0)

	// Convert image.RGBA to PNG bytes
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("failed to encode SVG as PNG: %w", err)
	}

	// Load the PNG as a texture
	return loadRasterTexture(renderer, buf.Bytes(), width, height)
}
