package diff

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func TestUnified(t *testing.T) {
	numbered := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n"
	cases := []struct{ name, a, b, want string }{
		{"same", "a\nb\n", "a\nb\n", ""},
		{"windows line endings", "a\r\nb\r\n", "a\nb\n", ""},
		{"one line changed", "a\nb\nc\n", "a\nx\nc\n", "@@ -1,3 +1,3 @@\n a\n-b\n+x\n c\n"},
		{"new file", "", "a\nb\n", "@@ -0,0 +1,2 @@\n+a\n+b\n"},
		{"emptied", "a\n", "", "@@ -1,1 +0,0 @@\n-a\n"},
		{"no final newline", "a\nb", "a\nb\n", "@@ -1,2 +1,2 @@\n a\n-b\n\\ No newline at end of file\n+b\n"},
		{"two hunks", numbered, "1\ntwo\n3\n4\n5\n6\n7\n8\n9\n10\neleven\n12\n",
			"@@ -1,5 +1,5 @@\n 1\n-2\n+two\n 3\n 4\n 5\n@@ -8,5 +8,5 @@\n 8\n 9\n 10\n-11\n+eleven\n 12\n"},
		{"close changes share a hunk", "1\n2\n3\n4\n5\n", "one\n2\n3\n4\nfive\n",
			"@@ -1,5 +1,5 @@\n-1\n+one\n 2\n 3\n 4\n-5\n+five\n"},
	}
	for _, c := range cases {
		want := c.want
		if want != "" {
			want = "--- from\n+++ to\n" + want
		}
		if got := Unified("from", "to", c.a, c.b); got != want {
			t.Errorf("%s:\ngot:\n%q\nwant:\n%q", c.name, got, want)
		}
	}
}

// The ops must rebuild both texts, whatever they contain.
func TestLinesRebuildsBothTexts(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	text := func() string {
		var b strings.Builder
		for range random.IntN(20) {
			b.WriteString([]string{"a\n", "b\n", "c\n", "\n"}[random.IntN(4)])
		}
		return b.String()
	}
	for range 500 {
		a, b := text(), text()
		var from, to strings.Builder
		for _, op := range Lines(a, b) {
			if op.Kind != '+' {
				from.WriteString(op.Line)
			}
			if op.Kind != '-' {
				to.WriteString(op.Line)
			}
		}
		if from.String() != a || to.String() != b {
			t.Fatalf("a=%q b=%q rebuilt as %q and %q", a, b, from.String(), to.String())
		}
	}
}

func TestHugeChangeIsStillComplete(t *testing.T) {
	a, b := strings.Repeat("old\n", 3000), strings.Repeat("new\n", 3000)
	if got := len(Lines(a, b)); got != 6000 {
		t.Fatalf("got %d ops, want 6000", got)
	}
}
