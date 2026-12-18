package playback

import (
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/player"
)

// faintVolume is what unmuting a volume of zero gives.
const faintVolume = 0.1

// Sound is how the songs are to be heard.
type Sound struct {
	Volume    float64 // from 0 to 1, as a slider shows it
	Muted     bool
	Gain      model.GainMode
	Equalizer model.Equalizer
}

// Volume is the place of the volume slider, from 0 to 1, muted or not.
func (p *Playback) Volume() ui.Reader[float64] { return p.volume }

// Muted tells whether the sound is off.
func (p *Playback) Muted() ui.Reader[bool] { return p.muted }

// GainMode is how the loudness of the songs is evened out.
func (p *Playback) GainMode() ui.Reader[model.GainMode] { return p.gain }

// Equalizer is what the equalizer is set to.
func (p *Playback) Equalizer() ui.Reader[model.Equalizer] { return p.equalizer }

// SetVolume sets the volume, from 0 to 1. Zero mutes.
func (p *Playback) SetVolume(v float64) {
	v = min(max(v, 0), 1)
	p.volume.Set(v)
	p.muted.Set(v == 0)
	p.volumeChanged()
}

// ChangeVolume moves the volume by d. It unmutes first.
func (p *Playback) ChangeVolume(d float64) { p.SetVolume(p.volume.Peek() + d) }

// ToggleMute turns the sound off, or on again as it was.
func (p *Playback) ToggleMute() {
	if p.muted.Peek() && p.volume.Peek() == 0 {
		p.SetVolume(faintVolume)
		return
	}
	p.muted.Set(!p.muted.Peek())
	p.volumeChanged()
}

// SetGainMode evens out the loudness in another way, from the song playing
// on.
func (p *Playback) SetGainMode(m model.GainMode) {
	p.gain.Set(m)
	p.engine.SetGain(p.gainOf())
	p.arm()
	p.soundChanged()
}

// SetEqualizer sets the equalizer.
func (p *Playback) SetEqualizer(e model.Equalizer) {
	p.equalizer.Set(e.Valid())
	p.engine.SetEqualizer(p.equalizer.Peek().Gains())
	p.soundChanged()
}

func (p *Playback) volumeChanged() {
	p.engine.SetVolume(p.audible())
	p.soundChanged()
}

func (p *Playback) soundChanged() {
	p.saveSound(Sound{
		Volume: p.volume.Peek(), Muted: p.muted.Peek(), Gain: p.gain.Peek(), Equalizer: p.equalizer.Peek(),
	})
}

// audible is the volume that is heard.
func (p *Playback) audible() float64 {
	if p.muted.Peek() {
		return 0
	}
	return p.volume.Peek()
}

// gainOf is the gain for the songs of the queue as it plays now.
func (p *Playback) gainOf() player.Gain {
	switch p.gain.Peek() {
	case model.GainOff:
		return player.GainOff
	case model.GainAlbum:
		return player.GainAlbum
	case model.GainSmart:
		if p.origin.Peek().Kind == model.FromAlbum && !p.shuffle.Peek() {
			return player.GainAlbum
		}
	}
	return player.GainTrack
}

// Levels tells how high each band of the sound reaches right now, from 0 to 1
// and from the lowest band to the highest, or false while that is not known.
// It changes all the time, and is measured only while it is asked for.
func (p *Playback) Levels() ([player.Bands]float64, bool) { return p.engine.Levels() }
