package online

import (
	"errors"
	"log"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// When the first pages of the source in use are fetched ahead of being opened:
// a while after it came to be in use, then time and again, for them to be new.
// It is put off by as much as the former while there is something to wait for.
const (
	idleAfter = 2 * time.Second
	idleEvery = 5 * time.Minute
)

// idle is what fetches the first pages ahead; main thread.
type idle struct {
	turn    int
	renewed *ui.Signal[int]
}

// FetchIdle has Home and Discover of a source fetched while nothing else is,
// from now on, "" for none; on the main thread. What is fetched is kept as if
// the page had been opened, and a page that shows changes with it.
func (c *Content) FetchIdle(source string) {
	c.idle.turn++
	if source != "" {
		c.idleIn(c.idleAfter(), c.idle.turn, source)
	}
}

func (c *Content) idleAfter() time.Duration {
	if c.IdleAfter > 0 {
		return c.IdleAfter
	}
	return idleAfter
}

func (c *Content) idleIn(after time.Duration, turn int, source string) {
	time.AfterFunc(after, func() {
		c.Post(func() {
			if turn != c.idle.turn {
				return
			}
			keys := c.idlePages(source)
			go func() {
				next := c.idleAfter()
				if c.fetchIdle(keys) {
					next = max(c.IdleEvery, next)
					if c.IdleEvery == 0 {
						next = idleEvery
					}
				}
				c.Post(func() {
					if turn == c.idle.turn {
						c.idleIn(next, turn, source)
					}
				})
			}()
		})
	})
}

// idlePage is a page fetched ahead.
type idlePage struct {
	key    string
	policy Policy
	fetch  func() (*model.Browse, error)
}

func (c *Content) idlePages(source string) []idlePage {
	var out []idlePage
	if c.SourceCan(source, string(plugin.OpHome)) {
		out = append(out, idlePage{c.key(source, "home"), PolicyHome, c.home(source)})
	}
	if c.SourceCan(source, string(plugin.OpBrowse)) {
		out = append(out, idlePage{c.key(source, "browse/"), PolicyBrowse, c.browse(source, "")})
	}
	return out
}

// fetchIdle fetches the pages that are not fresh one after another, and
// reports whether it got through them: it gives up once something else is
// fetched, a page that shows or the song playing.
func (c *Content) fetchIdle(pages []idlePage) bool {
	for _, p := range pages {
		if _, age, ok := c.Data.peek(p.key, p.policy); ok && age < p.policy.Fresh || c.Data.waits(p.key) {
			continue
		}
		if c.Data.busy() || c.Busy != nil && c.Busy() {
			return false
		}
		if _, err := Get(c.Data, p.key, p.policy, p.fetch); err != nil {
			if gone := (*model.SourceMissing)(nil); !errors.As(err, &gone) {
				log.Printf("online: %s ahead: %v", p.key, err)
			}
			continue
		}
		c.Post(func() { r := c.renewed(); r.Set(r.Peek() + 1) })
	}
	return true
}

func (c *Content) renewed() *ui.Signal[int] {
	if c.idle.renewed == nil {
		c.idle.renewed = ui.NewSignal(0)
	}
	return c.idle.renewed
}

// Renew keeps a page that shows up to what is fetched ahead, for as long as
// what it is called in is there.
func Renew[T any](c *Content, r *Result[T]) {
	ui.Watch(c.renewed().Get, func(now, _ int) {
		if now > 0 {
			r.renew()
		}
	})
}
