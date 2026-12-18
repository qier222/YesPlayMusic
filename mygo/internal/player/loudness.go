package player

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strings"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// loudness is all that makes the sound louder or softer, apart from the gain
// of each file.
type loudness struct {
	slider float64 // from 0 to 1
	fade   float64 // from 0 to 1, as a share of the amplitude
	preamp float64 // in decibels, never above 0
}

// SetVolume sets how loud it plays, from 0 to 1 as a slider shows it.
func (p *Player) SetVolume(v float64) {
	p.do(func(m *mpv) { p.loudness.slider = v; p.applyLoudness(m) })
}

// SetFade plays at a share of the volume, from 0 to 1.
func (p *Player) SetFade(f float64) {
	p.do(func(m *mpv) { p.loudness.fade = f; p.applyLoudness(m) })
}

// SetEqualizer makes each band of the sound louder or softer. The whole gets
// softer by the loudest band, for nothing to clip.
func (p *Player) SetEqualizer(gains model.Gains) {
	p.do(func(m *mpv) {
		before := p.equalizer
		if gains == before {
			return
		}
		p.equalizer = gains
		p.loudness.preamp = -max(slices.Max(gains[:]), 0)
		p.applyLoudness(m)
		if before != (model.Gains{}) && gains != (model.Gains{}) && tune(m, before, gains) {
			return
		}
		logError(m.set("af", strings.Trim(equalizerFilters(gains)+","+p.filters, ",")))
	})
}

func (p *Player) applyLoudness(m *mpv) {
	p.meter.undo(p.loudness.amplitude())
	if !p.silent {
		logError(m.setFloat("volume", p.loudness.volume()))
	}
}

// tune changes the gains of filters at work. Setting them up anew, which is
// the way when it returns false, can be heard.
func tune(m *mpv, from, to model.Gains) bool {
	for i, gain := range to {
		if gain == from[i] {
			continue
		}
		if _, err := m.command("", "af-command", bandLabel(i), "gain", decibels(gain), "equalizer"); err != nil {
			log.Print(err)
			return false
		}
	}
	return true
}

// equalizerFilters is the value of libmpv's af option for the gains, empty
// when they change nothing. Each band has a filter of its own with a label,
// for tune to find it.
func equalizerFilters(gains model.Gains) string {
	if gains == (model.Gains{}) {
		return ""
	}
	filters := make([]string, len(gains))
	for i, gain := range gains {
		filters[i] = fmt.Sprintf("@%s:lavfi-equalizer=f=%d:t=o:w=1:g=%s",
			bandLabel(i), model.EqualizerBands[i], decibels(gain))
	}
	return strings.Join(filters, ",")
}

func bandLabel(i int) string { return fmt.Sprintf("band%d", i) }

func decibels(v float64) string { return fmt.Sprintf("%.1f", v) }

// volume is the loudness as libmpv's volume.
func (l loudness) volume() float64 {
	return 100 * math.Cbrt(l.amplitude()*min(max(l.fade, 0), 1)) // libmpv cubes it
}

// amplitude is what the slider and the preamp make of the sound. The slider
// spans 40 dB, as ears hear loudness, with a straight run to silence in its
// last tenth.
func (l loudness) amplitude() float64 {
	const span, knee = 40, 0.1
	amplitude := func(x float64) float64 { return math.Pow(10, -span*(1-x)/20) }
	var a float64
	switch x := min(max(l.slider, 0), 1); {
	case x < knee:
		a = x / knee * amplitude(knee)
	default:
		a = amplitude(x)
	}
	return a * math.Pow(10, l.preamp/20)
}
