package platform

import (
	"sync"

	"github.com/godbus/dbus/v5"
)

// Notifications shows desktop notifications over org.freedesktop.Notifications
// as the Flutter version's Linux runner does: named YesPlayMusic whether or
// not a desktop entry is installed, silent, and each replacing the last.
type Notifications struct {
	mu   sync.Mutex
	conn *dbus.Conn
	id   uint32
}

// NotifyArgs are the arguments of Notify, as the Flutter runner sends them.
func NotifyArgs(replaces uint32, icon, title, body string) []any {
	if icon == "" {
		icon = "yesplaymusic"
	}
	hints := map[string]dbus.Variant{
		"suppress-sound": dbus.MakeVariant(true),
		"transient":      dbus.MakeVariant(true),
		"category":       dbus.MakeVariant("x-gnome.music"),
	}
	return []any{"YesPlayMusic", replaces, icon, title, body, []string{}, hints, int32(-1)}
}

// Show shows a notification with icon, a file path or an icon name ("" for
// the app's).
func (n *Notifications) Show(icon, title, body string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.conn == nil {
		conn, err := dbus.ConnectSessionBus()
		if err != nil {
			return err
		}
		n.conn = conn
	}
	obj := n.conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")
	var id uint32
	if err := obj.Call("org.freedesktop.Notifications.Notify", 0, NotifyArgs(n.id, icon, title, body)...).Store(&id); err != nil {
		return err
	}
	if id != 0 {
		n.id = id
	}
	return nil
}
