package plugins

import (
	"strings"
	"testing"
)

type owner struct{ id string }

var owners = map[string]*owner{}

func ownerOf(id string) *owner {
	if owners[id] == nil {
		owners[id] = &owner{id}
	}
	return owners[id]
}

func ask(t *testing.T, d *Dialogs, id string, o any) <-chan bool {
	t.Helper()
	if o == nil {
		o = ownerOf(id)
	}
	c, err := d.Ask(&DialogRequest{Owner: o, PluginID: id, PluginName: id, Title: "T", ConfirmText: "OK", CancelText: "Cancel"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func ids(rs []*DialogRequest) string {
	var s []string
	for _, r := range rs {
		s = append(s, r.PluginID)
	}
	return strings.Join(s, ",")
}

func TestDialogsAreSerialized(t *testing.T) {
	d := &Dialogs{}
	first, second, third := ask(t, d, "a", nil), ask(t, d, "b", nil), ask(t, d, "a", nil)
	if d.Active().PluginID != "a" || ids(d.Queued()) != "b,a" {
		t.Fatal(ids(d.Queued()))
	}
	d.CompleteActive(true)
	if !<-first || d.Active().PluginID != "b" {
		t.Fatal("first")
	}
	d.CompleteActive(false)
	if <-second || d.Active().PluginID != "a" {
		t.Fatal("second")
	}
	active := d.Active()
	d.Complete(active, false)
	if <-third {
		t.Fatal("third")
	}
	d.Complete(active, true)
	if d.Active() != nil || len(third) != 0 {
		t.Fatal("stale completion counted")
	}
}

func TestDialogQueueLimits(t *testing.T) {
	d := &Dialogs{}
	ask(t, d, "a", nil)
	ask(t, d, "a", nil)
	ask(t, d, "a", nil)
	if _, err := d.Ask(&DialogRequest{Owner: ownerOf("a"), PluginID: "a"}); err == nil || !strings.Contains(err.Error(), "too many queued dialogs for this plugin") {
		t.Fatal(err)
	}
	if len(d.Queued()) != 2 {
		t.Fatal(len(d.Queued()))
	}
	ask(t, d, "b", nil)
	ask(t, d, "c", nil)
	ask(t, d, "d", nil)
	if len(d.Queued()) != 5 {
		t.Fatal(len(d.Queued()))
	}
	if _, err := d.Ask(&DialogRequest{Owner: ownerOf("e"), PluginID: "e"}); err == nil || !strings.Contains(err.Error(), "too many queued dialogs") {
		t.Fatal(err)
	}
}

func TestClosingAPluginCancelsOnlyItsDialogs(t *testing.T) {
	d := &Dialogs{}
	activeA, queuedB, queuedA := ask(t, d, "a", nil), ask(t, d, "b", nil), ask(t, d, "a", nil)
	d.ClosePlugin(ownerOf("a"))
	if <-activeA || <-queuedA || d.Active().PluginID != "b" || len(d.Queued()) != 0 {
		t.Fatal("close")
	}
	d.CompleteActive(true)
	if !<-queuedB {
		t.Fatal("b")
	}
}

func TestCleanupIsPerInstance(t *testing.T) {
	d := &Dialogs{}
	oldOwner, newOwner := &owner{"same"}, &owner{"same"}
	old, cur := ask(t, d, "same", oldOwner), ask(t, d, "same", newOwner)
	d.ClosePlugin(oldOwner)
	if <-old || d.Active().Owner != newOwner {
		t.Fatal("old")
	}
	d.CompleteActive(true)
	if !<-cur {
		t.Fatal("new")
	}
}

func TestCloseAllSettlesFalse(t *testing.T) {
	d := &Dialogs{}
	one, two := ask(t, d, "a", nil), ask(t, d, "b", nil)
	d.CloseAll()
	if <-one || <-two || d.Active() != nil || len(d.Queued()) != 0 {
		t.Fatal("closeAll")
	}
}
