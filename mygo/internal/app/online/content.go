package online

import (
	"fmt"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// Content is the pages of the music source in use, kept in Data.
type Content struct {
	Data *Data
	// Plugin is a running source by ID, nil if there is none.
	Plugin func(id string) *plugin.Source
	// Chosen is the ID of the source in use.
	Chosen func() string
	Post   func(func())
	// Account is who is signed in to a source, "" for no one: each
	// account's content is kept apart.
	Account  func(source string) string
	revOnce  sync.Once
	revision *ui.Signal[int]
	language atomic.Value // a string: see SetLanguage
	// libraries are those read, by source, account and language; main thread.
	libraries map[string]*Library

	// Busy, if set, reports whether the song playing is still fetched, which
	// comes before what is fetched ahead. IdleAfter and IdleEvery are other
	// times for that than idleAfter and idleEvery, for tests.
	Busy                 func() bool
	IdleAfter, IdleEvery time.Duration
	idle                 idle
}

// SetLanguage tells the language sources answer in from now on: what they
// said in another is kept apart.
func (c *Content) SetLanguage(tag string) { c.language.Store(tag) }

func (c *Content) rev() *ui.Signal[int] {
	c.revOnce.Do(func() { c.revision = ui.NewSignal(0) })
	return c.revision
}

// Revision changes when content was forgotten, for what shows it to be
// fetched again.
func (c *Content) Revision() ui.Reader[int] { return c.rev() }

// Forgot tells what shows content that some was forgotten; any goroutine.
func (c *Content) Forgot() {
	r := c.rev()
	c.Post(func() {
		c.forgetLibraries()
		r.Set(r.Peek() + 1)
	})
}

// Source is the ID of the source in use, "local" for music files.
func (c *Content) Source() string { return c.Chosen() }

// Can reports whether the source in use has op.
func (c *Content) Can(op string) bool {
	s := c.Plugin(c.Chosen())
	return s != nil && s.Can(plugin.Op(op))
}

// SourceCan reports whether a source has op.
func (c *Content) SourceCan(source, op string) bool {
	s := c.Plugin(source)
	return s != nil && s.Can(plugin.Op(op))
}

// SearchKinds are what a source searches.
func (c *Content) SearchKinds(source string) []model.SearchKind {
	if s := c.Plugin(source); s != nil {
		return s.SearchKinds()
	}
	return nil
}

// Space is the cache namespace of a source, "source@account".
func (c *Content) Space(source string) string {
	a := ""
	if c.Account != nil {
		a = c.Account(source)
	}
	if a == "" {
		a = "guest"
	}
	return source + "@" + a
}

func (c *Content) key(source, path string) string {
	lang, _ := c.language.Load().(string)
	if lang == "" {
		lang = "zh-CN"
	}
	return c.Space(source) + "/" + lang + "/" + path
}

// on runs fn with the source of id, or fails.
func on[T any](c *Content, source string, fn func(s *plugin.Source) (*T, error)) func() (*T, error) {
	return func() (*T, error) {
		s := c.Plugin(source)
		if s == nil {
			return nil, &model.SourceMissing{ID: source}
		}
		return fn(s)
	}
}

// Home is the source's home page.
func (c *Content) Home() *Result[model.Browse] {
	src := c.Source()
	return Load(c.Data, c.Post, c.key(src, "home"), PolicyHome, c.home(src))
}

func (c *Content) home(source string) func() (*model.Browse, error) {
	return on(c, source, func(s *plugin.Source) (*model.Browse, error) { return s.Home() })
}

// Browse is a page of the source's Discover, "" for its first.
func (c *Content) Browse(page string) *Result[model.Browse] {
	src := c.Source()
	return Load(c.Data, c.Post, c.key(src, "browse/"+url.PathEscape(page)), PolicyBrowse, c.browse(src, page))
}

func (c *Content) browse(source, page string) func() (*model.Browse, error) {
	return on(c, source, func(s *plugin.Source) (*model.Browse, error) { return s.Browse(page) })
}

// Search finds a page of results of a kind in a source, and gives it to
// done on the main thread.
func (c *Content) Search(source, query string, kind model.SearchKind, offset int, done func(*model.SearchResult, error)) {
	path := fmt.Sprintf("search/%s/%s/%d", kind, url.PathEscape(query), offset)
	go func() {
		r, err := Get(c.Data, c.key(source, path), PolicySearch,
			on(c, source, func(s *plugin.Source) (*model.SearchResult, error) { return s.Search(query, kind, offset) }))
		c.Post(func() { done(r, err) })
	}()
}

// Suggest are searches that start as query does. It goes to the source
// each time: what it suggests changes with each letter.
func (c *Content) Suggest(src, query string, done func([]string)) {
	go func() {
		s := c.Plugin(src)
		var out []string
		if s != nil && s.Can(plugin.OpSuggest) {
			out, _ = s.Suggest(query)
		}
		c.Post(func() { done(out) })
	}()
}

// HotSearches are what many search now.
func (c *Content) HotSearches() *Result[[]model.HotSearch] {
	src := c.Source()
	return Load(c.Data, c.Post, c.key(src, "hotSearches"), PolicyHot,
		on(c, src, func(s *plugin.Source) (*[]model.HotSearch, error) {
			h, err := s.HotSearches()
			return &h, err
		}))
}

// Album is an album of a source with its songs.
func (c *Content) Album(source, id string) *Result[model.AlbumPage] {
	return Load(c.Data, c.Post, c.key(source, "album/"+url.PathEscape(id)), PolicyAlbum,
		on(c, source, func(s *plugin.Source) (*model.AlbumPage, error) { return s.Album(id) }))
}

// Artist is an artist of a source.
func (c *Content) Artist(source, id string) *Result[model.ArtistPage] {
	return Load(c.Data, c.Post, c.key(source, "artist/"+url.PathEscape(id)), PolicyArtist,
		on(c, source, func(s *plugin.Source) (*model.ArtistPage, error) { return s.Artist(id) }))
}

// Playlist is a playlist of a source with its songs.
func (c *Content) Playlist(source, id string) *Result[model.PlaylistDetail] {
	return Load(c.Data, c.Post, c.key(source, "playlist/"+url.PathEscape(id)), PolicyPlaylist,
		on(c, source, func(s *plugin.Source) (*model.PlaylistDetail, error) { return s.Playlist(id) }))
}

// Profile is the page of who is signed in to a source, read again each time
// it is shown.
func (c *Content) Profile(source string) *Result[model.Profile] {
	return Load(c.Data, c.Post, c.key(source, "profile"), PolicyMine,
		on(c, source, func(s *plugin.Source) (*model.Profile, error) { return s.Profile() }))
}

// AlbumNow finds an album of a source with its songs, and gives it to done
// on the main thread.
func (c *Content) AlbumNow(source, id string, done func(*model.AlbumPage, error)) {
	go func() {
		v, err := Get(c.Data, c.key(source, "album/"+url.PathEscape(id)), PolicyAlbum,
			on(c, source, func(s *plugin.Source) (*model.AlbumPage, error) { return s.Album(id) }))
		c.Post(func() { done(v, err) })
	}()
}

// ArtistNow finds an artist of a source with their songs, and gives it to
// done on the main thread.
func (c *Content) ArtistNow(source, id string, done func(*model.ArtistPage, error)) {
	go func() {
		v, err := Get(c.Data, c.key(source, "artist/"+url.PathEscape(id)), PolicyArtist,
			on(c, source, func(s *plugin.Source) (*model.ArtistPage, error) { return s.Artist(id) }))
		c.Post(func() { done(v, err) })
	}()
}

// PlaylistChanged has a playlist read again when next shown.
func (c *Content) PlaylistChanged(source, id string) {
	key := c.key(source, "playlist/"+url.PathEscape(id))
	go c.Data.Invalidate(key)
}

// Similar are songs like one.
func (c *Content) Similar(t *model.Track) *Result[[]*model.Track] {
	return Load(c.Data, c.Post, c.key(t.Source, "similar/"+url.PathEscape(t.ID)), PolicySimilar,
		on(c, t.Source, func(s *plugin.Source) (*[]*model.Track, error) {
			out, err := s.Similar(t.ID)
			return &out, err
		}))
}

// Comments finds a page of comments on a song, and gives it to done on the
// main thread. They are never kept: they change as people write.
func (c *Content) Comments(t *model.Track, sort string, offset int, done func(*model.CommentPage, error)) {
	go func() {
		var page *model.CommentPage
		s := c.Plugin(t.Source)
		err := error(&model.SourceMissing{ID: t.Source})
		if s != nil {
			page, err = s.Comments(t.ID, sort, offset)
		}
		c.Post(func() { done(page, err) })
	}()
}

// PostComment comments on a song, replying to replyTo when it isn't "", and
// gives done what the source made of it on the main thread: nil when the
// source doesn't tell.
func (c *Content) PostComment(t *model.Track, text, replyTo string, done func(*model.Comment, error)) {
	go func() {
		var made *model.Comment
		err := error(&model.SourceMissing{ID: t.Source})
		if s := c.Plugin(t.Source); s != nil {
			made, err = s.PostComment(t.ID, text, replyTo)
		}
		c.Post(func() { done(made, err) })
	}()
}

// LikeComment likes a comment on a song, or stops, and tells done how it
// went on the main thread.
func (c *Content) LikeComment(t *model.Track, id string, on bool, done func(error)) {
	go func() {
		err := error(&model.SourceMissing{ID: t.Source})
		if s := c.Plugin(t.Source); s != nil {
			err = s.LikeComment(t.ID, id, on)
		}
		c.Post(func() { done(err) })
	}()
}

// Lyrics are a song's lyrics, from its source, off the main thread; nil
// without any.
func (c *Content) Lyrics(t *model.Track) *model.Lyrics {
	v, err := Get(c.Data, c.key(t.Source, "lyrics/"+url.PathEscape(t.ID)), PolicyLyrics,
		on(c, t.Source, func(s *plugin.Source) (*model.Lyrics, error) { return s.Lyrics(t.ID) }))
	if err != nil {
		return nil
	}
	return v
}

// Stream is a song's stream from its source.
func (c *Content) Stream(source, id, quality string) (*model.AudioStream, error) {
	s := c.Plugin(source)
	if s == nil {
		return nil, &model.SourceMissing{ID: source}
	}
	return s.Stream(id, quality)
}

// Like likes a song at its source, or stops, and tells done how it went on
// the main thread.
func (c *Content) Like(t *model.Track, on bool, done func(error)) {
	go func() {
		err := error(&model.SourceMissing{ID: t.Source})
		if s := c.Plugin(t.Source); s != nil {
			err = s.Like(t.ID, on)
		}
		c.Post(func() {
			if err == nil {
				c.liked(t, on)
			}
			done(err)
		})
	}()
}

// AddToPlaylist puts a song in a playlist of its source, and tells done how
// it went on the main thread.
func (c *Content) AddToPlaylist(t *model.Track, playlist string, done func(error)) {
	go func() {
		err := error(&model.SourceMissing{ID: t.Source})
		if s := c.Plugin(t.Source); s != nil {
			err = s.AddToPlaylist(playlist, []string{t.ID})
		}
		c.Post(func() { done(err) })
	}()
}

// CreatePlaylistWith makes a playlist in t's source with t in it, and tells
// done how it went on the main thread.
func (c *Content) CreatePlaylistWith(t *model.Track, name string, done func(error)) {
	go func() {
		err := error(&model.SourceMissing{ID: t.Source})
		if s := c.Plugin(t.Source); s != nil {
			var pl *model.Playlist
			if pl, err = s.CreatePlaylist(name); err == nil && pl != nil && s.Can(plugin.OpAddToPlaylist) {
				err = s.AddToPlaylist(pl.ID, []string{t.ID})
			}
		}
		c.Post(func() { done(err) })
	}()
}

// Station finds the next songs of a source's station that can play, after the
// song seed, and gives them to done on the main thread. They are never kept:
// a station plays others each time.
func (c *Content) Station(source, id, seed string, done func([]*model.Track, error)) {
	go func() {
		var out []*model.Track
		err := error(&model.SourceMissing{ID: source})
		if s := c.Plugin(source); s != nil {
			var page *model.TrackPage
			if page, err = s.Station(id, seed); err == nil {
				for _, t := range page.Tracks {
					if !t.Unavailable {
						out = append(out, t)
					}
				}
			}
		}
		c.Post(func() { done(out, err) })
	}()
}

// MoreOfStation is Station for a queue that plays one.
func (c *Content) MoreOfStation(st model.Origin, seed string, done func([]*model.Track, error)) {
	c.Station(st.Source, st.ID, seed, done)
}

// Dislike tells t's source to play it less, in the station that played it or
// "", and tells done how it went on the main thread.
func (c *Content) Dislike(t *model.Track, station string, done func(error)) {
	go func() {
		err := error(&model.SourceMissing{ID: t.Source})
		if s := c.Plugin(t.Source); s != nil {
			err = s.Dislike(t.ID, station)
		}
		c.Post(func() { done(err) })
	}()
}

// IsLiked asks a source which songs the user likes there, and gives the
// answer to done on the main thread, nil when there is none.
func (c *Content) IsLiked(source string, ids []string, done func(map[string]bool)) {
	go func() {
		var out map[string]bool
		if s := c.Plugin(source); s != nil && s.Can(plugin.OpIsLiked) {
			if liked, err := s.IsLiked(ids); err == nil {
				out = liked
			}
		}
		c.Post(func() { done(out) })
	}()
}

// TrackMenu asks t's source what it adds to the menu of t, shown in
// playlist, and gives it to done on the main thread; a source that is slow
// to answer adds nothing.
func (c *Content) TrackMenu(t *model.Track, playlist string, done func(*model.TrackMenu)) {
	s := c.Plugin(t.Source)
	if s == nil || !s.Can(plugin.OpTrackMenu) {
		return
	}
	answer := make(chan *model.TrackMenu, 1)
	go func() {
		m, err := s.TrackMenu(t, playlist)
		if err != nil {
			m = nil
		}
		answer <- m
	}()
	go func() {
		select {
		case m := <-answer:
			if m != nil {
				c.Post(func() { done(m) })
			}
		case <-time.After(2 * time.Second):
		}
	}()
}

// MenuAction runs the item id t's source added to its menu, and tells done
// what it did on the main thread.
func (c *Content) MenuAction(t *model.Track, id, playlist string, done func(*model.MenuResult, error)) {
	go func() {
		var r *model.MenuResult
		err := error(&model.SourceMissing{ID: t.Source})
		if s := c.Plugin(t.Source); s != nil {
			r, err = s.MenuAction(id, t, playlist)
		}
		c.Post(func() { done(r, err) })
	}()
}

// SimilarNow finds the songs like t, and gives them to done on the main
// thread.
func (c *Content) SimilarNow(t *model.Track, done func([]*model.Track, error)) {
	go func() {
		v, err := Get(c.Data, c.key(t.Source, "similar/"+url.PathEscape(t.ID)), PolicySimilar,
			on(c, t.Source, func(s *plugin.Source) (*[]*model.Track, error) {
				out, err := s.Similar(t.ID)
				return &out, err
			}))
		var out []*model.Track
		if v != nil {
			out = *v
		}
		c.Post(func() { done(out, err) })
	}()
}

// SaveAlbum saves an album of a source in the user's library there, or takes
// it out, and tells done how it went on the main thread.
func (c *Content) SaveAlbum(source, id string, on bool, done func(error)) {
	c.change(source, "album/"+url.PathEscape(id), func(s *plugin.Source) error { return s.SaveAlbum(id, on) }, done)
}

// FollowArtist follows an artist of a source, or stops, and tells done how
// it went on the main thread.
func (c *Content) FollowArtist(source, id string, on bool, done func(error)) {
	key := c.key(source, "library")
	c.change(source, "artist/"+url.PathEscape(id), func(s *plugin.Source) error { return s.FollowArtist(id, on) }, func(err error) {
		if l := c.libraries[key]; err == nil && key == c.key(source, "library") && l != nil {
			c.Data.Invalidate(c.key(source, "library/followedArtists"))
			c.readLibrary(l)
		}
		done(err)
	})
}

// change does op in a source off the main thread; once it worked, the page
// of what changed is read again when next shown.
func (c *Content) change(source, page string, op func(*plugin.Source) error, done func(error)) {
	go func() {
		err := error(&model.SourceMissing{ID: source})
		if s := c.Plugin(source); s != nil {
			err = op(s)
		}
		if err == nil {
			c.Data.Invalidate(c.key(source, page))
		}
		c.Post(func() { done(err) })
	}()
}
