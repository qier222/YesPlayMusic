package shell_test

import (
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// The source catalog deliberately contains both an artist and songs credited to
// that artist. Neither makes an artist followed.
const distinctCatalog = `
export function library() { return {tracks:[{id:"s", name:"Catalog song",artists:[{id:"cat", name:"Catalog only"}]}],
 artists:[{id:"cat", name:"Catalog only"}], albums:[{id:"al", name:"Catalog album", released:"2020-01-01"}], more:false}; }
export function artist({id}) { return {artist:{id,name:"Artist detail"},tracks:[]}; }`

func TestLibraryArtistsRespectPluginCapabilities(t *testing.T) {
	for _, tc := range []struct {
		name, body, want string
		hasTab           bool
	}{
		{"writeOnly", "export function followArtist() {}", "Catalog album", false},
		{"empty", "export function followedArtists() { return []; }", l10n.LibraryNoArtists(), true},
		{"error", "export function followedArtists() { throw new Error('follows offline'); }", "follows offline", true},
		{"readOnlyPaged", `export function followedArtists({offset,limit}) {
 if (limit <= 0) throw new Error("bad limit");
 if (offset === 0) return {artists:[{id:"one",name:"First follow"}],more:true};
 if (offset === 1) return {artists:[{id:"two",name:"Second follow"}],more:false};
 throw new Error("bad offset"); }`, "Second follow", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := openPlugins(t)
			w.addSource("src.artists", distinctCatalog+tc.body)
			w.plugins.SetSource("src.artists")
			w.step(time.Second)
			w.library(navigation.Artists)
			w.until(func() bool { return w.HasText(tc.want) })
			w.wants(l10n.TabArtists(), tc.hasTab)
			if w.HasExactText("Catalog only") {
				t.Fatal("catalog artist appeared as a follow")
			}
			if tc.name == "readOnlyPaged" && !w.HasExactText("First follow") {
				t.Fatal("first page lost")
			}
			w.click("Coverflow")
			w.step(time.Second)
			w.wants(l10n.TabArtists(), tc.hasTab)
			w.app.Navigation.Go(navigation.Route{Page: navigation.Artist, Source: "src.artists", ID: "cat"})
			w.until(func() bool { return w.HasExactText("Artist detail") })
			w.wants(l10n.ActionFollow(), false)
			w.wants(l10n.ActionFollowing(), false)
		})
	}
}

func TestLocalArtistsFollowLocalLikesOnly(t *testing.T) {
	w := open(t)
	w.library(navigation.Artists)
	w.until(func() bool { return w.HasExactText(l10n.LibraryNoArtists()) })
	tk := w.app.Library.Tracks().Peek()[1]
	w.likes.Toggle("other:" + tk.ID)
	w.step(time.Second)
	w.wants(tk.Artists[0].Name, false)
	w.likes.Toggle(tk.Key())
	w.until(func() bool { return w.HasExactText(tk.Artists[0].Name) })
	w.wants("Artist", false)
	w.likes.Toggle(tk.Key())
	w.until(func() bool { return w.HasExactText(l10n.LibraryNoArtists()) })
}

func TestUnfollowFromLibraryWithoutArtistPage(t *testing.T) {
	w := openPlugins(t)
	w.addSource("src.follow", `
let on = true;
export function followedArtists() { return {artists:on ? [{id:"a", name:"My follow"}] : [], more:false}; }
export function followArtist({id,on:next}) { if(id !== "a") throw new Error("wrong artist"); on=next; }`)
	w.plugins.SetSource("src.follow")
	w.step(time.Second)
	w.library(navigation.Artists)
	w.until(func() bool { return w.HasExactText("My follow") })
	// The card takes a right click once it has come in.
	w.settle()
	w.rightClick("My follow")
	w.choose(l10n.ActionUnfollow())
	w.until(func() bool { return w.HasExactText(l10n.LibraryNoArtists()) })
}
