package model

import (
	"reflect"
	"sync"
)

// maxImageSets is how many images are known in sizes; songs, albums and
// artists seen again are known again.
const maxImageSets = 20000

// imageSets are the sizes of the online images seen, by their canonical URL:
// what shows a cover knows its URL and how large it draws it.
var imageSets = struct {
	sync.RWMutex
	now, before map[string]ImageSet // before goes once now is full
}{now: map[string]ImageSet{}}

// KnowImage remembers the sizes there are of the image at url.
func KnowImage(url string, set ImageSet) {
	if url == "" || set == (ImageSet{}) {
		return
	}
	m := &imageSets
	m.Lock()
	defer m.Unlock()
	if m.now[url] == set {
		return
	}
	if len(m.now) >= maxImageSets/2 {
		m.before, m.now = m.now, map[string]ImageSet{}
	}
	m.now[url] = set
}

// SizesOf is the sizes known of the image at url, none when it has one size.
func SizesOf(url string) (set ImageSet, known bool) {
	m := &imageSets
	m.RLock()
	defer m.RUnlock()
	if set, known = m.now[url]; !known {
		set, known = m.before[url]
	}
	return set, known
}

// ImageAt is the URL to load of the image at url for showing it px pixels
// wide: the smallest size that is enough, url itself when it has no sizes.
func ImageAt(url string, px int) string {
	if set, known := SizesOf(url); known {
		return set.Pick(px, url)
	}
	return url
}

// KnowImages remembers the sizes of the images in what was read from disk:
// those of the structs in v that have Images, by their Cover or Image.
func KnowImages(v any) { knowImages(reflect.ValueOf(v)) }

func knowImages(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			knowImages(v.Elem())
		}
	case reflect.Slice:
		switch v.Type().Elem().Kind() {
		case reflect.Pointer, reflect.Interface, reflect.Struct, reflect.Slice:
			for i := range v.Len() {
				knowImages(v.Index(i))
			}
		}
	case reflect.Struct:
		var url string
		var set ImageSet
		for i := range v.NumField() {
			f, is := v.Field(i), v.Type().Field(i)
			switch {
			case !is.IsExported():
			case f.Kind() == reflect.String:
				if is.Name == "Cover" || is.Name == "Image" {
					url = f.String()
				}
			case f.Type() == reflect.TypeFor[ImageSet]():
				set = f.Interface().(ImageSet)
			default:
				knowImages(f)
			}
		}
		KnowImage(url, set)
	}
}
