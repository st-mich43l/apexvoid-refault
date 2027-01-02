package fetch

import (
	"html"
	"strings"
)

// Tags that end a line. Headings and list items must stay on their own lines,
// because the required skills are told from the preferred ones by them.
var blocks = map[string]bool{
	"address": true, "article": true, "aside": true, "blockquote": true, "br": true, "dd": true, "div": true,
	"dl": true, "dt": true, "footer": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"header": true, "hr": true, "li": true, "main": true, "nav": true, "ol": true, "p": true, "pre": true,
	"section": true, "table": true, "tr": true, "ul": true,
}

// plain turns the HTML of a job ad into text. It keeps no markup, no attributes
// and nothing of scripts or styles, and follows no links.
func plain(source string) string {
	var out strings.Builder
	// A list item gets its mark with its first words, which may be inside a
	// paragraph of their own.
	item := false
	write := func(text string) {
		if item && strings.TrimSpace(text) != "" {
			out.WriteString("- ")
			item = false
		}
		out.WriteString(text)
	}
	for source != "" {
		start := strings.IndexByte(source, '<')
		if start < 0 {
			write(inline(source))
			break
		}
		write(inline(source[:start]))
		source = source[start:]
		if strings.HasPrefix(source, "<!--") {
			_, source, _ = strings.Cut(source[4:], "-->")
			continue
		}
		name, closing, rest, ok := tag(source)
		if !ok { // A "<" that starts no tag is part of the text.
			write("<")
			source = source[1:]
			continue
		}
		source = rest
		if (name == "script" || name == "style") && !closing {
			end := strings.Index(strings.ToLower(source), "</"+name)
			if end < 0 {
				break
			}
			source = source[end:]
			continue
		}
		if blocks[name] {
			out.WriteString("\n")
			if name == "li" {
				item = !closing
			}
		}
		if (name == "td" || name == "th") && closing {
			out.WriteString(" ")
		}
	}
	return tidy(out.String())
}

// inline is the text between two tags: line breaks in it are only spaces.
func inline(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		return r
	}, s)
	return strings.ReplaceAll(html.UnescapeString(s), "\u00a0", " ")
}

// tag reads the tag at the start of s, which begins with "<".
func tag(s string) (name string, closing bool, rest string, ok bool) {
	i := 1
	if i < len(s) && s[i] == '/' {
		closing, i = true, i+1
	}
	from := i
	for i < len(s) && (isLetter(s[i]) || (i > from && s[i] >= '0' && s[i] <= '9')) {
		i++
	}
	if i == from && !(i < len(s) && s[i] == '!') {
		return "", false, s, false
	}
	name = strings.ToLower(s[from:i])
	var quote byte
	for ; i < len(s); i++ {
		switch c := s[i]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			// A quote opens a value only after "=".
			if strings.HasSuffix(strings.TrimRight(s[:i], " "), "=") {
				quote = c
			}
		case c == '>':
			return name, closing, s[i+1:], true
		}
	}
	return name, closing, "", true // Never closed: the rest is not text.
}

func isLetter(c byte) bool { return (c|0x20) >= 'a' && (c|0x20) <= 'z' }

// tidy collapses spaces, and blank lines to one.
func tidy(s string) string {
	var lines []string
	blank := false
	for _, line := range strings.Split(s, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			blank = len(lines) > 0
			continue
		}
		// A list item is not set apart from the one before it.
		if blank && !(strings.HasPrefix(line, "- ") && strings.HasPrefix(lines[len(lines)-1], "- ")) {
			lines = append(lines, "")
		}
		lines = append(lines, line)
		blank = false
	}
	return strings.Join(lines, "\n")
}
