package gabagool

import (
	"errors"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type processHarness struct {
	s       *ProcessScreen[int]
	now     time.Time
	started chan struct{}
	release chan processReply
}

type processReply struct {
	value int
	err   error
}

func newProcessHarness(t *testing.T, opts ProcessMessageOptions) *processHarness {
	t.Helper()
	useTestUI(t)
	h := &processHarness{
		now:     time.Unix(1000, 0),
		started: make(chan struct{}),
		release: make(chan processReply),
	}
	h.s = NewProcessScreen("Working", opts, func() (int, error) {
		close(h.started)
		r := <-h.release
		return r.value, r.err
	})
	h.s.now = func() time.Time { return h.now }
	t.Cleanup(h.s.Close)
	return h
}

func (h *processHarness) hasStarted() bool {
	select {
	case <-h.started:
		return true
	default:
		return false
	}
}

func (h *processHarness) waitStarted(t *testing.T) {
	t.Helper()
	select {
	case <-h.started:
	case <-time.After(2 * time.Second):
		t.Fatal("fn did not start")
	}
}

func (h *processHarness) startFn(t *testing.T) {
	t.Helper()
	h.s.Tick(0)
	h.s.Tick(0)
	h.waitStarted(t)
}

func (h *processHarness) awaitResult(t *testing.T) Outcome {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !h.s.finished {
		if time.Now().After(deadline) {
			t.Fatal("fn result never arrived")
		}
		if o := h.s.Tick(0); o.Done || o.Err != nil {
			return o
		}
		time.Sleep(time.Millisecond)
	}
	return Outcome{}
}

func TestProcessStartsAfterFirstFrame(t *testing.T) {
	h := newProcessHarness(t, ProcessMessageOptions{})
	if o := h.s.Tick(0); o.Done || o.Err != nil {
		t.Fatalf("first tick %+v", o)
	}
	time.Sleep(10 * time.Millisecond)
	if h.hasStarted() {
		t.Fatal("fn started before the first frame")
	}
	if o := h.s.Tick(0); o.Done || o.Err != nil {
		t.Fatalf("second tick %+v", o)
	}
	h.waitStarted(t)
	h.release <- processReply{}
}

func TestProcessEndsAfter350ms(t *testing.T) {
	errX := errors.New("x")
	tests := []struct {
		name  string
		reply processReply
	}{
		{"value", processReply{value: 7}},
		{"error", processReply{err: errX}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newProcessHarness(t, ProcessMessageOptions{})
			h.startFn(t)
			t0 := h.now
			h.release <- tc.reply
			if o := h.awaitResult(t); o.Done || o.Err != nil {
				t.Fatalf("ended on arrival %+v", o)
			}
			h.now = t0.Add(350 * time.Millisecond)
			if o := h.s.Tick(0); o.Done || o.Err != nil {
				t.Fatalf("ended at 350ms %+v", o)
			}
			h.now = t0.Add(351 * time.Millisecond)
			if o := h.s.Tick(0); !o.Done || o.Err != nil {
				t.Fatalf("not done at 351ms %+v", o)
			}
			v, err := h.s.Result()
			if v != tc.reply.value || err != tc.reply.err {
				t.Fatalf("result %v, %v", v, err)
			}
		})
	}
}

func TestProcessLingersWhenResultReadEarly(t *testing.T) {
	h := newProcessHarness(t, ProcessMessageOptions{})
	h.startFn(t)
	t0 := h.now
	h.release <- processReply{value: 7}
	deadline := time.Now().Add(2 * time.Second)
	for {
		if v, _ := h.s.Result(); v == 7 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("fn result never arrived")
		}
		time.Sleep(time.Millisecond)
	}
	h.now = t0.Add(350 * time.Millisecond)
	if o := h.s.Tick(0); o.Done || o.Err != nil {
		t.Fatalf("ended at 350ms %+v", o)
	}
	h.now = t0.Add(351 * time.Millisecond)
	if o := h.s.Tick(0); !o.Done || o.Err != nil {
		t.Fatalf("not done at 351ms %+v", o)
	}
}

func TestProcessCancel(t *testing.T) {
	h := newProcessHarness(t, ProcessMessageOptions{CancelButton: constants.VirtualButtonB})
	h.startFn(t)
	if o := h.s.HandleInput(ui.Event{Button: constants.VirtualButtonB, Pressed: true, Repeat: true}); o.Done || o.Err != nil {
		t.Fatalf("repeat of B %+v", o)
	}
	if o := h.s.HandleInput(ui.Event{Button: constants.VirtualButtonA, Pressed: true}); o.Done || o.Err != nil {
		t.Fatalf("A %+v", o)
	}
	h.now = h.now.Add(constants.DefaultInputDelay)
	o := h.s.HandleInput(ui.Event{Button: constants.VirtualButtonB, Pressed: true})
	if o != (Outcome{Err: ErrCancelled}) {
		t.Fatalf("B %+v", o)
	}
	if o := h.s.HandleInput(ui.Event{Button: constants.VirtualButtonB, Pressed: true, Repeat: true}); o.Done || o.Err != nil {
		t.Fatalf("repeat of B after cancel %+v", o)
	}
	v, err := h.s.finish(o.Err)
	if v != 0 || !errors.Is(err, ErrCancelled) {
		t.Fatalf("finish %v, %v", v, err)
	}
	h.s.Close()
	sent := make(chan struct{})
	go func() {
		h.release <- processReply{value: 5}
		close(sent)
	}()
	select {
	case <-sent:
	case <-time.After(2 * time.Second):
		t.Fatal("unblocking fn blocked")
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		if v, _ := h.s.Result(); v == 5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("fn result never arrived after cancel")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestProcessCancelDebounce(t *testing.T) {
	h := newProcessHarness(t, ProcessMessageOptions{CancelButton: constants.VirtualButtonB})
	t0 := h.now
	h.s.HandleInput(ui.Event{Button: constants.VirtualButtonX, Pressed: true})
	h.now = t0.Add(constants.DefaultInputDelay / 2)
	if o := h.s.HandleInput(ui.Event{Button: constants.VirtualButtonB, Pressed: true}); o.Err != nil {
		t.Fatalf("B inside the debounce %+v", o)
	}
	h.now = t0.Add(constants.DefaultInputDelay)
	if o := h.s.HandleInput(ui.Event{Button: constants.VirtualButtonB, Pressed: true}); !errors.Is(o.Err, ErrCancelled) {
		t.Fatalf("B after the debounce %+v", o)
	}
}

func TestProcessIgnoresInputWithoutCancelButton(t *testing.T) {
	h := newProcessHarness(t, ProcessMessageOptions{ProcessInput: true})
	for _, b := range []constants.VirtualButton{constants.VirtualButtonA, constants.VirtualButtonB, constants.VirtualButtonStart} {
		h.now = h.now.Add(time.Second)
		if o := h.s.HandleInput(ui.Event{Button: b, Pressed: true}); o.Done || o.Err != nil {
			t.Fatalf("button %v gave %+v", b, o)
		}
	}
}

func TestProcessFinish(t *testing.T) {
	errX := errors.New("x")
	h := newProcessHarness(t, ProcessMessageOptions{})
	h.startFn(t)
	if v, err := h.s.finish(ErrQuit); v != 0 || err != nil {
		t.Fatalf("quit while running gave %v, %v", v, err)
	}
	h.release <- processReply{value: 3, err: errX}
	deadline := time.Now().Add(2 * time.Second)
	for {
		v, err := h.s.finish(ErrQuit)
		if v == 3 && err == errX {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("quit after fn gave %v, %v", v, err)
		}
		time.Sleep(time.Millisecond)
	}
	if v, err := h.s.finish(ErrCancelled); v != 3 || !errors.Is(err, ErrCancelled) {
		t.Fatalf("cancel gave %v, %v", v, err)
	}
	if v, err := h.s.finish(nil); v != 3 || err != errX {
		t.Fatalf("nil gave %v, %v", v, err)
	}
}

func TestProcessNilProgress(t *testing.T) {
	useRunWindow(t)
	s := NewProcessScreen("Working", ProcessMessageOptions{
		ShowProgressBar: true,
		FooterHelpItems: []FooterHelpItem{{ButtonName: "B", HelpText: "Cancel"}},
	}, func() (int, error) { return 0, nil })
	defer s.Close()
	if s.Progress == nil {
		t.Fatal("no progress bar")
	}
	r := internal.GetWindow().Renderer
	root := s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})
	root.Update(16 * time.Millisecond)
	r.SetDrawColor(0, 0, 0, 255)
	r.Clear()
	root.Draw(internal.NewDrawer(r))
	if got := s.Progress.Value(); got != 0 {
		t.Fatalf("value %v", got)
	}
}

func TestProcessStacksImageMessageAndBar(t *testing.T) {
	useRunWindow(t)
	tex, err := internal.GetWindow().Renderer.CreateTexture(sdl.PIXELFORMAT_RGBA8888, sdl.TEXTUREACCESS_STATIC, 1000, 2000)
	if err != nil {
		t.Skipf("no texture: %v", err)
	}
	s := NewProcessScreen("Working", ProcessMessageOptions{ShowProgressBar: true}, func() (int, error) { return 0, nil })
	defer s.Close()
	s.image = &imageView{tex: tex, w: 1000, h: 2000}
	root := s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})

	tk := ui.T()
	img := s.image.rect
	msg := s.Message.Bounds()
	bar := s.bar.rect
	if img.H <= 0 || img.W > 640-2*tk.ScreenMargin {
		t.Fatalf("image not fitted: %+v", img)
	}
	if img.Y+img.H+tk.SpaceXL > msg.Y {
		t.Fatalf("image %+v overlaps message %+v", img, msg)
	}
	if msg.Y+msg.H+tk.SpaceXL > bar.Y {
		t.Fatalf("message %+v overlaps bar %+v", msg, bar)
	}
	if bar.Y+bar.H > 480-tk.ScreenMargin {
		t.Fatalf("bar %+v leaves the screen", bar)
	}
	if want := min(float32(480), 900); bar.W != want {
		t.Fatalf("bar width %v, want %v", bar.W, want)
	}
	top := img.Y - tk.ScreenMargin
	bottom := 480 - tk.ScreenMargin - (bar.Y + bar.H)
	if d := top - bottom; d > 1 || d < -1 {
		t.Fatalf("group not centered: top %v bottom %v", top, bottom)
	}
}

func TestProcessFillsBackgroundColor(t *testing.T) {
	useRunWindow(t)
	blue := sdl.Color{R: 10, G: 20, B: 120}
	s := NewProcessScreen("Working", ProcessMessageOptions{BackgroundColor: blue}, func() (int, error) { return 0, nil })
	defer s.Close()
	root := s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})
	renderer := internal.GetWindow().Renderer
	renderer.SetDrawColor(0, 0, 0, 255)
	renderer.Clear()
	renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	root.Draw(internal.NewDrawer(renderer))
	if got := readPixel(t, renderer, 1, 1); got.R != blue.R || got.G != blue.G || got.B != blue.B || got.A != 255 {
		t.Fatalf("corner pixel %v, want opaque %v", got, blue)
	}
}
