package ui

import (
	"math"
	"testing"
	"time"
)

func TestScaledTokensScaleLengthsNotDurations(t *testing.T) {
	s := DefaultTokens().Scaled(0.625)
	if s.RowHeight != 38 || s.MarqueeSpeed != 150 {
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

func sizeTokens(t Tokens) []float32 {
	return []float32{t.ScreenMargin, t.SpaceXS, t.SpaceS, t.SpaceM, t.SpaceL, t.SpaceXL, t.RowHeight, t.PillPaddingX, t.TextPaddingX, t.FooterGap, t.FooterHeight, t.PillRadius, t.TitleSpacing, t.TextMaxWidth, t.BarMaxWidth}
}

func TestScaledTokensAreWholePixels(t *testing.T) {
	for _, f := range []float32{0.625, 0.703125, 1, 1.1875} {
		d := DefaultTokens()
		s := d.Scaled(f)
		raw := sizeTokens(d)
		for i, v := range sizeTokens(s) {
			want := float32(math.Round(float64(raw[i] * f)))
			if v != want || v != float32(math.Trunc(float64(v))) {
				t.Fatalf("factor %v token %d got %v want %v", f, i, v, want)
			}
		}
		if s.MarqueeSpeed != d.MarqueeSpeed*f {
			t.Fatalf("factor %v speed %v", f, s.MarqueeSpeed)
		}
	}
}

func TestScaledTokensKeepNonZeroSizesAtLeastOnePixel(t *testing.T) {
	s := Tokens{SpaceXS: 1, SpaceS: 0.4, RowHeight: 0, MarqueeSpeed: 0.3}.Scaled(0.625)
	if s.SpaceXS != 1 || s.SpaceS != 1 || s.RowHeight != 0 {
		t.Fatalf("%+v", s)
	}
	if s.MarqueeSpeed != 0.3*float32(0.625) {
		t.Fatalf("%+v", s)
	}
}

func TestScaledTokensAt640(t *testing.T) {
	s := DefaultTokens().Scaled(0.625)
	if s.ScreenMargin != 13 || s.SpaceXS != 3 || s.SpaceS != 5 || s.SpaceM != 8 || s.PillRadius != 19 || s.RowHeight != 38 {
		t.Fatalf("%+v", s)
	}
}

func TestScaledLayoutLimitsAt640(t *testing.T) {
	s := DefaultTokens().Scaled(0.625)
	if s.TitleSpacing != 3 || s.TextMaxWidth != 500 || s.BarMaxWidth != 563 {
		t.Fatalf("%+v", s)
	}
}
