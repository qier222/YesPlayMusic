package pages

import (
	"testing"

	s "github.com/egoist/mygo/style"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

func TestTheAlbumFooterHasTheDateAndCopyright(t *testing.T) {
	l10n.Set("en")
	t.Cleanup(func() { l10n.Set("zh") })
	for _, c := range []struct {
		a    model.Album
		want string
	}{
		{model.Album{Released: "2006-10-27", Year: 2006, Copyright: "℗ 2006 X"}, l10n.AlbumReleasedOn(l10n.DateYearMonthDay(2006, 10, 27)) + "\n℗ 2006 X"},
		{model.Album{Released: "2006", Year: 2006}, l10n.ReleasedIn(2006)},
		{model.Album{}, ""},
	} {
		if got := albumFooterText(&c.a); got != c.want {
			t.Errorf("footer of %+v = %q, want %q", c.a, got, c.want)
		}
	}
}

// The secondary text of an album page is white with an opacity, as in
// Flutter, so the cover's color under it shows through: on black it is
// Muted and Faint, on a red or a blue cover it takes their tint.
func TestAlbumTextLetsTheCoverShowThrough(t *testing.T) {
	for _, c := range []struct {
		name  string
		color s.Color
		alpha uint8
	}{{"muted", detailMuted, 161}, {"faint", detailFaint, 133}} {
		if c.color.R != 255 || c.color.G != 255 || c.color.B != 255 || c.color.A != c.alpha {
			t.Errorf("%s = %+v, want white at %d/255", c.name, c.color, c.alpha)
		}
	}
}
