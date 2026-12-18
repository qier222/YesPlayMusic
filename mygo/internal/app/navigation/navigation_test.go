package navigation

import "testing"

func TestBackAndForward(t *testing.T) {
	n := New()
	album := Route{Page: Album, ID: "a"}
	songs := Route{Page: Library, Tab: Songs}
	n.Replace(songs)
	n.Go(album)
	n.Go(album)
	n.Back()
	if r := n.Route().Peek(); r != songs || !n.WentBack().Peek() || n.CanBack() {
		t.Fatalf("back at %+v", r)
	}
	n.Forward()
	if r := n.Route().Peek(); r != album || n.WentBack().Peek() {
		t.Fatalf("forward at %+v", r)
	}
	n.Back()
	n.Go(Route{Page: Settings})
	n.Forward()
	if n.Route().Peek().Page != Settings {
		t.Error("went forward after going elsewhere")
	}
}
