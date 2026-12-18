package platform

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// A file the Flutter app wrote is read whole, and what is written is read
// the same.
func TestSearchesOfFlutter(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "search_history.json")
	if err := os.WriteFile(file, []byte(`{"queries":["jay","",7],"hits":[
		{"kind":"track","source":"s","id":"1","title":"Song","sub":"A, B","cover":"https://x/c.jpg","track":{"id":"1","source":"s","name":"Song",
		 "artists":[{"id":"a","name":"A"},{"name":"B"}],"album":{"id":"al","name":"Al","imageUrl":"https://x/c.jpg","images":{"small":"https://x/s.jpg"}},"duration":61000}},
		{"kind":"artist","source":"s","id":"a","title":"A"},"bad",{"kind":"album"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	f := NewSearches(dir)
	queries, hits := f.Load()
	if !reflect.DeepEqual(queries, []string{"jay"}) || len(hits) != 2 {
		t.Fatalf("read %q and %+v", queries, hits)
	}
	song := hits[0].Track
	if song == nil || song.Title != "Song" || song.Duration != 61*time.Second || len(song.Artists) != 2 || song.Images.Small == "" {
		t.Errorf("the song is %+v", song)
	}
	f.Save([]string{"new"}, hits)
	deadline := time.Now().Add(5 * time.Second)
	for {
		q, again := f.Load()
		if reflect.DeepEqual(q, []string{"new"}) {
			if !reflect.DeepEqual(again, hits) {
				t.Errorf("read back %+v, want %+v", again, hits)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("never written")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestNoSearchesYet(t *testing.T) {
	if q, h := NewSearches(t.TempDir()).Load(); q != nil || h != nil {
		t.Errorf("read %q and %v", q, h)
	}
}
