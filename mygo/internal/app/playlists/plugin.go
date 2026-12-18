package playlists

import (
	"context"
	"errors"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// FromPlugins are the playlists of the plugins: at is one that runs by its
// ID, nil when there is none, and chosen the ID of the one in use.
func FromPlugins(chosen func() string, at func(id string) *plugin.Source) Sources {
	return pluginSources{chosen, at}
}

type pluginSources struct {
	chosen func() string
	at     func(id string) *plugin.Source
}

func (p pluginSources) Chosen() string { return p.chosen() }

func (p pluginSources) At(id string) Source {
	return pluginSource{id, func() *plugin.Source { return p.at(id) }}
}

type pluginSource struct {
	id      string
	current func() *plugin.Source
}

var errNoPlaylist = errors.New("playlists: the source gave no playlist")

func (p pluginSource) src() (*plugin.Source, error) {
	if s := p.current(); s != nil {
		return s, nil
	}
	return nil, &model.SourceMissing{ID: p.id}
}

func (p pluginSource) Can(op Op) bool {
	s := p.current()
	return s != nil && s.Can(plugin.Op(op))
}

func (p pluginSource) Playlists(context.Context) ([]model.Playlist, error) {
	s, err := p.src()
	if err != nil || !s.Can(plugin.OpPlaylists) {
		return nil, err
	}
	list, err := s.Playlists()
	out := make([]model.Playlist, 0, len(list))
	for _, pl := range list {
		out = append(out, *pl)
	}
	return out, err
}

func (p pluginSource) Playlist(_ context.Context, id string) (model.PlaylistDetail, error) {
	s, err := p.src()
	if err != nil {
		return model.PlaylistDetail{}, err
	}
	d, err := s.Playlist(id)
	if err != nil || d == nil {
		return model.PlaylistDetail{}, errors.Join(err, errNoPlaylist)
	}
	return *d, nil
}

func (p pluginSource) Rename(_ context.Context, id, name string) error {
	s, err := p.src()
	if err != nil {
		return err
	}
	return s.RenamePlaylist(id, name)
}

func (p pluginSource) Delete(_ context.Context, id string) error {
	s, err := p.src()
	if err != nil {
		return err
	}
	return s.DeletePlaylist(id)
}

func (p pluginSource) Remove(_ context.Context, id string, trackIDs []string) error {
	s, err := p.src()
	if err != nil {
		return err
	}
	return s.RemoveFromPlaylist(id, trackIDs)
}

func (p pluginSource) Move(_ context.Context, id string, from, to int) error {
	s, err := p.src()
	if err != nil {
		return err
	}
	return s.MovePlaylistTrack(id, from, to)
}

func (p pluginSource) Save(_ context.Context, id string, on bool) error {
	s, err := p.src()
	if err != nil {
		return err
	}
	return s.SavePlaylist(id, on)
}
