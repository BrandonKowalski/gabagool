package gabagool

import (
	"errors"
	"math"
	"strings"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/img"
)

type ConfirmationScreen struct {
	Message   *ui.Text
	StatusBar *ui.StatusBar
	Footer    *ui.Footer

	image     *imageView
	confirm   constants.VirtualButton
	cancel    constants.VirtualButton
	gate      pressGate
	now       func() time.Time
	confirmed bool
}

func NewConfirmationScreen(message string, footerHelpItems []FooterHelpItem, options MessageOptions) *ConfirmationScreen {
	text := ui.NewText(message, internal.Fonts.SmallFont, internal.GetTheme().TextColor)
	s := &ConfirmationScreen{
		Message:   text,
		StatusBar: &ui.StatusBar{Options: options.StatusBar},
		Footer: &ui.Footer{
			Items:        footerHelpItems,
			CenterSingle: len(footerHelpItems) == 1,
		},
		confirm: constants.VirtualButtonA,
		cancel:  constants.VirtualButtonB,
		now:     time.Now,
	}
	if options.ConfirmButton != constants.VirtualButtonUnassigned {
		s.confirm = options.ConfirmButton
	}
	if options.CancelButton != constants.VirtualButtonUnassigned {
		s.cancel = options.CancelButton
	}
	window := internal.GetWindow()
	if window == nil {
		return s
	}
	text.MaxWidth = min(float32(math.Floor(float64(0.75*float32(window.GetWidth())))), ui.T().TextMaxWidth)
	if options.ImagePath != "" {
		s.image = loadMessageImage(window, options.ImagePath)
	}
	return s
}

func loadMessageImage(window *internal.Window, path string) *imageView {
	surface, err := img.Load(path)
	if err != nil {
		return nil
	}
	defer surface.Free()
	tex, err := window.Renderer.CreateTextureFromSurface(surface)
	if err != nil {
		return nil
	}
	return &imageView{
		tex:     tex,
		w:       surface.W,
		h:       surface.H,
		maxW:    float32(int32(float64(window.GetWidth()) / 1.75)),
		maxH:    float32(int32(float64(window.GetHeight()) / 1.75)),
		upscale: true,
	}
}

func (s *ConfirmationScreen) Root() ui.Component {
	t := ui.T()
	var group ui.Component = s.Message
	if s.image != nil && strings.TrimSpace(s.Message.Text) == "" {
		group = s.image
	} else if s.image != nil {
		group = ui.Column(t.SpaceXL, s.image, s.Message)
	}
	m := t.ScreenMargin
	content := ui.Column(t.FooterGap,
		ui.Row(0, ui.Grow(spacer{}), s.StatusBar),
		ui.Grow(centered(ui.Unbounded, group)),
		s.Footer,
	)
	return ui.Inset(ui.Insets{Top: m, Right: m, Bottom: m, Left: m}, content)
}

func (s *ConfirmationScreen) Tick(dt time.Duration) Outcome {
	return Outcome{}
}

func (s *ConfirmationScreen) HandleInput(ev ui.Event) Outcome {
	if !s.gate.accept(ev, s.now) {
		return Outcome{}
	}
	switch ev.Button {
	case s.confirm, constants.VirtualButtonStart:
		s.confirmed = true
		return Outcome{Done: true}
	case s.cancel:
		return Outcome{Done: true}
	}
	return Outcome{}
}

func (s *ConfirmationScreen) Result() (*ConfirmationResult, error) {
	if !s.confirmed {
		return nil, ErrCancelled
	}
	return &ConfirmationResult{Confirmed: true}, nil
}

func (s *ConfirmationScreen) finish(err error) (*ConfirmationResult, error) {
	if errors.Is(err, ErrQuit) {
		return nil, ErrCancelled
	}
	if err != nil {
		return nil, err
	}
	return s.Result()
}

func (s *ConfirmationScreen) Close() {
	if s.image != nil {
		s.image.Close()
	}
}
