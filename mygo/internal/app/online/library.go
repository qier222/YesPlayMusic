package online

import (
	"bytes"
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

const (
	libraryAgain   = 30 * time.Second       // a library read this lately is not read again as it shows
	libraryPublish = 150 * time.Millisecond // between the pages shown of one read for the first time
	libraryPages   = 400                    // at most, of a source that never says it is done
	releaseWorkers = 6                      // albums asked at once for their release
)

// Part is the songs, the albums or the artists of a Library.
type Part[T any] struct {
	items   *ui.Signal[[]T]
	loading *ui.Signal[bool]
	err     *ui.Signal[error]
}

func newPart[T any](loading bool) *Part[T] {
	return &Part[T]{items: ui.NewSignalFunc[[]T](nil, nil), loading: ui.NewSignal(loading), err: ui.NewSignalFunc[error](nil, nil)}
}

// Items are those read so far.
func (p *Part[T]) Items() []T { return p.items.Get() }

// Loading reports whether the first are still read.
func (p *Part[T]) Loading() bool { return p.loading.Get() }

// Err is why there is nothing to show, nil when reading did not fail.
func (p *Part[T]) Err() error { return p.err.Get() }

// Library is what the user keeps at a source: all a server of their own has,
// or the songs liked and the albums saved at a streaming service. The lists of
// one source are never put in another's.
type Library struct {
	Tracks  *Part[*model.Track]
	Albums  *Part[*model.Album]
	Artists *Part[*model.Artist]

	source string
	whole  bool            // the source has a library of its own
	given  []*model.Artist // the artists the source lists, none when it does not
	turn   atomic.Int64    // of the reading whose answers count
	readAt time.Time       // when that began
	stale  bool            // changed at the source since
}

// Library is what the user keeps at a source that runs, which it starts to
// read; main thread only.
func (c *Content) Library(source string) *Library {
	k := c.key(source, "library")
	if l := c.libraries[k]; l != nil {
		return l
	}
	can := func(op plugin.Op) bool { return c.SourceCan(source, string(op)) }
	whole := can(plugin.OpLibrary)
	songs, albums := whole || can(plugin.OpLiked), whole || can(plugin.OpSavedAlbums)
	l := &Library{
		Tracks: newPart[*model.Track](songs), Albums: newPart[*model.Album](albums), Artists: newPart[*model.Artist](songs || albums),
		source: source, whole: whole,
	}
	if c.libraries == nil {
		c.libraries = map[string]*Library{}
	}
	c.libraries[k] = l
	c.readLibrary(l)
	return l
}

// RefreshLibrary reads the library of a source again behind what it shows, as
// it comes to show: songs may have been liked in the service's own app.
func (c *Content) RefreshLibrary(source string) bool {
	l := c.libraries[c.key(source, "library")]
	if l != nil && (l.stale || c.Data.now().Sub(l.readAt) >= libraryAgain) {
		c.readLibrary(l)
		return true
	}
	return false
}

// RetryLibrary reads the library of a source again after a failure.
func (c *Content) RetryLibrary(source string) {
	if l := c.libraries[c.key(source, "library")]; l != nil {
		c.readLibrary(l)
	}
}

// forgetLibraries drops the libraries of other accounts and languages, whose
// answers on their way no longer count, and reads the others again.
func (c *Content) forgetLibraries() {
	for k, l := range c.libraries {
		if k == c.key(l.source, "library") && c.Plugin(l.source) != nil {
			c.readLibrary(l)
			continue
		}
		l.turn.Add(1)
		delete(c.libraries, k)
	}
}

// readLibrary reads all of l. What was kept shows first and is swapped for the
// whole answer; without any, the pages show as they come.
func (c *Content) readLibrary(l *Library) {
	turn := l.turn.Add(1)
	l.readAt, l.stale = c.Data.now(), false
	can := func(op plugin.Op) bool { return c.SourceCan(l.source, string(op)) }
	current := func() bool { return l.turn.Load() == turn }
	post := func(fn func()) {
		c.Post(func() {
			if current() {
				fn()
				l.count()
			}
		})
	}
	var wait sync.WaitGroup
	if l.whole || can(plugin.OpLiked) {
		readPart(c, l, "tracks", l.Tracks, l.Tracks.items.Set, &wait, current, post, func(s *plugin.Source, at int) ([]*model.Track, bool, error) {
			if l.whole {
				r, err := s.Library(model.SearchTracks, at)
				if err != nil {
					return nil, false, err
				}
				return r.Tracks, r.More, nil
			}
			r, err := s.Liked(at)
			if err != nil {
				return nil, false, err
			}
			return r.Tracks, r.More, nil
		}, nil)
	}
	if l.whole || can(plugin.OpSavedAlbums) {
		readPart(c, l, "albums", l.Albums, func(list []*model.Album) { l.Albums.items.Set(released(list, c.releases(l.source))) }, &wait, current, post, func(s *plugin.Source, at int) ([]*model.Album, bool, error) {
			if !l.whole {
				return s.SavedAlbums(at)
			}
			r, err := s.Library(model.SearchAlbums, at)
			if err != nil {
				return nil, false, err
			}
			return r.Albums, r.More, nil
		}, func(all []*model.Album) {
			if can(plugin.OpAlbum) {
				c.findReleases(l, all, current, post)
			}
		})
	}
	if l.whole {
		readPart(c, l, "artists", l.Artists, func(list []*model.Artist) { l.given = list }, &wait, current, post, func(s *plugin.Source, at int) ([]*model.Artist, bool, error) {
			r, err := s.Library(model.SearchArtists, at)
			if err != nil {
				return nil, false, err
			}
			return r.Artists, r.More, nil
		}, nil)
		return
	}
	go func() { // the artists are those of the songs and the albums
		wait.Wait()
		post(func() { l.Artists.loading.Set(false) })
	}()
}

// readPart reads a part of l off the main thread, and gives what it has to
// show through post. then, unless nil, is given the whole answer, off the main
// thread too.
func readPart[T any](c *Content, l *Library, name string, part *Part[T], show func([]T), wait *sync.WaitGroup,
	current func() bool, post func(func()), fetch func(s *plugin.Source, at int) ([]T, bool, error), then func([]T),
) {
	key := c.key(l.source, "library/"+name)
	before := len(part.items.Peek())
	has := before > 0
	if !has && !part.loading.Peek() { // again, after a failure
		part.loading.Set(true)
		part.err.Set(nil)
	}
	s := c.Plugin(l.source)
	wait.Go(func() {
		c.Data.mu.Lock()
		gen := c.Data.gen
		c.Data.mu.Unlock()
		kept, _, ok := c.Data.peek(key, PolicyMine)
		if ok {
			var list []T
			if ok = json.Unmarshal(kept, &list) == nil; ok && !has {
				model.KnowImages(list)
				post(func() { show(list); part.loading.Set(false); part.err.Set(nil) })
			}
		}
		has := has || ok
		fail := func(err error) {
			post(func() {
				part.loading.Set(false)
				if !has {
					part.err.Set(err)
				}
			})
		}
		if s == nil {
			fail(&model.SourceMissing{ID: l.source})
			return
		}
		var all []T
		shown := time.Time{}
		for range libraryPages {
			got, more, err := fetch(s, len(all))
			if !current() {
				return
			}
			if err != nil {
				fail(err)
				return
			}
			all = append(all, got...)
			if !more || len(got) == 0 {
				break
			}
			if !has && time.Since(shown) >= libraryPublish {
				shown = time.Now()
				list := slices.Clone(all)
				post(func() { show(list); part.err.Set(nil) })
			}
		}
		raw, err := json.Marshal(all)
		if err != nil {
			fail(err)
			return
		}
		// The same answer again would make the list anew for nothing.
		same := ok && bytes.Equal(raw, kept)
		if !same {
			c.Data.store(key, PolicyMine, raw, gen)
		}
		post(func() {
			// What shows may differ from what was kept: a song was unliked.
			if !same || before > 0 && before != len(all) {
				show(all)
			}
			part.loading.Set(false)
			part.err.Set(nil)
		})
		if then != nil && current() {
			then(all)
		}
	})
}

// releases are the releases of the albums of a source whose lists do not tell
// them, by ID, "" for those that have none.
func (c *Content) releases(source string) map[string]string {
	out := map[string]string{}
	if raw, _, ok := c.Data.peek(c.key(source, "library/released"), PolicyLyrics); ok {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

func noRelease(a *model.Album) bool { return a.Year == 0 && a.Released == "" && a.ID != "" }

// released is albums with the releases known of them.
func released(albums []*model.Album, known map[string]string) []*model.Album {
	out := slices.Clone(albums)
	for i, a := range out {
		if r := known[a.ID]; r != "" && noRelease(a) {
			dated := *a
			dated.Released, dated.Year = r, plugin.YearOf(r)
			out[i] = &dated
		}
	}
	return out
}

// findReleases asks for the releases the list of albums does not tell, which
// the shelf is ordered by, and shows them all at once.
func (c *Content) findReleases(l *Library, albums []*model.Album, current func() bool, post func(func())) {
	c.Data.mu.Lock()
	gen := c.Data.gen
	c.Data.mu.Unlock()
	known := c.releases(l.source)
	var todo []string
	for _, a := range albums {
		if _, ok := known[a.ID]; !ok && noRelease(a) {
			todo = append(todo, a.ID)
		}
	}
	s := c.Plugin(l.source)
	if len(todo) == 0 || s == nil {
		return
	}
	var mu sync.Mutex
	var wait sync.WaitGroup
	for range releaseWorkers {
		wait.Go(func() {
			for current() {
				mu.Lock()
				if len(todo) == 0 {
					mu.Unlock()
					return
				}
				id := todo[0]
				todo = todo[1:]
				mu.Unlock()
				if v, err := s.Album(id); err == nil {
					mu.Lock()
					known[id] = v.Album.Released
					mu.Unlock()
				}
			}
		})
	}
	wait.Wait()
	if raw, err := json.Marshal(known); err == nil {
		c.Data.store(c.key(l.source, "library/released"), PolicyLyrics, raw, gen)
	}
	post(func() { l.Albums.items.Set(released(l.Albums.items.Peek(), known)) })
}

// count works the artists out: those the source lists, or else those of the
// songs, or of the albums when there are no songs. Those with the most come
// first.
func (l *Library) count() {
	type found struct {
		artist *model.Artist
		n      int
		cover  string
	}
	by := map[string]*found{}
	var order []*found
	key := func(id, name string) string { return cmp.Or(id, strings.ToLower(name)) }
	add := func(ref model.ArtistRef, cover string) {
		k := key(ref.ID, ref.Name)
		f := by[k]
		if f == nil {
			f = &found{artist: &model.Artist{Source: l.source, ID: ref.ID, Name: ref.Name}}
			by[k], order = f, append(order, f)
		}
		f.n++
		f.cover = cmp.Or(f.cover, cover)
	}
	tracks, albums := l.Tracks.items.Peek(), l.Albums.items.Peek()
	for _, t := range tracks {
		for _, ref := range t.Artists {
			add(ref, t.Cover)
		}
	}
	covers := map[string]string{}
	for _, a := range albums {
		refs := a.Artists
		if len(refs) == 0 && a.Artist != "" {
			refs = []model.ArtistRef{{ID: a.ArtistID, Name: a.Artist}}
		}
		for _, ref := range refs {
			if n := strings.ToLower(ref.Name); covers[n] == "" {
				covers[n] = a.Cover
			}
			if len(tracks) == 0 {
				add(ref, a.Cover)
			}
		}
	}
	var out []*model.Artist
	at := map[string]*model.Artist{}
	put := func(a model.Artist, f *found) {
		if a.Name == "" {
			return
		}
		// A source that lists by pages may list an artist twice: rows are
		// of an artist, so they are one, with a picture either has.
		k := key(a.ID, a.Name)
		if had := at[k]; had != nil {
			if !had.Pictured && a.Cover != "" {
				had.Cover, had.Images, had.Pictured = a.Cover, a.Images, true
			}
			had.Following = had.Following || a.Following
			return
		}
		a.Pictured = a.Cover != ""
		if f != nil {
			a.Songs, a.Cover = f.n, cmp.Or(a.Cover, f.cover)
		}
		a.Cover = cmp.Or(a.Cover, covers[strings.ToLower(a.Name)])
		at[k] = &a
		out = append(out, &a)
	}
	if len(l.given) > 0 {
		for _, a := range l.given {
			put(*a, by[key(a.ID, a.Name)])
		}
	} else {
		for _, f := range order {
			put(*f.artist, f)
		}
	}
	slices.SortStableFunc(out, func(x, y *model.Artist) int { return cmp.Compare(y.Songs, x.Songs) })
	if !slices.EqualFunc(out, l.Artists.items.Peek(), func(x, y *model.Artist) bool {
		return x.ID == y.ID && x.Name == y.Name && x.Cover == y.Cover && x.Songs == y.Songs && x.Pictured == y.Pictured
	}) {
		l.Artists.items.Set(out)
	}
}

// streaming is the library of a source whose songs are those liked and whose
// albums are those saved, nil unless it was read.
func (c *Content) streaming(source string) *Library {
	if l := c.libraries[c.key(source, "library")]; l != nil && !l.whole {
		return l
	}
	return nil
}

// liked keeps the songs of a library in step with a like that went through.
func (c *Content) liked(t *model.Track, on bool) {
	l := c.streaming(t.Source)
	if l == nil {
		return
	}
	if on {
		l.stale = true // only its source knows the whole song
		return
	}
	l.Tracks.items.Set(slices.DeleteFunc(slices.Clone(l.Tracks.items.Peek()), func(x *model.Track) bool { return x.ID == t.ID }))
	l.count()
}

// AlbumSaved keeps the albums of a library in step with an album saved, or
// taken out.
func (c *Content) AlbumSaved(a *model.Album, on bool) {
	l := c.streaming(a.Source)
	if l == nil {
		return
	}
	list := slices.DeleteFunc(slices.Clone(l.Albums.items.Peek()), func(x *model.Album) bool { return x.ID == a.ID })
	if on {
		saved := *a
		saved.Saved, saved.Added = true, time.Now()
		list = slices.Insert(list, 0, &saved)
	}
	l.Albums.items.Set(list)
	l.count()
}
