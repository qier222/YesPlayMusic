//go:build darwin || linux

package player

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	meterLabel = "meter"
	// libmpv filters this long before the sound is heard.
	meterLead = 200 * time.Millisecond
)

// filterScale turns the volume of a band, as the filter measures it, into what
// bandsOf makes of the same sound. Fitted over three songs.
var filterScale = Levels{5.88, 3.71, 7.09, 6.76, 10.09, 11.49}

// meterFilter is the entry of libmpv's af option that measures: it lets the
// sound through in stereo, and tells the volume of each band of every 1024
// samples in their metadata.
var meterFilter = sync.OnceValue(func() string {
	var g, bands strings.Builder
	// To stereo as libmpv itself does it, without making it softer for nothing
	// to clip.
	g.WriteString("aresample=rematrix_maxval=1000,aformat=channel_layouts=stereo,asplit=2[o][a];" +
		"[a]pan=mono|c0=0.5*c0+0.5*c1,asplit=6")
	for i := range Bands {
		fmt.Fprintf(&g, "[s%d]", i)
	}
	for i := range Bands {
		lo, hi := bandEdges[i], bandEdges[i+1]
		fmt.Fprintf(&g, ";[s%d]highpass=f=%v,highpass=f=%v,lowpass=f=%v,lowpass=f=%v[b%d]", i, lo, lo, hi, hi, i)
		fmt.Fprintf(&bands, "[b%d]", i)
	}
	// The sound is in channels 1 and 2, the bands are in 3 to 8.
	fmt.Fprintf(&g, ";[o]%samerge=inputs=7,asetnsamples=n=1024:p=0,astats=metadata=1:reset=1:measure_perchannel=RMS_level:measure_overall=none,pan=stereo|c0=c0|c1=c1", &bands)
	return "@" + meterLabel + ":lavfi=graph=" + quoted(g.String())
})

// listenByFilter has libmpv measure from now on, where its filters can.
func (p *Player) listenByFilter(m *mpv) {
	if m.set("af", meterFilter()) != nil {
		return
	}
	p.filters = meterFilter()
	p.handleMu.Lock()
	p.handle = m
	p.handleMu.Unlock()
	p.meter.mu.Lock()
	p.meter.open = func() ear { return &filterEar{player: p} }
	p.meter.mu.Unlock()
}

// filterEar reads what meterFilter measured.
type filterEar struct {
	player *Player
	last   Levels
	coming []loudAt
}

type loudAt struct {
	at   time.Time
	loud Levels
}

func (e *filterEar) hear() (Levels, bool) {
	now := time.Now()
	if loud, ok := e.measured(); ok && loud != e.last {
		e.last = loud
		e.coming = append(e.coming, loudAt{now.Add(meterLead), loud})
	}
	var loud Levels
	due := 0
	for ; due < len(e.coming) && !e.coming[due].at.After(now); due++ {
		loud = e.coming[due].loud
	}
	e.coming = e.coming[due:]
	return loud, due > 0
}

func (e *filterEar) measured() (Levels, bool) {
	e.player.handleMu.Lock()
	defer e.player.handleMu.Unlock()
	if e.player.handle == nil {
		return Levels{}, false
	}
	return bandVolumes(e.player.handle.getMap("af-metadata/" + meterLabel))
}

func (e *filterEar) blocks() bool { return true }
func (e *filterEar) clear()       {}
func (e *filterEar) close()       {}

// bandVolumes reads the volume of each band in the metadata of meterFilter.
func bandVolumes(meta map[string]string) (Levels, bool) {
	var loud Levels
	for i := range loud {
		v, ok := meta[fmt.Sprintf("lavfi.astats.%d.RMS_level", i+3)]
		if !ok {
			return Levels{}, false
		}
		if db, err := strconv.ParseFloat(v, 64); err == nil && !math.IsNaN(db) && !math.IsInf(db, 1) {
			loud[i] = filterScale[i] * math.Pow(10, db/20)
		}
	}
	return loud, true
}
