package plugin

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// Programs a plugin may start with host.spawn are listed in
// permissions.process: a path (with a slash) relative to the plugin folder or
// absolute, a name looked up in PATH, * within one folder level, or a lone *
// for any. The user must also allow the plugin to run programs.

func isPath(s string) bool { return strings.ContainsAny(s, `/\`) }

func unify(s string) string { return strings.ReplaceAll(s, `\`, "/") }

func globPattern(pattern string) *regexp.Regexp {
	parts := strings.Split(pattern, "*")
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	return regexp.MustCompile("^" + strings.Join(parts, "[^/]*") + "$")
}

func joinPlugin(dir, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(dir, p)
}

// ProcessAllowed reports whether the process permission lists command.
func ProcessAllowed(command string, allowed []string, pluginDir string) bool {
	path := isPath(command)
	cmd := command
	if path {
		cmd = unify(joinPlugin(pluginDir, command))
	}
	for _, e := range allowed {
		if e == "*" {
			return true
		}
		if isPath(e) != path {
			continue
		}
		pat := e
		if path {
			pat = unify(joinPlugin(pluginDir, e))
		}
		if globPattern(pat).MatchString(cmd) {
			return true
		}
	}
	return false
}

// FindProgram gives the file command runs, or "" when there is none.
func FindProgram(command, pluginDir string) string {
	if isPath(command) {
		p := joinPlugin(pluginDir, command)
		if isExecutable(p) {
			return p
		}
		return ""
	}
	exts := []string{""}
	if runtime.GOOS == "windows" && filepath.Ext(command) == "" {
		pathext := os.Getenv("PATHEXT")
		if pathext == "" {
			pathext = ".EXE;.CMD;.BAT"
		}
		exts = slices.DeleteFunc(strings.Split(pathext, ";"), func(e string) bool { return e == "" })
	}
	for _, d := range SearchPath() {
		for _, e := range exts {
			if p := filepath.Join(d, command+e); isExecutable(p) {
				return p
			}
		}
	}
	return ""
}

func isExecutable(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular() && (runtime.GOOS == "windows" || st.Mode()&0o111 != 0)
}

// SearchPath is where program names are looked up. Apps opened from the
// Finder don't get the shell's PATH, so the usual install folders are added.
func SearchPath() []string {
	var out []string
	add := func(d string) {
		if d != "" && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		add(d)
	}
	if runtime.GOOS == "windows" {
		return out
	}
	for _, d := range []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/bin"} {
		add(d)
	}
	if home := os.Getenv("HOME"); home != "" {
		for _, d := range []string{".local/bin", ".local/share/mise/shims", ".deno/bin", ".bun/bin", ".volta/bin", ".asdf/shims"} {
			add(filepath.Join(home, d))
		}
	}
	return out
}

func childEnvironment() []string {
	env := os.Environ()
	if runtime.GOOS == "windows" {
		return env
	}
	env = slices.DeleteFunc(env, func(e string) bool { return strings.HasPrefix(e, "PATH=") })
	return append(env, "PATH="+strings.Join(SearchPath(), string(os.PathListSeparator)))
}

const (
	maxStderr   = 64 << 10
	maxOutLines = 10000
)

// process is a program a plugin started.
type process struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser

	mu      sync.Mutex
	lines   []string
	readers []chan *string
	done    bool
	stderr  []byte
	mark    []byte        // follows what the program wrote to stderr, nil once read
	errRead chan struct{} // ends once all before mark is in stderr
	exited  chan struct{}
	code    int
	inMu    sync.Mutex
	inLast  chan struct{} // ends when the last thing asked of stdin is done
}

func startProcess(path string, args []string) (*process, error) {
	cmd := exec.Command(path, args...)
	cmd.Env = childEnvironment()
	ownGroup(cmd)
	// Pipes of the system rather than Go's: a program's own children may
	// keep them open after it ends, and Wait would wait for them.
	outR, outW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		outR.Close()
		outW.Close()
		return nil, err
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		outR.Close()
		outW.Close()
		errR.Close()
		errW.Close()
		return nil, err
	}
	cmd.Stdout, cmd.Stderr = outW, errW
	cmd.WaitDelay = 2 * time.Second
	mark := []byte(rand.Text())
	pr := &process{cmd: cmd, stdin: stdin, exited: make(chan struct{}), mark: mark, errRead: make(chan struct{})}
	err = cmd.Start()
	outW.Close()
	if err != nil {
		errW.Close()
		outR.Close()
		errR.Close()
		return nil, err
	}
	go func() {
		defer outR.Close()
		sc := bufio.NewScanner(outR)
		sc.Buffer(make([]byte, 64<<10), 16<<20)
		for sc.Scan() {
			pr.line(sc.Text())
		}
		pr.eof()
		_, _ = io.Copy(io.Discard, outR) // after a line too long, so the program can end
	}()
	go func() {
		defer errR.Close()
		_, _ = io.Copy((*stderrWriter)(pr), errR)
		pr.mu.Lock()
		defer pr.mu.Unlock()
		pr.markRead()
	}()
	go func() {
		_ = cmd.Wait()
		pr.code = cmd.ProcessState.ExitCode()
		// Its last words may still be in the pipe, and the plugin reads them once
		// it knows the program ended. The end of the pipe doesn't tell they are
		// read, as the program's children may hold it open; the mark does.
		_, _ = errW.Write(mark)
		errW.Close()
		<-pr.errRead
		close(pr.exited)
	}()
	return pr, nil
}

type stderrWriter process

func (w *stderrWriter) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	from := max(len(w.stderr)-len(w.mark), 0)
	w.stderr = append(w.stderr, b...)
	if w.mark != nil {
		if i := bytes.Index(w.stderr[from:], w.mark); i >= 0 {
			w.stderr = slices.Delete(w.stderr, from+i, from+i+len(w.mark))
			(*process)(w).markRead()
		}
	}
	if len(w.stderr) > maxStderr {
		w.stderr = append([]byte(nil), w.stderr[len(w.stderr)-maxStderr:]...)
	}
	return len(b), nil
}

// markRead tells stderr is read up to the mark, or cannot be. mu is held.
func (pr *process) markRead() {
	if pr.mark != nil {
		pr.mark = nil
		close(pr.errRead)
	}
}

func (pr *process) line(l string) {
	pr.mu.Lock()
	defer pr.mu.Unlock()
	if len(pr.readers) > 0 {
		r := pr.readers[0]
		pr.readers = pr.readers[1:]
		r <- &l
	} else if len(pr.lines) < maxOutLines {
		pr.lines = append(pr.lines, l)
	}
}

func (pr *process) eof() {
	pr.mu.Lock()
	defer pr.mu.Unlock()
	if pr.done {
		return
	}
	pr.done = true
	for _, r := range pr.readers {
		r <- nil
	}
	pr.readers = nil
}

// readLine gives the next line of output, or nil at its end.
func (pr *process) readLine() *string {
	pr.mu.Lock()
	if len(pr.lines) > 0 {
		l := pr.lines[0]
		pr.lines = pr.lines[1:]
		pr.mu.Unlock()
		return &l
	}
	if pr.done {
		pr.mu.Unlock()
		return nil
	}
	r := make(chan *string, 1)
	pr.readers = append(pr.readers, r)
	pr.mu.Unlock()
	return <-r
}

func (pr *process) pid() int { return pr.cmd.Process.Pid }

func (pr *process) errorOutput() string {
	pr.mu.Lock()
	defer pr.mu.Unlock()
	return string(pr.stderr)
}

func (pr *process) wait() int {
	<-pr.exited
	return pr.code
}

// toStdin runs do off the plugin's thread, after what was asked before it:
// input written and then closed reaches the program whole.
func (pr *process) toStdin(do func()) {
	pr.inMu.Lock()
	before, done := pr.inLast, make(chan struct{})
	pr.inLast = done
	pr.inMu.Unlock()
	go func() {
		defer close(done)
		if before != nil {
			<-before
		}
		do()
	}()
}

func (pr *process) write(text string) {
	pr.toStdin(func() { _, _ = io.WriteString(pr.stdin, text) })
}

func (pr *process) closeStdin() {
	pr.toStdin(func() { _ = pr.stdin.Close() })
}

// kill ends the program and the programs it started.
func (pr *process) kill() { killGroup(pr.cmd) }
