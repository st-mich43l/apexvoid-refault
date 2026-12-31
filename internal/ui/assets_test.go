package ui

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// The screens are built from web/ui and committed. The page and every file it
// names must be in the binary, and it must need no inline script.
func TestTheScreensAreInTheBinary(t *testing.T) {
	p := serve(t)
	res := p.send(p.request("GET", "/", nil))
	body, _ := io.ReadAll(res.Body)
	page := string(body)
	if res.StatusCode != http.StatusOK || !strings.Contains(page, `<div id="root">`) {
		t.Fatalf("GET / gave %s:\n%s", res.Status, page)
	}
	if regexp.MustCompile(`<script(\s[^>]*)?>[^<]+</script>|\son\w+=`).MatchString(page) {
		t.Errorf("the page has an inline script, which the policy refuses:\n%s", page)
	}
	named := regexp.MustCompile(`(?:src|href)="([^"]+)"`).FindAllStringSubmatch(page, -1)
	if len(named) < 2 {
		t.Fatalf("the page names no script or style, so it was not built:\n%s", page)
	}
	for _, one := range named {
		if !strings.HasPrefix(one[1], "/assets/") {
			t.Errorf("the page loads %q from outside the program", one[1])
			continue
		}
		if got := p.send(p.request("GET", one[1], nil)); got.StatusCode != http.StatusOK {
			t.Errorf("%s gave %s", one[1], got.Status)
		}
	}
}
