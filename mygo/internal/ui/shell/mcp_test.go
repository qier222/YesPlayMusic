package shell_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/mcpserver"
	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
)

// fakeMCP runs no server: it keeps what it was told.
type fakeMCP struct {
	applied []mcp.Config
	saved   []mcp.Config
	err     error
	counts  [2]int
	svc     *mcpserver.Service
}

func (f *fakeMCP) Apply(c mcp.Config) { f.applied = append(f.applied, c) }
func (f *fakeMCP) Running() bool {
	return f.err == nil && len(f.applied) > 0 && f.applied[len(f.applied)-1].Enabled
}
func (f *fakeMCP) Err() error    { return f.err }
func (f *fakeMCP) Sessions() int { return 1 }

func (f *fakeMCP) service() *mcpserver.Service {
	f.counts = [2]int{7, 15}
	f.svc = mcpserver.New(mcp.Defaults(), f, func(c mcp.Config) { f.saved = append(f.saved, c) },
		func(c mcp.Config) (int, int) { return f.counts[0], f.counts[1] })
	f.svc.Bridge = "/Apps/YesPlayMusic"
	return f.svc
}

func (f *fakeMCP) last() mcp.Config { return f.saved[len(f.saved)-1] }

func openMCP(t *testing.T) *window {
	w := open(t)
	w.click("设置")
	w.click("MCP")
	w.until(func() bool { return w.HasText("启用本地 MCP 服务") })
	return w
}

func TestTheMCPServerIsTurnedOnAndTold(t *testing.T) {
	w := openMCP(t)
	if !w.HasExactText("已停止") || !w.HasText("初始仅暴露 7 个核心工具 + 按需发现 15 个扩展工具") {
		t.Fatalf("shows %q", w.Texts())
	}
	w.click("启用本地 MCP 服务")
	if len(w.mcp.applied) != 1 || !w.mcp.last().Enabled {
		t.Fatalf("applied %+v", w.mcp.applied)
	}
	if !w.HasExactText("运行中 · http://127.0.0.1:18888/mcp") || !w.HasExactText("1 会话") {
		t.Fatalf("shows %q", w.Texts())
	}
	w.click("MCP 懒加载模式")
	if w.mcp.last().Lazy || !w.HasText("全量暴露当前音乐来源支持的全部 22 个工具") {
		t.Fatalf("lazy %+v; shows %q", w.mcp.last(), w.Texts())
	}
	w.click("只读安全模式")
	if !w.mcp.last().ReadOnly {
		t.Fatal("read-only off")
	}
	w.mcp.err = errors.New("address already in use")
	w.mcp.svc.Changed()
	w.step(0)
	if !w.HasExactText("端口 18888 启动失败：address already in use") {
		t.Fatalf("shows %q", w.Texts())
	}
}

// focusPort clicks the port's field, left of its button: its label is the
// row's too.
func (w *window) focusPort() {
	r, ok := w.Find("应用")
	if !ok {
		w.t.Fatalf("no apply button: %q", w.Texts())
	}
	w.ClickAt(ui.Point{X: r.X - 56, Y: r.Y + r.H/2})
	w.step(0)
	if !w.Focused("监听端口") {
		w.t.Fatal("the port isn't focused")
	}
}

func TestThePortIsCheckedAndApplied(t *testing.T) {
	w := openMCP(t)
	w.focusPort()
	w.Type("9")
	w.click("应用")
	if !w.HasText("端口号需在 1024 ~ 65535 之间") || w.mcp.svc.Config().Port != 18888 {
		t.Fatalf("shows %q", w.Texts())
	}
	w.focusPort()
	for range 5 {
		w.Key(0, ui.KeyBackspace)
	}
	w.Type("18931")
	w.click("应用")
	if !w.HasText("已更新端口为 18931") || w.mcp.last().Port != 18931 {
		t.Fatalf("port %d; shows %q", w.mcp.svc.Config().Port, w.Texts())
	}
}

func TestTheTokenIsShownCopiedAndReset(t *testing.T) {
	w := openMCP(t)
	if w.HasText("••••••••") {
		t.Fatal("a token shows with auth off")
	}
	w.click("要求 Bearer Token")
	token := w.mcp.last().Token
	if len(token) != 32 || !w.HasExactText(token[:8]+"••••••••"+token[28:]) {
		t.Fatalf("token %q; shows %q", token, w.Texts())
	}
	w.click("复制")
	if w.copied != token || !w.HasText("已复制 Bearer Token") {
		t.Fatalf("copied %q", w.copied)
	}
	w.click("重置")
	if w.mcp.last().Token == token {
		t.Fatal("the token is kept")
	}
	w.click("复制 HTTP 配置")
	if !strings.Contains(w.copied, w.mcp.last().Token) || !strings.Contains(w.copied, "http://127.0.0.1:18888/mcp") {
		t.Fatalf("copied %q", w.copied)
	}
}

func TestClientsAreToldWhenTheToolsChange(t *testing.T) {
	w := open(t)
	told := 0
	w.mcp.svc.OnTools = func() { told++ }
	w.mcp.counts = [2]int{9, 20}
	w.mcp.svc.Changed()
	w.step(0)
	if told != 1 {
		t.Fatalf("told %d times", told)
	}
	w.mcp.svc.Changed()
	w.step(0)
	if told != 1 {
		t.Fatalf("told %d times with nothing changed", told)
	}
}

func TestTheStdioBridgeConfigIsShownAndCopied(t *testing.T) {
	w := openMCP(t)
	if !w.HasText("Stdio 桥接配置（支持自动唤醒）") || !w.HasText(`"command": "/Apps/YesPlayMusic"`) {
		t.Fatalf("no stdio card in %q", w.Texts())
	}
	w.click("要求 Bearer Token")
	w.Wheel(w.middle("复制 HTTP 配置"), 0, 600, true, 0)
	w.step(time.Second)
	w.click("复制 Stdio 桥接配置")
	if !strings.Contains(w.copied, `"--mcp-stdio"`) || !strings.Contains(w.copied, w.mcp.last().Token) || !w.HasText("已复制 Stdio 桥接配置") {
		t.Fatalf("copied %q", w.copied)
	}
}
