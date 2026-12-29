package playback

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/player"
)

// recorder is an engine that writes down what it is told.
type recorder struct {
	calls  []string
	loaded uint64 // ID of the last file
	queued uint64
	volume float64
	fade   float64
	gains  model.Gains
}

func (r *recorder) note(format string, args ...any) {
	r.calls = append(r.calls, fmt.Sprintf(format, args...))
}

func (r *recorder) Load(f player.File, start time.Duration, paused bool) {
	r.loaded = f.ID
	r.note("load %s", f.Path)
	if start != 0 || paused {
		r.note("from %v, paused %v", start, paused)
	}
}

func (r *recorder) Queue(f player.File) {
	r.queued = f.ID
	r.note("queue %s", f.Path)
}
func (r *recorder) Unqueue()                      { r.note("unqueue") }
func (r *recorder) Stop()                         { r.note("stop") }
func (r *recorder) SetPaused(paused bool)         { r.note("paused %v", paused) }
func (r *recorder) Seek(to time.Duration)         { r.note("seek %v", to) }
func (r *recorder) SetGain(g player.Gain)         { r.note("gain %v", g) }
func (r *recorder) Levels() (player.Levels, bool) { return player.Levels{}, false }
func (r *recorder) SetVolume(v float64)           { r.volume = v }
func (r *recorder) SetFade(f float64)             { r.fade = f }
func (r *recorder) SetEqualizer(g model.Gains)    { r.gains = g }

// memory is a session that is not on disk.
type memory struct {
	queue platform.Queue
	place platform.Place
}

func (m *memory) Load() (platform.Queue, platform.Place, error) { return m.queue, m.place, nil }
func (m *memory) SaveQueue(q platform.Queue) error              { m.queue = q; return nil }
func (m *memory) SavePlace(p platform.Place) error              { m.place = p; return nil }

// bench is a playback at work in a test.
type bench struct {
	*Playback
	t       *testing.T
	engine  *recorder
	session *memory
	saved   Sound
}

func start(t *testing.T) *bench { return startWith(t, &memory{}) }

func startWith(t *testing.T, m *memory) *bench {
	b := &bench{t: t, engine: &recorder{}, session: m}
	b.Playback = New(b.engine, Options{
		Sound:     Sound{Volume: 0.5, Gain: model.GainSmart},
		SaveSound: func(s Sound) { b.saved = s },
		Session:   m,
		Post:      func(func()) {},
	})
	t.Cleanup(b.Close)
	return b
}

// songs are one for each letter, of a minute.
func songs(letters string) Songs {
	s := Songs{}
	for _, l := range letters {
		s.Tracks = append(s.Tracks, song(string(l)))
	}
	return s
}

func song(id string) *model.Track { return &model.Track{ID: id, Duration: time.Minute} }

// playing is a playback of songs from the one at index.
func playing(t *testing.T, letters string, index int) *bench {
	t.Helper()
	b := start(t)
	b.Play(songs(letters), index)
	b.engine.calls = nil
	return b
}

// order is the queue, the current song in capitals.
func (b *bench) order() string {
	var s strings.Builder
	for i, e := range b.queue.entries {
		if i == b.queue.index {
			s.WriteString(strings.ToUpper(e.Track.ID))
		} else {
			s.WriteString(e.Track.ID)
		}
	}
	return s.String()
}

func (b *bench) wantOrder(want string) {
	b.t.Helper()
	if got := b.order(); got != want {
		b.t.Errorf("queue %q, want %q", got, want)
	}
}

// want checks the song, whether it plays, and what the engine was told since
// the last time.
func (b *bench) want(song string, playing bool, calls ...string) {
	b.t.Helper()
	got := ""
	if c := b.Current().Peek(); c != nil {
		got = c.ID
	}
	if got != song {
		b.t.Errorf("song %q, want %q", got, song)
	}
	if got := b.Playing().Peek(); got != playing {
		b.t.Errorf("playing %v, want %v", got, playing)
	}
	if !slices.Equal(b.engine.calls, calls) {
		b.t.Errorf("engine got %q, want %q", b.engine.calls, calls)
	}
	b.engine.calls = nil
}

func (b *bench) at(position time.Duration) {
	b.Handle(player.Event{Kind: player.EventPosition, ID: b.file, Time: position})
}

func (b *bench) end() { b.Handle(player.Event{Kind: player.EventEnded, ID: b.file}) }

func (b *bench) breaks() {
	b.Handle(player.Event{Kind: player.EventFailed, ID: b.file, Err: errors.New("no")})
}

func (b *bench) entry(song string) uint64 {
	b.t.Helper()
	for _, e := range b.queue.entries {
		if e.Track.ID == song {
			return e.ID
		}
	}
	b.t.Fatalf("no %q in the queue", song)
	return 0
}

func TestSongsFollowEachOther(t *testing.T) {
	b := playing(t, "abc", 0)
	b.end()
	b.want("b", true, "load b")
	b.end()
	b.want("c", true, "load c")
	b.end() // all repeat at first
	b.want("a", true, "load a")
}

func TestSongsTheSourceCannotPlayAreLeftOut(t *testing.T) {
	list := func() Songs {
		s := songs("abcd")
		s.Tracks[0].Unavailable, s.Tracks[2].Unavailable = true, true
		return s
	}
	for _, c := range []struct {
		index int
		song  string
	}{{0, "b"}, {1, "b"}, {2, "d"}, {3, "d"}} {
		b := start(t)
		b.Play(list(), c.index)
		b.want(c.song, true, "load "+c.song)
	}
	b := start(t)
	b.PlayShuffled(list())
	if n := len(b.order()); n != 2 {
		t.Errorf("%d songs in the queue, want 2", n)
	}
	b = start(t)
	none := songs("a")
	none.Tracks[0].Unavailable = true
	b.Play(none, 0)
	if c := b.Current().Peek(); c != nil {
		t.Errorf("plays %s", c.ID)
	}
}

func TestRepeat(t *testing.T) {
	b := playing(t, "ab", 1)
	if b.Repeat().Peek() != RepeatAll {
		t.Errorf("starts with %q", b.Repeat().Peek())
	}
	b.CycleRepeat()
	b.end()
	b.want("b", true, "load b") // one
	b.Next()                    // the user goes on all the same
	b.want("a", true, "load a")
	b.Next()
	b.CycleRepeat()
	b.engine.calls = nil
	b.end()
	b.want("b", false, "stop") // off
	b.Toggle()
	b.want("b", true, "load b")
	b.at(30 * time.Second)
	b.Next()
	b.want("b", false, "paused true", "seek 0s")
	b.Toggle()
	b.want("b", true, "paused false")
	b.CycleRepeat()
	b.Next()
	b.want("a", true, "load a") // all
}

func TestNextPlaysWhilePaused(t *testing.T) {
	b := playing(t, "ab", 0)
	b.Toggle()
	b.Next()
	b.want("b", true, "paused true", "load b")
}

func TestPreviousRestartsLateInTheSong(t *testing.T) {
	b := playing(t, "ab", 1)
	b.Toggle()
	b.want("b", false, "paused true")
	b.at(10 * time.Second)
	b.Previous()
	b.want("b", true, "seek 0s", "paused false")
	if b.WentBack() {
		t.Error("went back without another song")
	}
	b.Previous()
	b.want("a", true, "load a")
	if !b.WentBack() {
		t.Error("did not go back")
	}
	b.Previous()
	b.want("a", true, "seek 0s", "paused false")
	b.Next()
	if b.WentBack() {
		t.Error("Next went back")
	}
}

func TestEventsOfSkippedSongsAreIgnored(t *testing.T) {
	b := playing(t, "ab", 0)
	old := b.file
	b.Next()
	b.engine.calls = nil
	b.Handle(player.Event{Kind: player.EventEnded, ID: old})
	b.Handle(player.Event{Kind: player.EventPosition, ID: old, Time: 50 * time.Second})
	b.want("b", true)
	if got := b.Position().Peek(); got != 0 {
		t.Errorf("position %v", got)
	}
}

func TestScrubHoldsThePosition(t *testing.T) {
	b := playing(t, "a", 0)
	b.Scrub(30 * time.Second)
	b.at(time.Second)
	if got := b.Position().Peek(); got != 30*time.Second {
		t.Errorf("position %v while scrubbing", got)
	}
	b.want("a", true)
	b.Seek(2 * time.Minute)
	b.want("a", true, "seek 1m0s")
	b.at(59 * time.Second)
	if got := b.Position().Peek(); got != 59*time.Second {
		t.Errorf("position %v after the seek", got)
	}
}

func TestDurationFromTheEngine(t *testing.T) {
	b := playing(t, "a", 0)
	tell := func() { b.Handle(player.Event{Kind: player.EventDuration, ID: b.file, Time: time.Hour}) }
	tell()
	if got := b.Duration().Peek(); got != time.Hour {
		t.Errorf("the duration stayed the tag's: %v", got)
	}
	b.Play(Songs{Tracks: []*model.Track{{ID: "c"}}}, 0)
	tell()
	if got := b.Duration().Peek(); got != time.Hour {
		t.Errorf("duration %v", got)
	}
}

func TestVolumeAndMute(t *testing.T) {
	b := start(t)
	check := func(step string, volume, heard float64, muted bool) {
		t.Helper()
		if b.Volume().Peek() != volume || b.engine.volume != heard || b.Muted().Peek() != muted {
			t.Errorf("%s: volume %v, heard %v, muted %v", step, b.Volume().Peek(), b.engine.volume, b.Muted().Peek())
		}
	}
	check("start", 0.5, 0.5, false)
	b.ToggleMute()
	check("mute", 0.5, 0, true)
	b.ToggleMute()
	check("unmute", 0.5, 0.5, false)
	b.SetVolume(-1)
	check("zero", 0, 0, true)
	b.ToggleMute()
	check("unmute zero", faintVolume, faintVolume, false)
	if b.saved.Volume != faintVolume || b.saved.Muted {
		t.Errorf("saved %+v", b.saved)
	}
}

func TestEqualizer(t *testing.T) {
	b := start(t)
	b.SetEqualizer(model.Equalizer{Enabled: true, Preset: "rock"})
	if b.engine.gains != model.EqualizerPresets["rock"] {
		t.Errorf("plays with %v", b.engine.gains)
	}
	custom := model.Gains{20, -20, 3}
	b.SetEqualizer(model.Equalizer{Enabled: true, Preset: model.PresetCustom, Custom: custom})
	if want := (model.Gains{12, -12, 3}); b.engine.gains != want || b.saved.Equalizer.Custom != want {
		t.Errorf("plays with %v, saved %v", b.engine.gains, b.saved.Equalizer)
	}
	e := b.Equalizer().Peek()
	e.Enabled = false
	b.SetEqualizer(e)
	if b.engine.gains != (model.Gains{}) || b.saved.Equalizer.Custom[0] != 12 {
		t.Errorf("off, plays with %v, saved %v", b.engine.gains, b.saved.Equalizer)
	}
}

func TestSmartGainFollowsTheAlbum(t *testing.T) {
	b := start(t)
	check := func(what string, want player.Gain) {
		t.Helper()
		if got := b.gainOf(); got != want {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	album := songs("ab")
	album.Origin = model.Origin{Kind: model.FromAlbum}
	b.Play(album, 0)
	check("an album", player.GainAlbum)
	b.ToggleShuffle()
	check("an album shuffled", player.GainTrack)
	b.ToggleShuffle()
	b.Play(songs("ab"), 0)
	check("a list", player.GainTrack)
	b.engine.calls = nil
	b.SetGainMode(model.GainOff)
	check("off", player.GainOff)
	b.want("a", true, "gain no")
	b.SetGainMode(model.GainAlbum)
	check("always the album", player.GainAlbum)
	if b.saved.Gain != model.GainAlbum {
		t.Errorf("saved %q", b.saved.Gain)
	}
}

func TestSetCurrentPlayingIsIdempotentAndDoesNotPickASong(t *testing.T) {
	b := start(t)
	b.SetCurrentPlaying(true)
	b.SetCurrentPlaying(false)
	if b.current.Peek() != nil || len(b.engine.calls) != 0 {
		t.Fatal(b.engine.calls)
	}
	b.Play(songs("abc"), 1)
	b.Seek(13 * time.Second)
	b.engine.calls = nil
	for _, on := range []bool{true, false, false, true, true} {
		b.SetCurrentPlaying(on)
	}
	if !slices.Equal(b.engine.calls, []string{"paused true", "paused false"}) || b.current.Peek().ID != "b" || b.position.Peek() != 13*time.Second {
		t.Fatalf("calls %s, track %v", b.engine.calls, b.current.Peek())
	}
	// A restored/unloaded selection can be resumed; a load failure must not select c.
	b.halt()
	b.rest()
	b.chosen = false
	b.SetCurrentPlaying(true)
	b.Handle(player.Event{Kind: player.EventFailed, ID: b.engine.loaded, Err: errors.New("gone")})
	if b.playing.Peek() || b.current.Peek().ID != "b" {
		t.Fatal("failed resume picked another track")
	}
}

type clockRecorder struct {
	*recorder
	sample player.Progress
}

func (r *clockRecorder) Progress() player.Progress { return r.sample }

func TestMediaProgressBelongsToCurrentLoad(t *testing.T) {
	b := playing(t, "ab", 0)
	if _, ok := b.MediaProgress(); ok {
		t.Fatal("ordinary engine should use position events")
	}
	e := &clockRecorder{b.engine, player.Progress{ID: b.file, At: time.Now(), Position: time.Second}}
	b.Playback.engine = e
	if got, ok := b.MediaProgress(); !ok || got != e.sample {
		t.Fatal(got)
	}
	b.Scrub(3 * time.Second)
	if _, ok := b.MediaProgress(); ok {
		t.Fatal("scrubbing")
	}
	b.Seek(4 * time.Second)
	if _, ok := b.MediaProgress(); ok {
		t.Fatal("seek pending")
	}
	b.Next()
	if got, ok := b.MediaProgress(); !ok || got.ID != b.file || !got.At.IsZero() {
		t.Fatal("old file", got)
	}
}

func TestQueuedPositionAfterDragRelease(t *testing.T) {
	b := playing(t, "ab", 0)
	e := &clockRecorder{recorder: b.engine}
	b.Playback.engine = e
	for _, to := range []time.Duration{13 * time.Second, 2 * time.Second, 14 * time.Second} {
		stale := 4753808 * time.Microsecond
		b.Scrub(to)
		b.Seek(to)
		b.at(stale)
		if !b.Seeking().Peek() || b.Position().Peek() != to {
			t.Fatalf("target=%v overwritten by %v", to, b.Position().Peek())
		}
		e.sample = player.Progress{ID: b.file, At: time.Now(), Position: to}
		b.at(to)
		if b.Seeking().Peek() || b.Position().Peek() != to {
			t.Fatal("valid position rejected")
		}
		b.Toggle()
	}
}

func TestSuccessiveSeeksIgnoreEarlierAcknowledgement(t *testing.T) {
	b := playing(t, "ab", 0)
	e := &clockRecorder{recorder: b.engine}
	b.Playback.engine = e
	b.Seek(12 * time.Second)
	b.Seek(3 * time.Second)
	e.sample = player.Progress{ID: b.file, At: time.Now(), Position: 3 * time.Second}
	b.at(12 * time.Second)
	if b.Position().Peek() != 3*time.Second || !b.Seeking().Peek() {
		t.Fatal("earlier seek won")
	}
	b.at(3 * time.Second)
	if b.Seeking().Peek() {
		t.Fatal("second seek was not accepted")
	}
	b.Seek(8 * time.Second)
	old := b.file
	b.Next()
	b.Handle(player.Event{Kind: player.EventPosition, ID: old, Time: 8 * time.Second})
	if b.Position().Peek() != 0 || b.Seeking().Peek() {
		t.Fatal("old seek survived track change")
	}
}

func TestSeekFailureAllowsFreshLoad(t *testing.T) {
	b := playing(t, "a", 0)
	e := &clockRecorder{recorder: b.engine}
	b.Playback.engine = e
	old := b.file
	b.Seek(8 * time.Second)
	b.Handle(player.Event{Kind: player.EventFailed, ID: old, Err: errors.New("seek failed")})
	if b.Playing().Peek() || b.Seeking().Peek() {
		t.Fatal("failed seek did not stop")
	}
	b.SetCurrentPlaying(true)
	if b.file == old {
		t.Fatal("retry did not reload")
	}
	b.Handle(player.Event{Kind: player.EventPosition, ID: old, Time: 8 * time.Second})
	e.sample = player.Progress{ID: b.file, At: time.Now(), Position: time.Second}
	b.at(time.Second)
	if b.Position().Peek() != time.Second || b.Seeking().Peek() {
		t.Fatal("retry blocked")
	}
}
