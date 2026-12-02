package ui

import (
	"math"
	"time"
)

func Follow(current, target float32, halfLife, dt time.Duration) float32 {
	if halfLife <= 0 || dt <= 0 {
		if halfLife <= 0 {
			return target
		}
		return current
	}
	keep := math.Pow(0.5, float64(dt)/float64(halfLife))
	next := target + (current-target)*float32(keep)
	if math.Abs(float64(target-next)) < 0.5 {
		return target
	}
	return next
}
