package plugin

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

type uiAsks struct {
	mu   sync.Mutex
	list []map[string]any
}

func (u *uiAsks) get() []map[string]any {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]map[string]any(nil), u.list...)
}

// settled waits for told asks to arrive.
func (u *uiAsks) settled(n int) []map[string]any {
	for range 100 {
		if l := u.get(); len(l) >= n {
			return l
		}
		time.Sleep(5 * time.Millisecond)
	}
	return u.get()
}

func uiRuntime(t *testing.T, ask func(op string, a map[string]any) (any, error)) (*Runtime, *uiAsks) {
	js, err := os.ReadFile("testdata/ui.js")
	if err != nil {
		t.Fatal(err)
	}
	u := &uiAsks{}
	if ask == nil {
		ask = func(op string, a map[string]any) (any, error) {
			m := map[string]any{"op": op}
			for k, v := range a {
				m[k] = v
			}
			u.mu.Lock()
			u.list = append(u.list, m)
			u.mu.Unlock()
			if op == "ui.dialog" {
				return true, nil
			}
			return nil, nil
		}
	}
	r := startJS(t, string(js), map[string]any{"id": "ui.test", "name": "UI Test"}, func(o *Options) { o.Ask = ask })
	return r, u
}

func wantFail(t *testing.T, r *Runtime, op string, params map[string]any, text string) {
	t.Helper()
	if e := callErr(t, r, op, params); !strings.Contains(e.Message, text) {
		t.Errorf("%s %v: %q, want %q", op, params, e.Message, text)
	}
}

func TestToastIsToldInOrderWithoutALimit(t *testing.T) {
	r, u := uiRuntime(t, nil)
	if v := call(t, r, "toast", map[string]any{"text": "hello"}); v != "ok" {
		t.Fatal(v)
	}
	call(t, r, "manyToasts", nil)
	l := u.settled(21)
	if len(l) != 21 || l[0]["op"] != "ui.toast" || l[0]["text"] != "hello" || l[20]["text"] != "toast 19" {
		t.Errorf("asks = %v", l)
	}
}

func TestToastChecksItsText(t *testing.T) {
	r, u := uiRuntime(t, nil)
	wantFail(t, r, "toast", map[string]any{}, "text is required")
	wantFail(t, r, "toast", map[string]any{"text": 42}, "text must be a string")
	wantFail(t, r, "toast", map[string]any{"text": strings.Repeat("x", 121)}, "limited to 120 characters")
	for kind, text := range map[string]string{
		"toJSONObject": "text must be a string", "boxedString": "text must be a string",
		"object": "text must be a string", "array": "text must be a string", "number": "text must be a string",
		"boolean": "text must be a string", "function": "text must be a string", "symbol": "text must be a string",
		"null": "text is required", "undefined": "text is required",
	} {
		wantFail(t, r, "toastBad", map[string]any{"kind": kind}, text)
	}
	call(t, r, "toast", map[string]any{"text": "still valid"})
	if l := u.settled(1); !reflect.DeepEqual(l, []map[string]any{{"op": "ui.toast", "text": "still valid"}}) {
		t.Errorf("asks = %v", l)
	}
}

func TestDialogForwardsCheckedOptions(t *testing.T) {
	r, u := uiRuntime(t, nil)
	v := call(t, r, "dialog", map[string]any{"options": map[string]any{"title": "Delete?", "message": "This cannot be undone",
		"confirmText": "Delete", "cancelText": "Keep", "danger": true}})
	if v != true {
		t.Errorf("dialog = %v", v)
	}
	want := map[string]any{"op": "ui.dialog", "title": "Delete?", "message": "This cannot be undone",
		"confirmText": "Delete", "cancelText": "Keep", "danger": true}
	if l := u.get(); len(l) != 1 || !reflect.DeepEqual(l[0], want) {
		t.Errorf("asks = %v", l)
	}
	r, _ = uiRuntime(t, func(string, map[string]any) (any, error) { return false, nil })
	if v := call(t, r, "dialog", map[string]any{"options": map[string]any{"title": "Continue?"}}); v != false {
		t.Errorf("declined = %v", v)
	}
}

func TestDialogChecksItsOptions(t *testing.T) {
	r, u := uiRuntime(t, nil)
	x := strings.Repeat("x", 1001)
	for _, c := range []struct {
		options any
		text    string
	}{
		{nil, "options must be an object"}, {[]any{}, "options must be an object"},
		{map[string]any{}, "title is required"}, {map[string]any{"title": ""}, "title is required"},
		{map[string]any{"title": 1}, "title must be a string"},
		{map[string]any{"title": x[:81]}, "limited to 80 characters"},
		{map[string]any{"title": "T", "message": nil}, "message must be a string"},
		{map[string]any{"title": "T", "message": x}, "limited to 1000 characters"},
		{map[string]any{"title": "T", "confirmText": x[:25]}, "limited to 24 characters"},
		{map[string]any{"title": "T", "cancelText": 2}, "cancelText must be a string"},
		{map[string]any{"title": "T", "danger": 1}, "danger must be a boolean"},
		{map[string]any{"title": "T", "danger": nil}, "danger must be a boolean"},
	} {
		wantFail(t, r, "dialog", map[string]any{"options": c.options}, c.text)
	}
	for kind, text := range map[string]string{"messageFunction": "message must be a string",
		"confirmSymbol": "confirmText must be a string", "cancelObject": "cancelText must be a string",
		"dangerFunction": "danger must be a boolean"} {
		wantFail(t, r, "dialogWithBadOptional", map[string]any{"kind": kind}, text)
	}
	r.CloseUI()
	wantFail(t, r, "dialog", map[string]any{"options": map[string]any{"title": "Continue?"}}, "plugin is closing")
	if l := u.get(); len(l) != 0 {
		t.Errorf("asks = %v", l)
	}
	r, _ = uiRuntime(t, func(string, map[string]any) (any, error) {
		return nil, errors.New("ui.dialog: too many queued dialogs (at most 5)")
	})
	wantFail(t, r, "dialog", map[string]any{"options": map[string]any{"title": "Continue?"}}, "too many queued dialogs")
}
