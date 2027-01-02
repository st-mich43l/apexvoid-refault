// Package fetch downloads job ads from the public job board APIs of Greenhouse
// and Lever. It is for the maintainer's command only: the learner's command must
// never contain it, and a test of cmd/refault-jobs fails if it does.
//
// It asks for one thing at a time, at most once a second for each host, and
// never tries to get round a refusal.
package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// UserAgent says who is asking.
const UserAgent = "refault-jobs (+https://github.com/st-mich43l/apexvoid-refault)"

const (
	timeout = 15 * time.Second
	limit   = 20 << 20 // The largest answer read.
	retries = 3
	spacing = time.Second
	// A server that asks for longer than this is left for another day.
	longest = 2 * time.Minute
)

var (
	// ErrBlocked means that the source refused, and must not be asked again.
	ErrBlocked = errors.New("access refused")
	// ErrNotFound means that there is no such board.
	ErrNotFound = errors.New("no such board")
)

// The only hosts that are ever asked.
var sources = map[string]string{
	"greenhouse": "https://boards-api.greenhouse.io",
	"lever":      "https://api.lever.co",
	"lever-eu":   "https://api.eu.lever.co",
}

// Client asks the boards.
type Client struct {
	base  map[string]string
	http  *http.Client
	now   func() time.Time
	sleep func(context.Context, time.Duration) error
	last  map[string]time.Time // When each host was last asked.
}

// New is a client for the real hosts.
func New() *Client { return newClient(sources, http.DefaultTransport) }

func newClient(base map[string]string, transport http.RoundTripper) *Client {
	c := &Client{base: base, now: time.Now, sleep: sleep, last: map[string]time.Time{}}
	allowed := map[string]bool{}
	for _, b := range base {
		if u, err := url.Parse(b); err == nil {
			allowed[u.Scheme+"://"+u.Host] = true
		}
	}
	c.http = &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if !allowed[r.URL.Scheme+"://"+r.URL.Host] {
				return fmt.Errorf("refused a redirect to %s", r.URL.Host)
			}
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}
	return c
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// get asks for one address, and again after a 429 or a server error.
func (c *Client) get(ctx context.Context, address string) ([]byte, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	for attempt := 0; ; attempt++ {
		if last, ok := c.last[u.Host]; ok {
			if wait := spacing - c.now().Sub(last); wait > 0 {
				if err := c.sleep(ctx, wait); err != nil {
					return nil, err
				}
			}
		}
		body, status, header, err := c.once(ctx, address)
		c.last[u.Host] = c.now()
		if err != nil {
			return nil, err
		}
		switch {
		case status == http.StatusOK:
			if challenge(header, body) {
				return nil, fmt.Errorf("%w: the answer is a CAPTCHA page", ErrBlocked)
			}
			return body, nil
		case status == http.StatusUnauthorized || status == http.StatusForbidden || challenge(header, body):
			return nil, fmt.Errorf("%w: HTTP %d", ErrBlocked, status)
		case status == http.StatusNotFound:
			return nil, ErrNotFound
		case status != http.StatusTooManyRequests && status < 500:
			return nil, fmt.Errorf("HTTP %d", status)
		case attempt == retries:
			return nil, fmt.Errorf("HTTP %d, after %d tries", status, attempt+1)
		}
		wait, ok := retryAfter(header.Get("Retry-After"), c.now())
		if !ok {
			wait = time.Second << attempt
		}
		if wait > longest {
			return nil, fmt.Errorf("HTTP %d, and it asks to wait %s", status, wait.Round(time.Second))
		}
		if err := c.sleep(ctx, wait); err != nil {
			return nil, err
		}
	}
}

func (c *Client) once(ctx context.Context, address string) ([]byte, int, http.Header, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, 0, nil, err
	}
	request.Header.Set("User-Agent", UserAgent)
	request.Header.Set("Accept", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return nil, 0, nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, 0, nil, err
	}
	if len(body) > limit {
		return nil, 0, nil, fmt.Errorf("the answer is larger than %d MB", limit>>20)
	}
	return body, response.StatusCode, response.Header, nil
}

// challenge reports a page that asks for a person, where data was asked for.
func challenge(header http.Header, body []byte) bool {
	if !strings.Contains(header.Get("Content-Type"), "text/html") {
		return false
	}
	page := strings.ToLower(string(body))
	return strings.Contains(page, "captcha") || strings.Contains(page, "challenge-platform")
}

// retryAfter reads the header, in seconds or as a date.
func retryAfter(value string, now time.Time) (time.Duration, bool) {
	if n, err := strconv.Atoi(value); err == nil && n >= 0 {
		return time.Duration(min(n, 24*60*60)) * time.Second, true
	}
	if at, err := http.ParseTime(value); err == nil {
		return max(at.Sub(now), 0), true
	}
	return 0, false
}
