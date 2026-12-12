package gabagool

import (
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type helpOverlay struct {
	Title       string
	Lines       []string
	ExitText    string
	ShowingHelp bool

	scroller   *ui.Scroll
	lines      ui.Component
	title      *ui.Label
	exit       *ui.Label
	background *helpBackground
	root       ui.Component
}

func newHelpOverlay(title string, lines []string, exitText string) *helpOverlay {
	if title == "" {
		title = "Help"
	}
	theme := internal.GetTheme()
	exitColor := theme.TextColor
	exitColor.A = 150
	texts := make([]ui.Component, len(lines))
	for i, line := range lines {
		if line == "" {
			line = " "
		}
		texts[i] = &ui.Text{Text: line, Font: internal.Fonts.SmallFont, Color: theme.TextColor, Align: constants.TextAlignLeft}
	}
	h := &helpOverlay{
		Title:      title,
		Lines:      lines,
		ExitText:   exitText,
		lines:      ui.Column(0, texts...),
		title:      ui.NewLabel(title, internal.Fonts.MediumFont, theme.TextColor),
		exit:       ui.NewLabel(exitText, internal.Fonts.SmallFont, exitColor),
		background: &helpBackground{},
	}
	h.exit.Align = constants.TextAlignCenter
	h.scroller = &ui.Scroll{Content: h.lines, ShowScrollbar: true}
	return h
}

func (h *helpOverlay) show(on bool) {
	h.ShowingHelp = on
	if on {
		*h.scroller = ui.Scroll{Content: h.lines, ShowScrollbar: true}
	}
}

func (h *helpOverlay) scroll(direction int) {
	if !h.ShowingHelp {
		return
	}
	button := constants.VirtualButtonDown
	if direction < 0 {
		button = constants.VirtualButtonUp
	}
	h.scroller.HandleInput(ui.Event{Button: button, Pressed: true})
}

func (h *helpOverlay) Measure(c ui.Constraints) ui.Size {
	return ui.Size{}
}

func (h *helpOverlay) Layout(r sdl.FRect) {
	t := ui.T()
	m := t.ScreenMargin
	h.root = ui.Layers(
		h.background,
		ui.Inset(ui.Insets{Top: m, Right: m, Bottom: m, Left: m},
			ui.Column(t.SpaceM, h.title, ui.Grow(h.scroller), h.exit),
		),
	)
	h.root.Layout(r)
}

func (h *helpOverlay) Update(dt time.Duration) {
	if h.root != nil {
		h.root.Update(dt)
	}
}

func (h *helpOverlay) Draw(d *ui.Drawer) {
	if !h.ShowingHelp || h.root == nil {
		return
	}
	h.root.Draw(d)
}

type helpBackground struct {
	rect sdl.FRect
}

func (b *helpBackground) Measure(c ui.Constraints) ui.Size { return ui.Size{} }

func (b *helpBackground) Layout(r sdl.FRect) { b.rect = r }

func (b *helpBackground) Update(dt time.Duration) {}

func (b *helpBackground) Draw(d *ui.Drawer) {
	d.FillRect(b.rect, sdl.Color{A: 255})
}
