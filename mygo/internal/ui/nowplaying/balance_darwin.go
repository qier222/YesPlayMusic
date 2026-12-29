package nowplaying

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// Load NaturalLanguage only when a wrapped line needs segmentation.
// The caller stays on the UI thread and only supplies BMP Han characters.
func init() {
	hanTokens = systemHanTokens
}

var tokenizerClass = sync.OnceValue(func() objc.ID {
	if _, err := purego.Dlopen("/System/Library/Frameworks/NaturalLanguage.framework/NaturalLanguage", purego.RTLD_LAZY|purego.RTLD_LOCAL); err != nil {
		return 0
	}
	return objc.ID(objc.GetClass("NLTokenizer"))
})

func systemHanTokens(text string, visit func(int, int)) {
	class := tokenizerClass()
	if class == 0 {
		return
	}
	alloc, release := objc.RegisterName("alloc"), objc.RegisterName("release")
	tokens := class.Send(alloc).Send(objc.RegisterName("initWithUnit:"), uintptr(0))
	if tokens == 0 {
		return
	}
	defer tokens.Send(release)
	str := objc.ID(objc.GetClass("NSString")).Send(alloc).Send(objc.RegisterName("initWithUTF8String:"), text)
	if str == 0 {
		return
	}
	defer str.Send(release)
	tokens.Send(objc.RegisterName("setString:"), str)
	lookup := objc.RegisterName("tokenRangeAtIndex:")
	type bounds struct{ Start, Length uintptr }
	for i, n := uintptr(0), uintptr(len([]rune(text))); i < n; {
		span := objc.Send[bounds](tokens, lookup, i)
		if span.Start != i || span.Length == 0 || span.Length > n-i {
			return
		}
		visit(int(i), int(i+span.Length))
		i += span.Length
	}
}
