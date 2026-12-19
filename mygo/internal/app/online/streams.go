// Package online is what the app gets from online sources: where songs play
// from, what is fetched ahead of them, and pages of content.
package online

import (
	"context"
	"net/url"
	"slices"
	"sync"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Streamer finds the stream of a song of a source.
type Streamer func(source, id, quality string) (*model.AudioStream, error)

// Streams finds where online songs play from: the audio cache first, then
// streams found ahead of time, then the source. A song streamed is kept in
// the cache as it plays.
type Streams struct {
	Audio  *cache.Audio
	Stream Streamer
	// Space is the cache namespace of a source, "source@account".
	Space func(source string) string
	Now   func() time.Time

	mu        sync.Mutex
	preloaded map[string]preloaded // by cache key
	playing   string               // the key of the song downloaded as it plays
	stop      context.CancelFunc   // gives up downloading playing
}

type preloaded struct {
	stream *model.AudioStream
	at     time.Time
}

// preloadTTL is how long a stream found ahead of time is good: their
// addresses expire.
const preloadTTL = 10 * time.Minute

// quality is the quality asked of sources, as the Flutter app does.
const quality = "high"

func (s *Streams) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Key is the cache key of a song.
func (s *Streams) Key(t *model.Track) string {
	space := t.Source + "@guest"
	if s.Space != nil {
		space = s.Space(t.Source)
	}
	return space + "/" + t.ID
}

// local turns a stream that is a file into its path.
func local(st *model.AudioStream) string {
	if u, err := url.Parse(st.URL); err == nil && u.Scheme == "file" {
		return model.FilePath(u)
	}
	return st.URL
}

// Ready is where a song plays from, when that is known without asking its
// source.
func (s *Streams) Ready(t *model.Track) (string, map[string]string, bool) {
	key := s.Key(t)
	if st, ok := s.Audio.Get(key); ok {
		return local(st), nil, true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.preloaded[key]; ok && s.now().Sub(p.at) < preloadTTL {
		return local(p.stream), p.stream.Headers, true
	}
	return "", nil, false
}

// Reopen deliberately bypasses the preloaded link: the playback that
// used it broke. A late response after the listener switches tracks must
// not stop, replace or start a background download.
func (s *Streams) Reopen(t *model.Track) (string, map[string]string, error) {
	if st, ok := s.Audio.Get(s.Key(t)); ok {
		return local(st), nil, nil
	}
	st, err := s.Stream(t.Source, t.ID, quality)
	if err != nil {
		return "", nil, err
	}
	return local(st), st.Headers, nil
}

// Resolve finds where a song plays from, asking its source when need be,
// and keeps it in the cache as it plays. Off the main thread only.
func (s *Streams) Resolve(t *model.Track) (string, map[string]string, error) {
	key := s.Key(t)
	s.stopPlaying(key)
	if st, ok := s.Audio.Get(key); ok {
		return local(st), nil, nil
	}
	st := s.take(key)
	if st == nil {
		var err error
		if st, err = s.Stream(t.Source, t.ID, quality); err != nil {
			return "", nil, err
		}
	}
	s.mu.Lock()
	start := cache.Cacheable(st) && s.playing != key
	var ctx context.Context
	if start {
		var stop context.CancelFunc
		ctx, stop = context.WithCancel(context.Background())
		s.playing, s.stop = key, stop
	}
	s.mu.Unlock()
	if start {
		go func() {
			_ = s.Audio.CacheWith(ctx, key, st)
			s.mu.Lock()
			if s.playing == key && ctx.Err() == nil {
				s.stop()
				s.playing, s.stop = "", nil
			}
			s.mu.Unlock()
		}()
	}
	return local(st), st.Headers, nil
}

// stopPlaying stops downloading the song that played before key: no one
// listens to it any more.
func (s *Streams) stopPlaying(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.playing != "" && s.playing != key {
		s.stop()
		s.playing, s.stop = "", nil
	}
}

func (s *Streams) take(key string) *model.AudioStream {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.preloaded[key]
	delete(s.preloaded, key)
	if !ok || s.now().Sub(p.at) >= preloadTTL {
		return nil
	}
	return p.stream
}

func (s *Streams) preload(key string, st *model.AudioStream) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.preloaded == nil {
		s.preloaded = map[string]preloaded{}
	}
	s.preloaded[key] = preloaded{st, s.now()}
}

// forget drops streams found ahead for songs no longer coming.
func (s *Streams) forget(keep []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, p := range s.preloaded {
		if !slices.Contains(keep, k) || s.now().Sub(p.at) >= preloadTTL {
			delete(s.preloaded, k)
		}
	}
}

// Busy reports whether the song playing is still downloaded.
func (s *Streams) Busy() bool { return s.playingKey() != "" }

func (s *Streams) playingKey() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.playing
}

// forgetWhere drops the streams found ahead whose keys match picks.
func (s *Streams) forgetWhere(match func(key string) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range s.preloaded {
		if match(k) {
			delete(s.preloaded, k)
		}
	}
}
