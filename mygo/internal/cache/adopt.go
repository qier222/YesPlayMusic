package cache

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Found is a song another cache holds, with what Flutter's record of it says:
// when it was saved and what the stream was.
type Found struct {
	Key, File string
	Meta      map[string]any
	Size      int64
	Played    time.Time
}

// errDropped is a song invalidated since adopting began.
var errDropped = errors.New("audio cache: invalidated")

// drop notes an invalidation for what is being adopted. a.mu is held.
func (a *Audio) drop(match func(key string) bool) {
	if a.dropped != nil {
		a.dropped = append(a.dropped, match)
	}
}

// Adopt keeps copies of songs another cache holds, in their order, as far as
// the cache has room; where the disk can, the copies share their bytes with the
// songs. Those past their time, kept here already, being downloaded or
// invalidated meanwhile are skipped. The app may play, download and clear the
// while. It tells how many came, and whether it got to the end rather than ctx
// being done.
func (a *Audio) Adopt(ctx context.Context, songs []Found) (n int, done bool) {
	a.mu.Lock()
	a.dropped = []func(string) bool{}
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.dropped = nil
		a.mu.Unlock()
		if n > 0 {
			a.TrimSoon()
		}
	}()
	taken := a.Size()
	for _, s := range songs {
		if ctx.Err() != nil {
			return n, false
		}
		a.mu.Lock()
		limit := a.MaxBytes
		a.mu.Unlock()
		// What was played before these would only be trimmed again.
		if limit > 0 && taken+s.Size > limit/10*9 {
			break
		}
		switch came, err := a.adopt(ctx, s); {
		case ctx.Err() != nil:
			return n, false
		case diskFull(err):
			log.Printf("audio cache: no room for more of the songs kept before")
			return n, true
		case err != nil && !errors.Is(err, errDropped):
			log.Printf("audio cache: adopt: %v", err)
		case came:
			n++
			taken += s.Size
		}
	}
	return n, true
}

func (a *Audio) adopt(ctx context.Context, s Found) (came bool, err error) {
	num := func(k string) float64 { v, _ := s.Meta[k].(float64); return v }
	str := func(k string) string { v, _ := s.Meta[k].(string); return v }
	saved := time.UnixMilli(int64(num("at")))
	if num("at") == 0 || a.now().Sub(saved) > a.TTL || a.Has(s.Key) {
		return false, nil
	}
	// It counts as a download of the song: one started meanwhile waits for it,
	// and clearing the cache stops it.
	a.mu.Lock()
	if a.inflight == nil {
		a.inflight = map[string]*download{}
	}
	if _, ok := a.inflight[s.Key]; ok {
		a.mu.Unlock()
		return false, nil
	}
	ctx, cancel := context.WithCancel(ctx)
	d := &download{done: make(chan struct{}), cancel: cancel}
	a.inflight[s.Key] = d
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(a.inflight, s.Key)
		a.mu.Unlock()
		cancel()
		d.err = err
		close(d.done)
	}()

	if a.Has(s.Key) { // a download of it ended just now
		return false, nil
	}
	mp := a.metaPath(s.Key)
	if err := os.MkdirAll(filepath.Dir(mp), 0o755); err != nil {
		return false, err
	}
	ext := strings.TrimPrefix(filepath.Ext(s.File), ".")
	if ext == "" {
		ext = "audio"
	}
	name := hashed(s.Key) + "." + ext
	audio := filepath.Join(filepath.Dir(mp), name)
	tmp := audio + ".tmp"
	defer os.Remove(tmp)
	_ = os.Remove(tmp)
	// Not a hard link: that would be Flutter's own file, whose times are
	// changed here as it plays.
	if clone(s.File, tmp) != nil {
		if err := copyFile(ctx, s.File, tmp); err != nil {
			return false, err
		}
	}
	st, err := os.Stat(tmp)
	if err != nil {
		return false, err
	}
	m := audioMeta{Version: audioVersion, Key: s.Key, File: name, Saved: saved, Type: str("type"), Quality: str("quality"),
		BitRate: int(num("bitRate")), Size: int(st.Size()), Peak: num("peak"), Gain: num("gain"),
		AlbumPeak: num("albumPeak"), AlbumGain: num("albumGain")}
	b, _ := json.Marshal(m)
	defer os.Remove(mp + ".tmp")
	if err := os.WriteFile(mp+".tmp", b, 0o644); err != nil {
		return false, err
	}
	// As new, so that a trim spares it until its description is there too.
	now := time.Now()
	_ = os.Chtimes(tmp, now, now)
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, match := range a.dropped {
		if match(s.Key) {
			return false, errDropped
		}
	}
	if err := os.Rename(tmp, audio); err != nil {
		return false, err
	}
	if err := os.Rename(mp+".tmp", mp); err != nil {
		_ = os.Remove(audio)
		return false, err
	}
	_ = os.Chtimes(audio, s.Played, s.Played)
	return true, nil
}

// copyFile copies a file until ctx is done.
func copyFile(ctx context.Context, from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	_, err = io.CopyBuffer(struct{ io.Writer }{out}, readerFunc(func(p []byte) (int, error) {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		return in.Read(p)
	}), make([]byte, 256<<10))
	return errors.Join(err, out.Close())
}
