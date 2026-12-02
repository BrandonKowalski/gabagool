package ui

import (
	"testing"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
)

func TestStatusBarUsesTextCache(t *testing.T) {
	useTestTheme(t)
	before := internal.TextCacheLen()
	sb := &StatusBar{Options: StatusBarOptions{Enabled: true, ShowTime: true}}
	for i := 0; i < 10; i++ {
		drawOnce(t, sb)
	}
	if internal.TextCacheLen()-before > 1 {
		t.Fatal("status bar renders text outside the cache")
	}
}

func TestStatusBarWidthZeroWhenDisabled(t *testing.T) {
	useTestTheme(t)
	sb := &StatusBar{Options: StatusBarOptions{ShowTime: true}}
	if sb.Width() != 0 {
		t.Fatal("disabled status bar has width")
	}
	sb.Options.Enabled = true
	if sb.Width() <= 0 {
		t.Fatal("enabled status bar has no width")
	}
}

func TestStatusBarReadsDynamicIcon(t *testing.T) {
	useTestTheme(t)
	icon := NewDynamicStatusBarIcon("a")
	sb := &StatusBar{Options: StatusBarOptions{Enabled: true, Icons: []StatusBarIcon{{Dynamic: icon}}}}
	narrow := sb.Width()
	icon.SetText("a much longer icon text")
	if sb.Width() <= narrow {
		t.Fatal("dynamic icon text ignored")
	}
}
