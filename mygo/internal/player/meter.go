package player

import (
	"math"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// Nothing is measured once nobody asked for this long.
	meterRest = time.Second
	// The analysis looks back by its own steps, so this is part of how it
	// looks: 60 a second, as Flutter's bars have.
	meterTick = time.Second / 60
	// The levels fall once no sound came for this long.
	meterStale = 150 * time.Millisecond
)

// ear hears what plays. Only one goroutine uses it.
type ear interface {
	// hear tells how loud each band is now, or false when no sound came since
	// the last call.
	hear() (Levels, bool)
	// blocks tells whether each answer is of a piece of its own, to be taken
	// once. Else it is of the latest samples, also while no more come.
	blocks() bool
	// clear forgets what came before: another song follows.
	clear()
	close()
}

// meter measures how loud what plays is, as long as somebody looks.
type meter struct {
	open func() ear // nil where nothing can be heard
	// near is whether the ear answers at once, whoever asks: then whoever
	// looks at the levels measures them, and no goroutine wakes up for it.
	near bool
	gain atomic.Uint64

	mu      sync.Mutex
	running bool
	asked   time.Time
	heard   bool // whether any sound came yet
	held    bool // between two songs
	resets  int
	levels  Levels

	// Of a near ear.
	ear ear
	by  *listening
}

// meterSoon is how long levels last for others who look: two at once share one
// measurement, while one who looks 60 times a second gets a new one each time.
const meterSoon = 10 * time.Millisecond

// Levels tells how high each band of what plays reaches right now, or false
// while that is not known. It is measured only while it is asked for.
func (p *Player) Levels() (Levels, bool) { return p.meter.read() }

func (m *meter) read() (Levels, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.open == nil {
		return Levels{}, false
	}
	now := time.Now()
	if m.near {
		m.measure(now)
		m.asked = now
		return m.levels, m.heard
	}
	m.asked = now
	if !m.running {
		m.running = true
		go m.run(m.open)
	}
	return m.levels, m.heard
}

// measure moves the levels of a near ear on to now.
func (m *meter) measure(now time.Time) {
	if m.ear == nil {
		m.ear = m.open()
	}
	if m.by == nil || now.Sub(m.asked) > meterRest {
		m.by = &listening{resets: -1}
	}
	if now.Sub(m.by.stepped) >= meterSoon {
		loud, fresh := m.ear.hear()
		m.move(m.ear, m.by, now, loud, fresh)
	}
}

// hold keeps the levels at zero, so that the end of one song does not show in
// the next. release ends that.
func (m *meter) hold() { m.reset(true) }

func (m *meter) release() {
	m.mu.Lock()
	held := m.held
	m.mu.Unlock()
	if held {
		m.reset(false)
	}
}

func (m *meter) reset(hold bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.held, m.levels = hold, Levels{}
	m.resets++
}

func (m *meter) run(open func() ear) {
	e := open()
	defer e.close()
	tick := time.NewTicker(meterTick)
	defer tick.Stop()
	l := &listening{resets: -1} // it starts with a reset
	for now := time.Now(); m.listen(e, l, now); now = <-tick.C {
	}
}

// listening is what a run of the meter knows of what it heard.
type listening struct {
	analyzer analyzer
	resets   int
	last     Levels
	// When the levels last moved, and when a sound last came.
	stepped, sound time.Time
}

// listen moves the levels on to now, and returns false once nobody looks.
func (m *meter) listen(e ear, l *listening, now time.Time) bool {
	loud, fresh := e.hear()
	m.mu.Lock()
	defer m.mu.Unlock()
	if now.Sub(m.asked) > meterRest {
		m.running = false
		return false
	}
	m.move(e, l, now, loud, fresh)
	return true
}

// move moves the levels on to now with what e heard.
func (m *meter) move(e ear, l *listening, now time.Time, loud Levels, fresh bool) {
	if l.resets != m.resets {
		// What came is of the song before.
		e.clear()
		loud, fresh = Levels{}, false
		*l = listening{resets: m.resets}
	}
	if fresh {
		l.last, l.sound, m.heard = loud, now, true
	}
	silent := now.Sub(l.sound) > meterStale
	if silent {
		l.last = Levels{}
	}
	if !m.held && (fresh || silent || !e.blocks()) {
		dt := meterTick
		if !l.stepped.IsZero() {
			dt = now.Sub(l.stepped)
		}
		m.levels = l.analyzer.stepBands(l.last, dt.Seconds())
		l.stepped = now
	}
}

// undo makes up for an amplitude everything heard went through.
func (m *meter) undo(amplitude float64) {
	gain := 0.0
	if amplitude > 1e-3 {
		gain = 1 / amplitude
	}
	m.gain.Store(math.Float64bits(gain))
}

// amplify makes the samples as loud as before what undo made up for.
func (m *meter) amplify(pcm *[window]float32) {
	gain := float32(math.Float64frombits(m.gain.Load()))
	for i := range pcm {
		pcm[i] *= gain
	}
}
