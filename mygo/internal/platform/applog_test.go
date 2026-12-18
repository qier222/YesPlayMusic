package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readLog(t *testing.T, dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "app.log"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestABigLogIsRotatedOnStart(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "app.log"), []byte(strings.Repeat("x", LogRotateBytes+1)), 0o600)
	l, err := OpenLog(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	l.Line("I", "new")
	if st, err := os.Stat(filepath.Join(dir, "app.1.log")); err != nil || st.Size() != LogRotateBytes+1 {
		t.Errorf("rotated: %v", err)
	}
	if got := readLog(t, dir); !strings.HasSuffix(got, " I new\n") || len(got) > 100 {
		t.Errorf("log %q", got)
	}
}

func TestARunIsCapped(t *testing.T) {
	dir := t.TempDir()
	l, _ := OpenLog(dir)
	defer l.Close()
	big := strings.Repeat("y", 1<<20)
	for range 6 {
		l.Line("I", big)
	}
	l.Line("I", "after")
	text := readLog(t, dir)
	if len(text) >= LogSessionBytes+200 || !strings.Contains(text, "Log limit reached") || strings.Contains(text, "after") {
		t.Errorf("%d bytes", len(text))
	}
}

func TestCredentialsAreMasked(t *testing.T) {
	for in, want := range map[string]string{
		"Cookie: MUSIC_U=abc; os=pc\nnext line":                                                            "Cookie: ***\nnext line",
		"headers {authorization: Bearer xyz}":                                                              "headers {authorization: ***",
		"GET /a?access_token=t1&id=3&password=pw done":                                                     "GET /a?access_token=***&id=3&password=*** done",
		`{"token": "t2", "name": "晚风", "Password":"x"}`:                                                    `{"token": "***", "name": "晚风", "Password":"***"}`,
		"播放 晚风 失败：404":                                                                                     "播放 晚风 失败：404",
		`artwork: https://c.test/a/b.jpg?sig=s1&vkey=k: Get "https://c.test/a/b.jpg?sig=s1&vkey=k#f": EOF`: `artwork: https://c.test/a/b.jpg?*** Get "https://c.test/a/b.jpg?***": EOF`,
		"proxy http://me:pw@10.0.0.1:80/ off":                                                              "proxy http://***@10.0.0.1:80/ off",
		"open https://c.test/a.jpg: 404":                                                                   "open https://c.test/a.jpg: 404",
	} {
		if got := Redact(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
	dir := t.TempDir()
	l, _ := OpenLog(dir)
	defer l.Close()
	l.Write([]byte("set-cookie: sid=1\n"))
	if got := readLog(t, dir); !strings.HasSuffix(got, " I set-cookie: ***\n") {
		t.Errorf("log %q", got)
	}
	if l.Dir() != dir {
		t.Error(l.Dir())
	}
}
