package internal

import (
	"strings"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/veandco/go-sdl2/gfx"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

type TextScrollData struct {
	NeedsScrolling      bool
	ScrollOffset        int32
	TextWidth           int32
	ContainerWidth      int32
	Direction           int
	LastDirectionChange *time.Time
}

// wrapTextToLines splits text into rendered lines, wrapping on word
// boundaries so no line exceeds maxWidth. Explicit newlines are preserved as
// blank lines. It is the shared basis for RenderMultilineText and
// MultilineTextHeight so measurement and rendering always agree.
func wrapTextToLines(text string, font *ttf.Font, maxWidth int32, color sdl.Color) []string {
	normalized := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	paragraphs := strings.Split(normalized, "\n")
	var lines []string

	for _, paragraph := range paragraphs {

		if paragraph == "" {
			lines = append(lines, "")
			continue
		}

		words := strings.Fields(paragraph)
		if len(words) == 0 {
			continue
		}

		currentLine := words[0]

		for _, word := range words[1:] {

			testLine := currentLine + " " + word
			testSurface, err := font.RenderUTF8Blended(testLine, color)
			if err != nil {
				continue
			}

			fits := testSurface.W <= maxWidth
			testSurface.Free()

			if fits {
				currentLine = testLine
			} else {
				lines = append(lines, currentLine)
				currentLine = word
			}
		}

		if currentLine != "" {
			lines = append(lines, currentLine)
		}
	}

	return lines
}

// StackedLayout positions an image above a block of text as a single group
// centered vertically within a window of height winH. gap is the space between
// the image's bottom and the text's top. It returns the image's top Y and the
// text block's vertical center (the startY that RenderMultilineText's
// center alignment expects). If the group is taller than the window the image
// is pinned to the top so it stays on-screen.
func StackedLayout(winH, imgH, textH, gap int32) (imgY, textCenterY int32) {
	blockH := imgH + gap + textH
	top := (winH - blockH) / 2
	if top < 0 {
		top = 0
	}
	return top, top + imgH + gap + textH/2
}

// MultilineTextHeight returns the pixel height RenderMultilineText uses to
// vertically position text with the given font and maxWidth. Callers that
// stack text beneath other content use it to lay the two out without overlap.
func MultilineTextHeight(text string, font *ttf.Font, maxWidth int32) int32 {
	lines := wrapTextToLines(text, font, maxWidth, sdl.Color{R: 255, G: 255, B: 255, A: 255})
	if len(lines) == 0 {
		return 0
	}
	return int32(font.Height()) * int32(len(lines))
}

func RenderMultilineText(renderer *sdl.Renderer, text string, font *ttf.Font, maxWidth int32, x, startY int32, color sdl.Color, alignment ...constants.TextAlign) {

	textAlign := constants.TextAlignCenter
	if len(alignment) > 0 {
		textAlign = alignment[0]
	}

	lines := wrapTextToLines(text, font, maxWidth, color)

	if len(lines) == 0 {
		return
	}

	lineHeight := int32(font.Height())
	totalHeight := lineHeight * int32(len(lines))

	var currentY int32
	if textAlign == constants.TextAlignCenter {

		currentY = startY - totalHeight/2
	} else {

		currentY = startY
	}

	for _, line := range lines {

		if line == "" {
			currentY += lineHeight + 5
			continue
		}

		surface, err := font.RenderUTF8Blended(line, color)
		if err != nil {
			continue
		}

		texture, err := renderer.CreateTextureFromSurface(surface)
		if err == nil {
			rect := &sdl.Rect{
				Y: currentY,
				W: surface.W,
				H: surface.H,
			}

			if textAlign == constants.TextAlignCenter {
				rect.X = x - surface.W/2
			} else {
				rect.X = x
			}

			renderer.Copy(texture, nil, rect)
			texture.Destroy()
		}

		surface.Free()
		currentY += lineHeight + 5
	}
}

func RenderMultilineTextWithCache(
	renderer *sdl.Renderer,
	text string,
	font *ttf.Font,
	maxWidth int32,
	x, y int32,
	color sdl.Color,
	align constants.TextAlign,
	cache *TextureCache) {

	if text == "" {
		return
	}

	_, fontHeight, err := font.SizeUTF8("Aj")
	if err != nil {
		fontHeight = 20
	}

	lineSpacing := int32(float32(fontHeight) * 0.3)
	lineY := y

	normalized := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(normalized, "\n")
	for _, line := range lines {
		if line == "" {
			lineY += int32(fontHeight) + lineSpacing
			continue
		}

		remainingText := line
		for len(remainingText) > 0 {
			width, _, err := font.SizeUTF8(remainingText)
			if err != nil || int32(width) <= maxWidth {
				cacheKey := "line_" + remainingText + "_" + string(color.R) + string(color.G) + string(color.B)
				lineTexture := cache.Get(cacheKey)

				if lineTexture == nil {
					lineSurface, err := font.RenderUTF8Blended(remainingText, color)
					if err == nil {
						lineTexture, err = renderer.CreateTextureFromSurface(lineSurface)
						lineSurface.Free()

						if err == nil {
							cache.Set(cacheKey, lineTexture)
						}
					}
				}

				if lineTexture != nil {
					_, _, lineW, lineH, _ := lineTexture.Query()

					var lineX int32
					switch align {
					case constants.TextAlignCenter:
						lineX = x + (maxWidth-lineW)/2
					case constants.TextAlignRight:
						lineX = x + maxWidth - lineW
					default:
						lineX = x
					}

					lineRect := &sdl.Rect{
						X: lineX,
						Y: lineY,
						W: lineW,
						H: lineH,
					}

					renderer.Copy(lineTexture, nil, lineRect)
				}

				lineY += int32(fontHeight) + lineSpacing
				break
			}

			charsPerLine := WrapBreak(remainingText, int32(width), maxWidth)

			lineText := remainingText[:charsPerLine]
			cacheKey := "line_" + lineText + "_" + string(color.R) + string(color.G) + string(color.B)
			lineTexture := cache.Get(cacheKey)

			if lineTexture == nil {
				lineSurface, err := font.RenderUTF8Blended(lineText, color)
				if err == nil {
					lineTexture, err = renderer.CreateTextureFromSurface(lineSurface)
					lineSurface.Free()

					if err == nil {
						cache.Set(cacheKey, lineTexture)
					}
				}
			}

			if lineTexture != nil {
				_, _, lineW, lineH, _ := lineTexture.Query()

				var lineX int32
				switch align {
				case constants.TextAlignCenter:
					lineX = x + (maxWidth-lineW)/2
				case constants.TextAlignRight:
					lineX = x + maxWidth - lineW
				default:
					lineX = x
				}

				lineRect := &sdl.Rect{
					X: lineX,
					Y: lineY,
					W: lineW,
					H: lineH,
				}

				renderer.Copy(lineTexture, nil, lineRect)
			}

			lineY += int32(fontHeight) + lineSpacing

			if charsPerLine >= len(remainingText) {
				break
			}

			remainingText = remainingText[charsPerLine:]
			remainingText = strings.TrimLeft(remainingText, " ")
		}
	}
}

func DrawRoundedRect(renderer *sdl.Renderer, rect *sdl.Rect, radius int32, color sdl.Color) {
	if radius <= 0 {
		renderer.SetDrawColor(color.R, color.G, color.B, color.A)
		renderer.FillRect(rect)
		return
	}

	if atlas := Shapes(); atlas != nil {
		atlas.DrawRoundedRect(atlas.drawer, sdl.FRect{X: float32(rect.X), Y: float32(rect.Y), W: float32(rect.W), H: float32(rect.H)}, float32(radius), color)
		return
	}

	maxRadius := rect.W / 2
	if rect.H/2 < maxRadius {
		maxRadius = rect.H / 2
	}
	if radius > maxRadius {
		radius = maxRadius
	}

	gfx.RoundedBoxColor(renderer, rect.X, rect.Y, rect.X+rect.W-1, rect.Y+rect.H-1, radius, color)
}

func DrawFilledCircle(renderer *sdl.Renderer, centerX, centerY, radius int32, color sdl.Color) {
	if atlas := Shapes(); atlas != nil {
		atlas.DrawCircle(atlas.drawer, float32(centerX)+0.5, float32(centerY)+0.5, float32(radius)+0.5, color)
		return
	}
	gfx.FilledCircleColor(renderer, centerX, centerY, radius, color)
	gfx.AACircleColor(renderer, centerX, centerY, radius, color)
}

// DrawSmoothScrollbar renders a simple square scrollbar
func DrawSmoothScrollbar(renderer *sdl.Renderer, x, y, width, height int32, color sdl.Color) {
	if width <= 0 || height <= 0 {
		return
	}

	renderer.SetDrawColor(color.R, color.G, color.B, color.A)
	renderer.FillRect(&sdl.Rect{X: x, Y: y, W: width, H: height})
}

// DrawSmoothProgressBar renders a rectangular progress bar
func DrawSmoothProgressBar(renderer *sdl.Renderer, bgRect *sdl.Rect, fillWidth int32, bgColor, fillColor sdl.Color) {
	if bgRect == nil {
		return
	}

	// Draw background rectangle
	renderer.SetDrawColor(bgColor.R, bgColor.G, bgColor.B, bgColor.A)
	renderer.FillRect(bgRect)

	// Draw fill rectangle if there's progress
	if fillWidth > 0 && fillWidth <= bgRect.W {
		fillRect := &sdl.Rect{
			X: bgRect.X,
			Y: bgRect.Y,
			W: Min32(fillWidth, bgRect.W),
			H: bgRect.H,
		}
		renderer.SetDrawColor(fillColor.R, fillColor.G, fillColor.B, fillColor.A)
		renderer.FillRect(fillRect)
	}
}

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func Abs32(x int32) int32 {
	if x < 0 {
		return -x
	}
	return x
}

func Min32(a, b int32) int32 {
	if a < b {
		return a
	}
	return b
}
func Max32(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}

func HexToColor(hex uint32) sdl.Color {
	r := uint8((hex >> 16) & 0xFF)
	g := uint8((hex >> 8) & 0xFF)
	b := uint8(hex & 0xFF)

	return sdl.Color{R: r, G: g, B: b, A: 255}
}
