package online

import (
	"errors"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type page struct{ Title string }

type poster struct {
	mu  sync.Mutex
	fns []func()
}

func (p *poster) post(fn func()) { p.mu.Lock(); p.fns = append(p.fns, fn); p.mu.Unlock() }
func (p *poster) run(t *testing.T) {
	t.Helper()
	for range 400 {
		p.mu.Lock()
		fns := p.fns
		p.fns = nil
		p.mu.Unlock()
		for _, f := range fns {
			f()
		}
		if len(fns) > 0 {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("nothing posted")
}

func TestDataFreshStaleAndOld(t *testing.T) {
	now := time.Now()
	d := &Data{Dir: t.TempDir(), Now: func() time.Time { return now }}
	p := &poster{}
	var calls atomic.Int32
	title := "one"
	fetch := func() (*page, error) { calls.Add(1); return &page{title}, nil }
	pol := Policy{Fresh: time.Minute, MaxAge: time.Hour}

	r := Load(d, p.post, "s@guest/home", pol, fetch)
	if r.Value().Peek() != nil || !r.Loading().Peek() {
		t.Fatal("showed data before any")
	}
	p.run(t)
	if v := r.Value().Peek(); v == nil || v.Title != "one" {
		t.Fatalf("got %+v", v)
	}
	// Fresh: shown, not asked again.
	r = Load(d, p.post, "s@guest/home", pol, fetch)
	if r.Value().Peek().Title != "one" || r.Loading().Peek() || calls.Load() != 1 {
		t.Error("fresh data was fetched again")
	}
	// Stale: shown at once while fetched again.
	now = now.Add(2 * time.Minute)
	title = "two"
	r = Load(d, p.post, "s@guest/home", pol, fetch)
	if r.Value().Peek().Title != "one" || !r.Loading().Peek() {
		t.Error("stale data did not show while fetched")
	}
	p.run(t)
	if r.Value().Peek().Title != "two" {
		t.Error("not refreshed")
	}
	// From disk after a restart.
	d2 := &Data{Dir: d.Dir, Now: d.Now}
	r = Load(d2, p.post, "s@guest/home", pol, fetch)
	if r.Value().Peek() == nil || r.Value().Peek().Title != "two" || r.Loading().Peek() {
		t.Error("not read from disk")
	}
	// Past its age: nothing shows until fetched.
	now = now.Add(2 * time.Hour)
	r = Load(d2, p.post, "s@guest/home", pol, fetch)
	if r.Value().Peek() != nil {
		t.Error("showed data past its age")
	}
	p.run(t)
}

func TestSearchesStayInMemory(t *testing.T) {
	dir := t.TempDir()
	d := &Data{Dir: dir}
	if _, err := Get(d, "s@guest/search/x", PolicySearch, func() (*page, error) { return &page{"x"}, nil }); err != nil {
		t.Fatal(err)
	}
	d2 := &Data{Dir: dir}
	var asked bool
	_, _ = Get(d2, "s@guest/search/x", PolicySearch, func() (*page, error) { asked = true; return &page{"x"}, nil })
	if !asked {
		t.Error("a search was kept on disk")
	}
}

func TestOneFetchForManyAsks(t *testing.T) {
	d := &Data{}
	gate := make(chan struct{})
	var calls atomic.Int32
	fetch := func() (*page, error) { calls.Add(1); <-gate; return &page{"x"}, nil }
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = Get(d, "k", PolicyHome, fetch) }()
	}
	time.Sleep(30 * time.Millisecond)
	close(gate)
	wg.Wait()
	if calls.Load() != 1 {
		t.Errorf("%d fetches", calls.Load())
	}
}

func TestAFailureKeepsWhatShows(t *testing.T) {
	now := time.Now()
	d := &Data{Now: func() time.Time { return now }}
	p := &poster{}
	pol := Policy{Fresh: time.Minute, MaxAge: time.Hour}
	_, _ = Get(d, "k", pol, func() (*page, error) { return &page{"kept"}, nil })
	now = now.Add(5 * time.Minute)
	r := Load(d, p.post, "k", pol, func() (*page, error) { return nil, errors.New("offline") })
	p.run(t)
	if r.Value().Peek().Title != "kept" || r.Err().Peek() == nil {
		t.Errorf("value %+v err %v", r.Value().Peek(), r.Err().Peek())
	}
}

func TestInvalidateReachesWhatIsOnlyOnDisk(t *testing.T) {
	dir := t.TempDir()
	d := &Data{Dir: dir}
	for _, k := range []string{"s@guest/zh-CN/playlist/1", "s@guest/zh-CN/album/1", "t@guest/zh-CN/playlist/1"} {
		if _, err := Get(d, k, PolicyPlaylist, func() (*page, error) { return &page{"old"}, nil }); err != nil {
			t.Fatal(err)
		}
	}
	// After a restart nothing is in memory until it is read.
	d2 := &Data{Dir: dir}
	d2.InvalidateWhere(func(k string) bool { return strings.HasPrefix(k, "s@") && strings.Contains(k, "/playlist/") })
	if _, _, ok := d2.peek("s@guest/zh-CN/playlist/1", PolicyPlaylist); ok {
		t.Error("an invalidated entry was read from disk")
	}
	for _, k := range []string{"s@guest/zh-CN/album/1", "t@guest/zh-CN/playlist/1"} {
		if _, _, ok := d2.peek(k, PolicyPlaylist); !ok {
			t.Errorf("%s was dropped too", k)
		}
	}
	d2.Invalidate("t@")
	if _, _, ok := (&Data{Dir: dir}).peek("t@guest/zh-CN/playlist/1", PolicyPlaylist); ok {
		t.Error("Invalidate by prefix left the disk entry")
	}
}

func TestAFetchFromBeforeAnInvalidationIsNotKept(t *testing.T) {
	d := &Data{Dir: t.TempDir()}
	gate := make(chan struct{})
	got := make(chan *page, 1)
	go func() {
		v, _ := Get(d, "s@guest/zh-CN/playlist/1", PolicyPlaylist, func() (*page, error) { <-gate; return &page{"old"}, nil })
		got <- v
	}()
	time.Sleep(20 * time.Millisecond)
	d.Invalidate("s@")
	close(gate)
	if v := <-got; v == nil || v.Title != "old" {
		t.Fatalf("the asker got %+v", v)
	}
	if _, _, ok := d.peek("s@guest/zh-CN/playlist/1", PolicyPlaylist); ok {
		t.Error("an answer from before the invalidation was kept")
	}
	if _, _, ok := (&Data{Dir: d.Dir}).peek("s@guest/zh-CN/playlist/1", PolicyPlaylist); ok {
		t.Error("it was kept on disk")
	}
}

func TestMemoryKeepsTheRecentlyUsed(t *testing.T) {
	d := &Data{MaxEntries: 3}
	for _, k := range []string{"a", "b", "c"} {
		keep(t, d, k)
		time.Sleep(2 * time.Millisecond)
	}
	d.peek("a", PolicyPlaylist) // a is used again, b is now the oldest
	time.Sleep(2 * time.Millisecond)
	keep(t, d, "d")
	for k, want := range map[string]bool{"a": true, "b": false, "c": true, "d": true} {
		if _, _, ok := d.peek(k, PolicyPlaylist); ok != want {
			t.Errorf("%s in memory = %v", k, ok)
		}
	}
}

func TestTrimDeletesTheLeastRecentlyUsedFiles(t *testing.T) {
	dir := t.TempDir()
	d := &Data{Dir: dir}
	big := strings.Repeat("x", 1000)
	keys := []string{"s@guest/a", "s@guest/b", "s@guest/c", "s@guest/d"}
	base := time.Now().Add(-time.Hour)
	for i, k := range keys {
		if _, err := Get(d, k, PolicyPlaylist, func() (*page, error) { return &page{big}, nil }); err != nil {
			t.Fatal(err)
		}
		at := base.Add(time.Duration(i) * time.Minute)
		_ = os.Chtimes(d.file(k), at, at)
	}
	// Reading a puts it last.
	(&Data{Dir: dir}).peek("s@guest/a", PolicyPlaylist)
	d.MaxBytes = 2500
	d.Trim()
	for k, want := range map[string]bool{"s@guest/a": true, "s@guest/b": false, "s@guest/c": false, "s@guest/d": true} {
		if kept(d, k) != want {
			t.Errorf("%s kept = %v", k, !want)
		}
	}
	// Files past the longest age anything is shown go whatever the cap.
	old := time.Now().Add(-100 * 24 * time.Hour)
	_ = os.Chtimes(d.file("s@guest/d"), old, old)
	d.MaxBytes = 1 << 30
	d.Trim()
	if kept(d, "s@guest/d") {
		t.Error("a file past every age was kept")
	}
}

func TestTheSameAnswerKeepsWhatShows(t *testing.T) {
	now := time.Now()
	d := &Data{Now: func() time.Time { return now }}
	p := &poster{}
	pol := Policy{Fresh: time.Minute, MaxAge: time.Hour}
	_, _ = Get(d, "k", pol, func() (*page, error) { return &page{"kept"}, nil })
	for _, c := range []struct {
		title string
		same  bool
	}{{"kept", true}, {"new", false}} {
		now = now.Add(5 * time.Minute)
		r := Load(d, p.post, "k", pol, func() (*page, error) { return &page{c.title}, nil })
		shown := r.Value().Peek()
		p.run(t)
		if got := r.Value().Peek(); got.Title != c.title || (got == shown) != c.same || r.Loading().Peek() {
			t.Errorf("after %q shows %+v, the same one %v", c.title, got, got == shown)
		}
	}
}

func TestMemoryIsCappedByBytes(t *testing.T) {
	d := &Data{MaxMemory: 1000}
	big := func(k string, n int) {
		t.Helper()
		if _, err := Get(d, k, PolicyPlaylist, func() (*page, error) { return &page{strings.Repeat("x", n)}, nil }); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	big("a", 400)
	big("b", 400)
	big("c", 400)
	for k, want := range map[string]bool{"a": false, "b": true, "c": true} {
		if _, _, ok := d.peek(k, PolicyPlaylist); ok != want {
			t.Errorf("%s in memory = %v", k, ok)
		}
	}
	before := d.memBytes
	title := strings.Repeat("x", 5000)
	v, err := Get(d, "d", PolicyPlaylist, func() (*page, error) { return &page{title}, nil })
	if err != nil || v == nil || v.Title != title {
		t.Fatal("the caller did not receive the oversized answer", err)
	}
	if d.memBytes != before || len(d.used) != 2 || d.mem["b"].Data == nil || d.mem["c"].Data == nil || d.mem["d"].Data != nil {
		t.Errorf("oversized answer displaced small entries: %d bytes, %d entries", d.memBytes, len(d.mem))
	}
	d.Invalidate("b")
	if d.Invalidate("c"); d.memBytes != 0 || len(d.used) != 0 {
		t.Errorf("%d bytes counted in an empty memory", d.memBytes)
	}
}

func TestOversizedReplacementStaysOnlyOnDisk(t *testing.T) {
	d := &Data{Dir: t.TempDir(), MaxMemory: 4}
	d.store("k", PolicyPlaylist, []byte("1234"), 0)
	if d.memBytes != 4 || string(d.mem["k"].Data) != "1234" {
		t.Fatal("a value at the limit must fit")
	}
	d.store("k", PolicyPlaylist, []byte("12345"), 0)
	if len(d.mem) != 0 || d.memBytes != 0 || len(d.used) != 0 {
		t.Fatal("oversized replacement left a value in memory")
	}
	if data, _, ok := d.peek("k", PolicyPlaylist); !ok || string(data) != "12345" {
		t.Fatalf("read %s from disk", data)
	}
	if len(d.mem) != 0 || d.memBytes != 0 || len(d.used) != 0 {
		t.Fatal("reading the file repopulated memory")
	}
}

func TestOversizedWriteFailureDiscardsStaleFile(t *testing.T) {
	d := &Data{Dir: t.TempDir(), MaxMemory: 4}
	d.store("other", PolicyPlaylist, []byte("9"), 0)
	d.store("k", PolicyPlaylist, []byte("1234"), 0)
	if err := os.Mkdir(d.file("k")+".tmp", 0o755); err != nil {
		t.Fatal(err)
	}
	d.store("k", PolicyPlaylist, []byte("12345"), 0)
	if data, _, ok := d.peek("k", PolicyPlaylist); ok {
		t.Fatalf("read stale data %s after replacing the entry", data)
	}
	if data, _, ok := d.peek("other", PolicyPlaylist); !ok || string(data) != "9" {
		t.Error("lost an unrelated file")
	}
}

// An entry invalidated between its reading and its keeping does not come back.
func TestAReadDuringAnInvalidationIsNotKept(t *testing.T) {
	const key = "s@guest/zh-CN/playlist/1"
	dir := t.TempDir()
	keep(t, &Data{Dir: dir}, key)
	d := &Data{Dir: dir}
	defer func() { readFile = os.ReadFile }()
	readFile = func(f string) ([]byte, error) {
		b, err := os.ReadFile(f)
		readFile = os.ReadFile
		d.Invalidate("s@")
		return b, err
	}
	if _, _, ok := d.peek(key, PolicyPlaylist); ok {
		t.Error("what was invalidated shows")
	}
	if len(d.mem) != 0 {
		t.Error("what was invalidated is in memory")
	}

	// Nor one read before its file is deleted.
	keep(t, &Data{Dir: dir}, key)
	asked := false
	d.InvalidateWhere(func(k string) bool {
		if !asked {
			asked = true
			if _, _, ok := d.peek(key, PolicyPlaylist); ok || len(d.mem) != 0 {
				t.Error("what is being deleted was read")
			}
		}
		return k == key
	})
	if !asked {
		t.Error("the file was not looked at")
	}
}
