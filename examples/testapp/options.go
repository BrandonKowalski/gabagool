package main

import (
	"fmt"
	"strings"
	"sync/atomic"

	gaba "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/veandco/go-sdl2/sdl"
)

func standard(label string, values ...string) gaba.ItemWithOptions {
	opts := make([]gaba.Option, len(values))
	for i, v := range values {
		opts[i] = gaba.Option{DisplayName: v, Value: v}
	}
	return gaba.ItemWithOptions{Item: gaba.MenuItem{Text: label}, Options: opts}
}

func optionsSummary(res *gaba.OptionsListResult, err error) (string, error) {
	if err != nil {
		return "", err
	}
	lines := []string{fmt.Sprintf("Action %d, selected row %d", res.Action, res.Selected)}
	for _, it := range res.Items {
		if len(it.Options) == 0 {
			continue
		}
		o := it.Options[it.SelectedOption]
		if o.Type == gaba.OptionTypeClickable {
			continue
		}
		v := fmt.Sprintf("%v", o.Value)
		if c, ok := o.Value.(sdl.Color); ok {
			v = fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
		}
		if o.Masked {
			v = strings.Repeat("*", len([]rune(v)))
		}
		lines = append(lines, it.Item.Text+": "+v)
	}
	return strings.Join(lines, "\n"), nil
}

func optionsFooter() []gaba.FooterHelpItem {
	return []gaba.FooterHelpItem{
		{ButtonName: "B", HelpText: "Back"},
		{ButtonName: "X", HelpText: "Pick"},
		{ButtonName: "Start", HelpText: "Save", IsConfirmButton: true},
	}
}

func settingsItems() []gaba.ItemWithOptions {
	advanced := &atomic.Bool{}
	toggle := standard("Show advanced", "Off", "On")
	for i := range toggle.Options {
		toggle.Options[i].OnUpdate = func(v any) { advanced.Store(v == "On") }
	}
	hidden := func(it gaba.ItemWithOptions) gaba.ItemWithOptions {
		it.VisibleWhen = advanced
		return it
	}
	return []gaba.ItemWithOptions{
		standard("Language", "English", "Deutsch", "Francais", "Espanol", "Nihongo"),
		standard("Theme", "Dark", "Light", "System"),
		{Item: gaba.MenuItem{Text: "Player name"}, Options: []gaba.Option{{
			DisplayName: "Player", Value: "Player", Type: gaba.OptionTypeKeyboard, KeyboardPrompt: "Player",
		}}},
		{Item: gaba.MenuItem{Text: "Password"}, Options: []gaba.Option{{
			DisplayName: "hunter2", Value: "hunter2", Type: gaba.OptionTypeKeyboard, KeyboardPrompt: "hunter2", Masked: true,
		}}},
		{Item: gaba.MenuItem{Text: "Server URL"}, Options: []gaba.Option{{
			DisplayName: "http://192.168.1.10:8080", Value: "http://192.168.1.10:8080", Type: gaba.OptionTypeKeyboard,
			KeyboardPrompt: "http://192.168.1.10:8080", KeyboardLayout: gaba.KeyboardLayoutURL,
		}}},
		{Item: gaba.MenuItem{Text: "Accent color"}, Options: []gaba.Option{{
			DisplayName: "#008080", Value: sdl.Color{R: 0, G: 128, B: 128, A: 255}, Type: gaba.OptionTypeColorPicker,
		}}},
		toggle,
		hidden(standard("Advanced: frame skip", "0", "1", "2", "3")),
		hidden(standard("Advanced: audio latency", "Low", "Normal", "High")),
		standard("A label long enough that it has to be cut off on small screens", "and a value that is also far too long to fit"),
		{Item: gaba.MenuItem{Text: "Reset everything"}, Options: []gaba.Option{{DisplayName: "Run", Type: gaba.OptionTypeClickable}}},
	}
}

func optionsScenarios() []scenario {
	return []scenario{
		{"Settings, every option type", func() (string, error) {
			return optionsSummary(gaba.OptionsList("Settings", gaba.OptionListSettings{
				FooterHelpItems:  optionsFooter(),
				ListPickerButton: constants.VirtualButtonX,
			}, settingsItems()))
		}},
		{"Long list, starts at row 25", func() (string, error) {
			items := make([]gaba.ItemWithOptions, 40)
			for i := range items {
				items[i] = standard(fmt.Sprintf("Setting %02d", i+1), "Off", "On", "Auto")
			}
			return optionsSummary(gaba.OptionsList("Many settings", gaba.OptionListSettings{
				FooterHelpItems:      optionsFooter(),
				ListPickerButton:     constants.VirtualButtonX,
				InitialSelectedIndex: 24,
			}, items))
		}},
		{"List picker on A, small title", func() (string, error) {
			return optionsSummary(gaba.OptionsList("Picker on A", gaba.OptionListSettings{
				FooterHelpItems:  optionsFooter(),
				ListPickerButton: constants.VirtualButtonA,
				UseSmallTitle:    true,
			}, []gaba.ItemWithOptions{
				standard("Language", "English", "Deutsch", "Francais", "Espanol", "Nihongo"),
				standard("Region", "World", "Europe", "Japan", "North America"),
			}))
		}},
		{"Action buttons, back disabled", func() (string, error) {
			return optionsSummary(gaba.OptionsList("Actions", gaba.OptionListSettings{
				DisableBackButton:     true,
				ActionButton:          constants.VirtualButtonX,
				SecondaryActionButton: constants.VirtualButtonY,
				FooterHelpItems: []gaba.FooterHelpItem{
					{ButtonName: "X", HelpText: "Action"},
					{ButtonName: "Y", HelpText: "Other"},
					{ButtonName: "Start", HelpText: "Save", IsConfirmButton: true},
				},
			}, []gaba.ItemWithOptions{standard("Volume", "Low", "Medium", "High")}))
		}},
	}
}

func diagnosticScenarios() []scenario {
	return []scenario{
		{"SDL and renderer info", func() (string, error) {
			var linked sdl.Version
			sdl.GetVersion(&linked)
			lines := []string{
				fmt.Sprintf("SDL compiled %d.%d.%d, linked %d.%d.%d", sdl.MAJOR_VERSION, sdl.MINOR_VERSION, sdl.PATCHLEVEL, linked.Major, linked.Minor, linked.Patch),
			}
			if w := gaba.GetWindow(); w != nil {
				lines = append(lines, fmt.Sprintf("Window %dx%d", w.GetWidth(), w.GetHeight()))
				if info, err := w.Renderer.GetInfo(); err == nil {
					lines = append(lines, fmt.Sprintf("Renderer %s, vsync %v", info.Name, info.Flags&sdl.RENDERER_PRESENTVSYNC != 0))
				}
			}
			lines = append(lines, "Log: "+logPath)
			return strings.Join(lines, "\n"), nil
		}},
	}
}
