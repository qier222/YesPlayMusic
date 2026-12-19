package plugin

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Plugins return JSON; these turn it into the app's models without failing
// on a wrong type, as a plugin may give one.

type obj = map[string]any

func asObj(v any) obj {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return obj{}
}

func objs(v any) []obj {
	l, _ := v.([]any)
	out := make([]obj, 0, len(l))
	for _, x := range l {
		if m, ok := x.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func intOf(v any) int {
	switch v := v.(type) {
	case float64:
		return int(v)
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(v))
		return n
	}
	return 0
}

func floatOf(v any) float64 {
	switch v := v.(type) {
	case float64:
		return v
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return f
	}
	return 0
}

// imagePath is the address of an image as the app opens it: a file:// URL, as
// host.files.write returns, becomes the path of its file.
func imagePath(v any) string {
	s, _ := v.(string)
	if u, err := url.Parse(s); err == nil && u.Scheme == "file" {
		return model.FilePath(u)
	}
	return s
}

// imageOf reads imageUrl and images: the canonical URL is the legacy field,
// or the largest size without one.
func imageOf(j obj) (string, model.ImageSet) {
	s := imagePath
	im := asObj(j["images"])
	set := model.ImageSet{Small: s(im["small"]), Medium: s(im["medium"]), Large: s(im["large"])}
	image := imagePath(str(j["imageUrl"]))
	if image == "" {
		image = set.Largest()
	}
	model.KnowImage(image, set)
	return image, set
}

func timeOf(v any) time.Time {
	s := str(v)
	if s == "" {
		return time.Time{}
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

// YearOf is the year of a release as sources write it, 0 without one.
func YearOf(released string) int {
	y, _ := strconv.Atoi(strings.SplitN(released, "-", 2)[0])
	return y
}

func artistRefs(v any) []model.ArtistRef {
	var out []model.ArtistRef
	for _, a := range objs(v) {
		out = append(out, model.ArtistRef{ID: str(a["id"]), Name: str(a["name"])})
	}
	return out
}

func (s *Source) track(j obj) *model.Track {
	album := asObj(j["album"])
	cover, images := imageOf(album)
	if cover == "" {
		cover, images = imageOf(j)
	}
	released := str(album["released"])
	return &model.Track{
		Source: s.ID(), ID: str(j["id"]), Title: str(j["name"]),
		Artists:       artistRefs(j["artists"]),
		Album:         model.AlbumRef{ID: str(album["id"]), Name: str(album["name"]), ContentRating: model.ParseContentRating(str(album["contentRating"]))},
		ContentRating: model.ParseContentRating(str(j["contentRating"])),
		Duration:      time.Duration(intOf(j["duration"])) * time.Millisecond,
		Cover:         cover, Images: images,
		Added:       timeOf(j["added"]),
		Year:        YearOf(released),
		Unavailable: j["unavailable"] == true,
		URL:         str(j["url"]),
	}
}

func (s *Source) tracks(v any) []*model.Track {
	var out []*model.Track
	for _, t := range objs(v) {
		out = append(out, s.track(t))
	}
	return out
}

func (s *Source) album(j obj) *model.Album {
	cover, images := imageOf(j)
	a := &model.Album{
		Source: s.ID(), ID: str(j["id"]), Name: str(j["name"]), Cover: cover, Images: images,
		Artists: artistRefs(j["artists"]), Released: str(j["released"]), Saved: j["saved"] == true,
		Kind: str(j["kind"]), Count: intOf(j["trackCount"]), Copyright: str(j["copyright"]),
		Added: timeOf(j["added"]), ContentRating: model.ParseContentRating(str(j["contentRating"])),
	}
	a.Year = YearOf(a.Released)
	if len(a.Artists) > 0 {
		a.Artist, a.ArtistID = a.Artists[0].Name, a.Artists[0].ID
	}
	return a
}

func (s *Source) albums(v any) []*model.Album {
	var out []*model.Album
	for _, a := range objs(v) {
		out = append(out, s.album(a))
	}
	return out
}

func (s *Source) artist(j obj) *model.Artist {
	cover, images := imageOf(j)
	return &model.Artist{Source: s.ID(), ID: str(j["id"]), Name: str(j["name"]), Cover: cover,
		Images: images, Following: j["following"] == true}
}

func (s *Source) artists(v any) []*model.Artist {
	var out []*model.Artist
	for _, a := range objs(v) {
		out = append(out, s.artist(a))
	}
	return out
}

func (s *Source) playlist(j obj) *model.Playlist {
	cover, images := imageOf(j)
	return &model.Playlist{Source: s.ID(), ID: str(j["id"]), Name: str(j["name"]), Cover: cover,
		Images: images, Description: str(j["description"]), Owner: str(j["owner"]),
		Subtitle: str(j["subtitle"]), Count: intOf(j["trackCount"]), Mine: j["mine"] == true,
		Tags: tagsOf(j["tags"]), Saved: j["saved"] == true, Fixed: j["fixed"] == true, Plays: intOf(j["plays"]),
		Tracks: s.tracks(j["tracks"])}
}

func tagsOf(v any) []model.Tag {
	var out []model.Tag
	for _, t := range objs(v) {
		if name := str(t["name"]); name != "" {
			out = append(out, model.Tag{Name: name, Count: intOf(t["count"])})
		}
	}
	return out
}

func (s *Source) profile(j obj) *model.Profile {
	image, images := imageOf(j)
	top := asObj(j["topTracks"])
	p := &model.Profile{Name: str(j["name"]), Image: image, Images: images, Signature: str(j["signature"]),
		TopTitle: str(top["title"]), Playlists: s.playlists(j["playlists"])}
	badges, _ := j["badges"].([]any)
	for _, b := range badges {
		if text := str(b); text != "" {
			p.Badges = append(p.Badges, text)
		}
	}
	for _, f := range objs(j["facts"]) {
		p.Facts = append(p.Facts, model.Fact{Label: str(f["label"]), Value: str(f["value"])})
	}
	for _, x := range objs(j["stats"]) {
		p.Stats = append(p.Stats, model.Stat{Label: str(x["label"]), Unit: str(x["unit"]), Link: str(x["link"]), Value: intOf(x["value"])})
	}
	for _, a := range objs(j["topArtists"]) {
		p.TopArtists = append(p.TopArtists, model.TopArtist{Artist: s.artist(asObj(a["artist"])), Plays: intOf(a["plays"])})
	}
	for _, t := range objs(top["tracks"]) {
		p.TopTracks = append(p.TopTracks, model.TopTrack{Track: s.track(t), Plays: intOf(t["plays"])})
	}
	return p
}

func (s *Source) playlists(v any) []*model.Playlist {
	var out []*model.Playlist
	for _, p := range objs(v) {
		out = append(out, s.playlist(p))
	}
	return out
}

func (s *Source) searchResult(j obj) *model.SearchResult {
	return &model.SearchResult{Tracks: s.tracks(j["tracks"]), Albums: s.albums(j["albums"]),
		Artists: s.artists(j["artists"]), Playlists: s.playlists(j["playlists"]),
		More: j["more"] == true, Total: intOf(j["total"])}
}

func (s *Source) comment(j obj) *model.Comment {
	u := asObj(j["user"])
	icon, _ := imageOf(u)
	c := &model.Comment{ID: str(j["id"]), Text: str(j["text"]), UserID: str(u["id"]),
		UserName: str(u["name"]), UserIcon: icon, Likes: intOf(j["likes"]), Liked: j["liked"] == true}
	if ms := intOf(j["time"]); ms > 0 {
		c.Time = time.UnixMilli(int64(ms))
	}
	if r, ok := j["replyTo"].(map[string]any); ok {
		name := asObj(r["user"])["name"]
		if name == nil {
			name = r["userName"]
		}
		c.ReplyTo = &model.CommentQuote{ID: str(r["id"]), UserName: str(name), Text: str(r["text"])}
	}
	return c
}

func choices(v any) []model.Choice {
	var out []model.Choice
	for _, c := range objs(v) {
		ch := model.Choice{Title: str(c["title"]), Page: str(c["page"]), Selected: c["selected"] == true}
		for _, g := range objs(c["groups"]) {
			ch.Groups = append(ch.Groups, model.ChoiceGroup{Title: str(g["title"]), Options: choices(g["options"])})
		}
		if l, ok := c["images"].([]any); ok {
			for _, x := range l {
				if s := imagePath(x); s != "" {
					ch.Images = append(ch.Images, s)
				}
			}
		}
		out = append(out, ch)
	}
	return out
}

func (s *Source) browse(j obj) *model.Browse {
	b := &model.Browse{Tabs: choices(j["tabs"])}
	if rows, ok := j["filters"].([]any); ok {
		for _, r := range rows {
			if _, ok := r.([]any); ok {
				b.Filters = append(b.Filters, choices(r))
			}
		}
	}
	for _, x := range objs(j["sections"]) {
		sec := &model.Section{Title: str(x["title"]), Subtitle: str(x["subtitle"]), Style: str(x["style"]),
			Tracks: s.tracks(x["tracks"]), Albums: s.albums(x["albums"]), Artists: s.artists(x["artists"]),
			Playlists: s.playlists(x["playlists"])}
		for _, m := range objs(x["modes"]) {
			img, images := imageOf(m)
			sec.Modes = append(sec.Modes, model.Mode{Title: str(m["title"]), Subtitle: str(m["subtitle"]),
				Note: str(m["note"]), Image: img, Images: images, Tracks: s.tracks(m["tracks"]),
				Playlist: str(m["playlist"]), Station: str(m["station"])})
		}
		b.Sections = append(b.Sections, sec)
	}
	return b
}

// lyricsOf reads a plugin's lyrics: timed lines, else LRC text with an
// optional translation.
func lyricsOf(j obj) *model.Lyrics {
	ms := func(v any) time.Duration { return time.Duration(intOf(v)) * time.Millisecond }
	var lines []model.LyricLine
	for _, l := range objs(j["lines"]) {
		line := model.LyricLine{Start: ms(l["start"]), End: ms(l["end"]), Text: str(l["text"]), Translation: str(l["translation"])}
		var whole strings.Builder
		for _, w := range objs(l["words"]) {
			line.Words = append(line.Words, model.LyricWord{Start: ms(w["start"]), End: ms(w["end"]), Text: str(w["text"])})
			whole.WriteString(str(w["text"]))
		}
		if line.Text == "" {
			line.Text = whole.String()
		}
		lines = append(lines, line)
	}
	lrc, translation := str(j["lrc"]), str(j["translation"])
	if len(lines) == 0 {
		return model.ParseLyrics(lrc, translation)
	}
	return &model.Lyrics{LRC: lrc, Translation: translation, Lines: lines}
}

// trackJSON is how a song goes to a plugin, without the empty fields.
func trackJSON(t *model.Track) obj {
	if t == nil {
		return nil
	}
	j := obj{"id": t.ID, "source": t.Source, "name": t.Title}
	var artists []obj
	for _, a := range t.Artists {
		artists = append(artists, compact(obj{"id": a.ID, "name": a.Name}))
	}
	if len(artists) > 0 {
		j["artists"] = artists
	}
	album := obj{"id": t.Album.ID, "name": t.Album.Name, "contentRating": string(t.Album.ContentRating)}
	j["contentRating"] = string(t.ContentRating)
	if strings.HasPrefix(t.Cover, "http://") || strings.HasPrefix(t.Cover, "https://") {
		album["imageUrl"] = t.Cover
	}
	j["album"] = compact(album)
	if ms := t.Duration.Milliseconds(); ms > 0 {
		j["duration"] = ms
	}
	if t.Unavailable {
		j["unavailable"] = true
	}
	if t.URL != "" {
		j["url"] = t.URL
	}
	return compact(j)
}

func compact(j obj) obj {
	for k, v := range j {
		if v == nil || v == "" || v == false || v == 0 {
			delete(j, k)
		}
	}
	return j
}

func decode(raw json.RawMessage) any {
	var v any
	_ = json.Unmarshal(raw, &v)
	return v
}
