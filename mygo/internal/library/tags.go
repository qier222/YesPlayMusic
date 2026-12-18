package library

import (
	"strings"

	"go.senan.xyz/taglib"
)

// fileTags is what the tags and the stream of a file say. Its zero value is a
// file that could not be read.
type fileTags struct {
	title, album, albumArtist string
	artists                   []string
	year, disc, number        int
	durationMs                int64
	images                    []taglib.ImageDesc
}

// readTags reads what it can of a file: one with damaged tags still plays, and
// shows under its file name.
func readTags(path string) fileTags {
	var t fileTags
	if props, err := taglib.ReadProperties(path); err == nil {
		t.durationMs = props.Length.Milliseconds()
		t.images = props.Images
	}
	tags, err := taglib.ReadTags(path)
	if err != nil {
		return t
	}
	first := func(keys ...string) string {
		for _, k := range keys {
			for _, v := range tags[k] {
				if v = clean(v); v != "" {
					return v
				}
			}
		}
		return ""
	}
	for _, k := range []string{taglib.Artist, taglib.OriginalArtist, taglib.Performer} {
		if t.artists = splitArtists(strings.Join(tags[k], "\x00")); len(t.artists) > 0 {
			break
		}
	}
	t.title = first(taglib.Title)
	t.album = first(taglib.Album)
	t.albumArtist = first(taglib.AlbumArtist)
	t.year = leadingInt(first(taglib.OriginalDate, taglib.Date))
	t.disc = leadingInt(first(taglib.DiscNumber))
	t.number = leadingInt(first(taglib.TrackNumber))
	return t
}

// readCover returns the picture in the tags of a file, the front cover if it
// says which one that is.
func (t fileTags) readCover(path string) (data []byte, mime string) {
	if len(t.images) == 0 {
		return nil, ""
	}
	index := 0
	for i, img := range t.images {
		if img.Type == "Front Cover" {
			index = i
			break
		}
	}
	data, err := taglib.ReadImageOptions(path, index)
	if err != nil {
		return nil, ""
	}
	return data, t.images[index].MIMEType
}
