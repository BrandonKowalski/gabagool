package gabagool

import (
	"errors"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
)

type KeyboardLayout = ui.KeyboardLayout

const (
	KeyboardLayoutGeneral = ui.KeyboardLayoutGeneral
	KeyboardLayoutURL     = ui.KeyboardLayoutURL
	KeyboardLayoutNumeric = ui.KeyboardLayoutNumeric
)

type URLShortcut = ui.URLShortcut

// URLKeyboardConfig holds configuration for the URL keyboard.
type URLKeyboardConfig struct {
	// Shortcuts to display on the URL keyboard (up to 10).
	// 1-5 shortcuts: single row layout
	// 6-10 shortcuts: two row layout
	// If empty, 10 default shortcuts are used (two rows).
	Shortcuts []URLShortcut
}

const maxURLShortcuts = 10

var defaultURLShortcuts = []URLShortcut{
	{Value: "https://", SymbolValue: "http://"},
	{Value: "www.", SymbolValue: "ftp://"},
	{Value: ".com", SymbolValue: ".co"},
	{Value: ".org", SymbolValue: ".tv"},
	{Value: ".net", SymbolValue: ".me"},
	{Value: ".io", SymbolValue: ".gg"},
	{Value: ".dev", SymbolValue: ".uk"},
	{Value: ".app", SymbolValue: ".de"},
	{Value: ".edu", SymbolValue: ".ca"},
	{Value: ".gov", SymbolValue: ".au"},
}

// KeyboardResult represents the result of the Keyboard component.
type KeyboardResult struct {
	Text string
}

// Keyboard displays a virtual keyboard for text input.
// An optional layout parameter can be provided to use a specific keyboard layout.
// If no layout is specified, KeyboardLayoutGeneral is used.
// Returns ErrCancelled if the user exits without pressing Enter.
func Keyboard(initialText string, helpExitText string, layout ...KeyboardLayout) (*KeyboardResult, error) {
	return runKeyboardScreen(keyboardScreen(initialText, helpExitText, layout...))
}

// URLKeyboard displays a URL-optimized keyboard with customizable shortcuts.
// If 1-5 shortcuts are provided, a single row of shortcuts is shown.
// If 6-10 shortcuts are provided, two rows of shortcuts are shown.
// If no config is provided, 10 default shortcuts are used (two rows).
// Returns ErrCancelled if the user exits without pressing Enter.
func URLKeyboard(initialText string, helpExitText string, config ...URLKeyboardConfig) (*KeyboardResult, error) {
	return runKeyboardScreen(urlKeyboardScreen(initialText, helpExitText, config...))
}

func keyboardScreen(initialText, helpExitText string, layout ...KeyboardLayout) *KeyboardScreen {
	selected := KeyboardLayoutGeneral
	if len(layout) > 0 {
		selected = layout[0]
	}
	return NewKeyboardScreen(initialText, helpExitText, selected, nil)
}

func urlKeyboardScreen(initialText, helpExitText string, config ...URLKeyboardConfig) *KeyboardScreen {
	shortcuts := defaultURLShortcuts
	if len(config) > 0 && len(config[0].Shortcuts) > 0 {
		shortcuts = config[0].Shortcuts[:min(len(config[0].Shortcuts), maxURLShortcuts)]
	}
	return NewKeyboardScreen(initialText, helpExitText, KeyboardLayoutURL, shortcuts)
}

func runKeyboardScreen(s *KeyboardScreen) (*KeyboardResult, error) {
	err := Run(s)
	s.Field.Close()
	s.Keyboard.Close()
	if errors.Is(err, ErrQuit) {
		return nil, ErrCancelled
	}
	if err != nil {
		return nil, err
	}
	return s.Result()
}
