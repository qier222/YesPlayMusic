package pages

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
)

func TestCookieHeaderWaitsForEachName(t *testing.T) {
	jar := []mygo.Cookie{{Name: "a", Value: "1"}, {Name: "old", Value: "x", Expires: time.Now().Add(-time.Hour)}}
	if _, ok := cookieHeader(jar, []string{"a", "token"}); ok {
		t.Fatal("done without token")
	}
	if _, ok := cookieHeader(jar, []string{"old"}); ok {
		t.Fatal("an expired cookie counted")
	}
	jar = append(jar, mygo.Cookie{Name: "token", Value: "t"})
	if h, ok := cookieHeader(jar, []string{"a", "token"}); !ok || h != "a=1; token=t" {
		t.Fatalf("header %q %v", h, ok)
	}
}
