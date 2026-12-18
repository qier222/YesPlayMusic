package platform

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// A damaged file costs only what it holds.
func TestDamagedSessionFile(t *testing.T) {
	dir := t.TempDir()
	f := NewSessionFile(dir)
	if err := f.SaveQueue(Queue{Tracks: []*model.Track{{ID: "a"}}}); err != nil {
		t.Fatal(err)
	}
	if err := f.SavePlace(Place{Index: 0, Repeat: "one"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "place.json"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	q, p, err := f.Load()
	if err == nil {
		t.Error("the damage is not told")
	}
	if len(q.Tracks) != 1 || q.Tracks[0].ID != "a" {
		t.Errorf("queue is %+v after the place was damaged", q)
	}
	if p != (Place{}) {
		t.Errorf("place is %+v", p)
	}

	f.SavePlace(Place{Repeat: "one"})
	os.WriteFile(filepath.Join(dir, "queue.json"), []byte("{"), 0o644)
	q, p, _ = f.Load()
	if len(q.Tracks) != 0 || p.Repeat != "one" {
		t.Errorf("got %+v and %+v after the queue was damaged", q, p)
	}
}

// A damaged file that is written again is kept beside, to be mended by hand.
func TestADamagedFileIsPutAside(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"prefs.json", "queue.json"} {
		put(t, filepath.Join(dir, name), `{"volume":0.3,`)
	}
	prefs := NewPrefsFile(dir)
	p, err := prefs.Load()
	if err == nil || p.Volume != 0.72 {
		t.Errorf("volume %v, %v", p.Volume, err)
	}
	_, _, _ = NewSessionFile(dir).Load()
	if err := prefs.Save(p); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"prefs.json.bad", "queue.json.bad"} {
		if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != `{"volume":0.3,` {
			t.Errorf("%s: %q, %v", name, b, err)
		}
	}
	if _, err := prefs.Load(); err != nil {
		t.Error(err)
	}
}
