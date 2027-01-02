// Package extract holds the rules that read a job ad: which role, level and
// region it points to. It has no network and reads no files, so every command
// can use it and behaves the same.
package extract

import (
	"strings"
	"unicode"
)

// Vietnamese letters that carry marks, each as the letter it starts from, its
// marks, and the one character they make. A mark is: ^ circumflex, ( breve,
// + horn, ` grave, ' acute, ~ tilde, ? hook above, . dot below.
const vietnamese = `a a` + "`" + ` à
a ' á
a ~ ã
a ? ả
a . ạ
a ^ â
a ^` + "`" + ` ầ
a ^' ấ
a ^~ ẫ
a ^? ẩ
a ^. ậ
a ( ă
a (` + "`" + ` ằ
a (' ắ
a (~ ẵ
a (? ẳ
a (. ặ
e ` + "`" + ` è
e ' é
e ~ ẽ
e ? ẻ
e . ẹ
e ^ ê
e ^` + "`" + ` ề
e ^' ế
e ^~ ễ
e ^? ể
e ^. ệ
i ` + "`" + ` ì
i ' í
i ~ ĩ
i ? ỉ
i . ị
o ` + "`" + ` ò
o ' ó
o ~ õ
o ? ỏ
o . ọ
o ^ ô
o ^` + "`" + ` ồ
o ^' ố
o ^~ ỗ
o ^? ổ
o ^. ộ
o + ơ
o +` + "`" + ` ờ
o +' ớ
o +~ ỡ
o +? ở
o +. ợ
u ` + "`" + ` ù
u ' ú
u ~ ũ
u ? ủ
u . ụ
u + ư
u +` + "`" + ` ừ
u +' ứ
u +~ ữ
u +? ử
u +. ự
y ` + "`" + ` ỳ
y ' ý
y ~ ỹ
y ? ỷ
y . ỵ`

var marks = map[rune]byte{
	0x0300: '`', 0x0301: '\'', 0x0303: '~', 0x0309: '?', 0x0323: '.',
	0x0302: '^', 0x0306: '(', 0x031B: '+',
}

// A letter with marks, as a base letter and its marks in a fixed order.
type spelled struct {
	base  rune
	marks string
}

var composed, decomposed = func() (map[spelled]rune, map[rune]spelled) {
	to, from := map[spelled]rune{}, map[rune]spelled{}
	for _, line := range strings.Split(vietnamese, "\n") {
		field := strings.Fields(line)
		base, one := []rune(field[0])[0], []rune(field[2])[0]
		for _, upper := range []bool{false, true} {
			b, o := base, one
			if upper {
				b, o = unicode.ToUpper(b), unicode.ToUpper(o)
			}
			s := spelled{b, ordered(field[1])}
			to[s], from[o] = o, s
		}
	}
	return to, from
}()

// ordered puts the marks that change the letter before the tone.
func ordered(m string) string {
	var shape, tone string
	for _, r := range m {
		if strings.ContainsRune("^(+", r) {
			shape += string(r)
		} else {
			tone += string(r)
		}
	}
	return shape + tone
}

// compose joins Vietnamese letters and the marks typed after them into single
// characters, in whatever order the marks come.
func compose(s string) string {
	if strings.IndexFunc(s, func(r rune) bool { return marks[r] != 0 }) < 0 {
		return s
	}
	runes := []rune(s)
	var out strings.Builder
	for i := 0; i < len(runes); i++ {
		letter, ok := decomposed[runes[i]]
		if !ok {
			letter = spelled{base: runes[i]}
		}
		n := i + 1
		for n < len(runes) && marks[runes[n]] != 0 {
			letter.marks += string(marks[runes[n]])
			n++
		}
		if n > i+1 {
			letter.marks = ordered(letter.marks)
			if one, ok := composed[letter]; ok {
				out.WriteRune(one)
				i = n - 1
				continue
			}
		}
		out.WriteRune(runes[i])
	}
	return out.String()
}

// Clean makes text from outside safe to keep and to print: valid UTF-8, no
// control or invisible characters, plain spaces, and composed Vietnamese.
func Clean(s string) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\r':
			return '\n'
		case r == '\t' || unicode.Is(unicode.Zs, r):
			return ' '
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, s)
	return compose(s)
}

// Words lowercases text and turns everything but letters and digits into single
// spaces, with one at each end, so that a term matches whole words only.
func Words(s string) string {
	fields := strings.FieldsFunc(strings.ToLower(Clean(s)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return " " + strings.Join(fields, " ") + " "
}
