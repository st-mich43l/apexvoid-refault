package corpus

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/st-mich43l/apexvoid-refault/internal/jobs/extract"
)

// Personal data is removed before anything is saved. Addresses and numbers are
// found by their shape. A person's name cannot be told from any other word, so a
// line goes only when it says that it names a recruiter or a contact. A name on
// a line with no such words stays, in the local files only.
var (
	email = regexp.MustCompile(`(?i)[a-z0-9._%+-]+\s*(?:@|\[at\]|\(at\))\s*[a-z0-9-]+(?:\s*(?:\.|\[dot\]|\(dot\))\s*[a-z0-9-]+)*\s*(?:\.|\[dot\]|\(dot\))\s*[a-z]{2,}`)
	// A run of digits with the separators a phone number is written with. Commas
	// are not among them, which leaves salaries alone.
	number  = regexp.MustCompile(`\+?\(?\d[\d ().-]{6,}\d`)
	western = regexp.MustCompile(`^\(?\d{3}\)?[ .-]\d{3}[ .-]\d{4}$`)
	profile = regexp.MustCompile(`(?i)(?:https?://)?(?:[a-z]+\.)?linkedin\.com/in/[^\s)]*`)
	titled  = regexp.MustCompile(`\b(?:Mr|Ms|Mrs)\.?\s+\p{Lu}`)
)

// A line with one of these names somebody, or says how to reach them.
var contactWords = []string{
	"recruiter", "recruitment contact", "talent acquisition partner", "contact person", "contact us at",
	"please contact", "feel free to contact", "reach out to", "hiring manager is", "posted by",
	"liên hệ", "người liên hệ", "phụ trách tuyển dụng",
}

// These start a line that is a way to reach a person.
var contactLabels = []string{"contact:", "email:", "e-mail:", "phone:", "tel:", "mobile:", "zalo:", "skype:", "telegram:", "whatsapp:", "hotline:", "điện thoại:", "sđt:"}

// A block that LinkedIn pastes with the names of people on lines of their own.
var peopleBlocks = []string{"meet the hiring team", "people you can reach out to", "people you may know", "job poster"}

// The block ends at a heading of the ad itself, or after this many lines.
var adHeadings = []string{"about the job", "about the role", "job description", "requirements", "responsibilities", "qualifications", "mô tả công việc", "yêu cầu công việc"}

const blockLines = 8

// Scrub removes personal data from text.
func Scrub(text string) string {
	var kept []string
	skipping := 0
	for _, line := range strings.Split(extract.Clean(text), "\n") {
		lower := strings.ToLower(strings.TrimSpace(strings.TrimLeft(line, "-•*· ")))
		if skipping > 0 {
			skipping--
			if !startsWith(lower, adHeadings) {
				continue
			}
			skipping = 0
		}
		if startsWith(lower, peopleBlocks) {
			skipping = blockLines
			continue
		}
		if namesSomebody(line, lower) {
			continue
		}
		line = profile.ReplaceAllString(line, "")
		line = email.ReplaceAllString(line, "")
		line = number.ReplaceAllStringFunc(line, func(found string) string {
			if isPhone(found) {
				return ""
			}
			return found
		})
		kept = append(kept, strings.TrimRight(line, " "))
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

func namesSomebody(line, lower string) bool {
	if startsWith(lower, contactLabels) || titled.MatchString(line) {
		return true
	}
	for _, word := range contactWords {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

func startsWith(line string, any []string) bool {
	for _, start := range any {
		if strings.HasPrefix(line, start) {
			return true
		}
	}
	return false
}

// isPhone tells a phone number from a range of years, a salary or an address.
func isPhone(s string) bool {
	digits := 0
	for _, r := range s {
		if unicode.IsDigit(r) {
			digits++
		}
	}
	if digits < 9 || digits > 15 {
		return false
	}
	return strings.HasPrefix(s, "+") || strings.HasPrefix(strings.TrimLeft(s, "("), "0") || western.MatchString(s)
}
