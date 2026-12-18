package platform

import (
	"net"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
)

// UseSystemProxy has the app's requests go through the proxy of the macOS
// settings, which neither Go nor libmpv reads. It puts it in the environment,
// where Go's clients look and the programs of plugins inherit it. A proxy the
// environment already names is the user's choice and stays.
func UseSystemProxy() {
	for name, value := range proxyEnv(os.Getenv, func() string {
		if runtime.GOOS != "darwin" {
			return ""
		}
		out, _ := exec.Command("/usr/sbin/scutil", "--proxy").Output()
		return string(out)
	}) {
		_ = os.Setenv(name, value)
	}
}

// proxyEnv is what to add to the environment.
func proxyEnv(getenv func(string) string, scutil func() string) map[string]string {
	named := func(name string) string {
		if v := getenv(name); v != "" {
			return v
		}
		return getenv(strings.ToLower(name))
	}
	if named("HTTPS_PROXY") != "" || named("HTTP_PROXY") != "" {
		return nil
	}
	proxy, direct := named("ALL_PROXY"), ""
	if proxy == "" {
		proxy, direct = parseScutil(scutil())
	} else if !strings.HasPrefix(proxy, "http://") {
		return nil // Go's clients read the two others alone, and a SOCKS proxy is none of theirs
	}
	if proxy == "" {
		return nil
	}
	add := map[string]string{}
	set := func(name, value string) {
		add[name], add[strings.ToLower(name)] = value, value
	}
	set("HTTPS_PROXY", proxy)
	set("HTTP_PROXY", proxy)
	if named("NO_PROXY") == "" {
		set("NO_PROXY", strings.Trim("localhost,127.0.0.1,::1,.local,"+direct, ","))
	}
	return add
}

var (
	scutilLine = regexp.MustCompile(`(?m)^\s*(\w+) : (.+)$`)
	scutilList = regexp.MustCompile(`ExceptionsList : <array> \{([^}]*)\}`)
)

// parseScutil reads what "scutil --proxy" prints: the HTTPS proxy, else the
// HTTP one, and the hosts reached without it as NO_PROXY lists them.
func parseScutil(out string) (proxy, direct string) {
	values := map[string]string{}
	for _, m := range scutilLine.FindAllStringSubmatch(scutilList.ReplaceAllString(out, ""), -1) {
		values[m[1]] = strings.TrimSpace(m[2])
	}
	for _, kind := range []string{"HTTPS", "HTTP"} {
		host, port := values[kind+"Proxy"], values[kind+"Port"]
		if values[kind+"Enable"] == "1" && host != "" && port != "" {
			proxy = "http://" + net.JoinHostPort(host, port)
			break
		}
	}
	if proxy == "" {
		return "", ""
	}
	var hosts []string
	if list := scutilList.FindStringSubmatch(out); list != nil {
		for _, m := range scutilLine.FindAllStringSubmatch(list[1], -1) {
			hosts = append(hosts, strings.TrimPrefix(strings.TrimSpace(m[2]), "*"))
		}
	}
	return proxy, strings.Join(hosts, ",")
}
