// Package lyrics holds the lyrics of the current song.
package lyrics

import (
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Line is a line to show. It is sung from Start until End, or until the next
// line when End is 0.
type Line struct {
	Untimed           bool
	Start, End        time.Duration
	Text, Translation string
	Words             []model.LyricWord
}

// Place is how far a song is in its lyrics.
type Place struct {
	Last    int  // the last line reached, -1 before the first
	Singing bool // the line is still sung, no pause after it
}

// Active is the line being sung, or -1 for none.
func (p Place) Active() int {
	if p.Singing {
		return p.Last
	}
	return -1
}

// At is the place in lines at a time of the song.
func At(lines []Line, t time.Duration) Place {
	if len(lines) > 0 && lines[0].Untimed {
		return Place{Last: -1}
	}
	last := sort.Search(len(lines), func(i int) bool { return lines[i].Start > t }) - 1
	return Place{Last: last, Singing: last >= 0 && (lines[last].End == 0 || t < lines[last].End)}
}

// Lyrics loads the lyrics of one song at a time. Its methods are used on the
// main thread.
type Lyrics struct {
	load  func(song *model.Track) *model.Lyrics
	post  func(func())
	song  *model.Track
	words *model.Lyrics // as the source gives them
	reads int           // the last read, of which alone the lines show
	lines *ui.Signal[[]Line]

	loading *ui.Signal[bool]

	// Settled is called once it is known what lyrics the song has, or that
	// there is no song, and when they changed since.
	Settled func()
}

// New returns the lyrics that load reads for a song, which it calls in the
// background. post runs a function on the main thread.
func New(load func(song *model.Track) *model.Lyrics, post func(func())) *Lyrics {
	return &Lyrics{load: load, post: post, lines: ui.NewSignalFunc[[]Line](nil, nil), loading: ui.NewSignal(false)}
}

// Lines are the lines of the song, in order. There are none while they load,
// and for a song without lyrics.
func (l *Lyrics) Lines() ui.Reader[[]Line] { return l.lines }

// Loading is whether it is not known yet if the song has lyrics.
func (l *Lyrics) Loading() ui.Reader[bool] { return l.loading }

// Song is the song whose lyrics these are, nil for none.
func (l *Lyrics) Song() *model.Track { return l.song }

// Words are the lyrics of the song as its source gives them, nil while they
// load and without any.
func (l *Lyrics) Words() *model.Lyrics { return l.words }

// Show loads the lyrics of a song, or of none for nil.
func (l *Lyrics) Show(song *model.Track) {
	if song != nil && song.ID == "" {
		song = nil
	}
	if key(song) == key(l.song) {
		return
	}
	l.song = song
	l.words = nil
	l.lines.Set(nil)
	l.loading.Set(song != nil)
	if song == nil {
		l.reads++
		l.settled()
	}
	l.read()
}

// Reload reads the lyrics of the song again, as they may have changed on
// disk. The old ones show until the new ones are there.
func (l *Lyrics) Reload() { l.read() }

func (l *Lyrics) read() {
	if l.song == nil {
		return
	}
	l.reads++
	song, read := l.song, l.reads
	go func() {
		words := l.load(song)
		lines := visible(words)
		l.post(func() {
			if l.reads != read {
				return
			}
			same := !l.loading.Peek() && reflect.DeepEqual(words, l.words)
			l.words = words
			l.lines.Set(lines)
			l.loading.Set(false)
			if !same {
				l.settled()
			}
		})
	}()
}

func (l *Lyrics) settled() {
	if l.Settled != nil {
		l.Settled()
	}
}

func key(t *model.Track) string {
	if t == nil {
		return ""
	}
	return t.Key()
}

// visible leaves out the empty lines, which only end the line before them.
func visible(words *model.Lyrics) []Line {
	if words == nil {
		return nil
	}
	all := words.Lines
	var lines []Line
	for i, l := range all {
		if l.Text == "" {
			continue
		}
		line := Line{Untimed: words.Untimed, End: l.End, Start: l.Start, Text: l.Text, Translation: l.Translation, Words: l.Words}
		if i+1 < len(all) && all[i+1].Text == "" {
			line.End = all[i+1].Start
		}
		lines = append(lines, line)
	}
	return lines
}

// Display returns a copy for presentation. An untranslated line keeps its
// original even in translation-only mode; timing and source data never change.
func (l Line) Display(d model.LyricDisplay) Line {
	switch d {
	case model.LyricTranslation:
		if strings.TrimSpace(l.Translation) != "" {
			l.Text = l.Translation
			l.Words = nil
		}
		l.Translation = ""
	case model.LyricOriginal:
		l.Translation = ""
	}
	return l
}
