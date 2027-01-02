package extract_test

import (
	"encoding/json"
	"testing"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/jobs/extract"
)

func titles(t *testing.T) *extract.Titles {
	t.Helper()
	data, err := refault.Interviews.ReadFile("interviews/roles.json")
	if err != nil {
		t.Fatal(err)
	}
	var roles []struct{ ID string }
	if err := json.Unmarshal(data, &roles); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range roles {
		ids = append(ids, r.ID)
	}
	rules, err := extract.LoadTitles(refault.TitleRules, ids)
	if err != nil {
		t.Fatal(err)
	}
	return rules
}

func TestRole(t *testing.T) {
	rules := titles(t)
	for title, want := range map[string]string{
		"DevOps Engineer":                      "devops",
		"Senior Dev-Ops Engineer (Remote)":     "devops",
		"DevSecOps Specialist":                 "devops",
		"Cloud Engineer":                       "devops",
		"Kỹ sư DevOps":                         "devops",
		"Site Reliability Engineer II":         "sre",
		"DevOps/SRE Engineer":                  "sre",
		"Staff Software Engineer, Reliability": "",
		"Software Engineer - Platform":         "platform",
		"Platform Engineer":                    "platform",
		"Infrastructure Engineer":              "platform",
		"Data Platform Engineer":               "",
		"VoIP Engineer":                        "voice",
		"Telephony / SIP Engineer":             "voice",
		"Voice Over Artist":                    "",
		"Solutions Architect - DevOps":         "architect",
		"Cloud Solution Architect":             "architect",
		"DevOps Engineering Manager":           "",
		"DevOps Recruiter":                     "",
		"Account Executive, Platform":          "",
		"Hardware Reliability Engineer":        "",
		"Backend Engineer":                     "",
		"Nurse":                                "",
	} {
		if got := rules.Role(title); got != want {
			t.Errorf("Role(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestLevel(t *testing.T) {
	rules := titles(t)
	for _, c := range []struct{ title, text, want string }{
		{"Senior DevOps Engineer", "", "senior"},
		{"Sr. SRE", "", "senior"},
		{"DevOps Team Lead", "", "senior"},
		{"Senior Staff Platform Engineer", "", "staff"},
		{"Principal Solutions Architect", "", "staff"},
		{"Junior DevOps Engineer", "10 years of experience", "entry"},
		{"Middle DevOps Engineer", "", "mid"},
		{"Junior/Senior DevOps Engineer", "5 years of experience", "unknown"},
		{"DevOps Engineer", "", "unknown"},
		{"DevOps Engineer", "At least 1 year of experience with Linux.", "entry"},
		{"DevOps Engineer", "3-5 years of experience in operations.", "mid"},
		{"DevOps Engineer", "2 years of experience with Docker.\n6+ years of professional experience.", "senior"},
		{"Kỹ sư DevOps", "Có ít nhất 4 năm kinh nghiệm vận hành hệ thống.", "mid"},
		{"DevOps Engineer", "We have 15 years of experience in payments.", "unknown"},
		{"DevOps Engineer", "Our office opened 8 years ago.", "unknown"},
		// Years alone never make anyone staff.
		{"DevOps Engineer", "12+ years of experience.", "senior"},
	} {
		if got := rules.Level(c.title, c.text); got != c.want {
			t.Errorf("Level(%q, %q) = %q, want %q", c.title, c.text, got, c.want)
		}
	}
}

func TestRegion(t *testing.T) {
	rules := titles(t)
	for _, c := range []struct {
		location string
		remote   bool
		want     string
	}{
		{"Ho Chi Minh City, Vietnam", false, extract.Vietnam},
		{"Hà Nội", false, extract.Vietnam},
		{"TP. Hồ Chí Minh", false, extract.Vietnam},
		{"Remote - Vietnam", false, extract.Vietnam},
		{"Remote - APAC", false, extract.AsiaRemote},
		{"Singapore", true, extract.AsiaRemote},
		{"Remote, Worldwide", false, extract.AsiaRemote},
		{"Singapore", false, extract.Other},
		{"Remote - US", false, extract.Other},
		{"Remote", false, extract.Other},
		{"Seattle, WA (SEA) - Remote", false, extract.Other},
		{"Indianapolis, Indiana", true, extract.Other},
	} {
		if got := rules.Region(c.location, c.remote); got != c.want {
			t.Errorf("Region(%q, %t) = %q, want %q", c.location, c.remote, got, c.want)
		}
	}
}

// Vietnamese may arrive with each mark as a character of its own, in any order.
func TestClean(t *testing.T) {
	for in, want := range map[string]string{
		"Ye\u0302u ca\u0302\u0300u co\u0302ng vie\u0323\u0302c": "Yêu cầu công việc",
		"Yêu cầu":              "Yêu cầu",
		"ê\u0301":              "ế",       // A composed letter and a separate tone.
		"a\u0323\u0302":        "ậ",       // The marks in the other order.
		"U\u031B\u0301u":       "Ứu",      // A capital with a horn.
		"x\u0301":              "x\u0301", // Nothing to join it to.
		"a\u00a0b\tc\r\nd":     "a b c\nd",
		"ring\a\x1b[31m\u200b": "ring[31m",
	} {
		if got := extract.Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
}
