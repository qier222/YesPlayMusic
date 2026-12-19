package player

import (
	"errors"
	"math"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

// ErrStreamInterrupted means an already-playing progressive HTTP response
// demonstrably stopped short, not generic "loading failed" or natural EOF.
var ErrStreamInterrupted = errors.New("player: interrupted HTTP audio stream")

// The actual container is checked after load, so signed URLs and source
// endpoints without filename extensions can recover too.
func watchHTTP(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	switch strings.ToLower(path.Ext(u.Path)) {
	case ".m3u8", ".mpd":
		return false
	}
	return true
}

func progressiveAudio(format string) bool {
	switch format {
	case "mp3", "flac", "wav", "aac", "ogg", "aiff", "mov,mp4,m4a,3gp,3g2,mj2", "ape", "wv", "tta":
		return true
	}
	return false
}

// libmpv flattens read errors into EOF, but libavformat's HTTP protocol
// reports a precise pair of byte offsets for a truncated response. Unknown
// diagnostics are deliberately not recoverable. Never record URLs or logs.
func shortHTTPAt(message string) uint64 {
	protocol, rest, ok := strings.Cut(strings.TrimSpace(message), ": Stream ends prematurely at ")
	if !ok || protocol != "http" && protocol != "https" {
		return 0
	}
	got, want, ok := strings.Cut(rest, ", should be ")
	have, err := strconv.ParseUint(got, 10, 64)
	size, err2 := strconv.ParseUint(want, 10, 64)
	if ok && err == nil && err2 == nil && have > 0 && have < size && size != math.MaxUint64 {
		return have
	}
	return 0
}

func (f playing) interrupted() bool {
	// An incomplete read on a container probe or seek isn't by itself an
	// interrupted listen. Require actual playback and a clearly early end.
	if !f.watchHTTP || !f.progressive || f.httpRejected || !f.loaded || f.settling || f.seeking || f.position <= 0 {
		return false
	}
	if f.curlPartial {
		// Compare bytes when the backend knows the size, even if the demuxer
		// revised the duration down. Without a size, require a sequential
		// transfer that cannot have been replaced by a later range request.
		if f.streamSize == 0 {
			return f.sequential
		}
		return f.streamPos > 0 && f.streamPos < f.streamSize
	}
	return f.shortAt > 0 && f.duration-f.position > time.Second
}

// resumeSeek keeps a reopened track paused until its first playback restart
// confirms that libmpv actually reached the requested media position.
type resumeSeek struct {
	at     time.Duration
	paused bool
}

var errResumePosition = errors.New("player: could not resume at the interrupted position")

func (r *resumeSeek) reached(got time.Duration) bool {
	// Allow a packet of imprecision, not a restart from the beginning.
	return got >= 0 && got >= r.at-250*time.Millisecond && got <= r.at+250*time.Millisecond
}

// A rejected HTTP request (including expired credentials and removed media)
// is not a dropped connection. Never let an older short read override it.
func httpRejected(message string) bool {
	proto, status, ok := strings.Cut(strings.TrimSpace(message), ": HTTP error ")
	if !ok || (proto != "http" && proto != "https") {
		return false
	}
	code, _, _ := strings.Cut(status, " ")
	n, err := strconv.Atoi(code)
	return err == nil && len(code) == 3 && n >= 400 && n <= 599
}
