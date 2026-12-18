package plugin

import (
	"crypto/aes"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf16"

	"modernc.org/quickjs"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// hostError is an error the plugin sees as a thrown Error with this message.
type hostError string

func (e hostError) Error() string { return string(e) }

func hostErrorf(format string, a ...any) error { return hostError(fmt.Sprintf(format, a...)) }

// hostFunc is the prelude's single way out: __host(op, json) gives a JSON
// string or undefined. An error comes back as a string starting with NUL,
// which the shim throws as an Error.
func (r *Runtime) hostFunc(args []any) (any, error) {
	op, _ := args[0].(string)
	raw, _ := args[1].(string)
	out, err := r.host(op, raw)
	if err != nil {
		return "\x00" + err.Error(), nil
	}
	if out == nil {
		return quickjs.Undefined{}, nil
	}
	if b, ok := out.(json.RawMessage); ok {
		return string(b), nil
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "\x00" + err.Error(), nil
	}
	return string(b), nil
}

type args map[string]any

func (a args) str(key string) string { s, _ := a[key].(string); return s }

func (a args) int(key string) int { f, _ := a[key].(float64); return int(f) }

func (r *Runtime) host(op, raw string) (any, error) {
	var a args
	if op != "settle" && op != "storage.set" {
		var v any
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return nil, err
		}
		a, _ = v.(map[string]any)
		if a == nil {
			a = args{}
		}
	}
	switch op {
	case "info":
		return map[string]any{"platform": runtime.GOOS, "arch": runtime.GOARCH, "dir": r.opts.Dir,
			"dataDir": r.opts.DataDir, "pid": os.Getpid()}, nil
	case "log":
		r.log(str(a["level"]), str(a["message"]))
		return nil, nil
	case "settle":
		return nil, r.settle(raw)
	case "timer":
		return nil, r.timer(a)
	case "clearTimer":
		id := a.int("id")
		if t := r.timers[id]; t != nil {
			t.Stop()
			delete(r.timers, id)
		}
		if t := r.tickers[id]; t != nil {
			t.Stop()
			delete(r.tickers, id)
		}
		return nil, nil
	case "fetch":
		return nil, r.fetchStart(a)
	case "abort":
		r.abort(a.int("id"))
		return nil, nil
	case "body":
		return r.body(a)
	case "storage.get":
		v, ok := r.store()[a.str("key")]
		if !ok || string(v) == "null" {
			return nil, nil
		}
		return v, nil
	case "storage.set":
		var s struct {
			Key   string
			Value json.RawMessage
		}
		if err := json.Unmarshal([]byte(raw), &s); err != nil {
			return nil, err
		}
		return nil, r.storeSet(s.Key, s.Value)
	case "storage.remove":
		return nil, r.storeSet(a.str("key"), nil)
	case "cache.invalidate":
		return nil, r.cacheInvalidate(a)
	case "files.write":
		return r.fileWrite(a)
	case "files.read":
		return r.fileRead(a)
	case "files.url":
		p, err := r.file(a)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(p); err != nil {
			return nil, nil
		}
		return model.FileURL(p), nil
	case "files.remove":
		p, err := r.file(a)
		if err != nil {
			return nil, err
		}
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, hostErrorf("files: can't remove %s: %v", a["name"], err)
		}
		return nil, nil
	case "language":
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.language, nil
	case "t":
		return r.translate(a.str("text")), nil
	case "setting":
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.settings[a.str("key")], nil
	case "openURL":
		return nil, r.openURL(a.str("url"))
	case "md5":
		sum := md5.Sum([]byte(a.str("text")))
		return hex.EncodeToString(sum[:]), nil
	case "aesEcbEncrypt":
		return aesECBEncrypt(a.str("key"), a.str("text"))
	case "player.current":
		return nil, r.playerAsk(a, "state")
	case "player.lyrics":
		return nil, r.playerAsk(a, "lyrics")
	case "ui.toast":
		return nil, r.uiToast(a)
	case "ui.dialog":
		return nil, r.uiDialog(a)
	case "signInPrompt":
		if ask := r.opts.Ask; ask != nil {
			r.tell("signInPrompt", map[string]any{"qr": str(a["qr"]), "text": str(a["text"])})
		}
		return nil, nil
	case "webSignIn":
		return nil, r.webSignIn(a)
	case "spawn":
		return r.spawn(a)
	case "proc.pid":
		p, err := r.proc(a)
		if err != nil {
			return nil, err
		}
		return p.pid(), nil
	case "proc.write", "proc.closeStdin", "proc.kill":
		p, err := r.proc(a)
		if err != nil {
			return nil, err
		}
		switch op {
		case "proc.write":
			p.write(str(a["text"]))
		case "proc.closeStdin":
			p.closeStdin()
		default:
			p.kill()
		}
		return nil, nil
	case "proc.stderr":
		p, err := r.proc(a)
		if err != nil {
			return nil, err
		}
		return p.errorOutput(), nil
	case "proc.readLine", "proc.wait":
		p, err := r.proc(a)
		if err != nil {
			return nil, err
		}
		r.later(a, func() (any, error) {
			if op == "proc.wait" {
				return p.wait(), nil
			}
			if l := p.readLine(); l != nil {
				return *l, nil
			}
			return nil, nil
		})
		return nil, nil
	case "ipc.connect":
		return nil, r.ipcConnect(a)
	case "ipc.write", "ipc.read":
		c := r.ipcs[a.int("conn")]
		r.later(a, func() (any, error) {
			if c == nil {
				return nil, hostError("ipc: the connection is closed")
			}
			if op == "ipc.read" {
				if b := c.read(); b != nil {
					return base64.StdEncoding.EncodeToString(b), nil
				}
				return nil, nil
			}
			b, err := base64.StdEncoding.DecodeString(a.str("data"))
			if err != nil {
				return nil, err
			}
			return nil, c.write(b)
		})
		return nil, nil
	case "ipc.close":
		id := a.int("conn")
		if c := r.ipcs[id]; c != nil {
			c.close()
			delete(r.ipcs, id)
		}
		return nil, nil
	}
	return nil, hostErrorf("unknown host op: %s", op)
}

func (r *Runtime) settle(raw string) error {
	var s struct {
		ID    int
		OK    bool
		Value json.RawMessage
		Error struct{ Message, Code, Stack any }
	}
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return err
	}
	r.callsMu.Lock()
	c := r.calls[s.ID]
	if c != nil {
		delete(r.calls, s.ID)
	}
	r.callsMu.Unlock()
	if c == nil {
		return nil
	}
	if s.OK {
		c <- result{value: s.Value}
	} else if str(s.Error.Message) == "out of memory" && str(s.Error.Code) == "" {
		// The prelude's promise chain catches the engine's out-of-memory
		// error; the plugin is disabled all the same.
		c <- result{err: r.disable(&Error{Reason: OutOfMemory}, "out of memory")}
	} else {
		c <- result{err: &Error{Message: str(s.Error.Message), Code: str(s.Error.Code), Stack: str(s.Error.Stack)}}
	}
	return nil
}

func (r *Runtime) timer(a args) error {
	id := a.int("id")
	if len(r.timers)+len(r.tickers) > 1000 {
		return hostError("too many timers")
	}
	f, _ := a["ms"].(float64)
	d := time.Duration(f * float64(time.Millisecond))
	fire := fmt.Sprintf("__ypm.fire(%d)", id)
	if a["repeat"] == true {
		d = max(d, time.Millisecond)
		t := time.NewTicker(d)
		r.tickers[id] = t
		go func() {
			for {
				select {
				case <-t.C:
					// One tick at a time: a slow plugin drops ticks rather
					// than piling them up.
					fired := make(chan struct{})
					r.post(func() {
						if r.tickers[id] == t {
							r.enter(fire)
						}
						close(fired)
					})
					select {
					case <-fired:
					case <-r.done:
						return
					}
					if r.isStopped(id, t) {
						return
					}
				case <-r.done:
					return
				}
			}
		}()
		return nil
	}
	var t *time.Timer
	t = time.AfterFunc(d, func() {
		r.post(func() {
			if r.timers[id] == t {
				delete(r.timers, id)
				r.enter(fire)
			}
		})
	})
	r.timers[id] = t
	return nil
}

// isStopped is read from a ticker's goroutine, so it asks the VM's goroutine.
func (r *Runtime) isStopped(id int, t *time.Ticker) bool {
	c := make(chan bool, 1)
	r.post(func() { c <- r.tickers[id] != t })
	select {
	case v := <-c:
		return v
	case <-r.done:
		return true
	}
}

// later answers an async host call when f is done, which runs on a goroutine
// of its own.
func (r *Runtime) later(a args, f func() (any, error)) {
	id := a.int("id")
	go func() {
		v, err := f()
		r.post(func() {
			if err == nil {
				r.resolve(id, true, v)
				return
			}
			e := map[string]any{"name": "Error", "message": err.Error()}
			var pe *Error
			var xe *exec.Error
			switch {
			case errors.As(err, &pe):
				e["message"] = pe.Message
				e["code"] = pe.Code
			case errors.As(err, &xe):
				e["message"] = xe.Name + ": " + xe.Err.Error()
			}
			r.resolve(id, false, e)
		})
	}()
}

func (r *Runtime) cacheInvalidate(a args) error {
	ask := r.opts.Ask
	if ask == nil {
		return hostError("cache.invalidate is not available here")
	}
	paths, all, err := NormalizeCachePaths(a["paths"])
	if err != nil {
		return hostError(err.Error())
	}
	if !all && len(paths) == 0 {
		return nil
	}
	var p any
	if !all {
		p = paths
	}
	r.tell("cache.invalidate", map[string]any{"paths": p})
	return nil
}

// ── Storage: dataDir/storage.json ──

func (r *Runtime) storeFile() string { return filepath.Join(r.opts.DataDir, "storage.json") }

func (r *Runtime) store() map[string]json.RawMessage {
	if r.storage == nil {
		r.storage = map[string]json.RawMessage{}
		if b, err := os.ReadFile(r.storeFile()); err == nil {
			if json.Unmarshal(b, &r.storage) != nil {
				setAside(r.storeFile())
				r.storage = nil // what came before the damage
			}
			if r.storage == nil {
				r.storage = map[string]json.RawMessage{}
			}
		}
	}
	return r.storage
}

func (r *Runtime) storeSet(key string, value json.RawMessage) error {
	s := r.store()
	old, had := s[key]
	if value == nil || string(value) == "null" {
		if !had {
			return nil
		}
		delete(s, key)
	} else {
		s[key] = value
	}
	text, err := json.Marshal(s)
	if err == nil && len(text) > 8<<20 {
		err = hostError("storage is full (8 MB)")
	}
	if err != nil {
		if had {
			s[key] = old
		} else {
			delete(s, key)
		}
		return err
	}
	return writePrivate(r.storeFile(), text)
}

// ── Files: dataDir/files/ ──

var nameSeparators = regexp.MustCompile(`[/\\]`)

func (r *Runtime) file(a args) (string, error) {
	name := str(a["name"])
	parts := nameSeparators.Split(name, -1)
	// No colons: a drive-relative path like C:x leaves the folder on Windows.
	if name == "" || strings.Contains(name, ":") || filepath.IsAbs(name) ||
		slices.ContainsFunc(parts, func(s string) bool { return s == "" || s == "." || s == ".." }) {
		return "", hostErrorf("files: invalid name: %s", name)
	}
	return filepath.Join(append([]string{r.opts.DataDir, "files"}, parts...)...), nil
}

func (r *Runtime) fileWrite(a args) (any, error) {
	p, err := r.file(a)
	if err != nil {
		return nil, err
	}
	var b []byte
	if s, ok := a["base64"].(string); ok {
		if b, err = base64.StdEncoding.DecodeString(s); err != nil {
			return nil, err
		}
	} else {
		b = []byte(str(a["text"]))
	}
	if len(b) > r.opts.MaxBody {
		return nil, hostErrorf("files: %s is larger than %d MB", a["name"], r.opts.MaxBody>>20)
	}
	if used := r.filesSize(p); used+int64(len(b)) > r.opts.FilesQuota {
		return nil, hostErrorf("files: writing %s would keep over %d MB", a["name"], r.opts.FilesQuota>>20)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, hostErrorf("files: can't write %s: %v", a["name"], err)
	}
	if err := os.WriteFile(p+".tmp", b, 0o644); err != nil {
		return nil, hostErrorf("files: can't write %s: %v", a["name"], err)
	}
	if err := os.Rename(p+".tmp", p); err != nil {
		return nil, hostErrorf("files: can't write %s: %v", a["name"], err)
	}
	return model.FileURL(p), nil
}

// filesSize is the bytes of the plugin's files but the one at skip, which a
// write replaces.
func (r *Runtime) filesSize(skip string) int64 {
	var n int64
	_ = filepath.WalkDir(filepath.Join(r.opts.DataDir, "files"), func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() || p == skip {
			return nil
		}
		if info, err := e.Info(); err == nil {
			n += info.Size()
		}
		return nil
	})
	return n
}

func (r *Runtime) fileRead(a args) (any, error) {
	p, err := r.file(a)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, hostErrorf("files: can't read %s: %v", a["name"], err)
	}
	if a["as"] == "text" {
		return strings.ToValidUTF8(string(b), "�"), nil
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

func (r *Runtime) translate(text string) string {
	r.mu.Lock()
	lang := r.language
	r.mu.Unlock()
	if r.locale == nil || r.localeOf != lang {
		r.locale, r.localeOf = LoadLocale(r.opts.Dir, lang), lang
	}
	if t, ok := r.locale[text]; ok {
		return t
	}
	return text
}

func (r *Runtime) openURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return hostErrorf("not a web address: %s", raw)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", raw)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", raw)
	default:
		cmd = exec.Command("xdg-open", raw)
	}
	go func() {
		if err := cmd.Run(); err != nil {
			r.log("warn", err.Error())
		}
	}()
	return nil
}

// aesECBEncrypt is AES-ECB with PKCS#7 padding over UTF-8, in lowercase hex.
func aesECBEncrypt(key, text string) (string, error) {
	k := []byte(key)
	if len(k) != 16 && len(k) != 24 && len(k) != 32 {
		return "", hostError("aesEcbEncrypt: key must be 16, 24 or 32 bytes")
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return "", err
	}
	pad := aes.BlockSize - len(text)%aes.BlockSize
	src := append([]byte(text), slices.Repeat([]byte{byte(pad)}, pad)...)
	out := make([]byte, len(src))
	for i := 0; i < len(src); i += aes.BlockSize {
		block.Encrypt(out[i:], src[i:i+aes.BlockSize])
	}
	return hex.EncodeToString(out), nil
}

// ── Player (host.player): the app assembles the snapshot ──

func (r *Runtime) playerAsk(a args, permission string) error {
	if !slices.Contains(r.man.Player, permission) {
		name := "lyrics"
		if permission == "state" {
			name = "current"
		}
		return hostErrorf(`player.%s: missing player permission "%s"`, name, permission)
	}
	ask := r.opts.Ask
	if ask == nil {
		return hostError("host.player is not available here")
	}
	op := "player.lyrics"
	if permission == "state" {
		op = "player.current"
	}
	r.later(a, func() (any, error) { return ask(op, map[string]any{}) })
	return nil
}

// ── Plugin UI (host.ui) ──

func uiString(a map[string]any, op, key string, required bool, limit int) (string, error) {
	v, ok := a[key]
	if !ok || v == nil && required {
		if required {
			return "", hostErrorf("%s: %s is required", op, key)
		}
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", hostErrorf("%s: %s must be a string", op, key)
	}
	if len(utf16.Encode([]rune(s))) > limit {
		return "", hostErrorf("%s: %s is limited to %d characters", op, key, limit)
	}
	return s, nil
}

func (r *Runtime) uiToast(a args) error {
	text, err := uiString(a, "ui.toast", "text", true, 120)
	if err != nil {
		return err
	}
	ask := r.opts.Ask
	if ask == nil {
		return hostError("host.ui is not available here")
	}
	r.tell("ui.toast", map[string]any{"text": text})
	return nil
}

func (r *Runtime) uiDialog(a args) error {
	if r.uiClosed.Load() {
		return hostError("ui.dialog: plugin is closing")
	}
	o, ok := a["options"].(map[string]any)
	if !ok {
		return hostError("ui.dialog: options must be an object")
	}
	title, err := uiString(o, "ui.dialog", "title", true, 80)
	if err != nil {
		return err
	}
	if title == "" {
		return hostError("ui.dialog: title is required")
	}
	fields := map[string]any{"title": title}
	for _, f := range []struct {
		key   string
		limit int
	}{{"message", 1000}, {"confirmText", 24}, {"cancelText", 24}} {
		s, err := uiString(o, "ui.dialog", f.key, false, f.limit)
		if err != nil {
			return err
		}
		fields[f.key] = s
	}
	danger, isBool := o["danger"].(bool)
	if _, has := o["danger"]; has && !isBool {
		return hostError("ui.dialog: danger must be a boolean")
	}
	fields["danger"] = danger
	ask := r.opts.Ask
	if ask == nil {
		return hostError("host.ui is not available here")
	}
	r.later(a, func() (any, error) {
		v, err := ask("ui.dialog", fields)
		return v == true, err
	})
	return nil
}

// ── Web sign-in (host.webSignIn) ──

func (r *Runtime) webSignIn(a args) error {
	u, err := url.Parse(str(a["url"]))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return hostError("webSignIn: url must be http(s)")
	}
	raw := str(a["cookiesOf"])
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	of, err := url.Parse(raw)
	if err != nil || of.Hostname() == "" || !r.allows(of) {
		return hostError("webSignIn: cookiesOf must be a host in the plugin's network permission")
	}
	until, _ := a["until"].([]any)
	if len(until) == 0 {
		return hostError("webSignIn: until must name the cookies to wait for")
	}
	ask := r.opts.Ask
	if ask == nil {
		return hostError("webSignIn is not available here")
	}
	if of.Path == "" {
		of.Path = "/"
	}
	names := make([]string, len(until))
	for i, x := range until {
		names[i] = str(x)
	}
	var ua any
	if s, ok := a["userAgent"].(string); ok {
		ua = s
	}
	fields := map[string]any{"url": u.String(), "cookiesOf": of.String(), "until": names,
		"userAgent": ua, "title": r.man.Info.Name}
	r.later(a, func() (any, error) { return ask("webSignIn", fields) })
	return nil
}

// allows reports whether the plugin may reach u's host.
func (r *Runtime) allows(u *url.URL) bool {
	host := u.Hostname()
	// Once allowed to run programs it may reach localhost, to talk to them.
	if r.opts.AllowPrograms && len(r.man.Process) > 0 &&
		(host == "localhost" || host == "127.0.0.1" || host == "::1") {
		return true
	}
	r.mu.Lock()
	sets := []map[string]string{r.settings}
	for _, t := range r.trials {
		sets = append(sets, t)
	}
	r.mu.Unlock()
	for _, s := range sets {
		if HostAllowed(host, r.man.Network, func(k string) string { return settingHost(s[k]) }) {
			return true
		}
	}
	return false
}

// settingHost is the host of an address entered in a setting, also without
// a scheme (127.0.0.1:5244).
func settingHost(v string) string {
	s := strings.TrimSpace(v)
	if s == "" {
		return ""
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

// ── Programs (host.spawn) ──

func (r *Runtime) spawn(a args) (any, error) {
	cmd := a.str("command")
	if cmd == "" {
		return nil, hostError("spawn: no command")
	}
	if !ProcessAllowed(cmd, r.man.Process, r.opts.Dir) {
		return nil, hostErrorf("spawn: %s is not in the plugin's process permission", cmd)
	}
	if !r.opts.AllowPrograms {
		return nil, hostError("spawn: starting programs is not allowed: allow it for this plugin in Settings")
	}
	p := FindProgram(cmd, r.opts.Dir)
	if p == "" {
		return nil, hostErrorf("spawn: %s was not found", cmd)
	}
	if len(r.procs) >= 16 {
		return nil, hostError("spawn: too many programs")
	}
	var list []string
	if l, ok := a["args"].([]any); ok {
		for _, x := range l {
			list = append(list, str(x))
		}
	}
	pr, err := startProcess(p, list)
	if err != nil {
		return nil, hostErrorf("%s: %v", p, err)
	}
	r.nextProc++
	id := r.nextProc
	r.procs[id] = pr
	// Once the program has ended and its output is read, it needn't be kept.
	go func() {
		pr.wait()
		select {
		case <-time.After(time.Minute):
			r.post(func() { delete(r.procs, id) })
		case <-r.done:
		}
	}()
	return map[string]any{"proc": id, "path": p}, nil
}

func (r *Runtime) proc(a args) (*process, error) {
	if p := r.procs[a.int("proc")]; p != nil {
		return p, nil
	}
	return nil, hostError("the program has ended")
}

// ── Local channels (host.ipc) ──

func (r *Runtime) ipcConnect(a args) error {
	name, ok := a["name"].(string)
	if !ok || !IPCAllowed(name, r.man.IPC) {
		return hostErrorf("ipc: %v is not in the plugin's ipc permission", a["name"])
	}
	if len(r.ipcs) >= 4 {
		return hostError("ipc: too many connections")
	}
	r.later(a, func() (any, error) {
		c, err := connectIPC(name)
		if err != nil {
			return nil, hostErrorf("ipc: cannot connect to %s", name)
		}
		got := make(chan int, 1)
		r.post(func() {
			r.nextIPC++
			r.ipcs[r.nextIPC] = c
			got <- r.nextIPC
		})
		select {
		case id := <-got:
			return id, nil
		case <-r.done:
			c.close()
			return nil, &Error{Reason: Closed}
		}
	})
	return nil
}

// tell has the app do something without waiting for it, in the order asked.
func (r *Runtime) tell(op string, a map[string]any) {
	r.tellMu.Lock()
	defer r.tellMu.Unlock()
	r.tells = append(r.tells, func() { _, _ = r.opts.Ask(op, a) })
	if r.telling {
		return
	}
	r.telling = true
	go func() {
		for {
			r.tellMu.Lock()
			if len(r.tells) == 0 {
				r.telling = false
				r.tellMu.Unlock()
				return
			}
			f := r.tells[0]
			r.tells = r.tells[1:]
			r.tellMu.Unlock()
			f()
		}
	}()
}
