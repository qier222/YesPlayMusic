package plugin

import (
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNormalizeCachePaths(t *testing.T) {
	if p, all, err := NormalizeCachePaths(nil); p != nil || !all || err != nil {
		t.Error("nil is all")
	}
	if p, all, err := NormalizeCachePaths([]any{}); len(p) != 0 || all || err != nil {
		t.Error("empty")
	}
	if p, _, _ := NormalizeCachePaths([]any{"home", "browse/charts", "stream/t1"}); !reflect.DeepEqual(p, []string{"home", "browse/charts", "stream/t1"}) {
		t.Errorf("paths = %v", p)
	}
	for _, bad := range []string{"", "/home", "home/", "home//x", "../home", "home/../x", "nope", "home/subpage", "library/history"} {
		if _, _, err := NormalizeCachePaths([]any{bad}); err == nil || !strings.Contains(err.Error(), "cache.invalidate:") {
			t.Errorf("%q: %v", bad, err)
		}
	}
	for _, bad := range []any{[]any{"home", 1.0}, "home"} {
		if _, _, err := NormalizeCachePaths(bad); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}

func TestCacheAPIMatching(t *testing.T) {
	cases := map[[2]string]bool{
		{"playlist/123", "music@guest/zh-CN/playlist/123"}:       true,
		{"playlist/123", "music@u42/en/playlist/123"}:            true,
		{"playlist/123", "music@u42/en/playlist/1234"}:           false,
		{"playlist", "music@u42/en/playlist/123"}:                true,
		{"browse", "music@guest/zh-CN/browse"}:                   true,
		{"browse", "music@guest/zh-CN/browse/charts"}:            true,
		{"browse/charts", "music@guest/zh-CN/browse/charts"}:     true,
		{"home", "music@guest/zh-CN/home"}:                       true,
		{"home", "music@guest/zh-CN/homeless"}:                   false,
		{"library/tracks", "music@u42/library/tracks"}:           true,
		{"library", "music@u42/library/playlists"}:               true,
		{"library/artists", "music@u42/library/followedArtists"}: true,
		{"library/albums", "music@u42/library/followedArtists"}:  false,
		{"home", "other@guest/zh-CN/home"}:                       false,
	}
	for c, want := range cases {
		if got := CacheAPIMatches("music", c[0], false, c[1]); got != want {
			t.Errorf("%v = %v", c, got)
		}
	}
	if !CacheAPIMatches("music", "", true, "music@u42/en/home") || CacheAPIMatches("music", "", true, "other@u42/en/home") {
		t.Error("all")
	}
}

func TestCacheAudioMatching(t *testing.T) {
	cases := map[[2]string]bool{
		{"stream", "music@guest/t1"}:      true,
		{"stream", "music@u42/nested/t1"}: true,
		{"stream/t1", "music@guest/t1"}:   true,
		{"stream/t1", "music@u42/t1"}:     true,
		{"stream/t1", "music@u42/t10"}:    false,
		{"stream/t1", "other@u42/t1"}:     false,
	}
	for c, want := range cases {
		if got := CacheAudioMatches("music", c[0], false, c[1]); got != want {
			t.Errorf("%v = %v", c, got)
		}
	}
	if !CacheAudioMatches("music", "", true, "music@u42/t1") {
		t.Error("all")
	}
}

func TestInvalidationQueueCoalescesAndThrottles(t *testing.T) {
	type applied struct {
		source string
		paths  []string
	}
	var mu sync.Mutex
	var got []applied
	q := &InvalidationQueue{Apply: func(s string, p []string) {
		mu.Lock()
		got = append(got, applied{s, p})
		mu.Unlock()
	}, Coalesce: 20 * time.Millisecond, Interval: 80 * time.Millisecond}
	t.Cleanup(q.Close)
	count := func() int { mu.Lock(); defer mu.Unlock(); return len(got) }
	for i := range 100 {
		q.Request("music", []string{"home", "browse/" + string(rune('a'+i%26)) + string(rune('a'+i/26))}, false)
	}
	time.Sleep(50 * time.Millisecond)
	if count() != 1 || got[0].paths != nil {
		t.Fatalf("burst: %v", got)
	}
	q.Request("music", []string{"profile"}, false)
	time.Sleep(30 * time.Millisecond)
	if count() != 1 {
		t.Fatalf("not throttled: %v", got)
	}
	time.Sleep(80 * time.Millisecond)
	if count() != 2 || !reflect.DeepEqual(got[1].paths, []string{"profile"}) {
		t.Fatalf("trailing: %v", got)
	}
	q.Request("other", []string{"home"}, false)
	time.Sleep(40 * time.Millisecond)
	if count() != 3 || got[2].source != "other" {
		t.Fatalf("other: %v", got)
	}
}
