package platform

import (
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const scutilSays = `
<dictionary> {
  ExceptionsList : <array> {
    0 : 192.168.0.0/16
    1 : 10.0.0.0/8
    2 : *.corp.example
    3 : nas
  }
  HTTPEnable : 1
  HTTPPort : 8888
  HTTPProxy : 127.0.0.1
  HTTPSEnable : 1
  HTTPSPort : 7890
  HTTPSProxy : 10.0.0.2
  SOCKSEnable : 1
  SOCKSPort : 8889
  SOCKSProxy : 127.0.0.1
}
`

func TestParseScutil(t *testing.T) {
	for _, c := range []struct{ out, proxy, direct string }{
		{scutilSays, "http://10.0.0.2:7890", "192.168.0.0/16,10.0.0.0/8,.corp.example,nas"},
		{strings.Replace(scutilSays, "HTTPSEnable : 1", "HTTPSEnable : 0", 1), "http://127.0.0.1:8888", "192.168.0.0/16,10.0.0.0/8,.corp.example,nas"},
		{"<dictionary> {\n  HTTPEnable : 0\n}", "", ""},
		{"", "", ""},
	} {
		if proxy, direct := parseScutil(c.out); proxy != c.proxy || direct != c.direct {
			t.Errorf("got %q and %q, want %q and %q", proxy, direct, c.proxy, c.direct)
		}
	}
}

func TestTheEnvironmentNamesTheProxyFirst(t *testing.T) {
	for _, c := range []struct {
		env   map[string]string
		proxy string
	}{
		{nil, "http://10.0.0.2:7890"},
		{map[string]string{"https_proxy": "http://mine:1"}, ""},
		{map[string]string{"HTTP_PROXY": "http://mine:1"}, ""},
		{map[string]string{"ALL_PROXY": "http://mine:1"}, "http://mine:1"},
		{map[string]string{"ALL_PROXY": "socks5://mine:1"}, ""},
	} {
		add := proxyEnv(func(k string) string { return c.env[k] }, func() string { return scutilSays })
		if add["HTTPS_PROXY"] != c.proxy || add["http_proxy"] != c.proxy {
			t.Errorf("with %v adds %v", c.env, add)
		}
	}
	add := proxyEnv(func(k string) string { return map[string]string{"NO_PROXY": "a"}[k] }, func() string { return scutilSays })
	if _, changed := add["NO_PROXY"]; changed {
		t.Error("replaces the user's NO_PROXY")
	}
}

// Go reads the environment once, so this asks from a process of its own.
func TestRequestsHeedTheProxy(t *testing.T) {
	hosts := []string{"https://music.example.org/", "http://193.168.1.1/", "https://corp.example.com/", "http://nas2/",
		"http://localhost/", "http://127.0.0.1/", "http://printer.local/", "http://192.168.1.5/", "http://10.9.9.9/", "http://a.corp.example/", "http://nas/"}
	if os.Getenv("YPM_TEST_PROXY") != "" {
		for i, h := range hosts {
			req, _ := http.NewRequest(http.MethodGet, h, nil)
			u, err := http.ProxyFromEnvironment(req)
			if through := u != nil && u.Host == "10.0.0.2:7890"; err != nil || through != (i < 4) {
				t.Errorf("%s goes through %v: %v", h, u, err)
			}
		}
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRequestsHeedTheProxy$")
	cmd.Env = []string{"YPM_TEST_PROXY=1"}
	for k, v := range proxyEnv(func(string) string { return "" }, func() string { return scutilSays }) {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}
