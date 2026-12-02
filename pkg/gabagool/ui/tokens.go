package ui

import "time"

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
		MarqueeSpeed:   240,
		MarqueePause:   1250 * time.Millisecond,
		FollowHalfLife: 45 * time.Millisecond,
	}
}

func (t Tokens) Scaled(f float32) Tokens {
	t.ScreenMargin *= f
	t.SpaceXS *= f
	t.SpaceS *= f
	t.SpaceM *= f
	t.SpaceL *= f
	t.SpaceXL *= f
	t.RowHeight *= f
	t.PillPaddingX *= f
	t.TextPaddingX *= f
	t.FooterGap *= f
	t.FooterHeight *= f
	t.PillRadius *= f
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
