package playback

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	// sleepFade is how long the sound takes to fade out before the timer stops
	// it, in steps of sleepStep.
	sleepFade = 20 * time.Second
	sleepStep = 250 * time.Millisecond
)

// Sleep is when the playback stops by itself. Its zero value is never.
type Sleep struct {
	At        time.Time
	AfterSong bool // at the end of the current song
}

type sleepTimer struct {
	now   func() time.Time
	state *ui.Signal[Sleep]
	timer *time.Timer // the next step, nil without one
}

// Sleep is when the playback stops by itself.
func (p *Playback) Sleep() ui.Reader[Sleep] { return p.sleep.state }

// SleepAfter pauses in d, and fades out on the way there.
func (p *Playback) SleepAfter(d time.Duration) {
	p.setSleep(Sleep{At: p.sleep.now().Add(d)})
	p.sleepOn()
}

// SleepAfterSong stops at the end of the current song.
func (p *Playback) SleepAfterSong() { p.setSleep(Sleep{AfterSong: true}) }

// CancelSleep plays on.
func (p *Playback) CancelSleep() { p.setSleep(Sleep{}) }

func (p *Playback) setSleep(s Sleep) {
	p.stopSleepTimer()
	p.engine.SetFade(1)
	p.sleep.state.Set(s)
	p.arm()
}

func (p *Playback) stopSleepTimer() {
	if p.sleep.timer != nil {
		p.sleep.timer.Stop()
		p.sleep.timer = nil
	}
}

// sleepOn fades or pauses as the time left says, and waits for the next step.
func (p *Playback) sleepOn() {
	at := p.sleep.state.Peek().At
	if at.IsZero() {
		return // canceled while this step was on its way
	}
	left := at.Sub(p.sleep.now())
	if left <= 0 {
		if p.playing.Peek() {
			p.Toggle()
		}
		p.CancelSleep() // the full volume is back once it is paused
		return
	}
	wait := left - sleepFade
	if wait <= 0 {
		share := left.Seconds() / sleepFade.Seconds()
		p.engine.SetFade(share * share)
		wait = min(left, sleepStep)
	}
	p.stopSleepTimer()
	p.sleep.timer = time.AfterFunc(wait, func() { p.post(p.sleepOn) })
}
