// Package diff compares two texts line by line.
package diff

import (
	"fmt"
	"strings"
)

// Op is one line of a comparison: ' ' is in both texts, '-' only in the first
// and '+' only in the second. Line keeps its newline, if it had one.
type Op struct {
	Kind byte
	Line string
}

// Above this many cells the changed part is shown as removed and added whole.
const maxCells = 4_000_000

// Lines returns a shortest edit from a to b. CRLF counts as LF, so a file
// saved on Windows does not look rewritten.
func Lines(a, b string) []Op {
	x, y := split(a), split(b)
	start := 0
	for start < len(x) && start < len(y) && x[start] == y[start] {
		start++
	}
	end := 0
	for end < len(x)-start && end < len(y)-start && x[len(x)-1-end] == y[len(y)-1-end] {
		end++
	}
	var ops []Op
	add := func(kind byte, lines []string) {
		for _, l := range lines {
			ops = append(ops, Op{kind, l})
		}
	}
	add(' ', x[:start])
	ops = append(ops, middle(x[start:len(x)-end], y[start:len(y)-end])...)
	add(' ', x[len(x)-end:])
	return ops
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.SplitAfter(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// middle walks the longest-common-subsequence table of x and y.
func middle(x, y []string) []Op {
	var ops []Op
	i, j := 0, 0
	if len(x)*len(y) <= maxCells {
		// common[i][j] is the length of the longest shared sequence of x[i:] and y[j:].
		common := make([][]int, len(x)+1)
		for n := range common {
			common[n] = make([]int, len(y)+1)
		}
		for i := len(x) - 1; i >= 0; i-- {
			for j := len(y) - 1; j >= 0; j-- {
				if x[i] == y[j] {
					common[i][j] = common[i+1][j+1] + 1
				} else {
					common[i][j] = max(common[i+1][j], common[i][j+1])
				}
			}
		}
		for i < len(x) && j < len(y) {
			switch {
			case x[i] == y[j]:
				ops = append(ops, Op{' ', x[i]})
				i, j = i+1, j+1
			case common[i+1][j] >= common[i][j+1]:
				ops = append(ops, Op{'-', x[i]})
				i++
			default:
				ops = append(ops, Op{'+', y[j]})
				j++
			}
		}
	}
	for ; i < len(x); i++ {
		ops = append(ops, Op{'-', x[i]})
	}
	for ; j < len(y); j++ {
		ops = append(ops, Op{'+', y[j]})
	}
	return ops
}

// Unified formats the change from a to b with three lines of context, in the
// style of `diff -u`. It returns "" when there is no change.
func Unified(fromName, toName, a, b string) string {
	const context = 3
	ops := Lines(a, b)
	var changed []int
	for i, op := range ops {
		if op.Kind != ' ' {
			changed = append(changed, i)
		}
	}
	if len(changed) == 0 {
		return ""
	}
	var out strings.Builder
	fmt.Fprintf(&out, "--- %s\n+++ %s\n", fromName, toName)

	fromLine, toLine, done := 0, 0, 0 // Lines of a and b before ops[done].
	advance := func(to int) {
		for ; done < to; done++ {
			if ops[done].Kind != '+' {
				fromLine++
			}
			if ops[done].Kind != '-' {
				toLine++
			}
		}
	}
	for n := 0; n < len(changed); {
		first := changed[n]
		last := first
		for n < len(changed) && changed[n]-last <= 2*context+1 {
			last = changed[n]
			n++
		}
		lo, hi := max(first-context, 0), min(last+context+1, len(ops))
		advance(lo)
		fromCount, toCount := 0, 0
		for _, op := range ops[lo:hi] {
			if op.Kind != '+' {
				fromCount++
			}
			if op.Kind != '-' {
				toCount++
			}
		}
		fmt.Fprintf(&out, "@@ -%s +%s @@\n", span(fromLine, fromCount), span(toLine, toCount))
		for _, op := range ops[lo:hi] {
			out.WriteByte(op.Kind)
			out.WriteString(op.Line)
			if !strings.HasSuffix(op.Line, "\n") {
				out.WriteString("\n\\ No newline at end of file\n")
			}
		}
	}
	return out.String()
}

// span formats a hunk range. An empty range names the line before it.
func span(before, count int) string {
	if count == 0 {
		return fmt.Sprintf("%d,0", before)
	}
	return fmt.Sprintf("%d,%d", before+1, count)
}
