package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	gaba "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool"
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
	opts := gaba.ListOptions{
		Title:           "Gallery",
		Items:           items(30),
		FooterHelpItems: footer(),
	}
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
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown scenario %q\n", *scenario)
		os.Exit(2)
	}

	gaba.Init(gaba.Options{
		WindowTitle:    "gabagool gallery",
		ShowBackground: true,
		IsNextUI:       false,
	})
	defer gaba.Close()

	if _, err := gaba.List(opts); err != nil && err != gaba.ErrCancelled {
		fmt.Fprintln(os.Stderr, err)
	}
}
