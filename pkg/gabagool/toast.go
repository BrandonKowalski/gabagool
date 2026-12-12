package gabagool

import (
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

type ToastPosition = internal.ToastPosition

const (
	ToastBottom = internal.ToastBottom
	ToastTop    = internal.ToastTop
	ToastCenter = internal.ToastCenter
)

const DefaultToastDuration = internal.DefaultToastDuration

type ToastOptions = internal.ToastOptions

func ShowToast(message string, opts ToastOptions) {
	internal.ShowToast(message, opts)
}

func ClearToasts() {
	internal.ClearToasts()
}

func toastRect(pos ToastPosition, screenW, screenH, boxW, boxH float32, t ui.Tokens) sdl.FRect {
	x := float32(int32((screenW - boxW) / 2))
	var y float32
	switch pos {
	case ToastTop:
		y = t.ScreenMargin + t.SpaceS
	case ToastCenter:
		y = float32(int32((screenH - boxH) / 2))
	default:
		y = screenH - t.ScreenMargin - t.FooterHeight - t.SpaceS - boxH
	}
	return sdl.FRect{X: x, Y: y, W: boxW, H: boxH}
}

func toastText(font *ttf.Font, message string, maxW float32) string {
	return internal.Ellipsize(message, int32(maxW), func(s string) int32 {
		w, _, err := font.SizeUTF8(s)
		if err != nil {
			return int32(maxW) + 1
		}
		return int32(w)
	})
}

func drawToast(d *ui.Drawer, renderer *sdl.Renderer, screenW, screenH int32) {
	message, opts, ok := internal.ActiveToast(time.Now())
	if !ok {
		return
	}
	t := ui.T()
	padX := t.PillPaddingX + t.SpaceS
	padY := t.SpaceM + round32(t.SpaceXS/2)
	maxTextW := float32(screenW) - 2*(t.ScreenMargin+t.SpaceL) - 2*padX
	if maxTextW <= 0 {
		return
	}
	font := internal.Fonts.SmallFont
	if font == nil {
		return
	}
	message = toastText(font, message, maxTextW)
	if message == "" {
		return
	}
	theme := internal.GetTheme()
	tex, textW, textH := internal.RenderTextCached(renderer, font, message, theme.HighlightedTextColor)
	if tex == nil {
		return
	}
	shownW := min(float32(textW), maxTextW)
	box := toastRect(opts.Position, float32(screenW), float32(screenH), shownW+2*padX, float32(textH)+2*padY, t)
	internal.FillRounded(d, box, box.H/2, theme.HighlightColor)
	src := sdl.Rect{W: int32(shownW), H: textH}
	d.Copy(tex, &src, sdl.FRect{X: box.X + padX, Y: box.Y + padY, W: shownW, H: float32(textH)})
}
