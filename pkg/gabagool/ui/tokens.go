package ui

import (
	"math"
	"time"
)

type Tokens struct {
	ScreenMargin   float32
	SpaceXS        float32
	SpaceS         float32
	SpaceM         float32
	SpaceL         float32
	SpaceXL        float32
	RowHeight      float32
	PillPaddingX   float32
	TextPaddingX   float32
	FooterGap      float32
	FooterHeight   float32
	PillRadius     float32
	TitleSpacing   float32
	TextMaxWidth   float32
	BarMaxWidth    float32
	MarqueeSpeed   float32
	MarqueePause   time.Duration
	FollowHalfLife time.Duration
}

func DefaultTokens() Tokens {
	return Tokens{
		ScreenMargin:   20,
		SpaceXS:        4,
		SpaceS:         8,
		SpaceM:         12,
		SpaceL:         20,
		SpaceXL:        32,
		RowHeight:      60,
		PillPaddingX:   20,
		TextPaddingX:   20,
		FooterGap:      8,
		FooterHeight:   60,
		PillRadius:     30,
		TitleSpacing:   5,
		TextMaxWidth:   800,
		BarMaxWidth:    900,
		MarqueeSpeed:   240,
		MarqueePause:   1250 * time.Millisecond,
		FollowHalfLife: 20 * time.Millisecond,
	}
}

func scaleSize(v, f float32) float32 {
	if v == 0 {
		return 0
	}
	r := float32(math.Round(float64(v * f)))
	if r == 0 {
		return 1
	}
	return r
}

func (t Tokens) Scaled(f float32) Tokens {
	for _, p := range []*float32{
		&t.ScreenMargin, &t.SpaceXS, &t.SpaceS, &t.SpaceM, &t.SpaceL, &t.SpaceXL,
		&t.RowHeight, &t.PillPaddingX, &t.TextPaddingX, &t.FooterGap, &t.FooterHeight, &t.PillRadius,
		&t.TitleSpacing, &t.TextMaxWidth, &t.BarMaxWidth,
	} {
		*p = scaleSize(*p, f)
	}
	t.MarqueeSpeed *= f
	return t
}

var current = DefaultTokens()

func SetTokens(t Tokens) {
	current = t
}

func T() Tokens {
	return current
}
