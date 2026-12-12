package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	gaba "github.com/BrandonKowalski/gabagool/v3/pkg/gabagool"
)

type scenario struct {
	name string
	run  func() (string, error)
}

type section struct {
	name      string
	scenarios []scenario
}

const maxSummaryLines = 6

var (
	logPath string
	only    string
)

func sections() []section {
	return []section{
		{"Lists", listScenarios()},
		{"Keyboards", keyboardScenarios()},
		{"Confirmation", confirmationScenarios()},
		{"Selection", selectionScenarios()},
		{"Process", processScenarios()},
		{"Options List", optionsScenarios()},
		{"Detail", detailScenarios()},
		{"Downloads", downloadScenarios()},
		{"Toasts", toastScenarios()},
		{"Input", inputScenarios()},
		{"Diagnostics", diagnosticScenarios()},
	}
}

func main() {
	defaultLog := filepath.Join(exeDir(), "logs", "gabagool-test.log")
	flag.StringVar(&logPath, "log", defaultLog, "log file path")
	flag.StringVar(&only, "run", "", "run one scenario by Section/Name and exit")
	flag.Parse()

	gaba.Init(gaba.Options{
		WindowTitle:    "gabagool v3 test",
		ShowBackground: true,
		IsNextUI:       os.Getenv("PLATFORM") != "",
		LogPath:        logPath,
	})
	defer gaba.Close()

	gaba.GetLogger().Info("test app started", "log", logPath)
	if only != "" {
		runOne(only)
		return
	}
	runMenu("gabagool v3", sections())
}

func runOne(path string) {
	for _, s := range sections() {
		for _, sc := range s.scenarios {
			if s.name+"/"+sc.name == path {
				summary, err := sc.run()
				fmt.Printf("%s: %q %v\n", path, summary, err)
				return
			}
		}
	}
	fmt.Fprintf(os.Stderr, "unknown scenario %q\n", path)
	for _, s := range sections() {
		for _, sc := range s.scenarios {
			fmt.Fprintf(os.Stderr, "  %s/%s\n", s.name, sc.name)
		}
	}
	os.Exit(2)
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func runMenu(title string, all []section) {
	selected, start := 0, 0
	for {
		items := make([]gaba.MenuItem, len(all))
		for i, s := range all {
			items[i] = gaba.MenuItem{Text: s.name}
		}
		opts := gaba.DefaultListOptions(title, items)
		opts.SelectedIndex, opts.VisibleStartIndex = selected, start
		opts.FooterHelpItems = []gaba.FooterHelpItem{
			{ButtonName: "B", HelpText: "Quit"},
			{ButtonName: "A", HelpText: "Open", IsConfirmButton: true},
		}
		res, err := gaba.List(opts)
		if err != nil || len(res.Selected) == 0 {
			return
		}
		selected = res.Selected[0]
		start = max(selected-res.VisiblePosition, 0)
		runSection(all[selected])
	}
}

func runSection(s section) {
	selected, start := 0, 0
	for {
		items := make([]gaba.MenuItem, len(s.scenarios))
		for i, sc := range s.scenarios {
			items[i] = gaba.MenuItem{Text: sc.name}
		}
		opts := gaba.DefaultListOptions(s.name, items)
		opts.SelectedIndex, opts.VisibleStartIndex = selected, start
		opts.FooterHelpItems = []gaba.FooterHelpItem{
			{ButtonName: "B", HelpText: "Back"},
			{ButtonName: "A", HelpText: "Run", IsConfirmButton: true},
		}
		res, err := gaba.List(opts)
		if err != nil || len(res.Selected) == 0 {
			return
		}
		selected = res.Selected[0]
		start = max(selected-res.VisiblePosition, 0)
		sc := s.scenarios[selected]
		summary, runErr := sc.run()
		report(s.name+" / "+sc.name, summary, runErr)
	}
}

func report(name, summary string, err error) {
	status := "ok"
	switch {
	case errors.Is(err, gaba.ErrCancelled):
		status = "cancelled"
	case err != nil:
		status = "error: " + err.Error()
	}
	gaba.GetLogger().Info("scenario finished", "scenario", name, "status", status, "result", summary)
	lines := []string{name, "", "Status: " + status}
	if summary != "" {
		shown := strings.Split(summary, "\n")
		if len(shown) > maxSummaryLines {
			more := len(shown) - maxSummaryLines
			shown = append(shown[:maxSummaryLines], fmt.Sprintf("and %d more lines in the log", more))
		}
		lines = append(lines, "")
		lines = append(lines, shown...)
	}
	_, _ = gaba.ConfirmationMessage(strings.Join(lines, "\n"), []gaba.FooterHelpItem{
		{ButtonName: "A", HelpText: "OK", IsConfirmButton: true},
	}, gaba.MessageOptions{})
}
