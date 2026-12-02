package gabagool

import (
	"math"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

// ColorPicker represents a grid-based, color picker UI component
type ColorPicker struct {
	X, Y            int32
	Size            int32
	CellSize        int32
	CellPadding     int32
	GridRows        int32
	GridCols        int32
	SelectedIndex   int
	Visible         bool
	Colors          []sdl.Color
	OnColorSelected func(sdl.Color)
	StatusBar       StatusBarOptions
}

func NewHexColorPicker(window *internal.Window) *ColorPicker {
	// Initialize with 25 bold, highly distinguishable colors
	colors := []sdl.Color{
		// Row 1: Primary colors and variants
		{R: 255, G: 0, B: 0, A: 255},   // Red
		{R: 0, G: 255, B: 0, A: 255},   // Green
		{R: 0, G: 0, B: 255, A: 255},   // Blue
		{R: 255, G: 255, B: 0, A: 255}, // Yellow
		{R: 255, G: 0, B: 255, A: 255}, // Magenta

		// Row 2: Secondary colors and variants
		{R: 0, G: 255, B: 255, A: 255}, // Cyan
		{R: 255, G: 128, B: 0, A: 255}, // Orange
		{R: 128, G: 0, B: 255, A: 255}, // Purple
		{R: 0, G: 128, B: 0, A: 255},   // Dark Green
		{R: 128, G: 0, B: 0, A: 255},   // Maroon

		// Row 3: Tertiary colors
		{R: 0, G: 0, B: 128, A: 255},     // Navy
		{R: 0, G: 128, B: 128, A: 255},   // Teal
		{R: 128, G: 128, B: 0, A: 255},   // Olive
		{R: 128, G: 0, B: 128, A: 255},   // Purple
		{R: 255, G: 128, B: 128, A: 255}, // Pink

		// Row 4: Bright variants
		{R: 255, G: 192, B: 0, A: 255},   // Gold
		{R: 128, G: 255, B: 0, A: 255},   // Lime
		{R: 0, G: 128, B: 255, A: 255},   // Sky Blue
		{R: 255, G: 0, B: 128, A: 255},   // Rose
		{R: 128, G: 255, B: 255, A: 255}, // Light Cyan

		// Row 5: Grayscale + special colors
		{R: 255, G: 255, B: 255, A: 255}, // White
		{R: 192, G: 192, B: 192, A: 255}, // Silver
		{R: 128, G: 128, B: 128, A: 255}, // Gray
		{R: 64, G: 64, B: 64, A: 255},    // Dark Gray
		{R: 0, G: 0, B: 0, A: 255},       // Black
	}

	p := &ColorPicker{
		CellPadding:   int32(ui.T().SpaceXS),
		GridRows:      5,
		GridCols:      5,
		SelectedIndex: 0,
		Visible:       true,
		Colors:        colors,
		StatusBar:     DefaultStatusBarOptions(),
	}
	if window != nil {
		p.Layout(sdl.FRect{W: float32(window.GetWidth()), H: float32(window.GetHeight())})
	}
	return p
}

func (h *ColorPicker) Measure(c ui.Constraints) ui.Size { return ui.Size{} }

func (h *ColorPicker) Layout(r sdl.FRect) {
	h.Size = int32(math.Round(0.8 * float64(min(r.W, r.H))))
	h.CellSize = h.Size / (max(h.GridRows, h.GridCols) + 1)
	h.X = int32(math.Round(float64(r.X + r.W/2)))
	h.Y = int32(math.Round(float64(r.Y + r.H/2)))
}

func (h *ColorPicker) Update(dt time.Duration) {}

func pickerRect(x, y, w, h int32) sdl.FRect {
	return sdl.FRect{X: float32(x), Y: float32(y), W: float32(w), H: float32(h)}
}

func (h *ColorPicker) Draw(d *ui.Drawer) {
	if !h.Visible || h.GridCols <= 0 {
		return
	}
	step := h.CellSize + h.CellPadding
	startX := h.X - (h.GridCols*step)/2
	startY := h.Y - (h.GridRows*step)/2

	bgX, bgY := startX-h.CellPadding, startY-h.CellPadding
	bgW, bgH := h.GridCols*step+h.CellPadding, h.GridRows*step+h.CellPadding
	d.FillRect(pickerRect(bgX, bgY, bgW, bgH), sdl.Color{R: 255, G: 255, B: 255, A: 255})

	accent := internal.GetTheme().AccentColor
	bx, by, bw, bh := bgX-2, bgY-2, bgW+4, bgH+4
	d.FillRect(pickerRect(bx, by, bw, 1), accent)
	d.FillRect(pickerRect(bx, by+bh-1, bw, 1), accent)
	d.FillRect(pickerRect(bx, by, 1, bh), accent)
	d.FillRect(pickerRect(bx+bw-1, by, 1, bh), accent)

	for i, color := range h.Colors {
		if i >= int(h.GridRows*h.GridCols) {
			break
		}
		cellX := startX + int32(i)%h.GridCols*step
		cellY := startY + int32(i)/h.GridCols*step
		if i == h.SelectedIndex {
			d.FillRect(pickerRect(cellX-3, cellY-3, h.CellSize+6, h.CellSize+6), sdl.Color{A: 255})
		}
		d.FillRect(pickerRect(cellX, cellY, h.CellSize, h.CellSize), color)
	}
}

func (h *ColorPicker) HandleInput(ev ui.Event) bool {
	if !ev.Pressed || ev.Repeat || len(h.Colors) == 0 || h.GridCols <= 0 {
		return false
	}
	n, cols := len(h.Colors), int(h.GridCols)
	switch ev.Button {
	case constants.VirtualButtonRight:
		h.SelectedIndex = (h.SelectedIndex + 1) % n
	case constants.VirtualButtonLeft:
		h.SelectedIndex = (h.SelectedIndex - 1 + n) % n
	case constants.VirtualButtonUp:
		if h.SelectedIndex >= cols {
			h.SelectedIndex -= cols
		} else {
			h.SelectedIndex = min((n-1)/cols*cols+h.SelectedIndex, n-1)
		}
	case constants.VirtualButtonDown:
		if h.SelectedIndex+cols < n {
			h.SelectedIndex += cols
		} else {
			h.SelectedIndex %= cols
		}
	default:
		return false
	}
	return true
}

func (h *ColorPicker) getSelectedColor() sdl.Color {
	if h.SelectedIndex >= 0 && h.SelectedIndex < len(h.Colors) {
		return h.Colors[h.SelectedIndex]
	}
	return sdl.Color{R: 255, G: 255, B: 255, A: 255}
}

func (h *ColorPicker) selectColor(c sdl.Color) {
	h.SelectedIndex = 0
	for i, pc := range h.Colors {
		if pc.R == c.R && pc.G == c.G && pc.B == c.B {
			h.SelectedIndex = i
			return
		}
	}
}
