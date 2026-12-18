package pages

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// The layout of the list, in DIPs from its top.
const (
	songsTop         = 28
	songsBottom      = 200 // for the last song to come clear of the player bar
	songHeight       = 52
	monthHeight      = 58
	firstMonthHeight = 36
)

// songSort is an order of the song list.
type songSort int

const (
	byAdded songSort = iota
	byTitle
	byArtist
	byAlbum
)

// songOrder is the order of the song list. Z to A does not change the order
// by date.
type songOrder struct {
	by         songSort
	descending bool
}

// sorted returns tracks, which come newest first, in an order.
func (o songOrder) sorted(tracks []*model.Track) []*model.Track {
	if o.by == byAdded {
		return tracks
	}
	out := slices.Clone(tracks)
	model.SortByText(out, o.key, o.descending)
	return out
}

func (o songOrder) key(t *model.Track) string {
	switch o.by {
	case byTitle:
		return t.Title
	case byArtist:
		return t.ArtistNames()
	case byAlbum:
		return t.Album.Name
	}
	return ""
}

// songTimeline is the rows of the song list: songs under the month they were
// added in, or under their initial from A to Z.
type songTimeline struct {
	tracks   []*model.Track // in the order of the list
	rows     []songRow
	tops     []float32 // of each row
	height   float32   // of all rows
	duration time.Duration
}

// songRow is a song, or the heading of the songs of a section.
type songRow struct {
	track *model.Track
	index int // of the song in the list

	section section
	count   int

	end bool // the room after the last song
}

// section is the songs of a month or of an initial.
type section struct {
	title string // over its songs
	short string // beside the scrubber's ticks
	mark  string // in the scrubber for the first of its kind, empty for none
}

func monthSection(t time.Time) section {
	if t.IsZero() {
		return section{title: l10n.LibraryEarlier(), short: l10n.LibraryEarlier()}
	}
	return section{
		title: l10n.Month(t.Year(), t.Month()),
		short: fmt.Sprintf("%d.%02d", t.Year(), int(t.Month())),
		mark:  strconv.Itoa(t.Year()),
	}
}

// key identifies a row as the list changes.
func (r songRow) key() string {
	if r.end {
		return "end"
	}
	if r.track == nil {
		return "section " + r.section.title
	}
	return r.track.Key()
}

// newSongTimeline puts headings between tracks, which come newest first, in
// an order.
func newSongTimeline(tracks []*model.Track, order songOrder) *songTimeline {
	t := &songTimeline{tracks: order.sorted(tracks)}
	heading := -1
	for i, track := range t.tracks {
		t.duration += track.Duration
		var sec section
		if order.by == byAdded {
			sec = monthSection(track.Added)
		} else {
			initial := model.SortInitial(order.key(track))
			sec = section{title: initial, short: initial, mark: initial}
		}
		if heading < 0 || t.rows[heading].section != sec {
			heading = len(t.rows)
			t.add(songRow{section: sec})
		}
		t.rows[heading].count++
		t.add(songRow{track: track, index: i, section: sec})
	}
	return t
}

func (t *songTimeline) add(r songRow) {
	t.tops = append(t.tops, t.height)
	t.height += r.height(len(t.rows))
	t.rows = append(t.rows, r)
}

// height is that of the row at i.
func (r songRow) height(i int) float32 {
	switch {
	case r.track != nil:
		return songHeight
	case i == 0:
		return firstMonthHeight
	}
	return monthHeight
}

// scrollEnd is how far a list of a height scrolls.
func (t *songTimeline) scrollEnd(view float32) float32 {
	return max(songsTop+t.height+songsBottom-view, 0)
}

// sectionAt is the section at the top of the list scrolled down to y.
func (t *songTimeline) sectionAt(y float32) section {
	if len(t.rows) == 0 {
		return section{}
	}
	after := sort.Search(len(t.tops), func(i int) bool { return songsTop+t.tops[i] > y })
	return t.rows[max(after-1, 0)].section
}

// markStart is where the songs of a mark begin.
type markStart struct {
	section
	row int
	y   float32 // what the list scrolls to
}

func (t *songTimeline) marks() []markStart {
	var marks []markStart
	seen := map[string]bool{}
	for i, r := range t.rows {
		if r.track != nil || r.section.mark == "" || seen[r.section.mark] {
			continue
		}
		seen[r.section.mark] = true
		start := markStart{section: r.section, row: i}
		if i > 0 {
			start.y = songsTop + t.tops[i]
		}
		marks = append(marks, start)
	}
	return marks
}

// scrollKey names the order, for where its list was scrolled to.
func (o songOrder) scrollKey() string {
	way := "asc"
	if o.descending {
		way = "desc"
	}
	return [...]string{"added", "title", "artist", "album"}[o.by] + "/" + way
}
