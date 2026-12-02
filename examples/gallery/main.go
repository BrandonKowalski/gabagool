package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	gaba "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
)

const imagePath = ".github/resources/gabagool.gif"

var scenarios = []string{
	"list-basic",
	"list-scrolled",
	"list-long-text",
	"list-multiselect",
	"list-empty",
	"list-images",
	"list-statusbar-footer",
	"list-custom-side",
	"kb-general",
	"kb-url-5",
	"kb-url-10",
	"kb-numeric",
	"kb-general-symbols",
}

func runKeyboard(name string) bool {
	var err error
	switch name {
	case "kb-general":
		_, err = gaba.Keyboard("Hello", "Close")
	case "kb-url-5":
		_, err = gaba.Keyboard("Hello", "Close", gaba.KeyboardLayoutURL)
	case "kb-url-10":
		_, err = gaba.URLKeyboard("Hello", "Close")
	case "kb-numeric":
		_, err = gaba.Keyboard("123", "Close", gaba.KeyboardLayoutNumeric)
	case "kb-general-symbols":
		s := gaba.NewKeyboardScreen("Hello", "Close", gaba.KeyboardLayoutGeneral, nil)
		s.Keyboard.ToggleSymbols()
		if err := gaba.Run(s); err != nil && err != gaba.ErrQuit {
			fmt.Fprintln(os.Stderr, err)
		}
		s.Field.Close()
		s.Keyboard.Close()
		return true
	default:
		return false
	}
	if err != nil && err != gaba.ErrCancelled {
		fmt.Fprintln(os.Stderr, err)
	}
	return true
}

func items(n int) []gaba.MenuItem {
	out := make([]gaba.MenuItem, n)
	for i := range out {
		out[i] = gaba.MenuItem{Text: fmt.Sprintf("Item %02d", i+1)}
	}
	return out
}

func footer() []gaba.FooterHelpItem {
	return []gaba.FooterHelpItem{
		{ButtonName: "B", HelpText: "Back"},
		{ButtonName: "X", HelpText: "Options"},
		{ButtonName: "A", HelpText: "Select", IsConfirmButton: true},
	}
}

func listOptions(name string) (gaba.ListOptions, bool) {
	opts := gaba.DefaultListOptions("Gallery", items(30))
	opts.FooterHelpItems = footer()
	switch name {
	case "list-basic":
	case "list-scrolled":
		opts.SelectedIndex = 17
	case "list-long-text":
		opts.Title = "A very long title that should be ellipsized or scrolled because it cannot possibly fit"
		opts.Items[0].Text = strings.Repeat("Long text ", 12)[:120]
	case "list-multiselect":
		opts.InitialMultiSelectMode = true
		opts.Items[1].Selected = true
		opts.Items[3].Selected = true
	case "list-empty":
		opts.Items = nil
		opts.EmptyMessage = "Nothing here"
	case "list-images":
		opts.ShowImages = true
		for i := range opts.Items {
			opts.Items[i].ImageFilename = imagePath
		}
	case "list-custom-side":
		opts.SelectedIndex = 4
	case "list-statusbar-footer":
		opts.StatusBar = gaba.StatusBarOptions{
			Enabled:    true,
			ShowTime:   true,
			TimeFormat: gaba.TimeFormat24Hour,
			Icons:      []gaba.StatusBarIcon{{Text: "A"}, {Text: "B"}},
		}
	default:
		return opts, false
	}
	return opts, true
}

func main() {
	scenario := flag.String("scenario", "list-basic", strings.Join(scenarios, ", "))
	flag.Parse()

	opts, ok := listOptions(*scenario)
	isKeyboard := strings.HasPrefix(*scenario, "kb-")
	if !ok && !isKeyboard {
		fmt.Fprintf(os.Stderr, "unknown scenario %q\n", *scenario)
		os.Exit(2)
	}

	gaba.Init(gaba.Options{
		WindowTitle:    "gabagool gallery",
		ShowBackground: true,
		IsNextUI:       false,
	})
	defer gaba.Close()

	if isKeyboard {
		if !runKeyboard(*scenario) {
			fmt.Fprintf(os.Stderr, "unknown scenario %q\n", *scenario)
			os.Exit(2)
		}
		return
	}

	if *scenario == "list-custom-side" {
		runCustomSide(opts)
		return
	}

	if _, err := gaba.List(opts); err != nil && err != gaba.ErrCancelled {
		fmt.Fprintln(os.Stderr, err)
	}
}

type focusedLabel struct {
	*ui.Label
	state *ui.ListState
}

func (f focusedLabel) Update(dt time.Duration) {
	if f.state.Selected < len(f.state.Items) {
		f.Text = f.state.Items[f.state.Selected].Text
	}
	f.Label.Update(dt)
}

func runCustomSide(opts gaba.ListOptions) {
	s := gaba.NewListScreen(opts)
	label := ui.NewLabel("", s.Title.Font, s.Title.Color)
	label.Align = constants.TextAlignCenter
	s.Side = focusedLabel{Label: label, state: s.List.State}
	if err := gaba.Run(s); err != nil && err != gaba.ErrQuit {
		fmt.Fprintln(os.Stderr, err)
	}
}
