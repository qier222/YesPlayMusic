//go:build !windows

package plugin

import (
	"strconv"
	"syscall"
	"testing"
	"time"
)

func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

func waitDone(t *testing.T, pr *process) {
	t.Helper()
	done := make(chan struct{})
	go func() { pr.wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("wait never ended")
	}
}

func TestKillEndsWhatTheProgramStarted(t *testing.T) {
	pr, err := startProcess("/bin/sh", []string{"-c", "sleep 30 & echo $!; wait"})
	if err != nil {
		t.Fatal(err)
	}
	l := pr.readLine()
	if l == nil {
		t.Fatal("no pid")
	}
	child, _ := strconv.Atoi(*l)
	t.Cleanup(func() { _ = syscall.Kill(child, syscall.SIGKILL) })
	pr.kill()
	waitDone(t, pr)
	deadline := time.Now().Add(2 * time.Second)
	for alive(child) && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if alive(child) {
		t.Error("the program's own child outlived it")
	}
}

func TestWaitEndsWhileAChildHoldsTheOutput(t *testing.T) {
	pr, err := startProcess("/bin/sh", []string{"-c", "sleep 30 & echo $!; echo bye >&2; exit 4"})
	if err != nil {
		t.Fatal(err)
	}
	l := pr.readLine()
	child, _ := strconv.Atoi(*l)
	t.Cleanup(func() { _ = syscall.Kill(child, syscall.SIGKILL) })
	waitDone(t, pr)
	if pr.code != 4 {
		t.Errorf("code %d", pr.code)
	}
}

// The plugin reads what a program said of its failure once it ended, so wait
// doesn't end before that is read, however late the reader gets to run.
func TestWaitEndsWithTheErrorsRead(t *testing.T) {
	for _, script := range []string{"echo oops >&2; exit 3", "sleep 30 >/dev/null & echo oops >&2; exit 3"} {
		pr, err := startProcess("/bin/sh", []string{"-c", script})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(pr.kill)
		pr.mu.Lock() // holds the reader up
		select {
		case <-pr.exited:
			t.Error("wait ended with the errors unread")
		case <-time.After(300 * time.Millisecond):
		}
		pr.mu.Unlock()
		waitDone(t, pr)
		if got := pr.errorOutput(); got != "oops\n" || pr.code != 3 {
			t.Errorf("%q, code %d", got, pr.code)
		}
	}
}
