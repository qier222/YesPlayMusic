package plugin

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"modernc.org/quickjs"
)

//go:embed prelude.js
var prelude string

// shims gives the engine the few globals plugins may use that this build of
// QuickJS lacks, and hands the prelude a __host that throws plain Errors.
const shims = `(() => {
const g = globalThis;
const go = g.__hostGo;
delete g.__hostGo;
g.__host = (op, json) => {
  const r = go(op, json);
  if (typeof r === "string" && r.charCodeAt(0) === 0) throw new Error(r.slice(1));
  return r;
};
const abc = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
if (typeof g.btoa !== "function") g.btoa = (s) => {
  s = String(s);
  let out = "";
  for (let i = 0; i < s.length; i += 3) {
    const a = s.charCodeAt(i), b = s.charCodeAt(i + 1), c = s.charCodeAt(i + 2);
    if (a > 255 || b > 255 || c > 255) throw new Error("btoa: the string has characters outside Latin1");
    const n = (a << 16) | ((b || 0) << 8) | (c || 0);
    out += abc[n >> 18] + abc[(n >> 12) & 63] + (i + 1 < s.length ? abc[(n >> 6) & 63] : "=") + (i + 2 < s.length ? abc[n & 63] : "=");
  }
  return out;
};
if (typeof g.atob !== "function") g.atob = (s) => {
  s = String(s).replace(/[\t\n\f\r ]+/g, "").replace(/=+$/, "");
  let out = "", bits = 0, n = 0;
  for (const ch of s) {
    const v = abc.indexOf(ch);
    if (v < 0) throw new Error("atob: invalid base64");
    n = (n << 6) | v; bits += 6;
    if (bits >= 8) { bits -= 8; out += String.fromCharCode((n >> bits) & 255); }
  }
  return out;
};
if (typeof g.queueMicrotask !== "function") g.queueMicrotask = (fn) => { Promise.resolve().then(fn); };
})();`

// Reason says why a call failed.
type Reason int

const (
	Thrown      Reason = iota // the plugin threw an error
	LoadTimeout               // loading the plugin took too long
	OpTimeout                 // the call took longer than its limit
	Closed                    // the plugin was stopped
	Runaway                   // the plugin ran too long without yielding and was disabled
	OutOfMemory               // the plugin ran out of memory and was disabled
)

// Error is a failed plugin call. The UI words it by Reason; Message is the
// plugin's own text for Thrown.
type Error struct {
	Reason               Reason
	Code, Message, Stack string
	Op                   string        // for OpTimeout
	Limit                time.Duration // for OpTimeout and Runaway
}

func (e *Error) Error() string {
	switch e.Reason {
	case LoadTimeout:
		return "plugin: loading timed out"
	case OpTimeout:
		return fmt.Sprintf("plugin: %s timed out after %s", e.Op, e.Limit)
	case Closed:
		return "plugin: closed"
	case Runaway:
		return fmt.Sprintf("plugin: disabled after running for %s without a break", e.Limit)
	case OutOfMemory:
		return "plugin: disabled after running out of memory"
	}
	code := e.Code
	if code == "" {
		code = "failed"
	}
	return fmt.Sprintf("plugin (%s): %s", code, e.Message)
}

// Options set up a Runtime.
type Options struct {
	Manifest *Manifest
	Dir      string // the plugin folder
	DataDir  string // where the plugin keeps its storage and files
	Settings map[string]string
	Language string // the app's language as a BCP-47 tag; zh-CN without one
	Log      func(level, message string)
	// CallTimeout bounds a call (30 s without one); stream calls get twice
	// as long and signIn ten minutes.
	CallTimeout time.Duration
	// Slice bounds each run of JavaScript (5 s without one): a plugin that
	// runs longer without yielding is disabled.
	Slice   time.Duration
	MaxBody int // largest response body or file, 32 MB without one
	// MaxPendingBodies caps the bodies fetched and not read yet, the oldest
	// going first; 64 MB without one.
	MaxPendingBodies int
	// FilesQuota caps the files the plugin keeps, 256 MB without one.
	FilesQuota  int64
	MemoryLimit int // 128 MB without one
	Client      *http.Client
	// AllowPrograms is set when the user let this plugin start programs.
	AllowPrograms bool
	// Ask has the app do things for the plugin: show a dialog or toast, a
	// sign-in page, give the player's state, invalidate caches. It runs on
	// a goroutine of its own and may block.
	Ask func(op string, args map[string]any) (any, error)
	// OnBroken is called when the plugin is disabled.
	OnBroken func(*Error)
}

type result struct {
	value json.RawMessage
	err   error
}

// Runtime is one plugin running in its own JavaScript VM. All JavaScript runs
// on one goroutine; its methods may be called from any goroutine.
type Runtime struct {
	opts Options
	man  *Manifest
	vm   *quickjs.VM

	// The queue of work for the VM's goroutine.
	qmu     sync.Mutex
	queue   []func()
	wake    chan struct{}
	done    chan struct{}
	closing bool

	mu       sync.Mutex
	settings map[string]string
	trials   map[int]map[string]string // settings of testConnection calls by call id
	language string
	exports  []string

	callsMu  sync.Mutex
	calls    map[int]chan result
	nextCall atomic.Int64
	broken   atomic.Pointer[Error]
	uiClosed atomic.Bool

	// Owned by the VM's goroutine.
	closed   bool
	timers   map[int]*time.Timer
	tickers  map[int]*time.Ticker
	bodies   map[int][]byte
	bodyIDs  []int
	bodySize int // of bodies
	nextBody int
	storage  map[string]json.RawMessage
	locale   map[string]string
	localeOf string
	procs    map[int]*process
	nextProc int
	ipcs     map[int]*ipcConn
	nextIPC  int

	tellMu  sync.Mutex
	tells   []func()
	telling bool

	fetchSlots chan struct{} // one taken by each request in flight
	fetchMu    sync.Mutex
	fetches    map[int]func() // cancels a request in flight
	aborted    map[int]bool
	client     *http.Client
}

// Start makes a VM for a plugin and runs the prelude. Load runs the plugin.
func Start(o Options) (*Runtime, error) {
	if o.Language == "" {
		o.Language = "zh-CN"
	}
	if o.CallTimeout == 0 {
		o.CallTimeout = 30 * time.Second
	}
	if o.Slice == 0 {
		o.Slice = 5 * time.Second
	}
	if o.MaxBody == 0 {
		o.MaxBody = 32 << 20
	}
	if o.MemoryLimit == 0 {
		o.MemoryLimit = 128 << 20
	}
	// Flutter has neither cap: the JavaScript heap is capped, but not what
	// Go holds for it.
	if o.MaxPendingBodies == 0 {
		o.MaxPendingBodies = 64 << 20
	}
	if o.FilesQuota == 0 {
		o.FilesQuota = 256 << 20
	}
	vm, err := quickjs.NewVM()
	if err != nil {
		return nil, err
	}
	r := &Runtime{
		opts: o, man: o.Manifest, vm: vm,
		wake: make(chan struct{}, 1), done: make(chan struct{}),
		settings: map[string]string{}, trials: map[int]map[string]string{}, language: o.Language,
		calls:  map[int]chan result{},
		timers: map[int]*time.Timer{}, tickers: map[int]*time.Ticker{},
		bodies: map[int][]byte{}, procs: map[int]*process{}, ipcs: map[int]*ipcConn{},
		fetches: map[int]func(){}, aborted: map[int]bool{}, fetchSlots: make(chan struct{}, maxFetches),
		client: o.Client,
	}
	if r.client == nil {
		r.client = newHTTPClient()
	}
	for k, v := range o.Settings {
		r.settings[k] = v
	}
	vm.SetMemoryLimit(uintptr(o.MemoryLimit))
	vm.SetMaxStackSize(512 << 10)
	if err := vm.SetEvalTimeout(o.Slice); err != nil {
		vm.Close()
		return nil, err
	}
	if err := vm.RegisterHostFunc("__hostGo", r.hostFunc); err != nil {
		vm.Close()
		return nil, err
	}
	vm.SetModuleLoader(func(_ *quickjs.VM, name string) (string, error) {
		return r.module(name)
	}, func(_ *quickjs.VM, base, name string) (string, error) {
		if strings.HasPrefix(name, "./") || strings.HasPrefix(name, "../") {
			return path.Join(path.Dir(base), name), nil
		}
		return name, nil
	})
	for _, src := range []string{shims, prelude} {
		if _, err := vm.Eval(src, quickjs.EvalGlobal); err != nil {
			vm.Close()
			return nil, err
		}
	}
	go r.loop()
	return r, nil
}

// Manifest is the plugin's plugin.json.
func (r *Runtime) Manifest() *Manifest { return r.man }

// Dir is the plugin folder.
func (r *Runtime) Dir() string { return r.opts.Dir }

// Exports are the functions the plugin exports, once loaded.
func (r *Runtime) Exports() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.exports
}

// Broken is why the plugin was disabled, or nil.
func (r *Runtime) Broken() *Error { return r.broken.Load() }

// SetLanguage changes what host.language() gives and host.t() translates to.
func (r *Runtime) SetLanguage(tag string) {
	r.mu.Lock()
	r.language = tag
	r.mu.Unlock()
}

// SetSetting changes a setting's value.
func (r *Runtime) SetSetting(key, value string) {
	r.mu.Lock()
	r.settings[key] = value
	r.mu.Unlock()
}

// CloseUI stops new dialogs as the plugin shuts down.
func (r *Runtime) CloseUI() { r.uiClosed.Store(true) }

func (r *Runtime) post(f func()) {
	r.qmu.Lock()
	if r.closing {
		r.qmu.Unlock()
		return
	}
	r.queue = append(r.queue, f)
	r.qmu.Unlock()
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

func (r *Runtime) loop() {
	for {
		select {
		case <-r.wake:
		case <-r.done:
			return
		}
		for {
			r.qmu.Lock()
			if len(r.queue) == 0 {
				r.qmu.Unlock()
				break
			}
			f := r.queue[0]
			r.queue = r.queue[1:]
			r.qmu.Unlock()
			f()
		}
	}
}

// enter runs src and then the promise jobs it queued. A plugin that runs out
// of its slice or of memory is disabled; other errors are only logged.
func (r *Runtime) enter(src string) {
	if r.closed || r.broken.Load() != nil {
		return
	}
	_, err := r.vm.Eval(src, quickjs.EvalGlobal)
	if !fatal(err) {
		if err != nil {
			r.log("error", describeJS(err))
		}
		_, err = r.vm.ExecutePendingJobs()
	}
	if err == nil || r.isClosing() {
		return
	}
	if !fatal(err) {
		r.log("error", describeJS(err))
		return
	}
	why := &Error{Reason: Runaway, Limit: r.opts.Slice}
	if strings.Contains(err.Error(), "out of memory") {
		why = &Error{Reason: OutOfMemory}
	}
	r.disable(why, describeJS(err))
}

func (r *Runtime) disable(why *Error, detail string) *Error {
	r.broken.Store(why)
	r.log("error", why.Error()+"\n"+detail)
	r.failAll(why)
	if r.opts.OnBroken != nil {
		go r.opts.OnBroken(why)
	}
	return why
}

func fatal(err error) bool {
	if err == nil {
		return false
	}
	var e *quickjs.Error
	if errors.As(err, &e) {
		return e.Name == "InternalError" && (e.Message == "interrupted" || e.Message == "out of memory")
	}
	return strings.Contains(err.Error(), "out of memory") || err.Error() == "OOM"
}

func describeJS(err error) string {
	var e *quickjs.Error
	if errors.As(err, &e) && e.Stack != "" {
		return err.Error() + "\n" + e.Stack
	}
	return err.Error()
}

func (r *Runtime) log(level, msg string) {
	if r.opts.Log != nil {
		r.opts.Log(level, msg)
	}
}

func (r *Runtime) failAll(e *Error) {
	r.callsMu.Lock()
	calls := r.calls
	r.calls = map[int]chan result{}
	r.callsMu.Unlock()
	for _, c := range calls {
		c <- result{err: e}
	}
}

func (r *Runtime) register(id int) (chan result, error) {
	c := make(chan result, 1)
	r.callsMu.Lock()
	defer r.callsMu.Unlock()
	if r.calls == nil {
		return nil, &Error{Reason: Closed}
	}
	r.calls[id] = c
	return c, nil
}

func (r *Runtime) forget(id int) {
	r.callsMu.Lock()
	if r.calls != nil {
		delete(r.calls, id)
	}
	r.callsMu.Unlock()
}

// Load runs the plugin's main module and gives the functions it exports.
func (r *Runtime) Load() ([]string, error) {
	c, err := r.register(0)
	if err != nil {
		return nil, err
	}
	main, _ := json.Marshal(r.man.Main)
	r.post(func() { r.enter("__ypm.load(" + string(main) + ")") })
	t := time.NewTimer(r.opts.CallTimeout)
	defer t.Stop()
	select {
	case res := <-c:
		if res.err != nil {
			return nil, res.err
		}
		var names []string
		if err := json.Unmarshal(res.value, &names); err != nil {
			return nil, err
		}
		r.mu.Lock()
		r.exports = names
		r.mu.Unlock()
		return names, nil
	case <-t.C:
		r.forget(0)
		return nil, &Error{Reason: LoadTimeout}
	}
}

// Call calls the plugin's exported function op with params, an object
// argument, and gives the JSON value it returns.
func (r *Runtime) Call(op string, params map[string]any) (json.RawMessage, error) {
	if b := r.broken.Load(); b != nil {
		return nil, b
	}
	id := int(r.nextCall.Add(1))
	c, err := r.register(id)
	if err != nil {
		return nil, err
	}
	// Test Connection uses settings that aren't saved yet: during the call,
	// {setting:key} also allows the hosts in them.
	if s, ok := params["settings"].(map[string]any); ok && op == "testConnection" {
		trial := map[string]string{}
		for k, v := range s {
			trial[k] = str(v)
		}
		r.mu.Lock()
		r.trials[id] = trial
		r.mu.Unlock()
		defer func() {
			r.mu.Lock()
			delete(r.trials, id)
			r.mu.Unlock()
		}()
	}
	name, _ := json.Marshal(op)
	args, err := json.Marshal(params)
	if err != nil {
		r.forget(id)
		return nil, err
	}
	r.post(func() { r.enter(fmt.Sprintf("__ypm.call(%d, %s, %s)", id, name, args)) })
	limit := r.opts.CallTimeout
	switch op {
	case "signIn":
		limit = 10 * time.Minute
	case "stream":
		limit *= 2
	}
	t := time.NewTimer(limit)
	defer t.Stop()
	select {
	case res := <-c:
		return res.value, res.err
	case <-t.C:
		r.forget(id)
		return nil, &Error{Reason: OpTimeout, Op: op, Limit: limit}
	}
}

// Close stops the plugin: its timers, requests, programs and channels, and
// fails the calls still waiting.
func (r *Runtime) Close() {
	r.qmu.Lock()
	if r.closing {
		r.qmu.Unlock()
		return
	}
	r.queue = append(r.queue, func() {
		r.closed = true
		for _, t := range r.timers {
			t.Stop()
		}
		for _, t := range r.tickers {
			t.Stop()
		}
		for _, p := range r.procs {
			p.kill()
		}
		for _, c := range r.ipcs {
			c.close()
		}
		r.vm.Close()
		close(r.done)
	})
	r.closing = true
	r.qmu.Unlock()
	select {
	case r.wake <- struct{}{}:
	default:
	}
	r.fetchMu.Lock()
	for _, cancel := range r.fetches {
		cancel()
	}
	r.fetchMu.Unlock()
	r.failAll(&Error{Reason: Closed})
	r.callsMu.Lock()
	r.calls = nil
	r.callsMu.Unlock()
	r.uiClosed.Store(true)
	// A plugin stuck in a loop stops at once rather than at its slice's end.
	r.closedEarly()
	<-r.done
}

func (r *Runtime) isClosing() bool {
	r.qmu.Lock()
	defer r.qmu.Unlock()
	return r.closing
}

func (r *Runtime) closedEarly() {
	r.qmu.Lock()
	busy := len(r.queue) > 0
	r.qmu.Unlock()
	if busy {
		r.vm.Interrupt()
	}
}

func (r *Runtime) resolve(id int, ok bool, value any) {
	b, err := json.Marshal(value)
	if err != nil {
		b, _ = json.Marshal(map[string]any{"name": "Error", "message": err.Error()})
		ok = false
	}
	r.enter(fmt.Sprintf("__ypm.resolve(%d, %t, %s)", id, ok, b))
}

// module reads a module for the engine, only from inside the plugin folder,
// also after resolving links.
func (r *Runtime) module(name string) (string, error) {
	root, err := filepath.EvalSymlinks(r.opts.Dir)
	if err != nil {
		return "", err
	}
	p := filepath.Join(root, filepath.FromSlash(name))
	if !within(root, p) {
		return "", errors.New("outside the plugin: " + name)
	}
	if _, err := os.Stat(p); err != nil {
		return "", errors.New("no such file: " + name)
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil || !within(root, real) {
		return "", errors.New("outside the plugin: " + name)
	}
	b, err := os.ReadFile(real)
	return string(b), err
}

func within(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
