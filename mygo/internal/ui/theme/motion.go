package theme

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Fast is how long colors take to follow the pointer.
const Fast = 120 * time.Millisecond

// EaseOut starts at once and slows down to its end.
var EaseOut = ui.CubicBezier(0, 0, 0.58, 1)

// Curves that start fast, or end fast, or both start and end slowly.
var (
	EaseOutCubic   = ui.CubicBezier(0.215, 0.61, 0.355, 1)
	EaseInCubic    = ui.CubicBezier(0.55, 0.055, 0.675, 0.19)
	EaseInOutCubic = ui.CubicBezier(0.645, 0.045, 0.355, 1)
	// EaseInCubicBack is EaseInCubic run backwards, as Flutter runs the curve
	// of what goes back: it starts fast.
	EaseInCubicBack = ui.CubicBezier(0.325, 0.81, 0.45, 0.945)
	EaseIn          = ui.CubicBezier(0.42, 0, 1, 1)
	EaseInOut       = ui.CubicBezier(0.42, 0, 0.58, 1)
)

// Springy overshoots by bounce, from 0 to 1, and settles within the duration
// of its animation.
func Springy(bounce float64) ui.Easing {
	const omega = 12
	zeta := 1 - bounce
	damped := omega * math.Sqrt(1-zeta*zeta)
	position := func(t float64) float64 {
		if zeta >= 1 {
			return 1 - math.Exp(-omega*t)*(1+omega*t)
		}
		return 1 - math.Exp(-zeta*omega*t)*(math.Cos(damped*t)+zeta*omega/damped*math.Sin(damped*t))
	}
	return func(t float32) float32 {
		if t >= 1 {
			return 1
		}
		return float32(position(float64(t)))
	}
}

// Curve is an animation of a duration along an easing.
func Curve(d time.Duration, ease ui.Easing) ui.Animation {
	return ui.Animation{Duration: d, Ease: ease}
}

// FadeColors animates what changes color in a style.
var FadeColors = ui.Animate(&ui.Transition{Colors: true, Animation: Curve(Fast, ui.Linear)})

// FadeOpacity animates what comes and goes with the pointer.
var FadeOpacity = ui.Animate(&ui.Transition{Opacity: true, Animation: Curve(Fast, ui.Linear)})
