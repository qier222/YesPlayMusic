package plugin

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func newHTTPClient() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.DialContext = (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	t.ResponseHeaderTimeout = 60 * time.Second
	return &http.Client{Transport: t}
}

// maxFetches is how many requests of a plugin run at once; more wait. With
// MaxBody it bounds what Go holds of bodies being read.
const maxFetches = 8

var credentialHeaders = map[string]bool{"authorization": true, "cookie": true, "proxy-authorization": true}

func sameOrigin(a, b *url.URL) bool {
	return a.Scheme == b.Scheme && a.Hostname() == b.Hostname() && port(a) == port(b)
}

func port(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}

func (r *Runtime) fetchStart(a args) error {
	u, err := url.Parse(a.str("url"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return hostErrorf("fetch: only http(s) URLs: %s", a.str("url"))
	}
	if !r.allows(u) {
		return hostErrorf("fetch: %s is not in the plugin's network permission", u.Hostname())
	}
	id := a.int("id")
	ctx, cancel := context.WithCancel(context.Background())
	r.fetchMu.Lock()
	r.fetches[id] = cancel
	r.fetchMu.Unlock()
	go func() {
		var meta map[string]any
		var body []byte
		var err error
		select {
		case r.fetchSlots <- struct{}{}:
			meta, body, err = r.fetch(ctx, u, a)
			<-r.fetchSlots
		case <-ctx.Done():
			err = ctx.Err()
		}
		r.fetchMu.Lock()
		delete(r.fetches, id)
		aborted := r.aborted[id]
		delete(r.aborted, id)
		r.fetchMu.Unlock()
		cancel()
		if aborted {
			return
		}
		r.post(func() {
			if err != nil {
				msg := "fetch failed: " + err.Error()
				var he hostError
				if errors.As(err, &he) {
					msg = he.Error()
				}
				r.resolve(id, false, map[string]any{"name": "TypeError", "message": msg})
				return
			}
			r.nextBody++
			rid := r.nextBody
			r.bodies[rid] = body
			r.bodyIDs = append(r.bodyIDs, rid)
			r.bodySize += len(body)
			// An unread body isn't kept forever.
			for len(r.bodyIDs) > 1 && (len(r.bodies) > 32 || r.bodySize > r.opts.MaxPendingBodies) {
				r.bodySize -= len(r.bodies[r.bodyIDs[0]])
				delete(r.bodies, r.bodyIDs[0])
				r.bodyIDs = r.bodyIDs[1:]
			}
			meta["rid"] = rid
			r.resolve(id, true, meta)
		})
	}()
	return nil
}

func (r *Runtime) abort(id int) {
	r.fetchMu.Lock()
	defer r.fetchMu.Unlock()
	if cancel := r.fetches[id]; cancel != nil {
		r.aborted[id] = true
		cancel()
	}
}

func (r *Runtime) body(a args) (any, error) {
	rid := a.int("rid")
	b, ok := r.bodies[rid]
	if !ok {
		return nil, hostError("body is gone")
	}
	delete(r.bodies, rid)
	r.bodySize -= len(b)
	for i, x := range r.bodyIDs {
		if x == rid {
			r.bodyIDs = append(r.bodyIDs[:i], r.bodyIDs[i+1:]...)
			break
		}
	}
	if a["as"] == "base64" {
		return base64.StdEncoding.EncodeToString(b), nil
	}
	return strings.ToValidUTF8(string(b), "�"), nil
}

type header struct{ k, v string }

// fetch makes the request, following redirects itself so that each target
// is checked against the permission and credentials stay with their origin.
func (r *Runtime) fetch(ctx context.Context, u *url.URL, a args) (map[string]any, []byte, error) {
	method := a.str("method")
	if method == "" {
		method = "GET"
	}
	var headers []header
	if l, ok := a["headers"].([]any); ok {
		for _, h := range l {
			if kv, ok := h.([]any); ok && len(kv) == 2 {
				headers = append(headers, header{str(kv[0]), str(kv[1])})
			}
		}
	}
	var body []byte
	_, textBody := a["body"].(string)
	if s, ok := a["bodyBase64"].(string); ok {
		var err error
		if body, err = base64.StdEncoding.DecodeString(s); err != nil {
			return nil, nil, err
		}
		textBody = false
	} else if textBody {
		body = []byte(a.str("body"))
	}
	redirect := a.str("redirect")
	redirects := 0
	for {
		var rd io.Reader
		if body != nil {
			rd = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, method, u.String(), rd)
		if err != nil {
			return nil, nil, err
		}
		hasType := false
		for _, h := range headers {
			// The host is the URL's: the permission checks it, so a plugin
			// can't reach another site through an allowed address.
			if strings.EqualFold(h.k, "host") {
				continue
			}
			if strings.EqualFold(h.k, "content-type") {
				hasType = true
			}
			req.Header[h.k] = append(req.Header[h.k], h.v)
		}
		if body != nil && textBody && !hasType {
			req.Header.Set("Content-Type", "text/plain;charset=UTF-8")
		}
		rt := r.client.Transport
		if rt == nil {
			rt = http.DefaultTransport
		}
		res, err := rt.RoundTrip(req)
		if err != nil {
			return nil, nil, err
		}
		loc := res.Header.Get("Location")
		isRedirect := loc != "" && (res.StatusCode == 301 || res.StatusCode == 302 || res.StatusCode == 303 ||
			res.StatusCode == 307 || res.StatusCode == 308)
		if isRedirect && redirect != "manual" {
			_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
			res.Body.Close()
			if redirect == "error" {
				return nil, nil, hostError("fetch: redirected")
			}
			if redirects++; redirects > 10 {
				return nil, nil, hostError("fetch: too many redirects")
			}
			to, err := u.Parse(loc)
			if err != nil {
				return nil, nil, err
			}
			// Credentials don't follow to another origin, so tokens and
			// cookies don't leak to third parties.
			if !sameOrigin(u, to) {
				kept := headers[:0:0]
				for _, h := range headers {
					if !credentialHeaders[strings.ToLower(h.k)] {
						kept = append(kept, h)
					}
				}
				headers = kept
			}
			u = to
			if !r.allows(u) {
				return nil, nil, hostErrorf("fetch: redirected to %s, which is not in the plugin's network permission", u.Hostname())
			}
			if res.StatusCode == 303 || (res.StatusCode == 301 || res.StatusCode == 302) && method == "POST" {
				method, body = "GET", nil
			}
			continue
		}
		// A body that stalls for a minute fails, as a slow one doesn't.
		idle := time.AfterFunc(time.Minute, func() { res.Body.Close() })
		b, err := readBody(idleReader{res.Body, idle}, r.opts.MaxBody)
		idle.Stop()
		res.Body.Close()
		if err != nil {
			return nil, nil, err
		}
		var hs [][]string
		for k, vs := range res.Header {
			for _, v := range vs {
				hs = append(hs, []string{strings.ToLower(k), v})
			}
		}
		return map[string]any{
			"status":     res.StatusCode,
			"statusText": strings.TrimSpace(strings.TrimPrefix(res.Status, fmt.Sprint(res.StatusCode))),
			"url":        u.String(),
			"redirected": redirects > 0,
			"headers":    hs,
		}, b, nil
	}
}

type idleReader struct {
	rd io.Reader
	t  *time.Timer
}

func (r idleReader) Read(b []byte) (int, error) {
	n, err := r.rd.Read(b)
	r.t.Reset(time.Minute)
	return n, err
}

func readBody(rd io.Reader, limit int) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(rd, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(b) > limit {
		return nil, hostErrorf("fetch: response is over %d MB", limit>>20)
	}
	return b, nil
}
