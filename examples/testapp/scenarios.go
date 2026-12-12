package main

import (
	"errors"
	"fmt"
	"go.uber.org/atomic"
	"strings"
	"time"

	gaba "github.com/BrandonKowalski/gabagool/v3/pkg/gabagool"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
)

func numbered(prefix string, n int) []gaba.MenuItem {
	out := make([]gaba.MenuItem, n)
	for i := range out {
		out[i] = gaba.MenuItem{Text: fmt.Sprintf("%s %02d", prefix, i+1)}
	}
	return out
}

func listFooter() []gaba.FooterHelpItem {
	return []gaba.FooterHelpItem{
		{ButtonName: "B", HelpText: "Back"},
		{ButtonName: "A", HelpText: "Select", IsConfirmButton: true},
	}
}

func runList(opts gaba.ListOptions) (string, error) {
	if opts.FooterHelpItems == nil {
		opts.FooterHelpItems = listFooter()
	}
	res, err := gaba.List(opts)
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(res.Selected))
	for _, i := range res.Selected {
		names = append(names, res.Items[i].Text)
	}
	return fmt.Sprintf("Action %d, selected %s", res.Action, strings.Join(names, ", ")), nil
}

func listScenarios() []scenario {
	return []scenario{
		{"Basic, 50 items", func() (string, error) {
			return runList(gaba.DefaultListOptions("Basic", numbered("Item", 50)))
		}},
		{"Starts scrolled to item 30", func() (string, error) {
			opts := gaba.DefaultListOptions("Scrolled", numbered("Item", 50))
			opts.SelectedIndex = 29
			return runList(opts)
		}},
		{"Long text marquee", func() (string, error) {
			items := numbered("Item", 10)
			items[0].Text = "This entry is far too long to fit on one line so it scrolls when focused"
			items[2].Text = "Another very long entry that is not focused and should be ellipsized at the end"
			opts := gaba.DefaultListOptions("A title that is also much too long to fit across the screen", items)
			return runList(opts)
		}},
		{"Multi-select (Start confirms)", func() (string, error) {
			opts := gaba.DefaultListOptions("Multi-select", numbered("Game", 20))
			opts.InitialMultiSelectMode = true
			opts.Items[1].Selected = true
			opts.FooterHelpItems = []gaba.FooterHelpItem{
				{ButtonName: "B", HelpText: "Back"},
				{ButtonName: "A", HelpText: "Toggle"},
				{ButtonName: "Start", HelpText: "Confirm", IsConfirmButton: true},
			}
			return runList(opts)
		}},
		{"Reorder (Select to move)", func() (string, error) {
			opts := gaba.DefaultListOptions("Reorder", numbered("Slot", 12))
			opts.ReorderButton = constants.VirtualButtonSelect
			opts.FooterHelpItems = []gaba.FooterHelpItem{
				{ButtonName: "B", HelpText: "Back"},
				{ButtonName: "Select", HelpText: "Move"},
				{ButtonName: "A", HelpText: "Done", IsConfirmButton: true},
			}
			return runList(opts)
		}},
		{"Action buttons X and Y", func() (string, error) {
			opts := gaba.DefaultListOptions("Actions", numbered("Item", 10))
			opts.ActionButton = constants.VirtualButtonX
			opts.SecondaryActionButton = constants.VirtualButtonY
			opts.FooterHelpItems = []gaba.FooterHelpItem{
				{ButtonName: "B", HelpText: "Back"},
				{ButtonName: "X", HelpText: "Action"},
				{ButtonName: "Y", HelpText: "Other"},
				{ButtonName: "A", HelpText: "Select", IsConfirmButton: true},
			}
			return runList(opts)
		}},
		{"Images on the side", func() (string, error) {
			path, _ := testImage()
			opts := gaba.DefaultListOptions("Images", numbered("Cover", 15))
			opts.ShowImages = true
			for i := range opts.Items {
				opts.Items[i].ImageFilename = path
			}
			return runList(opts)
		}},
		{"Empty list", func() (string, error) {
			opts := gaba.DefaultListOptions("Empty", nil)
			opts.EmptyMessage = "Nothing to show here"
			return runList(opts)
		}},
		{"Status bar and small title", func() (string, error) {
			opts := gaba.DefaultListOptions("Status bar", numbered("Item", 20))
			opts.UseSmallTitle = true
			opts.StatusBar = gaba.StatusBarOptions{
				Enabled:  true,
				ShowTime: true,
				Icons:    []gaba.StatusBarIcon{{Text: "W"}, {Text: "B"}},
			}
			return runList(opts)
		}},
		{"Help overlay (Menu)", func() (string, error) {
			opts := gaba.DefaultListOptions("Help", numbered("Item", 10))
			opts.HelpButton = constants.VirtualButtonMenu
			opts.HelpTitle = "How this works"
			opts.HelpText = make([]string, 30)
			for i := range opts.HelpText {
				opts.HelpText[i] = fmt.Sprintf("• Help line %d, scroll with Up and Down", i+1)
			}
			opts.HelpExitText = "Press any button to close"
			opts.FooterHelpItems = []gaba.FooterHelpItem{
				{ButtonName: "Menu", HelpText: "Help"},
				{ButtonName: "A", HelpText: "Select", IsConfirmButton: true},
			}
			return runList(opts)
		}},
	}
}

func keyboardResult(res *gaba.KeyboardResult, err error) (string, error) {
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Text: %q", res.Text), nil
}

func keyboardScenarios() []scenario {
	return []scenario{
		{"General", func() (string, error) { return keyboardResult(gaba.Keyboard("", "Press any button to close")) }},
		{"General, prefilled", func() (string, error) {
			return keyboardResult(gaba.Keyboard("Prefilled text", "Press any button to close"))
		}},
		{"URL, 5 shortcuts", func() (string, error) {
			return keyboardResult(gaba.Keyboard("", "Press any button to close", gaba.KeyboardLayoutURL))
		}},
		{"URL, 10 default shortcuts", func() (string, error) {
			return keyboardResult(gaba.URLKeyboard("", "Press any button to close"))
		}},
		{"URL, custom shortcuts", func() (string, error) {
			return keyboardResult(gaba.URLKeyboard("", "Press any button to close", gaba.URLKeyboardConfig{
				Shortcuts: []gaba.URLShortcut{{Value: "https://", SymbolValue: "http://"}, {Value: ".lan", SymbolValue: ":8123"}},
			}))
		}},
		{"Numeric", func() (string, error) {
			return keyboardResult(gaba.Keyboard("", "Press any button to close", gaba.KeyboardLayoutNumeric))
		}},
	}
}

func confirmFooter() []gaba.FooterHelpItem {
	return []gaba.FooterHelpItem{
		{ButtonName: "B", HelpText: "No"},
		{ButtonName: "A", HelpText: "Yes", IsConfirmButton: true},
	}
}

func confirmResult(res *gaba.ConfirmationResult, err error) (string, error) {
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Confirmed: %v", res.Confirmed), nil
}

func confirmationScenarios() []scenario {
	return []scenario{
		{"Short message", func() (string, error) {
			return confirmResult(gaba.ConfirmationMessage("Delete this save file?", confirmFooter(), gaba.MessageOptions{}))
		}},
		{"Long wrapped message", func() (string, error) {
			msg := strings.Repeat("This message is long enough to wrap across several lines on a small screen. ", 5)
			return confirmResult(gaba.ConfirmationMessage(msg, confirmFooter(), gaba.MessageOptions{}))
		}},
		{"Image and message", func() (string, error) {
			path, _ := testImage()
			return confirmResult(gaba.ConfirmationMessage("Use this artwork?", confirmFooter(), gaba.MessageOptions{ImagePath: path}))
		}},
		{"Image only", func() (string, error) {
			path, _ := testImage()
			return confirmResult(gaba.ConfirmationMessage("", confirmFooter(), gaba.MessageOptions{ImagePath: path}))
		}},
		{"X confirms, Y cancels", func() (string, error) {
			return confirmResult(gaba.ConfirmationMessage("Press X to confirm or Y to cancel.\nA and B should do nothing.", []gaba.FooterHelpItem{
				{ButtonName: "Y", HelpText: "Cancel"},
				{ButtonName: "X", HelpText: "Confirm", IsConfirmButton: true},
			}, gaba.MessageOptions{ConfirmButton: constants.VirtualButtonX, CancelButton: constants.VirtualButtonY}))
		}},
		{"With status bar", func() (string, error) {
			return confirmResult(gaba.ConfirmationMessage("Status bar in the corner", confirmFooter(), gaba.MessageOptions{
				StatusBar: gaba.StatusBarOptions{Enabled: true, ShowTime: true},
			}))
		}},
	}
}

func selectionResult(res *gaba.SelectionMessageResult, err error) (string, error) {
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Index %d, value %v", res.SelectedIndex, res.SelectedValue), nil
}

func selectionFooter() []gaba.FooterHelpItem {
	return []gaba.FooterHelpItem{
		{ButtonName: "B", HelpText: "Back"},
		{ButtonName: "A", HelpText: "Choose", IsConfirmButton: true},
	}
}

func selectionScenarios() []scenario {
	regions := []gaba.SelectionOption{
		{DisplayName: "World", Value: "w"},
		{DisplayName: "Europe", Description: "Releases from Europe", Value: "eu"},
		{DisplayName: "Japan", Value: "jp"},
		{DisplayName: "North America", Description: "Releases from North America, which is a longer description that wraps onto a second line", Value: "na"},
		{DisplayName: "Asia", Value: "as"},
	}
	return []scenario{
		{"Five options with descriptions", func() (string, error) {
			return selectionResult(gaba.SelectionMessage("Pick a region", regions, selectionFooter(), gaba.SelectionMessageSettings{InitialSelection: 1}))
		}},
		{"Two options", func() (string, error) {
			return selectionResult(gaba.SelectionMessage("Keep these settings?", []gaba.SelectionOption{
				{DisplayName: "Keep", Value: true}, {DisplayName: "Revert", Value: false},
			}, selectionFooter(), gaba.SelectionMessageSettings{}))
		}},
		{"One option", func() (string, error) {
			return selectionResult(gaba.SelectionMessage("Only one choice", []gaba.SelectionOption{{DisplayName: "OK", Value: 1}}, selectionFooter(), gaba.SelectionMessageSettings{}))
		}},
		{"Back disabled", func() (string, error) {
			return selectionResult(gaba.SelectionMessage("You must pick one, B does nothing", regions, []gaba.FooterHelpItem{
				{ButtonName: "A", HelpText: "Choose", IsConfirmButton: true},
			}, gaba.SelectionMessageSettings{DisableBackButton: true}))
		}},
		{"Very long option names", func() (string, error) {
			return selectionResult(gaba.SelectionMessage("Names that do not fit", []gaba.SelectionOption{
				{DisplayName: "An extremely long option name", Value: 1},
				{DisplayName: "Another extremely long option", Value: 2},
				{DisplayName: "And a third very long one", Value: 3},
			}, selectionFooter(), gaba.SelectionMessageSettings{}))
		}},
	}
}

func processResult(v string, err error) (string, error) {
	return v, err
}

func processScenarios() []scenario {
	return []scenario{
		{"Two second task", func() (string, error) {
			return processResult(gaba.ProcessMessage("Working...", gaba.ProcessMessageOptions{}, func() (string, error) {
				time.Sleep(2 * time.Second)
				return "finished", nil
			}))
		}},
		{"Progress bar, 6 seconds", func() (string, error) {
			var p atomic.Float64
			return processResult(gaba.ProcessMessage("Downloading", gaba.ProcessMessageOptions{ShowProgressBar: true, Progress: &p}, func() (string, error) {
				for i := 1; i <= 60; i++ {
					time.Sleep(100 * time.Millisecond)
					p.Store(float64(i) / 60)
				}
				return "downloaded", nil
			}))
		}},
		{"Cancellable with B", func() (string, error) {
			var p atomic.Float64
			return processResult(gaba.ProcessMessage("Press B to cancel", gaba.ProcessMessageOptions{
				ShowProgressBar: true,
				Progress:        &p,
				CancelButton:    constants.VirtualButtonB,
				FooterHelpItems: []gaba.FooterHelpItem{{ButtonName: "B", HelpText: "Cancel"}},
			}, func() (string, error) {
				for i := 1; i <= 100; i++ {
					time.Sleep(100 * time.Millisecond)
					p.Store(float64(i) / 100)
				}
				return "ran to the end", nil
			}))
		}},
		{"Task that fails", func() (string, error) {
			return processResult(gaba.ProcessMessage("This will fail", gaba.ProcessMessageOptions{}, func() (string, error) {
				time.Sleep(time.Second)
				return "", errors.New("simulated failure")
			}))
		}},
		{"Instant task", func() (string, error) {
			return processResult(gaba.ProcessMessage("Instant", gaba.ProcessMessageOptions{}, func() (string, error) {
				return "done at once", nil
			}))
		}},
		{"Progress bar with no progress", func() (string, error) {
			return processResult(gaba.ProcessMessage("No progress value", gaba.ProcessMessageOptions{ShowProgressBar: true}, func() (string, error) {
				time.Sleep(2 * time.Second)
				return "empty bar, no crash", nil
			}))
		}},
		{"Image, natural size", func() (string, error) {
			_, data := testImage()
			return processResult(gaba.ProcessMessage("Loading artwork", gaba.ProcessMessageOptions{ImageBytes: data}, func() (string, error) {
				time.Sleep(2 * time.Second)
				return "image shown", nil
			}))
		}},
		{"Image, message and bar", func() (string, error) {
			_, data := testImage()
			var p atomic.Float64
			return processResult(gaba.ProcessMessage("Installing with a message that is long enough to wrap onto more than one line", gaba.ProcessMessageOptions{
				ImageBytes: data, ShowProgressBar: true, Progress: &p, ShowThemeBackground: true,
			}, func() (string, error) {
				for i := 1; i <= 30; i++ {
					time.Sleep(100 * time.Millisecond)
					p.Store(float64(i) / 30)
				}
				return "installed", nil
			}))
		}},
	}
}

func toastScenarios() []scenario {
	return []scenario{
		{"Bottom", func() (string, error) {
			gaba.ShowToast("Saved to the bottom of the screen", gaba.ToastOptions{Position: gaba.ToastBottom})
			return "Toast at the bottom for " + gaba.DefaultToastDuration.String(), nil
		}},
		{"Top", func() (string, error) {
			gaba.ShowToast("A toast at the top", gaba.ToastOptions{Position: gaba.ToastTop})
			return "Toast at the top for " + gaba.DefaultToastDuration.String(), nil
		}},
		{"Center", func() (string, error) {
			gaba.ShowToast("A toast in the center", gaba.ToastOptions{Position: gaba.ToastCenter})
			return "Toast in the center for " + gaba.DefaultToastDuration.String(), nil
		}},
		{"Three queued", func() (string, error) {
			gaba.ShowToast("First of three", gaba.ToastOptions{})
			gaba.ShowToast("Second of three, at the top", gaba.ToastOptions{Position: gaba.ToastTop})
			gaba.ShowToast("Third of three, in the center", gaba.ToastOptions{Position: gaba.ToastCenter})
			return "Three toasts queued, shown one after another", nil
		}},
		{"6 s toast while a List is open", func() (string, error) {
			gaba.ShowToast("This toast stays for 6 seconds", gaba.ToastOptions{Duration: 6 * time.Second})
			if _, err := runList(gaba.DefaultListOptions("Toast over a List", numbered("Item", 20))); err != nil && !errors.Is(err, gaba.ErrCancelled) {
				return "", err
			}
			return "6 s toast shown over a List", nil
		}},
		{"Clear", func() (string, error) {
			gaba.ShowToast("Cleared after 2 seconds", gaba.ToastOptions{Duration: 10 * time.Second})
			gaba.ShowToast("Queued, never shown", gaba.ToastOptions{Duration: 10 * time.Second})
			return processResult(gaba.ProcessMessage("Clearing toasts in 2 seconds", gaba.ProcessMessageOptions{}, func() (string, error) {
				time.Sleep(2 * time.Second)
				gaba.ClearToasts()
				time.Sleep(1500 * time.Millisecond)
				return "ClearToasts removed the shown and the queued toast", nil
			}))
		}},
	}
}
