package ui

import (
	"strings"

	"github.com/veandco/go-sdl2/sdl"
)

type KeyboardLayout int

const (
	KeyboardLayoutGeneral KeyboardLayout = iota
	KeyboardLayoutURL
	KeyboardLayoutNumeric
)

type URLShortcut struct {
	Value       string
	SymbolValue string
}

type keyKind int

const (
	keyChar keyKind = iota
	keyShortcut
	keyBackspace
	keyEnter
	keySpace
	keyShift
	keySymbols
)

type key struct {
	kind   keyKind
	lower  string
	upper  string
	symbol string
	span   int
	flex   bool
	rect   sdl.Rect
}

const (
	wideColumns     = 10
	numericColumns  = 3
	shortcutsPerRow = 5
	glyphBackspace  = "\U000F030D"
	glyphEnter      = "\U000F0311"
	glyphShift      = "\U000F0636"
	symbolsLabel    = "?123"
	lettersLabel    = "abc"
)

var defaultKeyboardURLShortcuts = []URLShortcut{
	{Value: "https://", SymbolValue: "http://"},
	{Value: ".com", SymbolValue: "192.168."},
	{Value: ".local", SymbolValue: ".home"},
	{Value: ".lan", SymbolValue: "10.0."},
	{Value: ".ts.net", SymbolValue: ":8080"},
}

func charRow(lower, upper, symbol string) []*key {
	lo, up, sy := []rune(lower), []rune(upper), []rune(symbol)
	row := make([]*key, len(lo))
	for i := range lo {
		row[i] = &key{kind: keyChar, lower: string(lo[i]), upper: string(up[i]), symbol: string(sy[i]), span: 1}
	}
	return row
}

func letterRow(lower, symbol string) []*key {
	return charRow(lower, strings.ToUpper(lower), symbol)
}

func specialKey(kind keyKind, span int, flex bool) *key {
	return &key{kind: kind, span: span, flex: flex}
}

func shiftRow(lower, symbol string) []*key {
	row := []*key{specialKey(keyShift, 1, true)}
	row = append(row, letterRow(lower, symbol)...)
	return append(row, specialKey(keyBackspace, 1, true))
}

func generalRows() [][]*key {
	return [][]*key{
		charRow("1234567890", "!@#$%^&*()", "!@#$%^&*()"),
		letterRow("qwertyuiop", "`~[]\\|{};:"),
		letterRow("asdfghjkl", "'\"<>?/+=_"),
		shiftRow("zxcvbnm", ",.-€£¥¢"),
		{specialKey(keySymbols, 2, false), specialKey(keySpace, 1, true), specialKey(keyEnter, 2, false)},
	}
}

func shortcutRows(shortcuts []URLShortcut) [][]*key {
	var rows [][]*key
	for start := 0; start < len(shortcuts); start += shortcutsPerRow {
		end := min(start+shortcutsPerRow, len(shortcuts))
		row := make([]*key, 0, end-start)
		for _, s := range shortcuts[start:end] {
			sym := s.SymbolValue
			if sym == "" {
				sym = s.Value
			}
			row = append(row, &key{kind: keyShortcut, lower: s.Value, upper: s.Value, symbol: sym, span: 1, flex: true})
		}
		rows = append(rows, row)
	}
	return rows
}

func urlRows(shortcuts []URLShortcut) [][]*key {
	if len(shortcuts) == 0 {
		shortcuts = defaultKeyboardURLShortcuts
	}
	rows := shortcutRows(shortcuts)
	return append(rows,
		charRow("/:@-_.~?#&", "/:@-_.~?#&", "0123456789"),
		letterRow("qwertyuiop", "qwertyuiop"),
		letterRow("asdfghjkl", "asdfghjkl"),
		shiftRow("zxcvbnm", "zxcvbnm"),
		[]*key{specialKey(keySymbols, 1, true), specialKey(keyEnter, 1, true)},
	)
}

func numericRows() [][]*key {
	return [][]*key{
		charRow("123", "123", "123"),
		charRow("456", "456", "456"),
		charRow("789", "789", "789"),
		{specialKey(keyBackspace, 1, false), charRow("0", "0", "0")[0], specialKey(keyEnter, 1, false)},
	}
}

func layoutRows(layout KeyboardLayout, shortcuts []URLShortcut) ([][]*key, int) {
	switch layout {
	case KeyboardLayoutURL:
		return urlRows(shortcuts), wideColumns
	case KeyboardLayoutNumeric:
		return numericRows(), numericColumns
	default:
		return generalRows(), wideColumns
	}
}
