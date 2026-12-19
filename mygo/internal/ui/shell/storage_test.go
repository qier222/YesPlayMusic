package shell_test

import (
	"slices"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestSettingsClearTheChosenCaches(t *testing.T) {
	w := open(t)
	w.click("设置")
	w.click("通用")
	w.until(func() bool { return w.HasExactText("623 MB") })
	for _, want := range []string{"API 3.0 MB", "音频 600 MB", "图片 20 MB"} {
		if !w.HasExactText(want) {
			t.Errorf("no %q: %q", want, w.Texts())
		}
	}
	w.clickScrolled("清除缓存")
	w.until(func() bool { return w.HasExactText("封面取色缓存") })
	w.click("清除")
	w.until(func() bool { return w.HasText("已清除 620 MB 缓存") })
	if !slices.Equal(w.cleared, []model.CacheKind{model.CacheImages, model.CacheAudio}) {
		t.Errorf("cleared %v", w.cleared)
	}
	w.until(func() bool { return w.HasExactText("3.0 MB") })
}
