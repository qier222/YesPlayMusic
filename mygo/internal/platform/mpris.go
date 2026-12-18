package platform

import (
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
)

// MPRISBusName is the name the Flutter version owns, which desktops and
// scripts look the player up by.
const MPRISBusName = "org.mpris.MediaPlayer2.YesPlayMusic"

const (
	mprisPath   = dbus.ObjectPath("/org/mpris/MediaPlayer2")
	mprisRoot   = "org.mpris.MediaPlayer2"
	mprisPlayer = "org.mpris.MediaPlayer2.Player"
	propsIface  = "org.freedesktop.DBus.Properties"
)

// MPRISState is what the player tells MPRIS clients.
type MPRISState struct {
	Key, Title, Album  string
	Artists            []string
	ArtURL             string // file:// or http(s)://, "" for none
	Duration, Position time.Duration
	Playing, Shuffle   bool
	Repeat             string // off, all or one
	Volume             float64
}

// MPRISCommand is what an MPRIS client asks.
type MPRISCommand struct {
	Name   string // play, pause, toggle, stop, next, previous, seek, shuffle, repeat, volume, raise, quit
	Pos    time.Duration
	On     bool
	Repeat string
	Volume float64
}

// MPRIS serves org.mpris.MediaPlayer2 on the session bus, as the Flutter
// version's runner does.
type MPRIS struct {
	conn *dbus.Conn
	name string
	run  func(MPRISCommand)

	mu     sync.Mutex
	state  *MPRISState
	sentAt time.Time
}

// StartMPRIS connects to the session bus and owns MPRISBusName, or a name
// of its own instance when another process owns it.
func StartMPRIS(run func(MPRISCommand)) (*MPRIS, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	m := &MPRIS{conn: conn, run: run}
	if err := m.export(); err != nil {
		conn.Close()
		return nil, err
	}
	if !m.request(MPRISBusName) && !m.request(MPRISBusName+".instance"+instanceSuffix(conn.Names())) {
		conn.Close()
		return nil, errors.New("mpris: no bus name")
	}
	return m, nil
}

// Name is the bus name it owns.
func (m *MPRIS) Name() string { return m.name }

func (m *MPRIS) request(name string) bool {
	r, err := m.conn.RequestName(name, dbus.NameFlagDoNotQueue)
	if err != nil || (r != dbus.RequestNameReplyPrimaryOwner && r != dbus.RequestNameReplyAlreadyOwner) {
		return false
	}
	m.name = name
	return true
}

func instanceSuffix(names []string) string {
	out := []byte{}
	if len(names) > 0 {
		for _, c := range []byte(names[0]) {
			if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
				out = append(out, c)
			} else {
				out = append(out, '_')
			}
		}
	}
	if len(out) == 0 {
		return "instance"
	}
	return string(out)
}

// Close lets go of the name and the bus.
func (m *MPRIS) Close() {
	if m.name != "" {
		_, _ = m.conn.ReleaseName(m.name)
	}
	m.conn.Close()
}

// Update tells clients what plays now, with only the properties that
// changed, and Seeked when the position jumped from where they count it.
func (m *MPRIS) Update(s MPRISState) {
	m.mu.Lock()
	old := m.state
	expected := m.positionLocked()
	m.state, m.sentAt = &s, time.Now()
	m.mu.Unlock()
	changed := MPRISChanges(old, &s)
	if len(changed) > 0 {
		m.emitChanged(changed)
	}
	if d := s.Position - expected; old != nil && old.Key == s.Key && (d > time.Second/2 || d < -time.Second/2) {
		_ = m.conn.Emit(mprisPath, mprisPlayer+".Seeked", s.Position.Microseconds())
	}
}

// Clear tells clients nothing plays.
func (m *MPRIS) Clear() {
	m.mu.Lock()
	old := m.state
	m.state = nil
	m.mu.Unlock()
	if old != nil {
		m.emitChanged(MPRISChanges(old, nil))
	}
}

func (m *MPRIS) emitChanged(changed map[string]dbus.Variant) {
	_ = m.conn.Emit(mprisPath, propsIface+".PropertiesChanged", mprisPlayer, changed, []string{})
}

func (m *MPRIS) positionLocked() time.Duration {
	if m.state == nil {
		return 0
	}
	p := m.state.Position
	if m.state.Playing {
		p += time.Since(m.sentAt)
	}
	if m.state.Duration > 0 && p > m.state.Duration {
		p = m.state.Duration
	}
	return p
}

// MPRISChanges are the player properties that differ between two states,
// nil for nothing playing.
func MPRISChanges(old, s *MPRISState) map[string]dbus.Variant {
	all := playerProps(s, 0)
	if old == nil && s == nil {
		return nil
	}
	before := playerProps(old, 0)
	out := map[string]dbus.Variant{}
	for k, v := range all {
		if k == "Position" {
			continue
		}
		if b, ok := before[k]; !ok || old == nil || s == nil || b.String() != v.String() {
			out[k] = v
		}
	}
	return out
}

// TrackID is a song's object path in MPRIS, as the Flutter version makes it.
func TrackID(key string) dbus.ObjectPath {
	if key == "" {
		return "/org/mpris/MediaPlayer2/Track/tnone"
	}
	return dbus.ObjectPath("/org/mpris/MediaPlayer2/Track/t" + hex.EncodeToString([]byte(key)))
}

func loopStatus(repeat string) string {
	switch repeat {
	case "off":
		return "None"
	case "one":
		return "Track"
	}
	return "Playlist"
}

func repeatMode(loop string) string {
	switch loop {
	case "None":
		return "off"
	case "Track":
		return "one"
	case "Playlist":
		return "all"
	}
	return ""
}

func metadata(s *MPRISState) map[string]dbus.Variant {
	md := map[string]dbus.Variant{}
	if s == nil {
		return md
	}
	md["mpris:trackid"] = dbus.MakeVariant(TrackID(s.Key))
	if s.Duration > 0 {
		md["mpris:length"] = dbus.MakeVariant(s.Duration.Microseconds())
	}
	if s.Title != "" {
		md["xesam:title"] = dbus.MakeVariant(s.Title)
	}
	if s.Album != "" {
		md["xesam:album"] = dbus.MakeVariant(s.Album)
	}
	if len(s.Artists) > 0 {
		md["xesam:artist"] = dbus.MakeVariant(s.Artists)
	}
	if s.ArtURL != "" {
		md["mpris:artUrl"] = dbus.MakeVariant(s.ArtURL)
	}
	return md
}

func playerProps(s *MPRISState, pos time.Duration) map[string]dbus.Variant {
	active := s != nil
	status, loop, shuffle, volume := "Stopped", "Playlist", false, 1.0
	canSeek := false
	if s != nil {
		status = "Paused"
		if s.Playing {
			status = "Playing"
		}
		loop, shuffle, volume = loopStatus(s.Repeat), s.Shuffle, s.Volume
		canSeek = s.Duration > 0
	}
	return map[string]dbus.Variant{
		"PlaybackStatus": dbus.MakeVariant(status),
		"LoopStatus":     dbus.MakeVariant(loop),
		"Rate":           dbus.MakeVariant(1.0),
		"MinimumRate":    dbus.MakeVariant(1.0),
		"MaximumRate":    dbus.MakeVariant(1.0),
		"Shuffle":        dbus.MakeVariant(shuffle),
		"Metadata":       dbus.MakeVariant(metadata(s)),
		"Volume":         dbus.MakeVariant(volume),
		"Position":       dbus.MakeVariant(pos.Microseconds()),
		"CanGoNext":      dbus.MakeVariant(active),
		"CanGoPrevious":  dbus.MakeVariant(active),
		"CanPlay":        dbus.MakeVariant(active),
		"CanPause":       dbus.MakeVariant(active),
		"CanSeek":        dbus.MakeVariant(canSeek),
		"CanControl":     dbus.MakeVariant(true),
	}
}

func rootProps() map[string]dbus.Variant {
	return map[string]dbus.Variant{
		"CanQuit":             dbus.MakeVariant(true),
		"CanRaise":            dbus.MakeVariant(true),
		"HasTrackList":        dbus.MakeVariant(false),
		"Identity":            dbus.MakeVariant("YesPlayMusic"),
		"DesktopEntry":        dbus.MakeVariant("yesplaymusic"),
		"SupportedUriSchemes": dbus.MakeVariant([]string{}),
		"SupportedMimeTypes":  dbus.MakeVariant([]string{}),
	}
}

func (m *MPRIS) props(iface string) (map[string]dbus.Variant, *dbus.Error) {
	switch iface {
	case mprisRoot:
		return rootProps(), nil
	case mprisPlayer:
		m.mu.Lock()
		defer m.mu.Unlock()
		return playerProps(m.state, m.positionLocked()), nil
	}
	return nil, dbus.MakeFailedError(errors.New("no interface " + iface))
}

type mprisProps struct{ m *MPRIS }

func (p mprisProps) Get(iface, name string) (dbus.Variant, *dbus.Error) {
	all, err := p.m.props(iface)
	if err != nil {
		return dbus.Variant{}, err
	}
	v, ok := all[name]
	if !ok {
		return dbus.Variant{}, dbus.MakeFailedError(errors.New("no property " + name))
	}
	return v, nil
}

func (p mprisProps) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	return p.m.props(iface)
}

func (p mprisProps) Set(iface, name string, v dbus.Variant) *dbus.Error {
	if iface != mprisPlayer {
		return dbus.MakeFailedError(errors.New("property " + name + " is not writable"))
	}
	switch name {
	case "LoopStatus":
		s, _ := v.Value().(string)
		mode := repeatMode(s)
		if mode == "" {
			return dbus.MakeFailedError(errors.New("unknown LoopStatus " + s))
		}
		p.m.run(MPRISCommand{Name: "repeat", Repeat: mode})
	case "Shuffle":
		on, _ := v.Value().(bool)
		p.m.run(MPRISCommand{Name: "shuffle", On: on})
	case "Volume":
		f, _ := v.Value().(float64)
		p.m.run(MPRISCommand{Name: "volume", Volume: max(0, f)})
	case "Rate":
		if f, _ := v.Value().(float64); f == 0 {
			p.m.run(MPRISCommand{Name: "pause"})
		}
	default:
		return dbus.MakeFailedError(errors.New("property " + name + " is not writable"))
	}
	return nil
}

type mprisRootObj struct{ m *MPRIS }

func (r mprisRootObj) Raise() *dbus.Error { r.m.run(MPRISCommand{Name: "raise"}); return nil }
func (r mprisRootObj) Quit() *dbus.Error  { r.m.run(MPRISCommand{Name: "quit"}); return nil }

type mprisPlayerObj struct{ m *MPRIS }

func (p mprisPlayerObj) Next() *dbus.Error      { p.m.run(MPRISCommand{Name: "next"}); return nil }
func (p mprisPlayerObj) Previous() *dbus.Error  { p.m.run(MPRISCommand{Name: "previous"}); return nil }
func (p mprisPlayerObj) Pause() *dbus.Error     { p.m.run(MPRISCommand{Name: "pause"}); return nil }
func (p mprisPlayerObj) PlayPause() *dbus.Error { p.m.run(MPRISCommand{Name: "toggle"}); return nil }
func (p mprisPlayerObj) Stop() *dbus.Error      { p.m.run(MPRISCommand{Name: "stop"}); return nil }
func (p mprisPlayerObj) Play() *dbus.Error      { p.m.run(MPRISCommand{Name: "play"}); return nil }

// seek moves by offset microseconds; past the end it goes to the next song.
func (p mprisPlayerObj) seek(offset int64) *dbus.Error {
	p.m.mu.Lock()
	s, at := p.m.state, p.m.positionLocked()
	p.m.mu.Unlock()
	if s == nil || s.Duration <= 0 {
		return nil
	}
	target := at + time.Duration(offset)*time.Microsecond
	if target >= s.Duration {
		p.m.run(MPRISCommand{Name: "next"})
		return nil
	}
	target = max(0, target)
	p.m.run(MPRISCommand{Name: "seek", Pos: target})
	_ = p.m.conn.Emit(mprisPath, mprisPlayer+".Seeked", target.Microseconds())
	return nil
}

// setPosition goes to pos microseconds in the song track names.
func (p mprisPlayerObj) setPosition(track dbus.ObjectPath, pos int64) *dbus.Error {
	p.m.mu.Lock()
	s := p.m.state
	p.m.mu.Unlock()
	if s == nil || track != TrackID(s.Key) || pos < 0 || pos >= s.Duration.Microseconds() {
		return nil
	}
	p.m.run(MPRISCommand{Name: "seek", Pos: time.Duration(pos) * time.Microsecond})
	_ = p.m.conn.Emit(mprisPath, mprisPlayer+".Seeked", pos)
	return nil
}

const mprisIntrospection = `
  <interface name="org.mpris.MediaPlayer2">
    <method name="Raise"/>
    <method name="Quit"/>
    <property name="CanQuit" type="b" access="read"/>
    <property name="CanRaise" type="b" access="read"/>
    <property name="HasTrackList" type="b" access="read"/>
    <property name="Identity" type="s" access="read"/>
    <property name="DesktopEntry" type="s" access="read"/>
    <property name="SupportedUriSchemes" type="as" access="read"/>
    <property name="SupportedMimeTypes" type="as" access="read"/>
  </interface>
  <interface name="org.mpris.MediaPlayer2.Player">
    <method name="Next"/>
    <method name="Previous"/>
    <method name="Pause"/>
    <method name="PlayPause"/>
    <method name="Stop"/>
    <method name="Play"/>
    <method name="Seek"><arg type="x" direction="in"/></method>
    <method name="SetPosition"><arg type="o" direction="in"/><arg type="x" direction="in"/></method>
    <signal name="Seeked"><arg type="x"/></signal>
    <property name="PlaybackStatus" type="s" access="read"/>
    <property name="LoopStatus" type="s" access="readwrite"/>
    <property name="Rate" type="d" access="readwrite"/>
    <property name="Shuffle" type="b" access="readwrite"/>
    <property name="Metadata" type="a{sv}" access="read"/>
    <property name="Volume" type="d" access="readwrite"/>
    <property name="Position" type="x" access="read"/>
    <property name="MinimumRate" type="d" access="read"/>
    <property name="MaximumRate" type="d" access="read"/>
    <property name="CanGoNext" type="b" access="read"/>
    <property name="CanGoPrevious" type="b" access="read"/>
    <property name="CanPlay" type="b" access="read"/>
    <property name="CanPause" type="b" access="read"/>
    <property name="CanSeek" type="b" access="read"/>
    <property name="CanControl" type="b" access="read"/>
  </interface>`

func (m *MPRIS) export() error {
	for iface, obj := range map[string]any{mprisRoot: mprisRootObj{m}, propsIface: mprisProps{m}} {
		if err := m.conn.Export(obj, mprisPath, iface); err != nil {
			return err
		}
	}
	// A table, as a method named Seek of another signature trips go vet.
	p := mprisPlayerObj{m}
	if err := m.conn.ExportMethodTable(map[string]any{
		"Next": p.Next, "Previous": p.Previous, "Pause": p.Pause, "PlayPause": p.PlayPause, "Stop": p.Stop,
		"Play": p.Play, "Seek": p.seek, "SetPosition": p.setPosition,
	}, mprisPath, mprisPlayer); err != nil {
		return err
	}
	node := `<node>` + introspect.IntrospectDeclarationString + mprisIntrospection + `</node>`
	return m.conn.Export(introspect.Introspectable(node), mprisPath, "org.freedesktop.DBus.Introspectable")
}
