package online

import (
	"slices"
	"sync"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// The lookahead: once playback settles, the next three online songs are
// downloaded one at a time, and the lyrics and covers of the next five are
// fetched. Only the next song is ever armed in the engine for no gap; the
// rest is there for skipping fast.
const (
	AheadAudio = 3
	AheadMeta  = 5
)

// PrefetchDelay is how long the queue must stay still before the lookahead
// starts, so skipping fast asks sources for nothing.
var PrefetchDelay = 1200 * time.Millisecond

// Prefetch fetches what comes after the song playing.
type Prefetch struct {
	Streams *Streams
	// Lyrics and Cover fetch a song's lyrics and a cover ahead; either may
	// be nil. They are called off the main thread.
	Lyrics func(t *model.Track)
	Cover  func(url string)
	// Can reports whether a source has lyrics.
	Can func(source, op string) bool

	mu      sync.Mutex
	timer   *time.Timer
	audio   []target // what the pump downloads, nearest first
	current string   // the key of the song playing
	pumping bool
	running string // the key the pump downloads
	gen     int
}

type target struct {
	track *model.Track
	key   string
}

// Follow tells what plays and what comes after it, in order, as the queue
// changes. Work for songs no longer coming stops at once; new work waits
// for the queue to stay still.
func (p *Prefetch) Follow(current *model.Track, upcoming []*model.Track, playing bool) {
	audio, lyrics, covers := p.targets(current, upcoming)
	p.mu.Lock()
	p.gen++
	gen := p.gen
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	p.current = ""
	if current != nil && online(current) {
		p.current = p.Streams.Key(current)
	}
	keys := make([]string, 0, len(audio)+1)
	keys = append(keys, p.current)
	for _, a := range audio {
		keys = append(keys, a.key)
	}
	if p.running != "" && !contains(keys, p.running) && p.running != p.Streams.playingKey() {
		p.Streams.Audio.Cancel(p.running)
	}
	p.audio = nil
	if playing && (len(audio)+len(lyrics)+len(covers)) > 0 {
		p.timer = time.AfterFunc(PrefetchDelay, func() { p.pass(gen, audio, lyrics, covers) })
	}
	p.mu.Unlock()
	p.Streams.forget(keys)
}

func contains(keys []string, k string) bool {
	for _, x := range keys {
		if x == k {
			return true
		}
	}
	return false
}

func online(t *model.Track) bool { return t.Source != "" && t.Source != model.SourceLocal }

func (p *Prefetch) targets(current *model.Track, upcoming []*model.Track) (audio []target, lyrics []*model.Track, covers []string) {
	seenA, seenL, seenC := map[string]bool{}, map[string]bool{}, map[string]bool{}
	cur := ""
	if current != nil {
		cur = current.Source + "\x00" + current.ID
	}
	for _, t := range upcoming {
		if len(audio) >= AheadAudio && len(lyrics) >= AheadMeta && len(covers) >= AheadMeta {
			break
		}
		id := t.Source + "\x00" + t.ID
		if online(t) && id != cur && len(audio) < AheadAudio {
			if k := p.Streams.Key(t); !seenA[k] {
				seenA[k] = true
				audio = append(audio, target{t, k})
			}
		}
		if len(lyrics) < AheadMeta && online(t) && (p.Can == nil || p.Can(t.Source, "lyrics")) && !seenL[id] {
			seenL[id] = true
			lyrics = append(lyrics, t)
		}
		if len(covers) < AheadMeta && t.Cover != "" && !seenC[t.Cover] {
			seenC[t.Cover] = true
			covers = append(covers, t.Cover)
		}
	}
	return audio, lyrics, covers
}

func (p *Prefetch) pass(gen int, audio []target, lyrics []*model.Track, covers []string) {
	p.mu.Lock()
	if gen != p.gen {
		p.mu.Unlock()
		return
	}
	p.audio = audio
	start := !p.pumping && len(audio) > 0
	if start {
		p.pumping = true
	}
	p.mu.Unlock()
	if p.Lyrics != nil {
		for _, t := range lyrics {
			go p.Lyrics(t)
		}
	}
	if p.Cover != nil {
		for _, c := range covers {
			go p.Cover(c)
		}
	}
	if start {
		go p.pump()
	}
}

// pump downloads the lookahead one song at a time. It waits while the song
// playing downloads, and reads the targets again after each step, so a queue
// that changed never gets stale work done.
func (p *Prefetch) pump() {
	failed := map[string]bool{}
	for {
		if k := p.Streams.playingKey(); k != "" {
			p.Streams.Audio.Wait(k)
		}
		p.mu.Lock()
		todo, current := slices.Clone(p.audio), p.current
		p.mu.Unlock()
		// The files are looked at without the lock, which the queue's
		// changes wait for.
		var next *target
		for i := range todo {
			a := todo[i]
			if failed[a.key] || a.key == current || p.Streams.Audio.Has(a.key) {
				continue
			}
			next = &a
			break
		}
		p.mu.Lock()
		if next == nil {
			// Done, unless the queue changed while the files were looked at.
			if slices.Equal(todo, p.audio) && current == p.current {
				p.pumping = false
				p.mu.Unlock()
				return
			}
			p.mu.Unlock()
			continue
		}
		if !slices.ContainsFunc(p.audio, func(t target) bool { return t.key == next.key }) {
			// The queue changed meanwhile: look again.
			p.mu.Unlock()
			continue
		}
		p.running = next.key
		p.mu.Unlock()

		st, err := p.Streams.Stream(next.track.Source, next.track.ID, quality)
		if err == nil {
			p.Streams.preload(next.key, st)
			if cache.Cacheable(st) {
				err = p.Streams.Audio.Cache(next.key, st)
			} else {
				failed[next.key] = true // found, and nothing to download
			}
		}
		if err != nil {
			failed[next.key] = true
		}
		p.mu.Lock()
		p.running = ""
		p.mu.Unlock()
	}
}

// Stop ends the lookahead, as playback stops or the cache is cleared.
func (p *Prefetch) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.gen++
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	p.audio = nil
	if p.running != "" && p.running != p.Streams.playingKey() {
		p.Streams.Audio.Cancel(p.running)
	}
}
