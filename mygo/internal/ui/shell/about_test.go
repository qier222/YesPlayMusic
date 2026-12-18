package shell_test

import (
	"slices"
	"testing"
)

// The about settings check for an update, and open the download, the project
// and the logs.
func TestAboutChecksForAnUpdate(t *testing.T) {
	w := open(t)
	w.click("设置")
	w.click("关于")
	w.until(func() bool { return w.HasText("版本 3.1.1") })
	w.click("检查更新")
	w.until(func() bool { return w.HasText("下载 3.2.0") })
	w.click("下载 3.2.0")
	w.click("打开")
	w.click("打开文件夹")
	w.step(0)
	if want := []string{"https://example.invalid/3.2.0", "https://github.com/qier222/YesPlayMusic", "/tmp/ypm-logs"}; !slices.Equal(w.opened, want) {
		t.Errorf("opened %q", w.opened)
	}
	w.click("自动检查更新")
	w.step(0)
	if !w.updater.AutoCheck() {
		t.Error("automatic check still off")
	}
	w.updater.Stop()
}
