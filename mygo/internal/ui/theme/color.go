// Package theme holds the colors, type and motion of the interface.
package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The app is dark only.
var (
	Ground   = s.Hex("#0B0B0D") // behind everything
	Surface  = s.Hex("#18181B") // rows and cards
	Raised   = s.Hex("#242428") // on a surface, and chosen things
	Hover    = s.Hex("#303036")
	Ink      = s.Hex("#F7F7F8") // text, from strong to faint
	Muted    = s.Hex("#A1A1AA")
	Faint    = s.Hex("#85858F")
	Floating = s.Hex("#18181B") // the player bar and menus
	Tip      = s.Hex("#2E2E33")
	White    = s.Hex("#FFFFFF")
	Line     = s.RGBA(255, 255, 255, 15./255) // dividers
	Error    = s.Hex("#FF8589")               // text and icons of what went wrong

	// Accent is the color the user picks. It comes from the window's theme,
	// so that it can change while the app runs.
	Accent = s.Palette.Accent
	// InactiveAccent is what the accent turns to in a window without the
	// focus: white as bright on the ground as mygo's gray #71717A, in
	// relative luminance (108/255 makes #727273 there, 0.1685 against
	// 0.1673).
	InactiveAccent = White.Alpha(108.0 / 255)

	// RailIcon and RailIconActive are see-through, for a cover reaching
	// under the rail to show in them.
	RailIcon       = s.RGBA(255, 255, 255, 168./255)
	RailIconActive = s.RGBA(255, 255, 255, 242./255)
)

// Window returns the theme of the window, for what mygo draws itself, with
// the accent color chosen.
func Window(accent s.Color) *ui.Theme {
	t := ui.DarkTheme()
	t.Accent = accent
	// What has the accent turns gray when the window loses the focus, as
	// mygo's default does, but in see-through white, for a cover's tint to
	// show through it as through the rest of the text.
	t.InactiveAccent = InactiveAccent
	t.Background, t.Surface = Ground, Surface
	t.Text, t.TextMuted = Ink, Muted
	t.Inverse, t.InverseText = Tip, White
	t.DisableAutoDimming = true // what is disabled has a look of its own
	return t
}

// Glass is the faintest see-through color that looks like c on the ground.
// Over a cover it lets the cover through, where c would hide it.
func Glass(c s.Color) s.Color {
	ground := Ground
	from := [3]float32{float32(ground.R), float32(ground.G), float32(ground.B)}
	to := [3]float32{float32(c.R), float32(c.G), float32(c.B)}
	lighter := to[0]+to[1]+to[2] >= from[0]+from[1]+from[2]
	var alpha float32
	for i := range from {
		room := from[i]
		if lighter {
			room = 255 - from[i]
		}
		if room > 0 {
			alpha = max(alpha, abs(to[i]-from[i])/room)
		}
	}
	if alpha == 0 {
		return Clear(ground)
	}
	alpha = min(alpha, 1)
	channel := func(i int) uint8 { return uint8(min(max(from[i]+(to[i]-from[i])/alpha, 0), 255) + 0.5) }
	return s.RGBA(channel(0), channel(1), channel(2), alpha)
}

// Clear is c seen through entirely, for c to fade in from: fading from
// s.Transparent passes through gray.
func Clear(c s.Color) s.Color { return c.Alpha(0) }

func abs(x float32) float32 { return max(x, -x) }
