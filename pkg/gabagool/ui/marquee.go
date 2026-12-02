package ui

import "time"

const marqueeEase = 0.2

type Marquee struct {
	overflow float32
	elapsed  time.Duration
	offset   float32
}

func (m *Marquee) Reset(textW, boxW float32) {
	m.overflow = textW - boxW
	if m.overflow < 0 {
		m.overflow = 0
	}
	m.elapsed = 0
	m.offset = 0
}

func (m *Marquee) Active() bool {
	return m.overflow > 0
}

func (m *Marquee) Offset() float32 {
	return m.offset
}

func (m *Marquee) Update(dt time.Duration, speed float32, pause time.Duration) {
	if !m.Active() || speed <= 0 {
		m.offset = 0
		return
	}
	if dt < 0 {
		dt = 0
	}
	if pause < 0 {
		pause = 0
	}
	travel := marqueeTravelSeconds(m.overflow, speed)
	cycle := time.Duration((2*pause.Seconds() + 2*travel) * float64(time.Second))
	m.elapsed += dt
	if cycle > 0 {
		m.elapsed %= cycle
	} else {
		m.elapsed = 0
	}
	t := m.elapsed.Seconds()
	p := pause.Seconds()
	var o float32
	switch {
	case t < p:
		o = 0
	case t < p+travel:
		o = marqueeDistance(t-p, m.overflow, speed)
	case t < 2*p+travel:
		o = m.overflow
	default:
		o = m.overflow - marqueeDistance(t-2*p-travel, m.overflow, speed)
	}
	if o < 0 {
		o = 0
	}
	if o > m.overflow {
		o = m.overflow
	}
	m.offset = o
}

func marqueeTravelSeconds(d, speed float32) float64 {
	ramp := marqueeEase * float64(d)
	rampT := 2 * ramp / float64(speed)
	return 2*rampT + (float64(d)-2*ramp)/float64(speed)
}

func marqueeDistance(t float64, d, speed float32) float32 {
	v := float64(speed)
	total := float64(d)
	ramp := marqueeEase * total
	rampT := 2 * ramp / v
	a := v / rampT
	switch {
	case t <= 0:
		return 0
	case t < rampT:
		return float32(0.5 * a * t * t)
	case t < rampT+(total-2*ramp)/v:
		return float32(ramp + v*(t-rampT))
	case t < marqueeTravelSeconds(d, speed):
		r := marqueeTravelSeconds(d, speed) - t
		return float32(total - 0.5*a*r*r)
	}
	return d
}

func marqueeTiming(speed float32, pause time.Duration) (float32, time.Duration) {
	t := T()
	if speed <= 0 {
		speed = t.MarqueeSpeed
	}
	if pause == 0 {
		pause = t.MarqueePause
	} else if pause < 0 {
		pause = 0
	}
	return speed, pause
}
