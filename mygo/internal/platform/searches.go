package platform

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Searches keeps the recent searches and what was opened from their results,
// in the file the Flutter app uses.
type Searches struct {
	path   string
	mu     sync.Mutex // one write at a time
	latest []byte     // what each write writes, so a late one is never stale
}

// NewSearches keeps them in dir.
func NewSearches(dir string) *Searches {
	return &Searches{path: filepath.Join(dir, "search_history.json")}
}

// Load reads both, newest first.
func (f *Searches) Load() (queries []string, hits []model.SearchHit) {
	var j struct {
		Queries []any
		Hits    []any
	}
	b, err := os.ReadFile(f.path)
	if err != nil || json.Unmarshal(b, &j) != nil {
		return nil, nil
	}
	for _, x := range j.Queries {
		if q, _ := x.(string); q != "" {
			queries = append(queries, q)
		}
	}
	for _, x := range j.Hits {
		m, ok := x.(map[string]any)
		if !ok {
			continue
		}
		s := func(k string) string { v, _ := m[k].(string); return v }
		h := model.SearchHit{Kind: s("kind"), Source: s("source"), ID: s("id"), Title: s("title"), Sub: s("sub"), Cover: s("cover"), ContentRating: model.ParseContentRating(s("contentRating"))}
		if t, ok := m["track"].(map[string]any); ok {
			h.Track = flutterTrack(t)
		}
		if h.ID != "" && h.Title != "" {
			hits = append(hits, h)
		}
	}
	return queries, hits
}

// Save writes both in the background.
func (f *Searches) Save(queries []string, hits []model.SearchHit) {
	list := make([]map[string]any, 0, len(hits))
	for _, h := range hits {
		j := filled(map[string]any{"kind": h.Kind, "source": h.Source, "id": h.ID, "title": h.Title, "sub": h.Sub, "cover": h.Cover, "contentRating": string(h.ContentRating)})
		if h.Track != nil {
			j["track"] = trackAsFlutter(h.Track)
		}
		list = append(list, j)
	}
	b, _ := json.Marshal(map[string]any{"queries": append([]string{}, queries...), "hits": list})
	f.mu.Lock()
	f.latest = b
	f.mu.Unlock()
	go f.write()
}

func (f *Searches) write() {
	f.mu.Lock()
	defer f.mu.Unlock()
	_ = os.MkdirAll(filepath.Dir(f.path), 0o755)
	tmp := f.path + ".tmp"
	if os.WriteFile(tmp, f.latest, 0o644) == nil {
		_ = os.Rename(tmp, f.path)
	}
}

// trackAsFlutter is a song as the Flutter app writes it, which flutterTrack
// reads.
func trackAsFlutter(t *model.Track) map[string]any {
	var artists []any
	for _, a := range t.Artists {
		artists = append(artists, filled(map[string]any{"id": a.ID, "name": a.Name}))
	}
	album := filled(map[string]any{"id": t.Album.ID, "name": t.Album.Name, "imageUrl": t.Cover, "contentRating": string(t.Album.ContentRating)})
	if im := filled(map[string]any{"small": t.Images.Small, "medium": t.Images.Medium, "large": t.Images.Large}); len(im) > 0 {
		album["images"] = im
	}
	j := filled(map[string]any{"id": t.ID, "source": t.Source, "name": t.Title, "contentRating": string(t.ContentRating)})
	j["album"] = album
	if len(artists) > 0 {
		j["artists"] = artists
	}
	if ms := t.Duration.Milliseconds(); ms > 0 {
		j["duration"] = ms
	}
	if t.Unavailable {
		j["unavailable"] = true
	}
	if !t.Added.IsZero() {
		j["added"] = t.Added.Format(time.RFC3339Nano)
	}
	return j
}

// filled is j without its empty texts.
func filled(j map[string]any) map[string]any {
	for k, v := range j {
		if v == "" {
			delete(j, k)
		}
	}
	return j
}
