package playback

import (
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/player"
)

// recoverStream re-resolves the current track once, without starting a new
// listen, changing the queue, or counting time spent reconnecting as played.
func (p *Playback) recoverStream(at time.Duration) {
	t := p.current.Peek()
	p.lastFile++
	f := player.File{ID: p.lastFile, Resume: true}
	p.file, p.retried, p.reopening = f.ID, true, true
	p.resumeAt = p.position.Peek() // includes a seek made after the failure was posted
	if p.scrubbing {
		p.resumeAt = p.clamp(at) // a drag isn't a committed seek
		p.position.Set(p.resumeAt)
		p.scrubbing = false
	}
	// Even if the engine already went on to a gapless follower, its old ID
	// precedes f.ID. Stop it; late events can't select it in the app.
	p.armed = armed{}
	p.engine.Stop()
	go func() {
		st, err := p.streams.Reopen(t)
		p.post(func() {
			if !p.reopening || !p.loaded || p.file != f.ID {
				return
			}
			p.reopening = false
			if err != nil {
				p.position.Set(p.resumeAt)
				p.scrubbing = false
				p.fail(err)
				return
			}
			f.Path, f.Headers, f.ExpiresAt, f.Gain = st.Path(), st.Headers, st.ExpiresAt, p.gainOf()
			p.engine.Load(f, p.resumeAt, !p.playing.Peek())
			p.arm()
		})
	}()
}
