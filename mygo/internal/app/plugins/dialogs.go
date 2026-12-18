package plugins

import (
	"errors"
	"fmt"
	"sync"
)

// Dialog limits: how many may wait per plugin and in all.
const (
	MaxQueuedPerPlugin = 2
	MaxQueuedGlobal    = 5
)

// DialogRequest is a confirmation a plugin asked for with host.ui.dialog.
type DialogRequest struct {
	// Owner is the plugin instance that asked. Cleanup goes by it, never by
	// PluginID: a restarted plugin has the same id while the old one closes.
	Owner                                any
	PluginID, PluginName, Title, Message string
	ConfirmText, CancelText              string
	Danger                               bool

	once sync.Once
	done chan bool
}

func (r *DialogRequest) settle(v bool) bool {
	settled := false
	r.once.Do(func() { r.done <- v; settled = true })
	return settled
}

// Dialogs shows plugins' dialogs one at a time, in order. Each request
// settles once; closing its plugin settles it false. Its methods may be
// called from any goroutine.
type Dialogs struct {
	OnChange func()

	mu     sync.Mutex
	active *DialogRequest
	queue  []*DialogRequest
	closed bool
}

// Active is the dialog to show, or nil.
func (d *Dialogs) Active() *DialogRequest {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.active
}

// Queued are the dialogs waiting, oldest first.
func (d *Dialogs) Queued() []*DialogRequest {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]*DialogRequest(nil), d.queue...)
}

func (d *Dialogs) queuedFor(id string) int {
	n := 0
	for _, r := range d.queue {
		if r.PluginID == id {
			n++
		}
	}
	return n
}

// Ask queues a dialog and returns a channel that gets true only when the
// user confirms.
func (d *Dialogs) Ask(r *DialogRequest) (<-chan bool, error) {
	d.mu.Lock()
	switch {
	case d.closed:
		d.mu.Unlock()
		return nil, errors.New("ui.dialog: the UI is closed")
	case d.queuedFor(r.PluginID) >= MaxQueuedPerPlugin:
		d.mu.Unlock()
		return nil, fmt.Errorf("ui.dialog: too many queued dialogs for this plugin (at most %d)", MaxQueuedPerPlugin)
	case len(d.queue) >= MaxQueuedGlobal:
		d.mu.Unlock()
		return nil, fmt.Errorf("ui.dialog: too many queued dialogs (at most %d)", MaxQueuedGlobal)
	}
	r.done = make(chan bool, 1)
	if d.active == nil {
		d.active = r
	} else {
		d.queue = append(d.queue, r)
	}
	d.mu.Unlock()
	d.changed()
	return r.done, nil
}

func (d *Dialogs) changed() {
	if d.OnChange != nil {
		d.OnChange()
	}
}

func (d *Dialogs) promote() {
	if d.active == nil && len(d.queue) > 0 {
		d.active, d.queue = d.queue[0], d.queue[1:]
	}
}

// Complete answers r if it is still the one shown, so a double click can't
// answer the next one.
func (d *Dialogs) Complete(r *DialogRequest, v bool) {
	d.mu.Lock()
	if d.active != r || r == nil {
		d.mu.Unlock()
		return
	}
	d.active = nil
	r.settle(v)
	d.promote()
	d.mu.Unlock()
	d.changed()
}

// CompleteActive answers the dialog shown.
func (d *Dialogs) CompleteActive(v bool) { d.Complete(d.Active(), v) }

// ClosePlugin settles false what one plugin instance asked.
func (d *Dialogs) ClosePlugin(owner any) {
	d.mu.Lock()
	changed := false
	if d.active != nil && d.active.Owner == owner {
		d.active.settle(false)
		d.active = nil
		changed = true
	}
	rest := d.queue[:0]
	for _, r := range d.queue {
		if r.Owner == owner {
			r.settle(false)
			changed = true
		} else {
			rest = append(rest, r)
		}
	}
	d.queue = rest
	if changed {
		d.promote()
	}
	d.mu.Unlock()
	if changed {
		d.changed()
	}
}

// CloseAll settles everything false.
func (d *Dialogs) CloseAll() {
	d.mu.Lock()
	if d.active != nil {
		d.active.settle(false)
		d.active = nil
	}
	for _, r := range d.queue {
		r.settle(false)
	}
	d.queue = nil
	d.mu.Unlock()
	d.changed()
}

// Close settles everything false and takes no more.
func (d *Dialogs) Close() {
	d.mu.Lock()
	d.closed = true
	d.mu.Unlock()
	d.CloseAll()
}
