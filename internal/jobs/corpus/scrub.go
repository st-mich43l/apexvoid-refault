package corpus

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/st-mich43l/apexvoid-refault/internal/jobs/extract"
)

// Personal data is removed before anything is saved, and as little else as
// possible, because the rest of a line may be a requirement.
//
// Addresses, numbers and profile links are found by their shape and cut out. A
// person's name cannot be told from any other word, so it is found only by what
// is around it: a label such as "HR:", a title such as "Ms.", or words such as
// "please contact" in front of it. Then the sentence or the labelled part goes.
// A name with none of these stays, in the local files only.
var (
	// Spaces are allowed around "[at]" and "[dot]", never around a plain "." or
	// "@": a sentence's end or "Life @ Somewhere" would be eaten. "a.b @ c.com"
	// is the one spaced form taken, as its first half is no word.
	email = regexp.MustCompile(`(?i)(?:[a-z0-9._%+-]+(?:@|\s*(?:\[at\]|\(at\))\s*)|[a-z0-9]+(?:[._+-][a-z0-9]+)+\s+@\s+)` +
		`[a-z0-9-]+(?:(?:\.|\s*(?:\[dot\]|\(dot\))\s*)[a-z0-9-]+)*(?:\.|\s*(?:\[dot\]|\(dot\))\s*)[a-z]{2,}`)
	profile = regexp.MustCompile(`(?i)(?:https?://)?(?:[a-z]+\.)?linkedin\.com/in/[^\s)]*`)

	// A run of digits with the separators a phone number is written with, every
	// kind of dash among them. Commas are not, which leaves salaries alone.
	number = regexp.MustCompile(`(?:\+\(?|\(\+?)?\d[\d ().\x{2010}-\x{2015}\x{2212}-]{6,}\d`)
	dashes = regexp.MustCompile(`[\x{2010}-\x{2015}\x{2212}]`)
	spaced = regexp.MustCompile(`\s+-\s+|\s+[\x{2010}-\x{2015}\x{2212}]\s+`)
	around = regexp.MustCompile(`\s*-\s*`)

	// North American numbers, with or without the leading 1.
	western = regexp.MustCompile(`^(?:1[ .-]?)?(?:\(\d{3}\)[ .-]?|\d{3}[ .-])\d{3}[ .-]\d{4}$`)
	// Vietnam's country code written without "+". A number there goes on with 2,
	// 3, 5, 7, 8 or 9.
	vietnam = regexp.MustCompile(`^\(?84\)?[ .-]?[235789]`)
	address = regexp.MustCompile(`^(?:(?:25[0-5]|2[0-4]\d|1?\d?\d)\.){3}(?:25[0-5]|2[0-4]\d|1?\d?\d)$`)
	// An amount with its thousands set apart by dots.
	amount = regexp.MustCompile(`^[1-9]\d{0,2}(?:\.\d{3}){2,}$`)
)

// isPhone tells a phone number from a range of years, a salary or an address.
func isPhone(s string) bool {
	s = dashes.ReplaceAllString(s, "-")
	if address.MatchString(s) || amount.MatchString(s) {
		return false
	}
	digits := 0
	for _, r := range s {
		if unicode.IsDigit(r) {
			digits++
		}
	}
	if digits < 9 || digits > 15 {
		return false
	}
	switch {
	case strings.HasPrefix(s, "+") || strings.HasPrefix(s, "(+"):
		return true
	case strings.HasPrefix(strings.TrimLeft(s, "("), "0"):
		return !strings.HasPrefix(s, "0 -") // A range that starts at nothing.
	case digits >= 11 && digits <= 12 && vietnam.MatchString(s):
		return true
	}
	return western.MatchString(around.ReplaceAllString(s, "-"))
}

// dropNumbers cuts out phone numbers. Two of them with a dash between read as one
// long run, so the parts of a run that is no number are looked at too.
func dropNumbers(line string) string {
	return number.ReplaceAllStringFunc(line, func(found string) string {
		if isPhone(found) {
			return ""
		}
		var out strings.Builder
		from := 0
		for _, gap := range append(spaced.FindAllStringIndex(found, -1), []int{len(found), len(found)}) {
			if part := found[from:gap[0]]; !isPhone(part) {
				out.WriteString(part)
			}
			out.WriteString(found[gap[0]:gap[1]])
			from = gap[1]
		}
		return out.String()
	})
}

// A word of a name starts with a capital.
const (
	word  = `\p{Lu}[\p{L}\p{M}'’]*`
	name  = word + `(?:[ -]` + word + `){0,3}`
	honor = `(?:(?:Mr|Ms|Mrs)\.?\s+|(?:[Cc]hị|[Aa]nh)\s+)`
	// What may come after a name. Anything else means it was not one.
	after = `(?:\s*$|\s*[.,;:!?(|)\x{2013}\x{2014}-]|\s+(?:for|at|via|on|if|to|directly|will|de|để|qua|theo|nhé)\b|\s+để|\s+nhé)`
)

var (
	// Labels in front of a person, and labels in front of a way to reach one.
	personLabel = regexp.MustCompile(`(?i)(?:^|[\s(])(?:hr(?: contact)?|hiring (?:manager|contact)|talent (?:acquisition(?: partner| specialist)?|partner)|(?:your )?recruiter|recruitment contact|contact(?: person)?|posted by|job poster|người liên hệ|người phụ trách|phụ trách tuyển dụng|liên hệ(?: tuyển dụng)?)\s*[:：]`)
	reachLabel  = regexp.MustCompile(`(?i)(?:^|[\s(])(phone|tel|mobile|hotline|điện thoại|sđt|e-?mail|zalo|skype|telegram|whatsapp)\s*[:：]`)

	// A label's value that names somebody: a name, or a handle.
	somebody = regexp.MustCompile(`^\s*(?:(?:` + honor + `)?` + name + after + `|(?:@\S+|\S*_\S*)\s*$)`)
	// A label's value that reaches somebody, once addresses and numbers are cut
	// out: nothing, a handle, one word, or digits.
	handle = regexp.MustCompile(`^\s*@?\S+\s*$`)
	digits = regexp.MustCompile(`(?:\d[ .-]?){6,}`)
	empty  = regexp.MustCompile(`^[\s.,;()/|-]*$`)

	titled = regexp.MustCompile(`\b(?:Mr|Ms|Mrs)\.?\s+\p{Lu}`)
	// "Please contact Mai", "liên hệ chị Lan".
	asked = regexp.MustCompile(`(?i:\b(?:contact|reach out to|get in touch with|speak (?:to|with)|ask for|e-?mail)|liên hệ(?: với)?|\bgặp)\s+(?:(?i:our|the)\s+)?(?:(?i:recruiter|hiring manager|talent partner|hr),?\s+)?(?:` + honor + `)?(` + name + `)` + after)
	// "Recruiter, Mai Tran", "the hiring manager is Mai", "our recruiter Mai". A
	// role with a capital word straight after it, as in "Recruiter Chat", names
	// nobody unless it is somebody's: "our", "your".
	role = regexp.MustCompile(`(?:(?i:\b(?:recruiter|hiring manager|talent (?:partner|acquisition(?: partner| specialist)?)|contact person))(?:\s*[,\x{2013}\x{2014}-]|\s+(?:is|là))` +
		`|(?i:\b(?:our|your|my)\s+(?:recruiter|hiring manager|talent (?:partner|acquisition partner)))|(?i:\bposted by)|người liên hệ|người phụ trách)` +
		`\s+(?:` + honor + `)?(` + name + `)` + after)
	// "Message me", "inbox mình".
	me = regexp.MustCompile(`(?i:\b(?:contact|reach out to|message|dm|inbox|e-?mail|call|ping|add)\s+me\b|(?:liên hệ|inbox|nhắn(?: tin)?)\s+(?:cho\s+)?mình)`)
	// "Chị Lan phụ trách tuyển dụng": a title with no verb, beside recruiting.
	recruiting = regexp.MustCompile(`(?i)tuyển dụng|liên hệ`)
	colleague  = regexp.MustCompile(`(?:^|[^\p{L}])(?:[Cc]hị|[Aa]nh)\s+(\p{Lu}\p{Ll}+)`)
)

// Words with a capital that are no person: teams, things and roles.
var notPeople = []string{
	"our", "the", "your", "this", "that", "other", "all", "us", "hr", "team", "teams", "engineering", "product", "platform",
	"security", "support", "sales", "marketing", "finance", "legal", "design", "data", "infrastructure", "operations",
	"kubernetes", "customer", "customers", "stakeholders", "vendors", "partners", "coordinator", "tools", "experience",
	"partner", "specialist", "screen", "interview", "manager", "lead", "recruiter", "hiring", "talent", "acquisition",
}

// person reports whether a match of asked or role captured a person's name.
func person(pattern *regexp.Regexp, sentence string) bool {
	for _, m := range pattern.FindAllStringSubmatch(sentence, -1) {
		first := strings.Fields(strings.ReplaceAll(m[1], "-", " "))[0]
		// A word all in capitals is a team or a tool, such as SRE.
		if !slices.Contains(notPeople, strings.ToLower(first)) && strings.IndexFunc(first, unicode.IsLower) >= 0 {
			return true
		}
	}
	return false
}

func namesSomebody(sentence string) bool {
	if titled.MatchString(sentence) || me.MatchString(sentence) || person(asked, sentence) || person(role, sentence) {
		return true
	}
	if !recruiting.MatchString(sentence) {
		return false
	}
	for _, m := range colleague.FindAllStringSubmatchIndex(sentence, -1) {
		// "Tiếng Anh" is the English language.
		if !strings.HasSuffix(strings.ToLower(sentence[max(0, m[0]-16):m[0]+1]), "tiếng ") {
			return true
		}
	}
	return false
}

// valueAt is what follows a label, as far as it can matter: a name or a number
// comes at once. Looking no further keeps a long line quick.
func valueAt(sentence string, from int) string {
	return sentence[from:min(len(sentence), from+120)]
}

// cutLabel cuts a labelled part off a sentence, from the label to the end.
func cutLabel(sentence string) string {
	for _, m := range personLabel.FindAllStringIndex(sentence, -1) {
		rest := valueAt(sentence, m[1])
		if empty.MatchString(rest) || somebody.MatchString(rest) {
			return sentence[:m[0]]
		}
	}
	for _, m := range reachLabel.FindAllStringSubmatchIndex(sentence, -1) {
		// A mail or a phone label has had its value cut out, or still shows it. A
		// messenger is reached by a handle, which is one word.
		label, rest := strings.ToLower(sentence[m[2]:m[3]]), valueAt(sentence, m[1])
		reaches := empty.MatchString(rest) || digits.MatchString(rest)
		switch label {
		case "zalo", "skype", "telegram", "whatsapp":
			reaches = reaches || handle.MatchString(rest)
		case "email", "e-mail":
			reaches = empty.MatchString(rest) || strings.Contains(rest, "@")
		}
		if reaches {
			return sentence[:m[0]]
		}
	}
	return sentence
}

// Words that end in a dot without ending a sentence.
var shortened = []string{"mr", "mrs", "ms", "dr", "e.g", "i.e", "vs", "etc", "no", "st", "tp", "inc", "ltd", "jr", "sr"}

// sentences cuts a line after ".", "!", "?", ";" or "|", keeping every character.
func sentences(line string) []string {
	var parts []string
	from := 0
	runes := []rune(line)
	at := 0 // The byte at runes[i].
	for i, r := range runes {
		end := at + len(string(r))
		at = end
		if !strings.ContainsRune(".!?;|…", r) || i+1 >= len(runes) || runes[i+1] != ' ' {
			continue
		}
		if r == '.' {
			before := line[from : end-1]
			last := strings.ToLower(strings.Trim(before[strings.LastIndexByte(before, ' ')+1:], "(\"'"))
			if slices.Contains(shortened, last) || len([]rune(last)) == 1 {
				continue
			}
		}
		parts = append(parts, line[from:end])
		from = end
	}
	return append(parts, line[from:])
}

// A block that LinkedIn pastes with the names of people on lines of their own.
var peopleBlocks = []string{"meet the hiring team", "people you can reach out to", "people you may know", "job poster"}

// The block ends at a heading of the ad, a list item or a sentence, and after
// this many lines at the latest.
var adHeadings = []string{"about the job", "about the role", "job description", "requirements", "responsibilities", "qualifications", "mô tả công việc", "yêu cầu công việc"}

const (
	blockLines = 8
	longLine   = 100 // No name or job title under it is longer.
	sentence   = 6   // The fewest words of a line that is taken for a sentence.
)

func ofTheAd(line, lower string) bool {
	// A short "•" line is LinkedIn's degree of connection, such as "• 3rd+".
	return startsWith(lower, adHeadings) || strings.HasPrefix(line, "- ") ||
		(strings.HasPrefix(line, "• ") && len(strings.Fields(line)) > 3) || len([]rune(line)) > longLine || (len(strings.Fields(line)) >= sentence && strings.ContainsAny(line[len(line)-1:], ".!?"))
}

// A line that holds a name of two to four words and nothing else.
var nameAlone = regexp.MustCompile(`^` + word + `(?:[ -]` + word + `){1,3}$`)

var bullet = regexp.MustCompile(`^\s*(?:[-•*·]\s+|\d+[.)]\s+)?`)

// scrubLine removes what is personal from one line.
func scrubLine(line string) string {
	line = profile.ReplaceAllString(line, "")
	line = email.ReplaceAllString(line, "")
	line = dropNumbers(line)
	mark := bullet.FindString(line)
	var kept strings.Builder
	cut := false
	for _, s := range sentences(line[len(mark):]) {
		if namesSomebody(s) {
			cut = true
			continue
		}
		rest := cutLabel(s)
		cut = cut || rest != s
		kept.WriteString(rest)
	}
	out := strings.TrimRight(kept.String(), " ")
	if cut {
		// What led up to the part that went is left hanging.
		out = strings.TrimLeft(strings.TrimRight(out, " ,;:|(-–—"), " ")
		if out == "" {
			return ""
		}
	}
	return strings.TrimRight(mark+out, " ")
}

// Scrub removes personal data from text.
func Scrub(text string) string {
	var kept []string
	skipping, nameMayFollow := 0, false
	for _, line := range strings.Split(extract.Clean(text), "\n") {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(strings.TrimLeft(trimmed, "-•*· "))
		if skipping > 0 {
			skipping--
			if trimmed == "" || !ofTheAd(trimmed, lower) {
				continue
			}
			skipping = 0
		}
		if startsWith(lower, peopleBlocks) {
			skipping = blockLines
			continue
		}
		if trimmed == "" {
			kept = append(kept, "")
			continue
		}
		if nameMayFollow && nameAlone.MatchString(trimmed) {
			nameMayFollow = false
			continue
		}
		// A label alone on its line has its name on the next one.
		m := personLabel.FindStringIndex(trimmed)
		nameMayFollow = m != nil && m[0] == 0 && empty.MatchString(trimmed[m[1]:])
		if out := scrubLine(line); out != "" {
			kept = append(kept, out)
		}
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

func startsWith(line string, any []string) bool {
	for _, start := range any {
		if strings.HasPrefix(line, start) {
			return true
		}
	}
	return false
}
