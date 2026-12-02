package gabagool

import (
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

type FooterGroup = ui.FooterGroup

const (
	FooterGroupAuto  = ui.FooterGroupAuto
	FooterGroupLeft  = ui.FooterGroupLeft
	FooterGroupRight = ui.FooterGroupRight
)

type FooterHelpItem = ui.FooterHelpItem

func renderFooter(
	renderer *sdl.Renderer,
	font *ttf.Font,
	footerHelpItems []FooterHelpItem,
	bottomPadding int32,
	transparentBackground bool,
	centerSingleItem bool,
) {
	if len(footerHelpItems) == 0 {
		return
	}
	window := internal.GetWindow()
	height := ui.T().FooterHeight
	footer := &ui.Footer{Items: footerHelpItems, Transparent: transparentBackground, CenterSingle: centerSingleItem}
	footer.Layout(sdl.FRect{
		X: float32(bottomPadding),
		Y: float32(window.GetHeight()-bottomPadding) - height*5/6,
		W: float32(window.GetWidth() - 2*bottomPadding),
		H: height,
	})
	footer.Draw(drawerFor(renderer))
}
