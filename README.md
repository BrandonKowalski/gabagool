<!-- trunk-ignore-all(markdownlint/MD033) -->
<!-- trunk-ignore(markdownlint/MD041) -->
<div align="center">

# gabagool

A Go-based UI library for building graphical interfaces on retro gaming handhelds that support SDL2.

![Bring it here](./.github/resources/gabagool.gif)

> 🇮🇹 (Chase, Grey, & HBO Home Entertainment, 1999–2007) 🇮🇹

[![license-badge-img]][license-badge]
[![godoc-badge-img]][godoc-badge]
[![stars-badge-img]][stars-badge]

</div>

---

## Features

- **Ready-made screens** - Lists, option menus, detail pages, keyboards, dialogs, downloads and progress, each a single blocking call
- **Smooth drawing** - Screens share one frame loop with animated scrolling, marquees for long text and key repeat
- **Custom screens** - Build your own from the `ui` package, or swap parts of the built-in ones
- **Toasts** - Queued messages drawn over whichever screen is open
- **Input handling** - Virtual buttons, custom mappings, chords, sequences and a mapping wizard
- **Router-based navigation** - Screen transitions with explicit data flow
- **Responsive design** - Fonts and spacing scale with the screen width, and the display can be rotated
- **Image support** - PNG, JPEG and SVG
- **Platform support** - NextUI theming, fonts and power button handling

---

## Installation

gabagool needs Go 1.24 or newer and the SDL2 libraries.

#### macOS (Homebrew)

```bash
brew install sdl2 sdl2_image sdl2_ttf sdl2_gfx
```

#### Linux (Debian/Ubuntu)

```bash
sudo apt-get install libsdl2-dev libsdl2-image-dev libsdl2-ttf-dev libsdl2-gfx-dev
```

### Install the package

```bash
go get github.com/BrandonKowalski/gabagool/v3
```

---

## Quick Start

```go
package main

import (
	"fmt"

	gaba "github.com/BrandonKowalski/gabagool/v3/pkg/gabagool"
)

func main() {
	gaba.Init(gaba.Options{
		WindowTitle:    "My App",
		ShowBackground: true,
		IsNextUI:       true,
	})
	defer gaba.Close()

	options := gaba.DefaultListOptions("Main Menu", []gaba.MenuItem{
		{Text: "Option 1"},
		{Text: "Option 2"},
		{Text: "Option 3"},
	})
	options.FooterHelpItems = []gaba.FooterHelpItem{
		{ButtonName: "B", HelpText: "Quit"},
		{ButtonName: "A", HelpText: "Select"},
	}

	result, err := gaba.List(options)
	if err != nil || len(result.Selected) == 0 {
		return
	}

	fmt.Println(result.Items[result.Selected[0]].Text)
}
```

Leave `IsNextUI` off when the app runs on anything other than NextUI. `PrimaryThemeColorHex` then sets the accent color.

To run on a desktop, set `ENVIRONMENT=DEV`. This opens a 1024x768 window, and `WINDOW_WIDTH` and `WINDOW_HEIGHT` change its size:

```bash
ENVIRONMENT=DEV WINDOW_WIDTH=640 WINDOW_HEIGHT=480 go run .
```

| Key         | Button     | Key    | Button |
|-------------|------------|--------|--------|
| Arrow keys  | D-pad      | L      | L1     |
| A, B, X, Y  | A, B, X, Y | R      | R1     |
| Return      | Start      | ;      | L2     |
| Space       | Select     | T      | R2     |
| H           | Menu       |        |        |

---

## Upgrading from v2

1. Change the import path from `gabagool/v2` to `gabagool/v3`.
2. The default shortcuts on the 10-key URL keyboard are now aimed at home servers (`192.168.`, `.local`, `:8080`). Pass your own through `URLKeyboardConfig` if you relied on the old ones.
3. If you draw through `GetWindow()`, `Present()` is gone. Use `PresentFrame()`, or write a [custom screen](#custom-screens).
4. Remove `FooterText` and `FooterColor` from `ListOptions` and `ProcessInput` from `ProcessMessageOptions`. They had no effect and are gone. Use `FooterHelpItems` for footer hints.

The other functions and option structs from v2.30 keep their names and fields. The drawing underneath them was rewritten, so check your screens on a device after upgrading.

---

## Components

Each component is a function that blocks until the user is done with the screen.

### List

`List` shows a scrollable list. Start from `DefaultListOptions` and assign buttons for the features you want: multi-select, select all, reorder, help overlay, and up to three action buttons. `result.Action` says how the user left the list, and `result.Selected` holds the chosen indices.

Two `MenuItem` fields are new in v3:

- `Header` draws the row as a dimmed section heading with a rule beside it. The cursor skips headers, and they never appear in results.
- `Value` draws dimmed text at the right edge of the row.

```go
options := gaba.DefaultListOptions("Library", []gaba.MenuItem{
	{Text: "Handhelds", Header: true},
	{Text: "Game Boy", Value: "128"},
	{Text: "Game Gear", Value: "42"},
	{Text: "Consoles", Header: true},
	{Text: "Super Nintendo", Value: "310"},
})
options.MultiSelectButton = constants.VirtualButtonSelect
options.FooterHelpItems = []gaba.FooterHelpItem{
	{ButtonName: "B", HelpText: "Back"},
	{ButtonName: "A", HelpText: "Select"},
	{ButtonName: "Start", HelpText: "Confirm", MultiSelectOnly: true},
}
result, err := gaba.List(options)
```

Indices count header rows, so `result.Selected` always indexes into the slice you passed in.

To reopen a list where the user left it, set `SelectedIndex` to `result.Selected[0]` and `VisibleStartIndex` to `result.Selected[0] - result.VisiblePosition`.

`OnL1` and `OnR1` take the current index and return the index to jump to. They are ignored in multi-select mode.

### Graph List

`GraphList` is a list with colored lanes, dots and fork lines down the left side, for histories that branch. Order rows newest first. `ParentID` links a row to one further down, and 0 means it has no parent.

```go
rows := []gaba.GraphRow{
	{ID: 3, ParentID: 1, Lane: 1, Text: "Boss retry"},
	{ID: 2, ParentID: 1, Lane: 0, Text: "Level 2", Current: true},
	{ID: 1, Lane: 0, Text: "Level 1"},
}
result, err := gaba.GraphList(gaba.DefaultGraphListOptions("Save history", rows, 2))
```

With `MoreAvailable` set, moving onto the last row returns `GraphListLoadMore`. Append more rows and call `GraphList` again with the returned `Selected` and `VisibleStartIndex`.

### Options List

`OptionsList` is a settings menu. Each row holds one or more `Option` values, and left and right cycle through them.

| Type                    | Behavior                                             |
|-------------------------|------------------------------------------------------|
| `OptionTypeStandard`    | A fixed choice                                       |
| `OptionTypeKeyboard`    | A opens a keyboard. `Masked` hides the text          |
| `OptionTypeColorPicker` | A opens a 5x5 grid of colors                         |
| `OptionTypeClickable`   | A closes the menu with `ListActionSelected`          |

```go
settings := gaba.OptionListSettings{
	ListPickerButton: constants.VirtualButtonX,
	FooterFor: func(items []gaba.ItemWithOptions, selected int) []gaba.FooterHelpItem {
		footer := []gaba.FooterHelpItem{
			{ButtonName: "B", HelpText: "Back"},
			{ButtonName: "Start", HelpText: "Save"},
		}
		if selected >= 0 && len(items[selected].Options) > 1 {
			footer = append(footer, gaba.FooterHelpItem{ButtonName: "X", HelpText: "Choices"})
		}
		return footer
	},
}
result, err := gaba.OptionsList("Settings", settings, []gaba.ItemWithOptions{
	{Item: gaba.MenuItem{Text: "Display", Header: true}},
	{
		Item: gaba.MenuItem{Text: "Theme"},
		Options: []gaba.Option{
			{DisplayName: "Dark", Value: "dark"},
			{DisplayName: "Light", Value: "light"},
		},
	},
})
```

- `FooterFor` rebuilds the footer after every button press, so hints can follow the cursor. It replaces `FooterHelpItems`. `selected` is -1 when no row can be selected.
- `ListPickerButton` opens the choices for a row as a full list.
- `ActionButton` set to A closes the menu with `ListActionTriggered` when the row holds a standard option.
- `Visible` or `VisibleWhen` hides a row, for example based on another option's `OnUpdate`.
- Start closes the menu with `ListActionConfirmed`. `ConfirmButton` changes the button.

### Detail Screen

`DetailScreen` shows a scrolling page of sections: slideshows, images, key and value info, descriptions, dropdowns and tables. Start from `DefaultInfoScreenOptions` and build sections with the `New...Section` functions. Dropdown choices come back in `result.DropdownSelections`.

An image section can load while the page is open. It shows a progress bar if the load takes longer than half a second, and takes up no space if the load fails:

```go
load := gaba.NewImageLoad()
go func() {
	path, err := fetchCover(load.SetProgress)
	if err != nil {
		load.Fail()
		return
	}
	load.Ready(path)
}()

options := gaba.DefaultInfoScreenOptions()
options.Sections = []gaba.Section{
	gaba.NewLoadingImageSection("", "Loading cover", load, 400, 300, constants.TextAlignCenter),
	gaba.NewInfoSection("Info", []gaba.MetadataItem{{Label: "Year", Value: "1989"}}),
	gaba.NewDescriptionSection("About", "A puzzle game about falling blocks."),
}
result, err := gaba.DetailScreen("Tetris", options, []gaba.FooterHelpItem{
	{ButtonName: "B", HelpText: "Back"},
	{ButtonName: "A", HelpText: "Play"},
})
```

### Keyboard

`Keyboard` takes the initial text, the text shown at the bottom of its help overlay, and an optional layout: `KeyboardLayoutGeneral`, `KeyboardLayoutURL` or `KeyboardLayoutNumeric`. `URLKeyboard` takes up to 10 shortcuts of your own.

```go
result, err := gaba.Keyboard("", "Press any button to close")

result, err = gaba.URLKeyboard("https://", "Press any button to close", gaba.URLKeyboardConfig{
	Shortcuts: []gaba.URLShortcut{
		{Value: ".com", SymbolValue: ".net"},
		{Value: ".local", SymbolValue: ":8080"},
	},
})
```

Start accepts the text, Y cancels, B deletes, L1 and R1 move the text cursor, and Menu shows help.

### Confirmation Message

`ConfirmationMessage` asks the user to confirm or cancel, with an optional image above the text. Cancelling returns `ErrCancelled`.

### Selection Message

`SelectionMessage` shows a message with choices to move between using left and right. A choice with a `Description` replaces the message while it is selected.

### Process Message

`ProcessMessage` runs a function in the background, shows a message until it finishes, and returns whatever the function returns.

```go
progress := atomic.NewFloat64(0)
count, err := gaba.ProcessMessage("Scanning library", gaba.ProcessMessageOptions{
	ShowProgressBar: true,
	Progress:        progress,
	CancelButton:    constants.VirtualButtonB,
	FooterHelpItems: []gaba.FooterHelpItem{{ButtonName: "B", HelpText: "Cancel"}},
}, func() (int, error) {
	return scanLibrary(progress.Store)
})
```

`Progress` runs from 0 to 1 and comes from `go.uber.org/atomic`. `CancelButton` closes the screen with `ErrCancelled` but does not stop your function, so signal it yourself if it should end early. `BackgroundColor` fills the screen when `ShowThemeBackground` is off.

### Download Manager

`DownloadManager` downloads files over HTTP, three at a time unless `MaxConcurrent` says otherwise. Give a `Download` a `Fetch` function to do the transfer yourself and only use the progress screen:

```go
result, err := gaba.DownloadManager([]gaba.Download{
	{
		URL:         "https://example.com/box-art.zip",
		Location:    "/tmp/box-art.zip",
		DisplayName: "Box art",
	},
	{
		DisplayName: "Saves",
		Fetch: func(ctx context.Context, report func(done, total int64)) error {
			return syncSaves(ctx, report)
		},
	},
}, nil, gaba.DownloadManagerOptions{AutoContinueOnComplete: true})
```

`Fetch` should return when its context is cancelled, because the screen waits for it. Failed downloads are listed in `result.Failed`, while cancelling returns `ErrCancelled`. The labels on the screen can be replaced through `DownloadManagerOptions` for other languages.

### Toasts

`ShowToast` queues a short message that is drawn over whichever screen is open. It can be called from any goroutine.

```go
gaba.ShowToast("Saved", gaba.ToastOptions{
	Position: gaba.ToastTop,
	Duration: 3 * time.Second,
})
```

Toasts show one at a time, at the bottom for two seconds by default. `ClearToasts` removes the current one and everything queued.

### Status Bar

Most screens accept `StatusBarOptions`, which puts a clock and up to three icons in the top right corner. Icons are text, usually Nerd Font glyphs. Use `NewDynamicStatusBarIcon` for one you want to update from another goroutine, such as battery or WiFi state.

### Footer

`FooterHelpItem` describes one button hint. The hints are labels only and do not bind buttons.

- `Group` pins a hint to the left or right side
- `Show` hides or shows a hint at runtime
- `HelpTextDynamic` changes the text at runtime
- `MultiSelectOnly` shows a hint only while a `List` is in multi-select mode
- `IsConfirmButton` hides a hint while a `List` is in multi-select mode with nothing selected

---

## Errors

Backing out of a screen returns `ErrCancelled`, which `IsCancelled` checks for. `IsInfrastructureError` reports a problem in gabagool itself, such as calling a component before `Init`.

Closing the window ends the current screen:

| Component                                           | Returns                                   |
|-----------------------------------------------------|-------------------------------------------|
| `List`                                              | No error and an empty `Selected`          |
| `OptionsList`                                       | No error and a `Selected` of -1           |
| `ProcessMessage`                                    | Your function's result if it has finished, otherwise zero values |
| `GraphList`, `DetailScreen`, keyboards, dialogs, downloads | `ErrCancelled`                            |
| `Run`                                               | `ErrQuit`                                 |

---

## Input System

gabagool maps physical inputs to virtual buttons, so the same code works across devices.

### Custom Input Mapping

Load a mapping from embedded JSON before calling `Init`:

```go
gaba.SetInputMappingBytes(mappingJSON)
```

Or point `INPUT_MAPPING_PATH` at a JSON file. Embedded bytes win if both are set.

`ShowInputCapture` walks the user through holding each button and returns a mapping you can save:

```go
mapping := gaba.ShowInputCapture(gaba.InputCaptureOptions{})
err := mapping.SaveToJSON("input_mapping.json")
```

On game controllers A and B are swapped by default, and so are X and Y, to match Nintendo-style layouts. `FlipFaceButtons` turns the swap off. `DisabledInputSources` ignores keyboard, controller or joystick events on devices that report the same press twice.

### Button Combos

A chord is a set of buttons pressed together. A sequence is pressed in order. Register them after `Init`:

```go
err := gaba.RegisterChord("quick_menu", []constants.VirtualButton{
	constants.VirtualButtonL1,
	constants.VirtualButtonR1,
}, gaba.ChordOptions{
	Hold:      2 * time.Second,
	Strict:    true,
	OnTrigger: openQuickMenu,
})

err = gaba.RegisterSequence("secret", []constants.VirtualButton{
	constants.VirtualButtonUp,
	constants.VirtualButtonUp,
	constants.VirtualButtonDown,
	constants.VirtualButtonDown,
}, gaba.SequenceOptions{
	OnTrigger: unlockSecret,
})
```

`Hold` is how long a chord must be held before it triggers, and `Strict` stops it from triggering when other buttons are involved. With `Hold` set, `OnTrigger` runs on its own goroutine, so do not open a screen from it.

---

## Multi-Screen Navigation

The `router` package runs an app with several screens. Each screen is a function from an input to a result, and one transition function decides where to go next.

```go
package main

import (
	"errors"
	"log"

	gaba "github.com/BrandonKowalski/gabagool/v3/pkg/gabagool"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/router"
)

const (
	ScreenList router.Screen = iota
	ScreenDetail
)

type ListInput struct {
	Selected     int
	VisibleStart int
}

type ListResult struct {
	Chosen bool
	Name   string
	Resume ListInput
}

type DetailInput struct {
	Name string
}

func showList(in ListInput) (ListResult, error) {
	options := gaba.DefaultListOptions("Games", []gaba.MenuItem{{Text: "Tetris"}, {Text: "Dr. Mario"}})
	options.SelectedIndex = in.Selected
	options.VisibleStartIndex = in.VisibleStart

	res, err := gaba.List(options)
	if errors.Is(err, gaba.ErrCancelled) {
		return ListResult{}, nil
	}
	if err != nil {
		return ListResult{}, err
	}
	if len(res.Selected) == 0 {
		return ListResult{}, nil
	}

	i := res.Selected[0]
	return ListResult{
		Chosen: true,
		Name:   res.Items[i].Text,
		Resume: ListInput{Selected: i, VisibleStart: i - res.VisiblePosition},
	}, nil
}

func showDetail(in DetailInput) error {
	_, err := gaba.DetailScreen(in.Name, gaba.DefaultInfoScreenOptions(), nil)
	if errors.Is(err, gaba.ErrCancelled) {
		return nil
	}
	return err
}

func main() {
	gaba.Init(gaba.Options{WindowTitle: "My App", IsNextUI: true})
	defer gaba.Close()

	r := router.New()

	r.Register(ScreenList, func(input any) (any, error) {
		return showList(input.(ListInput))
	})

	r.Register(ScreenDetail, func(input any) (any, error) {
		return nil, showDetail(input.(DetailInput))
	})

	r.OnTransition(func(from router.Screen, result any, stack *router.Stack) (router.Screen, any) {
		switch from {
		case ScreenList:
			res := result.(ListResult)
			if res.Chosen {
				stack.Push(ScreenList, res.Resume, nil)
				return ScreenDetail, DetailInput{Name: res.Name}
			}
		case ScreenDetail:
			if entry := stack.Pop(); entry != nil {
				return entry.Screen, entry.Input
			}
		}
		return router.ScreenExit, nil
	})

	if err := r.Run(ScreenList, ListInput{}); err != nil {
		log.Println(err)
	}
}
```

---

## Custom Screens

`Run` drives anything that implements `Screen`:

```go
type Screen interface {
	Root() ui.Component
	HandleInput(ev ui.Event) Outcome
	Tick(dt time.Duration) Outcome
}
```

`Root` returns what to draw, built from the `ui` package: `Column`, `Row`, `Split`, `Inset`, `Layers`, `Label`, `Text`, `List`, `Image`, `ProgressBar`, `Footer` and more. `HandleInput` receives presses, releases and repeats, and `Tick` runs once per frame. Returning `Outcome{Done: true}` or an `Err` ends the screen.

```go
type counterScreen struct {
	count  int
	label  *ui.Label
	footer *ui.Footer
}

func (s *counterScreen) Root() ui.Component {
	s.label.Text = fmt.Sprintf("Count: %d", s.count)
	m := ui.T().ScreenMargin
	return ui.Inset(ui.Insets{Top: m, Right: m, Bottom: m, Left: m},
		ui.Column(ui.T().FooterGap, ui.Grow(s.label), s.footer))
}

func (s *counterScreen) HandleInput(ev ui.Event) gaba.Outcome {
	if !ev.Pressed {
		return gaba.Outcome{}
	}
	switch ev.Button {
	case constants.VirtualButtonA:
		s.count++
	case constants.VirtualButtonB:
		return gaba.Outcome{Done: true}
	}
	return gaba.Outcome{}
}

func (s *counterScreen) Tick(dt time.Duration) gaba.Outcome {
	return gaba.Outcome{}
}
```

`ui.NewLabel` and `ui.NewText` take a `*ttf.Font` from `go-sdl2`, so open one with `ttf.OpenFont` after `Init`.

Most built-in components also have a constructor, such as `NewListScreen` or `NewDetailScreen`, that returns the screen without running it. Change its parts, pass it to `Run`, then read `Result`. Call `Close` afterwards on the screens that have it. This puts your own component beside a list:

```go
screen := gaba.NewListScreen(options)
screen.Side = preview
if err := gaba.Run(screen); err != nil {
	return err
}
result, err := screen.Result()
```

Spacing, row height and animation timing come from `ui.Tokens`. Start from `ui.DefaultTokens`, change what you need and pass it as `Tokens` in `Options`. Values are for a 1024 pixel wide screen, and `Init` scales them to the real one.

---

## Configuration

### Environment Variables

| Variable                   | Effect                                                                         |
|----------------------------|--------------------------------------------------------------------------------|
| `ENVIRONMENT`              | `DEV` runs in a desktop window                                                 |
| `WINDOW_WIDTH`             | Window width with `ENVIRONMENT=DEV`                                            |
| `WINDOW_HEIGHT`            | Window height with `ENVIRONMENT=DEV`                                           |
| `NEXTVAL_PATH`             | NextUI theme settings file to load with `ENVIRONMENT=DEV` and `IsNextUI`       |
| `BACKGROUND_PATH`          | Background image to load with `ENVIRONMENT=DEV` and `IsNextUI`                 |
| `SCREENSHOT_PATH`          | Saves a PNG of the window and closes it, with `ENVIRONMENT=DEV`                |
| `SCREENSHOT_FRAME`         | Frame to capture for `SCREENSHOT_PATH`, 30 by default                          |
| `FALLBACK_FONT`            | Font file to use instead of the embedded ones                                  |
| `NITRATES`                 | Any value turns on gabagool's debug logging                                    |
| `INPUT_CAPTURE`            | Any value runs the mapping wizard, saves `custom_input_mapping.json` and exits |
| `INPUT_MAPPING_PATH`       | Input mapping JSON file                                                        |
| `FLIP_FACE_BUTTONS`        | `1` turns off the A/B and X/Y swap                                             |
| `DISABLE_KEYBOARD_INPUT`   | `1` ignores keyboard events                                                    |
| `DISABLE_CONTROLLER_INPUT` | `1` ignores game controller events                                             |
| `DISABLE_JOYSTICK_INPUT`   | `1` ignores raw joystick events                                                |
| `PLATFORM`                 | NextUI platform: `tg5040`, `tg5050`, `my355` or `h700`                         |

### Build Tags

Fonts are embedded in the binary. To make it smaller, leave them out and set `FALLBACK_FONT` on the device:

- `nodefaultfont` drops the font used outside NextUI
- `nonextuifonts` drops the two NextUI fonts

---

## Examples

- [`examples/testapp`](examples/testapp) opens every built-in screen except the graph list, with variants, on a desktop or as a NextUI pak
- [`examples/gallery`](examples/gallery) opens one screen at a time, and `scripts/screenshots.sh OUTDIR` saves each one at several resolutions

<!-- Badges - Italian flag colors: Green (#009246), White (#F4F5F0), Red (#CE2B37) -->

[license-badge-img]: https://img.shields.io/github/license/BrandonKowalski/gabagool?style=for-the-badge&color=009246

[license-badge]: LICENSE

[godoc-badge-img]: https://img.shields.io/badge/godoc-reference-F4F5F0?style=for-the-badge

[godoc-badge]: https://pkg.go.dev/github.com/BrandonKowalski/gabagool/v3

[stars-badge-img]: https://img.shields.io/github/stars/BrandonKowalski/gabagool?style=for-the-badge&color=CE2B37

[stars-badge]: https://github.com/BrandonKowalski/gabagool/stargazers
