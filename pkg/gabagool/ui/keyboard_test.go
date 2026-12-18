package ui

import (
	"fmt"
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

type keyboardCase struct {
	name      string
	layout    KeyboardLayout
	shortcuts []URLShortcut
}

var keyboardSizes = [][2]int32{{640, 480}, {720, 720}, {1024, 768}, {1280, 720}}

func testShortcuts(n int) []URLShortcut {
	out := make([]URLShortcut, n)
	for i := range out {
		out[i] = URLShortcut{Value: fmt.Sprintf("s%d.", i), SymbolValue: fmt.Sprintf(".x%d", i)}
	}
	return out
}

func keyboardCases() []keyboardCase {
	cases := []keyboardCase{
		{name: "general", layout: KeyboardLayoutGeneral},
		{name: "numeric", layout: KeyboardLayoutNumeric},
	}
	for _, n := range []int{1, 5, 6, 7, 10} {
		cases = append(cases, keyboardCase{name: fmt.Sprintf("url-%d", n), layout: KeyboardLayoutURL, shortcuts: testShortcuts(n)})
	}
	return cases
}

func scaleFor(w int32) float32 {
	f := float32(w) / 1024
	if w > 1024 {
		f = 1 + (f-1)*0.75
	}
	return f
}

func useScaledTokens(t *testing.T, w int32) {
	t.Helper()
	prev := T()
	SetTokens(DefaultTokens().Scaled(scaleFor(w)))
	t.Cleanup(func() { SetTokens(prev) })
}

func keyboardArea(w, h int32) sdl.FRect {
	tk := T()
	top := tk.ScreenMargin + tk.RowHeight + tk.SpaceM
	bottom := tk.ScreenMargin + tk.FooterGap + tk.FooterHeight
	return sdl.FRect{X: tk.ScreenMargin, Y: top, W: float32(w) - 2*tk.ScreenMargin, H: float32(h) - top - bottom}
}

func laidOutKeyboard(t *testing.T, c keyboardCase, w, h int32) (*Keyboard, sdl.FRect) {
	t.Helper()
	useScaledTokens(t, w)
	k := NewKeyboard(c.layout, c.shortcuts)
	area := keyboardArea(w, h)
	k.Layout(area)
	return k, area
}

func pressKey(k *Keyboard, b constants.VirtualButton) bool {
	return k.HandleInput(Event{Button: b, Pressed: true})
}

func keyLabel(k *key) string {
	switch k.kind {
	case keyBackspace:
		return "backspace"
	case keyEnter:
		return "enter"
	case keySpace:
		return "space"
	case keyShift:
		return "shift"
	case keySymbols:
		return "symbols"
	}
	return k.lower
}

func covers(r sdl.Rect, x int32) bool {
	return x >= r.X && x < r.X+r.W
}

func findKey(t *testing.T, k *Keyboard, label string) (int, int) {
	t.Helper()
	for r, row := range k.rows {
		for c, kk := range row {
			if keyLabel(kk) == label {
				return r, c
			}
		}
	}
	t.Fatalf("no key %q", label)
	return 0, 0
}

func selectKey(t *testing.T, k *Keyboard, label string) {
	t.Helper()
	k.selRow, k.selCol = findKey(t, k, label)
	k.anchorSet = false
}

func selectedLabel(k *Keyboard) string {
	return keyLabel(k.rows[k.selRow][k.selCol])
}

func TestKeyboardVerticalMovesFollowTheDrawing(t *testing.T) {
	moves := []struct {
		dir, back constants.VirtualButton
		step      int
	}{
		{constants.VirtualButtonDown, constants.VirtualButtonUp, 1},
		{constants.VirtualButtonUp, constants.VirtualButtonDown, -1},
	}
	for _, size := range keyboardSizes {
		for _, c := range keyboardCases() {
			t.Run(fmt.Sprintf("%s %dx%d", c.name, size[0], size[1]), func(t *testing.T) {
				k, _ := laidOutKeyboard(t, c, size[0], size[1])
				for r, row := range k.rows {
					for col := range row {
						for _, m := range moves {
							next := r + m.step
							if next < 0 || next >= len(k.rows) {
								continue
							}
							k.selRow, k.selCol = r, col
							k.anchorSet = false
							from := k.keyRect(r, col)
							center := from.X + from.W/2
							pressKey(k, m.dir)
							if k.selRow != next {
								t.Fatalf("from %q moved to row %d, want %d", keyLabel(row[col]), k.selRow, next)
							}
							landed := k.keyRect(k.selRow, k.selCol)
							drawn := false
							for cc := range k.rows[next] {
								if covers(k.keyRect(next, cc), center) {
									drawn = true
								}
							}
							if drawn && !covers(landed, center) {
								t.Errorf("from %q went to %q, which is not drawn under it", keyLabel(row[col]), selectedLabel(k))
							}
							pressKey(k, m.back)
							if k.selRow != r || k.selCol != col {
								t.Errorf("from %q and back ended on %q", keyLabel(row[col]), selectedLabel(k))
							}
						}
					}
				}
			})
		}
	}
}

func TestKeyboardMovesToTheNearestKeyWhenNothingIsBelow(t *testing.T) {
	k, _ := laidOutKeyboard(t, keyboardCase{layout: KeyboardLayoutGeneral}, 1024, 768)
	selectKey(t, k, "p")
	pressKey(k, constants.VirtualButtonDown)
	if got := selectedLabel(k); got != "l" {
		t.Errorf("down from p went to %q, want l", got)
	}
	selectKey(t, k, "backspace")
	pressKey(k, constants.VirtualButtonUp)
	if got := selectedLabel(k); got != "l" {
		t.Errorf("up from backspace went to %q, want l", got)
	}
}

func TestKeyboardAnchorSurvivesWideKeys(t *testing.T) {
	k, _ := laidOutKeyboard(t, keyboardCase{layout: KeyboardLayoutGeneral}, 1024, 768)
	selectKey(t, k, "w")
	wRow, wCol := k.selRow, k.selCol
	w := k.keyRect(wRow, wCol)
	center := w.X + w.W/2
	for i := 0; i < 3; i++ {
		pressKey(k, constants.VirtualButtonDown)
	}
	if k.selRow != len(k.rows)-1 {
		t.Fatalf("three downs from w reached row %d", k.selRow)
	}
	pressKey(k, constants.VirtualButtonDown)
	if k.selRow != 0 || !covers(k.keyRect(k.selRow, k.selCol), center) || selectedLabel(k) != "2" {
		t.Fatalf("wrap landed on %q", selectedLabel(k))
	}
	pressKey(k, constants.VirtualButtonDown)
	if k.selRow != wRow || k.selCol != wCol {
		t.Fatalf("down from 2 landed on %q, want w", selectedLabel(k))
	}
	for i := 0; i < len(k.rows); i++ {
		pressKey(k, constants.VirtualButtonUp)
		drawn := false
		for c := range k.rows[k.selRow] {
			if covers(k.keyRect(k.selRow, c), center) {
				drawn = true
			}
		}
		if drawn && !covers(k.keyRect(k.selRow, k.selCol), center) {
			t.Errorf("up landed on %q, not under w", selectedLabel(k))
		}
	}
	if k.selRow != wRow || k.selCol != wCol {
		t.Fatalf("up through every row landed on %q, want w", selectedLabel(k))
	}
	for _, b := range []constants.VirtualButton{constants.VirtualButtonLeft, constants.VirtualButtonRight} {
		pressKey(k, constants.VirtualButtonDown)
		if !k.anchorSet {
			t.Fatalf("anchor not set after a vertical move")
		}
		pressKey(k, b)
		if k.anchorSet {
			t.Errorf("button %v kept the anchor", b)
		}
	}
}

func TestKeyboardRowsAreSymmetric(t *testing.T) {
	for _, size := range keyboardSizes {
		for _, c := range keyboardCases() {
			t.Run(fmt.Sprintf("%s %dx%d", c.name, size[0], size[1]), func(t *testing.T) {
				k, area := laidOutKeyboard(t, c, size[0], size[1])
				gridL, gridR := int32(1<<30), int32(-1<<30)
				for _, row := range k.rows {
					for _, kk := range row {
						gridL = min(gridL, kk.rect.X)
						gridR = max(gridR, kk.rect.X+kk.rect.W)
					}
				}
				ax, aw := int32(area.X), int32(area.W)
				if d := (gridL - ax) - (ax + aw - gridR); d < -1 || d > 1 {
					t.Errorf("grid %d..%d not centered in %d..%d", gridL, gridR, ax, ax+aw)
				}
				for r, row := range k.rows {
					first, last := row[0].rect, row[len(row)-1].rect
					left, right := first.X, last.X+last.W
					edge := false
					for _, kk := range row {
						if kk.flex || kk.kind != keyChar && kk.kind != keyShortcut {
							edge = true
						}
					}
					if edge && (left != gridL || right != gridR) {
						t.Errorf("row %d spans %d..%d, want %d..%d", r, left, right, gridL, gridR)
					}
					if d := (left - gridL) - (gridR - right); d < -1 || d > 1 {
						t.Errorf("row %d at %d..%d not centered in %d..%d", r, left, right, gridL, gridR)
					}
					for i := 1; i < len(row); i++ {
						if row[i].rect.Y != row[0].rect.Y || row[i].rect.H != row[0].rect.H {
							t.Errorf("row %d keys not aligned", r)
						}
					}
				}
			})
		}
	}
}

func TestKeyboardKeysFit(t *testing.T) {
	for _, size := range keyboardSizes {
		for _, c := range keyboardCases() {
			t.Run(fmt.Sprintf("%s %dx%d", c.name, size[0], size[1]), func(t *testing.T) {
				k, area := laidOutKeyboard(t, c, size[0], size[1])
				a := internal.RoundFRect(area)
				var rects []sdl.Rect
				for r, row := range k.rows {
					for col := range row {
						rects = append(rects, k.keyRect(r, col))
					}
				}
				for i, x := range rects {
					if x.X < a.X || x.Y < a.Y || x.X+x.W > a.X+a.W || x.Y+x.H > a.Y+a.H {
						t.Errorf("key %v outside %v", x, a)
					}
					if float32(x.W) < T().SpaceXL {
						t.Errorf("key %v narrower than %v", x, T().SpaceXL)
					}
					if x.H <= 0 {
						t.Errorf("key %v has no height", x)
					}
					for _, y := range rects[i+1:] {
						if x.HasIntersection(&y) {
							t.Errorf("keys %v and %v overlap", x, y)
						}
					}
				}
			})
		}
	}
}

func TestKeyboardTyping(t *testing.T) {
	var typed []string
	backs, enters := 0, 0
	wire := func(k *Keyboard) {
		k.OnType = func(s string) { typed = append(typed, s) }
		k.OnBackspace = func() { backs++ }
		k.OnEnter = func() { enters++ }
	}
	typeKey := func(t *testing.T, k *Keyboard, label string) string {
		t.Helper()
		typed = nil
		selectKey(t, k, label)
		if !pressKey(k, constants.VirtualButtonA) {
			t.Fatalf("A on %q not consumed", label)
		}
		if len(typed) != 1 {
			t.Fatalf("A on %q typed %v", label, typed)
		}
		return typed[0]
	}

	k, _ := laidOutKeyboard(t, keyboardCase{layout: KeyboardLayoutGeneral}, 1024, 768)
	wire(k)
	if got := typeKey(t, k, "q"); got != "q" {
		t.Errorf("q typed %q", got)
	}
	k.ToggleShift()
	if got := typeKey(t, k, "q"); got != "Q" {
		t.Errorf("shift q typed %q", got)
	}
	if got := typeKey(t, k, "1"); got != "!" {
		t.Errorf("shift 1 typed %q", got)
	}
	k.ToggleShift()
	if got := typeKey(t, k, "1"); got != "1" {
		t.Errorf("1 typed %q", got)
	}
	k.ToggleSymbols()
	for label, want := range map[string]string{"q": "`", "a": "'", "z": ",", "1": "!", "m": "¢"} {
		if got := typeKey(t, k, label); got != want {
			t.Errorf("symbols %s typed %q, want %q", label, got, want)
		}
	}
	k.ToggleSymbols()
	if got := typeKey(t, k, "space"); got != " " {
		t.Errorf("space typed %q", got)
	}
	selectKey(t, k, "backspace")
	pressKey(k, constants.VirtualButtonA)
	selectKey(t, k, "enter")
	pressKey(k, constants.VirtualButtonA)
	if backs != 1 || enters != 1 {
		t.Errorf("backspace %d enter %d", backs, enters)
	}
	selectKey(t, k, "shift")
	pressKey(k, constants.VirtualButtonA)
	if !k.shift {
		t.Errorf("A on shift did not toggle shift")
	}
	selectKey(t, k, "symbols")
	pressKey(k, constants.VirtualButtonA)
	if !k.symbols {
		t.Errorf("A on ?123 did not toggle symbols")
	}
	if pressKey(k, constants.VirtualButtonB) || pressKey(k, constants.VirtualButtonX) {
		t.Errorf("grid consumed a button it does not own")
	}

	u, _ := laidOutKeyboard(t, keyboardCase{layout: KeyboardLayoutURL, shortcuts: []URLShortcut{{Value: "www.", SymbolValue: ".co"}, {Value: ".com"}}}, 1024, 768)
	wire(u)
	if got := typeKey(t, u, "www."); got != "www." {
		t.Errorf("shortcut typed %q", got)
	}
	if got := typeKey(t, u, "/"); got != "/" {
		t.Errorf("url / typed %q", got)
	}
	u.ToggleSymbols()
	if got := typeKey(t, u, "www."); got != ".co" {
		t.Errorf("symbols shortcut typed %q", got)
	}
	if got := typeKey(t, u, ".com"); got != ".com" {
		t.Errorf("symbols shortcut without symbol typed %q", got)
	}
	if got := typeKey(t, u, "/"); got != "0" {
		t.Errorf("symbols / typed %q", got)
	}

	n, _ := laidOutKeyboard(t, keyboardCase{layout: KeyboardLayoutNumeric}, 1024, 768)
	wire(n)
	n.ToggleShift()
	n.ToggleSymbols()
	if n.shift || n.symbols {
		t.Errorf("numeric toggled modes")
	}
	if got := typeKey(t, n, "7"); got != "7" {
		t.Errorf("numeric 7 typed %q", got)
	}
}

func TestKeyboardNoBlankShortcuts(t *testing.T) {
	k := NewKeyboard(KeyboardLayoutURL, testShortcuts(7))
	if len(k.rows[0]) != 5 || len(k.rows[1]) != 2 {
		t.Fatalf("shortcut rows %d and %d", len(k.rows[0]), len(k.rows[1]))
	}
	for _, row := range k.rows[:2] {
		for _, kk := range row {
			if kk.kind != keyShortcut {
				t.Fatalf("row holds %q", keyLabel(kk))
			}
		}
	}
	for r, row := range k.rows {
		for _, kk := range row {
			if (kk.kind == keyChar || kk.kind == keyShortcut) && (kk.lower == "" || kk.upper == "" || kk.symbol == "") {
				t.Errorf("row %d has a blank key", r)
			}
		}
	}
	d := NewKeyboard(KeyboardLayoutURL, nil)
	if len(d.rows[0]) != 5 || d.rows[0][0].lower != "https://" || d.rows[0][4].symbol != ":8080" {
		t.Errorf("default url shortcuts %q", keyLabel(d.rows[0][0]))
	}
}

func TestKeyboardDrawsAndFreesLabels(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 640, 480)
	k, _ := laidOutKeyboard(t, keyboardCase{layout: KeyboardLayoutGeneral}, 640, 480)
	k.Font = internal.LoadTestFont(18)
	k.GlyphFont = internal.LoadTestFont(24)
	k.Draw(d)
	n := len(k.labels)
	if n == 0 {
		t.Fatalf("no label textures")
	}
	k.Draw(d)
	if len(k.labels) != n {
		t.Errorf("second frame made %d textures, first %d", len(k.labels), n)
	}
	sel := k.keyRect(k.selRow, k.selCol)
	if litPixels(t, d, sel) == 0 {
		t.Errorf("selected key not drawn")
	}
	k.ToggleShift()
	k.Draw(d)
	if _, ok := k.labels[labelKey{text: "Q", color: internal.GetTheme().TextColor}]; !ok {
		t.Errorf("shift did not rebuild labels")
	}
	if _, ok := k.labels[labelKey{text: "q", color: internal.GetTheme().TextColor}]; ok {
		t.Errorf("stale lower case label kept")
	}
	k.Close()
	if len(k.labels) != 0 {
		t.Errorf("close kept %d textures", len(k.labels))
	}
}

func TestKeyboardTieInNavigationDistanceGoesLeft(t *testing.T) {
	k, _ := laidOutKeyboard(t, keyboardCase{layout: KeyboardLayoutGeneral}, 1024, 768)
	row := k.rows[1]
	for c := range row {
		row[c].rect = sdl.Rect{X: 1000 + int32(c)*100, W: 50, H: 10}
	}
	row[2].rect = sdl.Rect{X: 0, W: 10, H: 10}
	row[4].rect = sdl.Rect{X: 30, W: 10, H: 10}
	k.selRow, k.selCol = 0, 0
	k.anchorSet, k.anchorX = true, 20
	pressKey(k, constants.VirtualButtonDown)
	if k.selRow != 1 || k.selCol != 2 {
		t.Errorf("tie went to row %d column %d, want row 1 column 2", k.selRow, k.selCol)
	}
}

func TestKeyboardRightmostFlexKeyGetsTheRemainder(t *testing.T) {
	sawRemainder := false
	for _, size := range keyboardSizes {
		for _, n := range []int{3, 4, 5, 7, 10} {
			k, _ := laidOutKeyboard(t, keyboardCase{layout: KeyboardLayoutURL, shortcuts: testShortcuts(n)}, size[0], size[1])
			for r, row := range k.rows {
				var flex []*key
				for _, kk := range row {
					if kk.flex {
						flex = append(flex, kk)
					}
				}
				if len(flex) < 2 {
					continue
				}
				first, last := flex[0], flex[len(flex)-1]
				for _, kk := range flex[1 : len(flex)-1] {
					if kk.rect.W != first.rect.W {
						t.Errorf("%dx%d n=%d row %d: middle flex key width %d, first %d", size[0], size[1], n, r, kk.rect.W, first.rect.W)
					}
				}
				if last.rect.W < first.rect.W {
					t.Errorf("%dx%d n=%d row %d: last flex key %d narrower than first %d", size[0], size[1], n, r, last.rect.W, first.rect.W)
				}
				if last.rect.W > first.rect.W {
					sawRemainder = true
				}
			}
		}
	}
	if !sawRemainder {
		t.Fatal("no size produced a flex remainder")
	}
}

func TestKeyboardKeyHeightIsCapped(t *testing.T) {
	useScaledTokens(t, 1024)
	k := NewKeyboard(KeyboardLayoutGeneral, nil)
	k.Layout(sdl.FRect{X: 0, Y: 0, W: 1000, H: 5000})
	c := int32(k.cols)
	g := roundPx(1000 * keyboardWidthShare * keyGapWidth)
	u := (roundPx(1000*keyboardWidthShare) - (c-1)*g) / c
	want := roundPx(float64(u) * keyMaxAspect)
	for r, row := range k.rows {
		for _, kk := range row {
			if kk.rect.H != want {
				t.Fatalf("row %d key height %d, want %d", r, kk.rect.H, want)
			}
		}
	}
}

func TestKeyboardAndFieldCloseTwiceReleaseTextures(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 640, 480)
	k, _ := laidOutKeyboard(t, keyboardCase{layout: KeyboardLayoutGeneral}, 640, 480)
	k.Font = internal.LoadTestFont(18)
	k.GlyphFont = internal.LoadTestFont(24)
	f := NewTextField(internal.LoadTestFont(18), "Hello")
	f.Layout(sdl.FRect{X: 10, Y: 10, W: 300, H: 50})
	k.Draw(d)
	f.Draw(d)
	if len(k.labels) == 0 || f.tex == nil {
		t.Fatal("nothing to release")
	}
	for range 2 {
		f.Close()
		k.Close()
		if len(k.labels) != 0 || f.tex != nil {
			t.Fatalf("textures kept: %d labels, field texture %v", len(k.labels), f.tex)
		}
	}
}

func TestKeyboardActiveKeyInkContrastsWithAccent(t *testing.T) {
	prev := internal.GetTheme()
	defer internal.SetTheme(prev)
	internal.SetTheme(internal.Theme{
		HighlightColor:       internal.HexToColor(0xFFFFFF),
		AccentColor:          internal.HexToColor(0x1E2329),
		ButtonLabelColor:     internal.HexToColor(0x1E2329),
		TextColor:            internal.HexToColor(0xFFFFFF),
		HighlightedTextColor: internal.HexToColor(0x000000),
		HintColor:            internal.HexToColor(0xFFFFFF),
	})
	theme := internal.GetTheme()
	k := NewKeyboard(KeyboardLayoutGeneral, nil)
	k.ToggleShift()
	for _, row := range k.rows {
		for _, kk := range row {
			if kk.kind != keyShift {
				continue
			}
			fill, ink := k.colors(theme, kk, false)
			if fill != theme.AccentColor {
				t.Fatalf("active shift fill %v, want accent", fill)
			}
			if ink != theme.HintColor {
				t.Errorf("active shift ink %v, want hint color %v", ink, theme.HintColor)
			}
			return
		}
	}
	t.Fatal("no shift key")
}
