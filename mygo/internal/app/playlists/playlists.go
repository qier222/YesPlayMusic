// Package playlists keeps the playlists of a source, and changes them there.
//
// As in the Flutter version, playlists come from an online source: the app has
// none of its own, so without a source there are none.
package playlists

import (
	"context"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Op is something a source can do with its playlists.
type Op string

const (
	OpRename Op = "renamePlaylist"
	OpDelete Op = "deletePlaylist"
	OpRemove Op = "removeFromPlaylist"
	OpMove   Op = "movePlaylistTrack"
	OpSave   Op = "savePlaylist"
)

// Source keeps playlists. Its methods run off the main thread.
type Source interface {
	Can(op Op) bool
	Playlists(ctx context.Context) ([]model.Playlist, error)
	Playlist(ctx context.Context, id string) (model.PlaylistDetail, error)
	Rename(ctx context.Context, id, name string) error
	Delete(ctx context.Context, id string) error
	Remove(ctx context.Context, id string, trackIDs []string) error
	Move(ctx context.Context, id string, from, to int) error
	// Save puts someone's playlist in the user's library, or takes it out.
	Save(ctx context.Context, id string, on bool) error
}

// Sources are the sources there are. One is in use: its playlists are the
// user's library, but a playlist of any may be open.
type Sources interface {
	// Chosen is the ID of the source in use.
	Chosen() string
	// At is a source by its ID, nil when it isn't there.
	At(id string) Source
}

// Playlists are those of the source in use, as last read, with the changes
// made since, and the songs of any playlist opened. A source is told by its
// ID, "" for the one in use.
type Playlists struct {
	of      Sources
	post    func(func())
	list    *ui.Signal[[]model.Playlist]
	loading *ui.Signal[bool]
	err     *ui.Signal[error]
	shown   string                      // the source list is of
	others  map[string][]model.Playlist // the lists of the sources used before
	turn    int                         // of the reading whose answer counts
	details map[key]*Detail
	open    key // the last page opened by Detail, not a background Fetch
	access  uint64
	moving  map[key]bool
	// saved are the playlists of others in the user's library.
	saved  *ui.Signal[map[key]bool]
	saving map[key]bool
	// SavedChanged is told which playlist the user saved or took out.
	SavedChanged func(source, id string)
}

type key struct{ source, id string }

// Detail is a playlist with its songs, as it is read.
type Detail struct {
	used  uint64
	value *ui.Signal[*model.PlaylistDetail]
	err   *ui.Signal[error]
}

// Value is the playlist, nil until read.
func (d *Detail) Value() ui.Reader[*model.PlaylistDetail] { return d.value }

// Err is why it could not be read, nil when it could.
func (d *Detail) Err() ui.Reader[error] { return d.err }

func newDetail() *Detail {
	return &Detail{value: ui.NewSignalFunc[*model.PlaylistDetail](nil, nil), err: ui.NewSignalFunc[error](nil, nil)}
}

// only is the one source there is.
type only struct{ src Source }

func (only) Chosen() string     { return "" }
func (o only) At(string) Source { return o.src }

// New keeps the playlists of src alone, which may be nil. post runs a
// function on the main thread.
func New(src Source, post func(func())) *Playlists { return NewOf(only{src}, post) }

// NewOf keeps the playlists of sources.
func NewOf(sources Sources, post func(func())) *Playlists {
	p := &Playlists{of: sources, post: post, list: ui.NewSignalFunc[[]model.Playlist](nil, nil),
		loading: ui.NewSignal(sources.At(sources.Chosen()) != nil), err: ui.NewSignalFunc[error](nil, nil), shown: sources.Chosen(), others: map[string][]model.Playlist{},
		saved: ui.NewSignalFunc[map[key]bool](nil, nil), saving: map[key]bool{}}
	p.forget()
	return p
}

func (p *Playlists) forget() {
	p.details = map[key]*Detail{}
	p.open, p.access = key{}, 0
	p.moving = map[key]bool{}
}

func (p *Playlists) key(source, id string) key {
	if source == "" {
		source = p.of.Chosen()
	}
	return key{source, id}
}

func (p *Playlists) at(source string) Source { return p.of.At(p.key(source, "").source) }

// Can reports whether a source can do op.
func (p *Playlists) Can(source string, op Op) bool {
	s := p.at(source)
	return s != nil && s.Can(op)
}

// List is the playlists, none until Load reads them.
func (p *Playlists) List() ui.Reader[[]model.Playlist] { return p.list }

// Loading reports whether the first are still read.
func (p *Playlists) Loading() ui.Reader[bool] { return p.loading }

// Err is why there are none to show, nil when reading did not fail.
func (p *Playlists) Err() ui.Reader[error] { return p.err }

// Switch shows the playlists of the source in use, as it became another: those
// last read of it, until it answers.
func (p *Playlists) Switch() {
	if now := p.of.Chosen(); now != p.shown {
		p.others[p.shown] = p.list.Peek()
		p.list.Set(p.others[now])
		delete(p.others, now)
		p.shown = now
	}
	p.forget()
	p.Load()
}

// Of gives done the playlists of any source, once read: those kept at once.
func (p *Playlists) Of(source string, done func([]model.Playlist, error)) {
	source = p.key(source, "").source
	if list := p.list.Peek(); source == p.shown && len(list) > 0 {
		done(list, nil)
		return
	}
	if list := p.others[source]; len(list) > 0 && source != p.shown {
		done(list, nil)
		return
	}
	src := p.at(source)
	if src == nil {
		done(nil, &model.SourceMissing{ID: source})
		return
	}
	p.run(func(ctx context.Context) func() {
		list, err := src.Playlists(ctx)
		return func() {
			if err == nil && source != p.shown {
				p.others[source] = list
			}
			done(list, err)
		}
	})
}

// Changed has what was kept of a playlist, whose songs changed elsewhere than
// here, read again, and the playlists of its source. id is "" for a new one.
func (p *Playlists) Changed(source, id string) {
	k := p.key(source, id)
	delete(p.details, k)
	delete(p.others, k.source)
	if k.source == p.shown {
		p.Load()
	}
}

// Forget forgets the playlists of a source not in use, whose account changed.
func (p *Playlists) Forget(source string) { delete(p.others, source) }

// Reset forgets all that was read, as another account came, and reads the
// playlists again.
func (p *Playlists) Reset() {
	clear(p.others)
	p.list.Set(nil)
	p.shown = p.of.Chosen()
	p.forget()
	p.Load()
}

// Load reads the playlists of the source in use again.
func (p *Playlists) Load() {
	p.turn++ // an answer on its way is of another source, account or time
	turn, source := p.turn, p.of.Chosen()
	src := p.at(source)
	if p.err.Peek() != nil {
		p.err.Set(nil)
	}
	if first := src != nil && len(p.list.Peek()) == 0; first != p.loading.Peek() {
		p.loading.Set(first)
	}
	if src == nil {
		return
	}
	p.run(func(ctx context.Context) func() {
		list, err := src.Playlists(ctx)
		return func() {
			if p.turn != turn {
				return
			}
			p.loading.Set(false)
			if err != nil {
				if len(p.list.Peek()) == 0 {
					p.err.Set(err)
				}
				return
			}
			if !reflect.DeepEqual(list, p.list.Peek()) {
				p.list.Set(list)
			}
			saved := maps.Clone(p.saved.Peek())
			maps.DeleteFunc(saved, func(k key, _ bool) bool { return k.source == source && !p.saving[k] })
			p.keep(saved, func(set map[key]bool) {
				for _, pl := range list {
					if k := (key{source, pl.ID}); pl.Saved && !pl.Mine && !p.saving[k] {
						set[k] = true
					}
				}
			})
		}
	})
}

// keep is the playlists saved from now on: saved with a change.
func (p *Playlists) keep(saved map[key]bool, change func(map[key]bool)) {
	if saved == nil {
		saved = map[key]bool{}
	}
	change(saved)
	p.saved.Set(saved)
}

const maxDetails = 8

// detail keeps the most recently used playlists. The open page needs its
// signal for edits, and a pending move may yet have to be undone.
func (p *Playlists) detail(k key) (*Detail, bool) {
	d, ok := p.details[k]
	if !ok {
		d = newDetail()
		p.details[k] = d
	}
	p.access++
	d.used = p.access
	p.trimDetails()
	return d, ok
}

func (p *Playlists) trimDetails() {
	for len(p.details) > maxDetails {
		var oldest key
		var used uint64
		for k, d := range p.details {
			if k != p.open && !p.moving[k] && (used == 0 || d.used < used) {
				oldest, used = k, d.used
			}
		}
		if used == 0 {
			return
		}
		delete(p.details, oldest)
	}
}

// Detail is a playlist with its songs, which it starts to read.
func (p *Playlists) Detail(source, id string) *Detail {
	k := p.key(source, id)
	p.open = k
	d, ok := p.detail(k)
	if !ok || d.err.Peek() != nil {
		if ok {
			d.err.Set(nil)
		}
		p.read(k, d, nil)
	}
	return d
}

// read reads a playlist into d, and gives it to done.
func (p *Playlists) read(k key, d *Detail, done func(*model.PlaylistDetail, error)) {
	src := p.of.At(k.source)
	if src == nil {
		return
	}
	p.run(func(ctx context.Context) func() {
		v, err := src.Playlist(ctx, k.id)
		return func() {
			if err == nil && d.value.Peek() == nil {
				d.value.Set(&v)
				if p.details[k] == d && !p.saving[k] {
					p.mark(k, v.Saved)
				}
			} else if err != nil {
				d.err.Set(err)
			}
			if done != nil {
				done(d.value.Peek(), err)
			}
		}
	})
}

// Fetch gives done the playlist with its songs, once read.
func (p *Playlists) Fetch(source, id string, done func(*model.PlaylistDetail, error)) {
	k := p.key(source, id)
	d, _ := p.detail(k)
	if v := d.value.Peek(); v != nil {
		done(v, nil)
		return
	}
	p.read(k, d, done)
}

// Saved reports whether a playlist of someone else is in the user's library.
func (p *Playlists) Saved(source, id string) bool { return p.saved.Get()[p.key(source, id)] }

func (p *Playlists) mark(k key, on bool) {
	if p.saved.Peek()[k] == on {
		return
	}
	p.keep(maps.Clone(p.saved.Peek()), func(set map[key]bool) {
		if on {
			set[k] = true
		} else {
			delete(set, k)
		}
	})
}

// ToggleSave saves someone's playlist to the user's library, or takes it
// out: at once, and back when the source fails to. It tells done how it went.
func (p *Playlists) ToggleSave(pl model.Playlist, done func(on bool, err error)) {
	k := p.key(pl.Source, pl.ID)
	src := p.of.At(k.source)
	if src == nil || !src.Can(OpSave) || p.saving[k] {
		return
	}
	on := !p.saved.Peek()[k]
	p.saving[k] = true
	p.mark(k, on)
	p.run(func(ctx context.Context) func() {
		err := src.Save(ctx, k.id, on)
		return func() {
			delete(p.saving, k)
			if err != nil {
				p.mark(k, !on)
				done(on, err)
				return
			}
			if k.source == p.of.Chosen() {
				list := slices.DeleteFunc(slices.Clone(p.list.Peek()), func(x model.Playlist) bool { return x.ID == k.id })
				if on {
					pl.Saved, pl.Tracks = true, nil
					list = slices.Insert(list, 0, pl)
				}
				p.list.Set(list)
			}
			if d, ok := p.details[k]; ok && d.value.Peek() != nil {
				v := *d.value.Peek()
				v.Saved = on
				d.value.Set(&v)
			}
			if p.SavedChanged != nil {
				p.SavedChanged(k.source, k.id)
			}
			done(on, nil)
		}
	})
}

// Rename renames a playlist, and tells done whether it did.
func (p *Playlists) Rename(source, id, name string, done func(error)) {
	name = strings.TrimSpace(name)
	if !p.Can(source, OpRename) || name == "" {
		return
	}
	k, src := p.key(source, id), p.at(source)
	p.run(func(ctx context.Context) func() {
		err := src.Rename(ctx, id, name)
		return func() {
			if err == nil {
				p.edit(k, func(pl *model.Playlist) { pl.Name = name }, nil)
			}
			done(err)
		}
	})
}

// Delete deletes a playlist, and tells done whether it did.
func (p *Playlists) Delete(source, id string, done func(error)) {
	if !p.Can(source, OpDelete) {
		return
	}
	k, src := p.key(source, id), p.at(source)
	p.run(func(ctx context.Context) func() {
		err := src.Delete(ctx, id)
		return func() {
			if err == nil {
				if k.source == p.of.Chosen() {
					p.list.Set(slices.DeleteFunc(slices.Clone(p.list.Peek()), func(pl model.Playlist) bool { return pl.ID == id }))
				}
				delete(p.details, k)
			}
			done(err)
		}
	})
}

// Remove takes a song out of a playlist, and tells done whether it did.
func (p *Playlists) Remove(source, id string, t *model.Track, done func(error)) {
	if !p.Can(source, OpRemove) {
		return
	}
	k, src := p.key(source, id), p.at(source)
	p.run(func(ctx context.Context) func() {
		err := src.Remove(ctx, id, []string{t.ID})
		return func() {
			if err == nil {
				p.edit(k, nil, func(rows []model.PlaylistRow) []model.PlaylistRow {
					return slices.DeleteFunc(rows, func(r model.PlaylistRow) bool { return r.Track.Key() == t.Key() })
				})
			}
			done(err)
		}
	})
}

// CanMove reports whether a song of a playlist can be moved now: not while
// another move of it is on its way.
func (p *Playlists) CanMove(source, id string) bool {
	return p.Can(source, OpMove) && !p.moving[p.key(source, id)]
}

// Move moves the song at from to to, in the playlist at once, and back when
// the source fails to.
func (p *Playlists) Move(source, id string, from, to int, done func(error)) {
	if !p.CanMove(source, id) || from == to || from < 0 || to < 0 {
		return
	}
	move := func(a, b int) func([]model.PlaylistRow) []model.PlaylistRow {
		return func(rows []model.PlaylistRow) []model.PlaylistRow {
			if a >= len(rows) || b >= len(rows) {
				return rows
			}
			r := rows[a]
			rows = slices.Delete(rows, a, a+1)
			return slices.Insert(rows, b, r)
		}
	}
	k, src := p.key(source, id), p.at(source)
	p.moving[k] = true
	p.edit(k, nil, move(from, to))
	p.run(func(ctx context.Context) func() {
		err := src.Move(ctx, id, from, to)
		return func() {
			delete(p.moving, k)
			if err != nil {
				p.edit(k, nil, move(to, from))
			}
			p.trimDetails()
			done(err)
		}
	})
}

// edit changes what is kept of a playlist.
func (p *Playlists) edit(k key, info func(*model.Playlist), rows func([]model.PlaylistRow) []model.PlaylistRow) {
	if info != nil && k.source == p.of.Chosen() {
		list := slices.Clone(p.list.Peek())
		for i := range list {
			if list[i].ID == k.id {
				info(&list[i])
			}
		}
		p.list.Set(list)
	}
	if at, ok := p.details[k]; ok && at.value.Peek() != nil {
		d := *at.value.Peek()
		if info != nil {
			info(&d.Playlist)
		}
		if rows != nil {
			d.Rows = rows(slices.Clone(d.Rows))
		}
		at.value.Set(&d)
	}
}

// run does work off the main thread, and what it returns on it.
func (p *Playlists) run(work func(context.Context) func()) {
	go func() {
		then := work(context.Background())
		p.post(then)
	}()
}
