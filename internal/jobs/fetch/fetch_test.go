package fetch

// Nothing here touches a live site: every source is a server on this computer.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// serve is a client whose three sources are one local server. The waits it asks
// for are recorded and not waited.
func serve(t *testing.T, handler http.HandlerFunc) (*Client, *[]time.Duration) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	c := newClient(map[string]string{"greenhouse": server.URL, "lever": server.URL, "lever-eu": server.URL}, http.DefaultTransport)
	at := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	waits := &[]time.Duration{}
	c.now = func() time.Time { return at }
	c.sleep = func(_ context.Context, d time.Duration) error {
		*waits = append(*waits, d)
		at = at.Add(d)
		return nil
	}
	return c, waits
}

func postings(c *Client, source string) (int, error) {
	ads, err := c.Postings(context.Background(), Board{source, "lanternfreight"})
	return len(ads), err
}

const oneJob = `{"jobs":[{"id":7,"title":"DevOps Engineer","company_name":"Lantern Freight",
"first_published":"2027-01-01T09:00:00+07:00","location":{"name":"Hanoi; Remote - APAC"},
"content":"&lt;h3&gt;Requirements&lt;/h3&gt;&lt;ul&gt;&lt;li&gt;&lt;p&gt;Linux &amp;amp; Docker&lt;/p&gt;&lt;/li&gt;&lt;li&gt;Terraform&lt;/li&gt;&lt;/ul&gt;"}]}`

func TestGreenhouse(t *testing.T) {
	var asked, agent string
	c, _ := serve(t, func(w http.ResponseWriter, r *http.Request) {
		asked, agent = r.Method+" "+r.URL.String(), r.UserAgent()
		io.WriteString(w, oneJob)
	})
	ads, err := c.Postings(context.Background(), Board{"greenhouse", "lanternfreight"})
	if err != nil || len(ads) != 1 {
		t.Fatalf("%v, %v", ads, err)
	}
	if asked != "GET /v1/boards/lanternfreight/jobs?content=true" || agent != UserAgent {
		t.Errorf("asked %q as %q", asked, agent)
	}
	a := ads[0]
	if a.SourceID != "7" || a.Employer != "Lantern Freight" || a.Posted != "2027-01-01" || len(a.Locations) != 2 || a.Locations[1].Name != "Remote - APAC" {
		t.Errorf("got %+v", a)
	}
	if want := "Requirements\n\n- Linux & Docker\n- Terraform"; a.Text != want {
		t.Errorf("text %q, want %q", a.Text, want)
	}
}

func TestLeverPages(t *testing.T) {
	var skips []string
	c, waits := serve(t, func(w http.ResponseWriter, r *http.Request) {
		skips = append(skips, r.URL.Query().Get("skip"))
		n := 3
		if r.URL.Query().Get("skip") == "0" {
			n = page
		}
		var list []string
		for i := range n {
			list = append(list, fmt.Sprintf(`{"id":"%s-%d","text":"SRE","createdAt":1798761600000,"workplaceType":"remote",
"categories":{"location":"Singapore","allLocations":["Singapore","Hanoi"]},"description":"<p>About</p>",
"lists":[{"text":"Nice to have","content":"<li>Go</li>"}],"additional":"<p>Thanks</p>"}`, r.URL.Query().Get("skip"), i))
		}
		io.WriteString(w, "["+strings.Join(list, ",")+"]")
	})
	ads, err := c.Postings(context.Background(), Board{"lever", "lanternfreight"})
	if err != nil || len(ads) != page+3 {
		t.Fatalf("%d ads, %v", len(ads), err)
	}
	if strings.Join(skips, ",") != fmt.Sprintf("0,%d", page) {
		t.Errorf("pages %v", skips)
	}
	a := ads[0]
	if a.Posted != "2027-01-01" || len(a.Locations) != 2 || !a.Locations[0].Remote || a.Text != "About\n\nNice to have\n\n- Go\n\nThanks" {
		t.Errorf("got %+v", a)
	}
	if len(*waits) != 1 || (*waits)[0] != time.Second {
		t.Errorf("one request a second: waited %v", *waits)
	}
}

func TestNoSuchBoard(t *testing.T) {
	c, _ := serve(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	if _, err := postings(c, "greenhouse"); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestRetryAfterIsHonoured(t *testing.T) {
	calls := 0
	c, waits := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		if calls++; calls == 1 {
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		io.WriteString(w, oneJob)
	})
	if n, err := postings(c, "greenhouse"); err != nil || n != 1 {
		t.Fatalf("%d, %v", n, err)
	}
	if calls != 2 || (*waits)[0] != 7*time.Second {
		t.Errorf("%d calls, waited %v", calls, *waits)
	}
}

func TestAServerErrorIsTriedThreeMoreTimes(t *testing.T) {
	calls := 0
	c, waits := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusBadGateway)
	})
	if _, err := postings(c, "greenhouse"); err == nil || calls != 4 {
		t.Fatalf("%d calls, %v", calls, err)
	}
	if fmt.Sprint(*waits) != "[1s 2s 4s]" {
		t.Errorf("waited %v", *waits)
	}
}

func TestALongWaitIsLeftForAnotherDay(t *testing.T) {
	calls := 0
	c, _ := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.Header().Set("Retry-After", "3600")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	if _, err := postings(c, "greenhouse"); err == nil || calls != 1 {
		t.Errorf("%d calls, %v", calls, err)
	}
}

func TestARefusalIsNotArguedWith(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"401": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) },
		"403": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) },
		"a CAPTCHA page": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			io.WriteString(w, "<html>Complete the CAPTCHA to continue</html>")
		},
	} {
		calls := 0
		c, _ := serve(t, func(w http.ResponseWriter, r *http.Request) { calls++; handler(w, r) })
		if _, err := postings(c, "greenhouse"); !errors.Is(err, ErrBlocked) || calls != 1 {
			t.Errorf("%s: %d calls, %v", name, calls, err)
		}
	}
}

func TestRedirectToAStrangeHost(t *testing.T) {
	reached := false
	stranger := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
		io.WriteString(w, oneJob)
	}))
	defer stranger.Close()
	c, _ := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, stranger.URL, http.StatusFound)
	})
	if _, err := postings(c, "greenhouse"); err == nil || !strings.Contains(err.Error(), "refused a redirect") || reached {
		t.Errorf("reached %t, %v", reached, err)
	}
}

func TestATooLargeAnswer(t *testing.T) {
	c, _ := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"jobs":[],"x":"`+strings.Repeat("a", limit)+`"}`)
	})
	if _, err := postings(c, "greenhouse"); err == nil || !strings.Contains(err.Error(), "larger than 20 MB") {
		t.Errorf("got %v", err)
	}
}

func TestBrokenJSON(t *testing.T) {
	c, _ := serve(t, func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, `{"jobs":[`) })
	for _, source := range []string{"greenhouse", "lever"} {
		if _, err := postings(c, source); err == nil || !strings.Contains(err.Error(), "not the expected JSON") {
			t.Errorf("%s: %v", source, err)
		}
	}
}

func TestBoards(t *testing.T) {
	good := `[{"source":"greenhouse","board":"a-b_1"},{"source":"lever-eu","board":"a"}]`
	if list, err := LoadBoards([]byte(good)); err != nil || len(list) != 2 {
		t.Fatalf("%v, %v", list, err)
	}
	for _, bad := range []string{
		`[{"source":"ashby","board":"a"}]`,
		`[{"source":"lever","board":"a/b"}]`,
		`[{"source":"lever","board":"a?x=1"}]`,
		`[{"source":"lever","board":".."}]`,
		`[{"source":"lever","board":""}]`,
		`[{"source":"lever","board":"a"},{"source":"lever","board":"a"}]`,
		`[{"source":"lever","board":"a","host":"example.com"}]`,
	} {
		if _, err := LoadBoards([]byte(bad)); err == nil {
			t.Errorf("%s passed", bad)
		}
	}
}

func TestTheRealHostsAreTheOnlyOnes(t *testing.T) {
	var hosts []string
	for _, base := range sources {
		hosts = append(hosts, strings.TrimPrefix(base, "https://"))
	}
	for _, host := range hosts {
		switch host {
		case "boards-api.greenhouse.io", "api.lever.co", "api.eu.lever.co":
		default:
			t.Errorf("%s is asked", host)
		}
	}
	if len(hosts) != 3 {
		t.Errorf("%d hosts", len(hosts))
	}
}

func TestPlain(t *testing.T) {
	for in, want := range map[string]string{
		"<h2>Requirements</h2><p><strong>Must</strong> know<br>Linux</p>": "Requirements\n\nMust know\nLinux",
		"<ul>\n  <li>One</li>\n  <li><p>Two</p></li>\n</ul><p>After</p>":  "- One\n- Two\n\nAfter",
		"a<script>alert('<p>no</p>')</script><style>p{}</style>b":         "ab",
		`<a href="https://example.com/?a>b" title='x>y'>link</a>`:         "link",
		"<!-- hidden <p> -->shown":                                        "shown",
		"latency < 5 ms and 2 > 1":                                        "latency < 5 ms and 2 > 1",
		"&lt;p&gt; is text&nbsp;here":                                     "<p> is text here",
		"<li></li><h3>Next</h3>":                                          "Next",
		"open <div":                                                       "open",
		"it's <b>fine</b>":                                                "it's fine",
	} {
		if got := plain(in); got != want {
			t.Errorf("plain(%q) = %q, want %q", in, got, want)
		}
	}
}

func FuzzPlain(f *testing.F) {
	f.Add("<ul><li><p>a</p></li></ul>")
	f.Add("<a b='")
	f.Add("<<<!-- <script")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 1<<12 {
			t.Skip(strconv.Itoa(len(s)))
		}
		plain(s) // It must end, and not panic.
	})
}
