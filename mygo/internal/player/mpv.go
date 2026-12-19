package player

import (
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego"
)

// The parts of libmpv's client API (mpv/client.h) the player uses.

const (
	formatString  = 1
	formatFlag    = 3
	formatInt64   = 4
	formatDouble  = 5
	formatNode    = 6
	formatNodeMap = 8

	eventNone            = 0
	eventShutdown        = 1
	eventLogMessage      = 2
	eventStartFile       = 6
	eventEndFile         = 7
	eventFileLoaded      = 8
	eventPlaybackRestart = 21
	eventPropertyChange  = 22
	eventHook            = 25

	endFileEOF   = 0
	endFileError = 4
)

type mpvEvent struct {
	ID            int32
	Error         int32
	ReplyUserdata uint64
	Data          unsafe.Pointer
}

type mpvEventProperty struct {
	Name   *byte
	Format int32
	Data   unsafe.Pointer
}

type mpvEventLogMessage struct {
	Prefix, Level, Text *byte
}

type mpvEventHook struct {
	Name *byte
	ID   uint64
}

type mpvEventStartFile struct{ EntryID int64 }

type mpvEventEndFile struct {
	Reason  int32
	Error   int32
	EntryID int64
}

// mpvNode is a tagged union. Its value is an integer here, as most of its
// members are no pointers and the garbage collector would choke on them.
type mpvNode struct {
	Value  uint64
	Format int32
	_      int32
}

type mpvNodeList struct {
	Num    int32
	Values *mpvNode
	Keys   **byte
}

// mpv is a handle of libmpv. Every method may be called from any thread.
type mpv struct {
	handle unsafe.Pointer

	// indexed tells whether loadfile takes an index before the options of the
	// file, as it does since mpv 0.38.
	indexed bool

	apiVersion   func() uint64
	setOption    func(h unsafe.Pointer, name, value string) int32
	setProperty  func(h unsafe.Pointer, name, value string) int32
	getProperty  func(h unsafe.Pointer, name string, format int32, data unsafe.Pointer) int32
	observe      func(h unsafe.Pointer, reply uint64, name string, format int32) int32
	commandRet   func(h unsafe.Pointer, args, result unsafe.Pointer) int32
	freeNode     func(node unsafe.Pointer)
	requestLogs  func(h unsafe.Pointer, level string) int32
	hookAdd      func(h unsafe.Pointer, reply uint64, name string, priority int32) int32
	hookContinue func(h unsafe.Pointer, id uint64) int32
	waitEvent    func(h unsafe.Pointer, timeout float64) *mpvEvent
	errorString  func(code int32) string
	initialize   func(h unsafe.Pointer) int32
	terminate    func(h unsafe.Pointer)
	createHandle func() unsafe.Pointer
}

// openMPV loads libmpv and starts it with options. An option this build of
// libmpv does not know is left out.
func openMPV(options [][2]string) (*mpv, error) {
	lib, err := openLibrary()
	if err != nil {
		return nil, err
	}
	m := &mpv{}
	for name, fn := range map[string]any{
		"mpv_client_api_version":   &m.apiVersion,
		"mpv_create":               &m.createHandle,
		"mpv_initialize":           &m.initialize,
		"mpv_terminate_destroy":    &m.terminate,
		"mpv_set_option_string":    &m.setOption,
		"mpv_set_property_string":  &m.setProperty,
		"mpv_get_property":         &m.getProperty,
		"mpv_observe_property":     &m.observe,
		"mpv_command_ret":          &m.commandRet,
		"mpv_free_node_contents":   &m.freeNode,
		"mpv_request_log_messages": &m.requestLogs,
		"mpv_hook_add":             &m.hookAdd,
		"mpv_hook_continue":        &m.hookContinue,
		"mpv_wait_event":           &m.waitEvent,
		"mpv_error_string":         &m.errorString,
	} {
		sym, err := librarySymbol(lib, name)
		if err != nil {
			return nil, fmt.Errorf("player: %s: %w", name, err)
		}
		purego.RegisterFunc(fn, sym)
	}
	m.indexed = m.apiVersion() >= 2<<16|3
	useCNumbers()
	if m.handle = m.createHandle(); m.handle == nil {
		return nil, errors.New("player: libmpv could not start")
	}
	for _, o := range options {
		m.setOption(m.handle, o[0], o[1])
	}
	if err := m.check(m.initialize(m.handle)); err != nil {
		m.terminate(m.handle)
		return nil, err
	}
	return m, nil
}

func (m *mpv) check(code int32) error {
	if code >= 0 {
		return nil
	}
	return fmt.Errorf("player: libmpv: %s", m.errorString(code))
}

func (m *mpv) set(name, value string) error {
	return m.check(m.setProperty(m.handle, name, value))
}

func (m *mpv) setFloat(name string, v float64) error {
	return m.set(name, strconv.FormatFloat(v, 'f', -1, 64))
}

func (m *mpv) getFloat(name string) (float64, error) {
	v := new(float64)
	err := m.check(m.getProperty(m.handle, name, formatDouble, unsafe.Pointer(v)))
	return *v, err
}

func (m *mpv) getFlag(name string) (bool, error) {
	v := new(int32)
	err := m.check(m.getProperty(m.handle, name, formatFlag, unsafe.Pointer(v)))
	return *v != 0, err
}

// propertyText returns a string property, or empty if it is absent.
func (m *mpv) propertyText(name string) string {
	var n mpvNode
	if m.getProperty(m.handle, name, formatNode, unsafe.Pointer(&n)) < 0 {
		return ""
	}
	defer m.freeNode(unsafe.Pointer(&n))
	if n.Format == formatString {
		return goString(*(**byte)(unsafe.Pointer(&n.Value)))
	}
	return ""
}

// getMap reads a property made of names and texts, nil without it.
func (m *mpv) getMap(name string) map[string]string {
	node := new(mpvNode)
	if m.getProperty(m.handle, name, formatNode, unsafe.Pointer(node)) < 0 {
		return nil
	}
	defer m.freeNode(unsafe.Pointer(node))
	if node.Format != formatNodeMap {
		return nil
	}
	list := *(**mpvNodeList)(unsafe.Pointer(&node.Value))
	keys := unsafe.Slice(list.Keys, list.Num)
	texts := make(map[string]string, list.Num)
	for i, v := range unsafe.Slice(list.Values, list.Num) {
		if v.Format == formatString {
			texts[goString(keys[i])] = goString(*(**byte)(unsafe.Pointer(&v.Value)))
		}
	}
	return texts
}

// load opens a file, in place of all others or after them, and returns the ID
// libmpv gives it. Each of options applies to that file alone.
func (m *mpv) load(path, flags string, options ...string) (int64, error) {
	args := []string{"loadfile", path, flags}
	if len(options) > 0 {
		if m.indexed {
			args = append(args, "-1")
		}
		args = append(args, strings.Join(options, ","))
	}
	return m.command("playlist_entry_id", args...)
}

// command runs a command and returns the integer its result holds under key,
// 0 without one.
func (m *mpv) command(key string, args ...string) (int64, error) {
	argv := make([]*byte, 0, len(args)+1)
	for _, a := range args {
		argv = append(argv, unsafe.StringData(a+"\x00"))
	}
	argv = append(argv, nil)
	result := new(mpvNode)
	err := m.check(m.commandRet(m.handle, unsafe.Pointer(&argv[0]), unsafe.Pointer(result)))
	runtime.KeepAlive(argv)
	if err != nil {
		return 0, err
	}
	defer m.freeNode(unsafe.Pointer(result))
	return result.int(key), nil
}

func (n *mpvNode) int(key string) int64 {
	if n.Format != formatNodeMap {
		return 0
	}
	list := *(**mpvNodeList)(unsafe.Pointer(&n.Value))
	keys := unsafe.Slice(list.Keys, list.Num)
	for i, v := range unsafe.Slice(list.Values, list.Num) {
		if v.Format == formatInt64 && goString(keys[i]) == key {
			return int64(v.Value)
		}
	}
	return 0
}

func goString(p *byte) string {
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}
