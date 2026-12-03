package gabagool

import (
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
)

type TimeFormat = ui.TimeFormat

const (
	TimeFormat24Hour = ui.TimeFormat24Hour
	TimeFormat12Hour = ui.TimeFormat12Hour
)

type DynamicStatusBarIcon = ui.DynamicStatusBarIcon

func NewDynamicStatusBarIcon(initialText string) *DynamicStatusBarIcon {
	return ui.NewDynamicStatusBarIcon(initialText)
}

type StatusBarIcon = ui.StatusBarIcon

type StatusBarOptions = ui.StatusBarOptions

func DefaultStatusBarOptions() StatusBarOptions {
	return ui.DefaultStatusBarOptions()
}
