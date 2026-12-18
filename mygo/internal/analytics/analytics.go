// Package analytics sends anonymous usage stats, as the Flutter version does,
// to a Google Analytics 4 /g/collect endpoint: which pages open, which source
// plays, plugin changes, MCP use, and once a day the system, the settings and
// the plugins. No songs, accounts, search terms or file paths. Events wait in
// a queue and go out together every 30 seconds, and as the app quits.
package analytics

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Collect is Google Analytics' endpoint.
const Collect = "https://www.google-analytics.com/g/collect"

// SessionTimeout is how long idle starts a new session.
const SessionTimeout = 30 * time.Minute

// Event is a name and its parameters: strings, or numbers sent as numbers.
type Event struct {
	Name   string
	Params map[string]any
}

// Options set up a Client.
type Options struct {
	// Endpoint is where events go, Collect in a release; MeasurementID is
	// the GA4 stream. Without both the client sends nothing.
	Endpoint, MeasurementID string
	// File keeps the choice, the client ID and the count of sessions.
	File       string
	AppVersion string
	// Locale is the system's, as zh_CN.UTF-8 or en-US.
	Locale string
	// UserAgent is a browser's for the system, which GA4 needs to take a
	// hit and tell its system.
	UserAgent string
	// Screen is the screen's size in points, as 1512x982, or "".
	Screen func() string
	Client *http.Client
	Now    func() time.Time
	// Every is how long events wait to go out together; Daily how long
	// after Start the daily events first go. 30 seconds when zero.
	Every, Daily time.Duration
}

// Client queues events and sends them.
type Client struct {
	o Options

	mu           sync.Mutex
	enabled      bool
	clientID     string
	firstVisit   bool
	sessions     int
	session      int64
	hits         int
	last         time.Time
	queue        []Event
	flushTimer   *time.Timer
	dailyTimer   *time.Timer
	daily        func() []Event
	mcpCalls     int
	mcpErrors    int
	mcpSessions  int
	mcpTools     map[string]int
	sending      sync.Mutex
	stoppedDaily bool
}

// New reads what File kept. Sending is on unless the user turned it off.
func New(o Options) *Client {
	if o.Client == nil {
		o.Client = &http.Client{Timeout: 30 * time.Second}
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Every == 0 {
		o.Every = 30 * time.Second
	}
	if o.Daily == 0 {
		o.Daily = 30 * time.Second
	}
	c := &Client{o: o, enabled: true, mcpTools: map[string]int{}}
	if b, err := os.ReadFile(o.File); err == nil {
		var j map[string]any
		if json.Unmarshal(b, &j) == nil {
			if on, ok := j["enabled"].(bool); ok {
				c.enabled = on
			}
			if id, ok := j["clientId"].(string); ok {
				c.clientID = id
			}
			if n, ok := j["sessionCount"].(float64); ok {
				c.sessions = int(n)
			}
		}
	}
	return c
}

// Enabled is the user's choice.
func (c *Client) Enabled() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.enabled
}

func (c *Client) active() bool {
	return c.enabled && c.o.Endpoint != "" && c.o.MeasurementID != ""
}

// Start begins a session and, while sending is on, the daily events: the
// system and what daily returns (the settings, the plugins), first after
// Options.Daily, as the plugins have loaded, then every day.
func (c *Client) Start(daily func() []Event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.daily = daily
	now := c.o.Now()
	c.session, c.last = now.Unix(), now
	if c.clientID == "" {
		// As GA on the web: a random number, then the first run's time.
		n, _ := rand.Int(rand.Reader, big.NewInt(1<<31))
		c.clientID = fmt.Sprintf("%d.%d", n.Int64(), c.session)
		c.firstVisit = true
	}
	c.sessions++
	if c.firstVisit {
		// GA4 counts a user as new only by first_open, ahead of what the
		// window told before Start.
		c.queue = append([]Event{{Name: "first_open"}}, c.queue...)
	}
	c.save()
	c.schedule()
}

// schedule (re)starts the daily events; c.mu is held.
func (c *Client) schedule() {
	if c.dailyTimer != nil {
		c.dailyTimer.Stop()
		c.dailyTimer = nil
	}
	if !c.active() || c.daily == nil || c.stoppedDaily {
		return
	}
	var tick func()
	tick = func() {
		c.Daily()
		c.mu.Lock()
		if c.dailyTimer != nil && !c.stoppedDaily {
			c.dailyTimer = time.AfterFunc(24*time.Hour, tick)
		}
		c.mu.Unlock()
	}
	c.dailyTimer = time.AfterFunc(c.o.Daily, tick)
}

// Daily queues the daily events now.
func (c *Client) Daily() {
	c.mu.Lock()
	daily := c.daily
	mcp := c.takeMCP()
	c.mu.Unlock()
	if daily != nil {
		for _, e := range daily() {
			c.Event(e.Name, e.Params)
		}
	}
	if mcp != nil {
		c.Event("mcp_daily", mcp)
	}
}

// SetEnabled keeps the choice; off drops what waits to go.
func (c *Client) SetEnabled(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = on
	if !on {
		c.queue = nil
	}
	c.save()
	c.schedule()
}

// Event queues an event while sending is on. Strings over 100 characters
// are cut, as GA4 takes no more.
func (c *Client) Event(name string, params map[string]any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.active() {
		return
	}
	c.rotate()
	c.queue = append(c.queue, Event{Name: name, Params: params})
	if c.flushTimer == nil {
		c.flushTimer = time.AfterFunc(c.o.Every, func() { c.Flush(0) })
	}
}

// rotate starts a new session after SessionTimeout idle or past midnight;
// c.mu is held.
func (c *Client) rotate() {
	now := c.o.Now()
	if c.last.IsZero() {
		// Before Start, which begins the session.
		return
	}
	if Rotates(c.last, now) {
		c.session = now.Unix()
		c.sessions++
		c.hits = 0
		c.save()
	}
	c.last = now
}

// Rotates reports whether a new session starts: idle past SessionTimeout, or
// past local midnight.
func Rotates(last, now time.Time) bool {
	if now.Before(last) {
		return false
	}
	if now.Sub(last) >= SessionTimeout {
		return true
	}
	ly, lm, ld := last.Date()
	ny, nm, nd := now.Date()
	return ly != ny || lm != nm || ld != nd
}

// RecordMCPCall counts a tool call for the day's mcp_daily event, sent on
// its own never.
func (c *Client) RecordMCPCall(tool string, failed bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mcpCalls++
	if failed {
		c.mcpErrors++
	}
	c.mcpTools[tool]++
}

// MCPSession tells of an MCP client that connected, as mcp_session_start
// and in the day's count.
func (c *Client) MCPSession(client string) {
	if client = strings.TrimSpace(client); client == "" {
		client = "unknown"
	}
	c.mu.Lock()
	c.mcpSessions++
	c.mu.Unlock()
	c.Event("mcp_session_start", map[string]any{"client_name": client})
}

// takeMCP takes the MCP counts since the last time, nil with none; c.mu is
// held.
func (c *Client) takeMCP() map[string]any {
	if c.mcpCalls == 0 && c.mcpSessions == 0 {
		return nil
	}
	m := map[string]any{"calls": c.mcpCalls, "errors": c.mcpErrors, "sessions": c.mcpSessions, "tools": ToolList(c.mcpTools, 100)}
	c.mcpCalls, c.mcpErrors, c.mcpSessions = 0, 0, 0
	c.mcpTools = map[string]int{}
	return m
}

// ToolList is the most called tools, comma separated, within max
// characters; ties go by name.
func ToolList(counts map[string]int, max int) string {
	names := make([]string, 0, len(counts))
	for n := range counts {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if counts[names[i]] != counts[names[j]] {
			return counts[names[i]] > counts[names[j]]
		}
		return names[i] < names[j]
	})
	var b strings.Builder
	for _, n := range names {
		extra := len(n)
		if b.Len() > 0 {
			extra++
		}
		if b.Len()+extra > max {
			break
		}
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(n)
	}
	return b.String()
}

// Flush sends what waits, in batches of 20, giving up after timeout (none
// when 0).
func (c *Client) Flush(timeout time.Duration) {
	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	c.sending.Lock()
	defer c.sending.Unlock()
	for {
		c.mu.Lock()
		if c.flushTimer != nil {
			c.flushTimer.Stop()
			c.flushTimer = nil
		}
		if !c.active() || c.clientID == "" {
			c.queue = nil
		}
		if len(c.queue) == 0 {
			c.mu.Unlock()
			return
		}
		batch := c.queue[:min(20, len(c.queue))]
		c.queue = c.queue[len(batch):]
		c.hits++
		first := c.firstVisit && c.hits == 1
		if first {
			c.firstVisit = false
		}
		u := c.collectURL(c.hits, first)
		c.mu.Unlock()
		c.post(ctx, u, Encode(batch, c.o.AppVersion))
		if ctx.Err() != nil {
			return
		}
	}
}

// Stop ends the daily events.
func (c *Client) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stoppedDaily = true
	if c.dailyTimer != nil {
		c.dailyTimer.Stop()
		c.dailyTimer = nil
	}
}

// collectURL is the address of a batch; c.mu is held.
func (c *Client) collectURL(hit int, first bool) string {
	q := url.Values{}
	q.Set("v", "2")
	q.Set("tid", c.o.MeasurementID)
	q.Set("cid", c.clientID)
	q.Set("sid", strconv.FormatInt(c.session, 10))
	q.Set("sct", strconv.Itoa(c.sessions))
	q.Set("seg", "1")
	q.Set("_s", strconv.Itoa(hit))
	if hit == 1 {
		q.Set("_ss", "1")
	}
	if first {
		q.Set("_fv", "1")
	}
	if ul := Locale(c.o.Locale); ul != "" {
		q.Set("ul", ul)
	}
	if c.o.Screen != nil {
		if sr := c.o.Screen(); sr != "" {
			q.Set("sr", sr)
		}
	}
	q.Set("dl", "https://app.yesplaymusic/")
	q.Set("dt", "YesPlayMusic")
	return c.o.Endpoint + "?" + q.Encode()
}

func (c *Client) post(ctx context.Context, u, body string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewBufferString(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	if c.o.UserAgent != "" {
		req.Header.Set("User-Agent", c.o.UserAgent)
	}
	res, err := c.o.Client.Do(req)
	if err != nil {
		return
	}
	res.Body.Close()
}

// save keeps the choice and who sends; c.mu is held. Other keys stay.
func (c *Client) save() {
	if c.o.File == "" {
		return
	}
	j := map[string]any{}
	if b, err := os.ReadFile(c.o.File); err == nil {
		_ = json.Unmarshal(b, &j)
	}
	j["enabled"] = c.enabled
	j["clientId"] = c.clientID
	j["sessionCount"] = c.sessions
	b, err := json.Marshal(j)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(c.o.File), 0o755)
	tmp := c.o.File + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		_ = os.Rename(tmp, c.o.File)
	}
}

// Encode is the body of a batch: a line of form values for each event, with
// the app's version on each, numbers as epn. and strings as ep.
func Encode(events []Event, version string) string {
	lines := make([]string, len(events))
	for i, e := range events {
		q := url.Values{}
		q.Set("en", e.Name)
		q.Set("_et", "100")
		q.Set("ep.app_version", version)
		for k, v := range e.Params {
			switch n := v.(type) {
			case int:
				q.Set("epn."+k, strconv.Itoa(n))
			case int64:
				q.Set("epn."+k, strconv.FormatInt(n, 10))
			case float64:
				q.Set("epn."+k, strconv.FormatFloat(n, 'f', -1, 64))
			default:
				s := fmt.Sprint(v)
				if r := []rune(s); len(r) > 100 {
					s = string(r[:100])
				}
				q.Set("ep."+k, s)
			}
		}
		lines[i] = q.Encode()
	}
	return strings.Join(lines, "\n")
}

// Locale is a system locale as GA4's ul: zh_CN.UTF-8 is zh-cn.
func Locale(l string) string {
	base := strings.SplitN(strings.SplitN(l, ".", 2)[0], "@", 2)[0]
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(base), "_", "-"))
}

// LibrarySize buckets a count of songs, without the number.
func LibrarySize(n int) string {
	switch {
	case n <= 0:
		return "0"
	case n <= 100:
		return "1-100"
	case n <= 1000:
		return "101-1000"
	default:
		return "1000+"
	}
}

// WindowSize buckets a window's width in points.
func WindowSize(width float64) string {
	switch {
	case width < 1000:
		return "compact"
	case width < 1400:
		return "medium"
	default:
		return "wide"
	}
}

// Scale is a display's scale as 2x or 1.25x.
func Scale(s float64) string {
	if s <= 0 {
		return "1x"
	}
	return strconv.FormatFloat(float64(int(s*100+0.5))/100, 'f', -1, 64) + "x"
}

// UserAgent is a browser's for goos, which GA4 takes hits from.
func UserAgent(goos string) string {
	switch goos {
	case "darwin":
		return "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	case "windows":
		return "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	default:
		return "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	}
}
