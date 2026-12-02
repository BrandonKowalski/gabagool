package ui

import (
	"testing"
	"time"
)

func TestScaledTokensScaleLengthsNotDurations(t *testing.T) {
	s := DefaultTokens().Scaled(0.625)
	if s.RowHeight != 37.5 || s.MarqueeSpeed != 150 {
		t.Fatalf("%+v", s)
	}
	if s.MarqueePause != 1250*time.Millisecond || s.FollowHalfLife != 45*time.Millisecond {
		t.Fatalf("%+v", s)
	}
}

func TestDefaultTokensReferenceValues(t *testing.T) {
	d := DefaultTokens()
	if d.ScreenMargin != 20 || d.PillRadius != 30 || d.FooterHeight != 60 || d.MarqueeSpeed != 240 {
		t.Fatalf("%+v", d)
	}
}

func TestSetTokensRoundTrips(t *testing.T) {
	old := T()
	defer SetTokens(old)
	SetTokens(DefaultTokens().Scaled(2))
	if T().RowHeight != 120 {
		t.Fatalf("%+v", T())
	}
}
