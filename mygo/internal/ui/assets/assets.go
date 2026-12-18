// Package assets embeds the fonts and icons of the interface. They are copies
// of those in the repository's assets folder, which go:embed cannot reach.
package assets

import (
	"embed"
	"fmt"
	"path"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed fonts/*.ttf icons/*/*.svg plugins/*.png app_icon.png
var files embed.FS

// FontFamily is the family name that the face in fonts/<name>-<weight>.ttf is
// registered under. Each face has a family of its own: MyGo does not find the
// 900 ones by their weight, as the fonts call it by another number.
func FontFamily(name string, weight int) string {
	return fmt.Sprintf("ypm-%s-%d", name, weight)
}

// RegisterFonts makes the fonts known to the text system. It is called once,
// before the first window.
func RegisterFonts() error {
	fonts, err := files.ReadDir("fonts")
	if err != nil {
		return err
	}
	for _, f := range fonts {
		data, err := files.ReadFile(path.Join("fonts", f.Name()))
		if err != nil {
			return err
		}
		if err := ui.RegisterFont(data, "ypm-"+strings.TrimSuffix(f.Name(), ".ttf")); err != nil {
			return fmt.Errorf("assets: %s: %w", f.Name(), err)
		}
	}
	return nil
}

var icons sync.Map // file name → *ui.SVG

// Icon returns the icon drawn for a size of 16, 20 or 24. It takes the color
// of the text around it.
func Icon(name string, size int) *ui.SVG {
	file := fmt.Sprintf("icons/%d/%s.svg", size, name)
	if svg, ok := icons.Load(file); ok {
		return svg.(*ui.SVG)
	}
	data, err := files.ReadFile(file)
	if err != nil {
		panic(err) // a misspelled name
	}
	svg, _ := icons.LoadOrStore(file, ui.MustParseSVG(data))
	return svg.(*ui.SVG)
}

var pluginIcons sync.Map // id → ui.ImageSource, nil when there is none

// PluginIcon is the icon the app has of an official plugin, or nil.
func PluginIcon(id string) ui.ImageSource {
	if v, ok := pluginIcons.Load(id); ok {
		src, _ := v.(ui.ImageSource)
		return src
	}
	var src ui.ImageSource
	if data, err := files.ReadFile("plugins/" + id + ".png"); err == nil {
		src, _ = ui.DecodeImage(data)
	}
	pluginIcons.Store(id, src)
	return src
}

var appIcon = sync.OnceValue(func() ui.ImageSource {
	data, _ := files.ReadFile("app_icon.png")
	src, _ := ui.DecodeImage(data)
	return src
})

// AppIcon is the app's icon.
func AppIcon() ui.ImageSource { return appIcon() }

// AppIconPNG is the app's icon as PNG data, for the system to show.
func AppIconPNG() []byte {
	data, _ := files.ReadFile("app_icon.png")
	return data
}
