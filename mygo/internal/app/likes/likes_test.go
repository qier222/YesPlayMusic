package likes

import (
	"errors"
	"testing"
)

func TestToggle(t *testing.T) {
	l := New()
	l.Toggle("a")
	if !l.Has("a") || l.Has("b") {
		t.Fatal("a is not liked alone")
	}
	l.Toggle("a")
	if l.Has("a") {
		t.Fatal("a is still liked")
	}
	l.Toggle("")
	if l.Has("") {
		t.Fatal("liked no song")
	}
}

func TestALikeTheSourceRefusesIsTakenBack(t *testing.T) {
	l := New()
	var sent []bool
	var failed []bool
	refuse := false
	l.Send = func(key string, on bool, done func(error)) {
		sent = append(sent, on)
		if refuse {
			done(errors.New("no"))
		} else {
			done(nil)
		}
	}
	l.Failed = func(on bool, _ error) { failed = append(failed, on) }
	l.Toggle("a")
	refuse = true
	l.Toggle("a")
	if !l.Has("a") || len(sent) != 2 || sent[0] != true || sent[1] != false || len(failed) != 1 || failed[0] != false {
		t.Fatalf("liked %v, sent %v, failed %v", l.Has("a"), sent, failed)
	}
}
