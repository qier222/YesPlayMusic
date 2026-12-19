package widget

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// RatingLabel gives a row or card an accessible name even when its
// children are not read separately.
func RatingLabel(title string, rating model.ContentRating) string {
	if rating == model.ContentExplicit {
		return title + " · " + l10n.ExplicitContent()
	}
	return title
}

// ExplicitBadge marks only content rated explicit by its source.
func ExplicitBadge(rating model.ContentRating) {
	if rating != model.ContentExplicit {
		return
	}
	label := l10n.ExplicitContent()
	// E is the content rating symbol, not a translation of the label.
	ui.Row().Label(label).Tooltip(label).Style(
		s.Height(17), s.PaddingX(4), s.Radius(4), s.Align(s.Center), s.NoShrink(true), s.Background(theme.Raised),
	).Children(func() { ui.Text("E").Style(theme.Text(11, 800, theme.Body), s.TextColor(theme.Ink)) })
}

// RatedTitle leaves unrated titles as-is and keeps the badge visible when
// a long title has to shrink.
func RatedTitle(title string, rating model.ContentRating, style ...s.Attr) {
	if rating != model.ContentExplicit {
		ui.Text(title).Style(style...)
		return
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
		ui.Text(title).Style(s.Of(style...), s.MinWidth(0))
		ExplicitBadge(rating)
	})
}
