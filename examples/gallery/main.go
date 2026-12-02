package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/veandco/go-sdl2/sdl"
	"go.uber.org/atomic"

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
	"confirm-text",
	"confirm-image",
	"select-3",
	"process-text",
	"process-image",
	"process-progress",
	"opts-basic",
}

func runMessage(name string) bool {
	var err error
	switch name {
	case "confirm-text":
		_, err = gaba.ConfirmationMessage("Delete this save file? This cannot be undone and the slot will be empty afterwards.", footer(), gaba.MessageOptions{})
	case "confirm-image":
		_, err = gaba.ConfirmationMessage("Install the update now?", footer(), gaba.MessageOptions{ImagePath: imagePath})
	case "select-3":
		_, err = gaba.SelectionMessage("Choose a region", []gaba.SelectionOption{
			{DisplayName: "Europe", Description: "Releases from Europe", Value: "eu"},
			{DisplayName: "Japan", Value: "jp"},
			{DisplayName: "North America", Description: "Releases from North America", Value: "na"},
			{DisplayName: "Asia", Value: "as"},
			{DisplayName: "World", Value: "w"},
		}, footer(), gaba.SelectionMessageSettings{})
	case "process-text":
		_, err = gaba.ProcessMessage("Scanning your library, this may take a moment", gaba.ProcessMessageOptions{FooterHelpItems: footer()}, func() (int, error) {
			time.Sleep(30 * time.Second)
			return 0, nil
		})
	case "process-image":
		data, readErr := os.ReadFile(imagePath)
		if readErr != nil {
			fmt.Fprintln(os.Stderr, readErr)
			return true
		}
		_, err = gaba.ProcessMessage("Loading", gaba.ProcessMessageOptions{ImageBytes: data, FooterHelpItems: footer()}, func() (int, error) {
			time.Sleep(30 * time.Second)
			return 0, nil
		})
	case "process-progress":
		progress := atomic.NewFloat64(0.42)
		_, err = gaba.ProcessMessage("Downloading", gaba.ProcessMessageOptions{ShowProgressBar: true, Progress: progress, FooterHelpItems: footer()}, func() (int, error) {
			time.Sleep(30 * time.Second)
			return 0, nil
		})
	case "opts-basic":
		_, err = gaba.OptionsList("Settings", gaba.OptionListSettings{FooterHelpItems: footer()}, []gaba.ItemWithOptions{
			{Item: gaba.MenuItem{Text: "Language"}, Options: []gaba.Option{
				{DisplayName: "English", Value: "en"},
				{DisplayName: "Francais", Value: "fr"},
				{DisplayName: "Deutsch", Value: "de"},
			}},
			{Item: gaba.MenuItem{Text: "Password"}, Options: []gaba.Option{
				{DisplayName: "secret", Value: "secret", Type: gaba.OptionTypeKeyboard, KeyboardPrompt: "Password", Masked: true},
			}},
			{Item: gaba.MenuItem{Text: "Clear cache"}, Options: []gaba.Option{
				{DisplayName: "Run", Value: "run", Type: gaba.OptionTypeClickable},
			}},
			{Item: gaba.MenuItem{Text: "Accent color"}, Options: []gaba.Option{
				{DisplayName: "Teal", Value: sdl.Color{R: 0, G: 128, B: 128, A: 255}, Type: gaba.OptionTypeColorPicker},
			}},
			{Item: gaba.MenuItem{Text: "A setting whose label is far too long to fit on a narrow screen"}, Options: []gaba.Option{
				{DisplayName: "An equally long value that also overflows its half of the row", Value: "long"},
			}},
		})
	default:
		return false
	}
	if err != nil && err != gaba.ErrCancelled {
		fmt.Fprintln(os.Stderr, err)
	}
	return true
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
		defer s.Close()
		s.Keyboard.ToggleSymbols()
		if err := gaba.Run(s); err != nil && err != gaba.ErrQuit {
			fmt.Fprintln(os.Stderr, err)
		}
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
	isMessage := false
	for _, n := range scenarios[13:] {
		isMessage = isMessage || n == *scenario
	}
	if !ok && !isKeyboard && !isMessage {
		fmt.Fprintf(os.Stderr, "unknown scenario %q\n", *scenario)
		os.Exit(2)
	}

	gaba.Init(gaba.Options{
		WindowTitle:    "gabagool gallery",
		ShowBackground: true,
		IsNextUI:       false,
	})
	defer gaba.Close()

	if isMessage {
		runMessage(*scenario)
		return
	}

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
