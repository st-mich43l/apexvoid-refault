package corpus_test

// Every name, number and address here is invented.

import (
	"strings"
	"testing"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/jobs/corpus"
)

func TestScrubKeepsRequirementsWhole(t *testing.T) {
	for _, line := range []string{
		"Strong Kafka. Reach out to other teams to debug incidents",
		"Build a recruiter platform on Kubernetes",
		"Build a Recruiter Platform on Kubernetes",
		"Liên hệ giữa các đội: Kubernetes, Terraform",
		"Liên hệ khách hàng để xử lý sự cố Kubernetes",
		"Giao tiếp tiếng Anh, Linux và liên hệ với đối tác",
		"- You will contact vendors and reach out to Engineering and Product.",
		"- Reach out to SRE for help with on-call.",
		"- Be the first point of contact: triage alerts and page the owner.",
		"- Experience with Call Center systems",
		"Mobile: React Native experience",
		"Telegram: bot API experience",
		"Email: design reliable delivery queues",
		"HR: Workday integration experience",
		"Ask for help early, e.g. in the incident channel",
		"- Step two: Talent Acquisition Partner Call",
		"- (15 minutes) Recruiter Phone Chat",
		"- (50 minutes) Hiring Manager Conversation",
		"- Lastly, a Hiring Manager Whiteboard Hour",
		"Our dogs @ Quillstone.example",
		"We only write from an @example.com address, or @jobs.example.com.",
		"Apply on our site, not @example.com. We reply in a week.",
		"- Salary 20.000.000 - 30.000.000 VND",
		"- Salary 20.000.000 – 30.000.000 VND",
		"- Up to 84.500.000.000 VND of traffic",
		"- 5 years of experience, 2019–2024 and 2015 - 2019 - 2024",
		"- Networks such as 10.0.0.0/24, 192.168.100.200 and 84.200.100.150",
		"- Scale from 0 - 100 000 000 events",
		"- Dates 05.01.2027 - 09.01.2027 and TLS 1.3",
		"- Ports 8080 and 9092, 99.999% uptime",
	} {
		if got := corpus.Scrub(line); got != line {
			t.Errorf("Scrub(%q) = %q", line, got)
		}
	}
}

func TestScrubRemovesOnlyThePerson(t *testing.T) {
	for in, want := range map[string]string{
		"Terraform required. Please contact Mai Tran for details.": "Terraform required.",
		"Please email help@example.com. We reply fast.":            "Please email . We reply fast.",
		"Write to help[at]example.co. Need Linux.":                 "Write to . Need Linux.",
		"Write to mai [at] example [dot] com today":                "Write to  today",
		"Write to mai.tran @ example.com today":                    "Write to  today",
		"Our recruiter Mai Tran will call. Linux.":                 "Linux.",
		"Posted by Mai Tran":                                       "",
		"- Terraform required. Please contact Mai Tran.":           "- Terraform required.",
		"- Contact Bao for details. Kafka is a must.":              "- Kafka is a must.",
		"Kafka is a must; email Mai at the office":                 "Kafka is a must",
		"Our recruiter, Mai Tran, will call you. Bring questions.": "Bring questions.",
		"The hiring manager is Mai. Linux is required.":            "Linux is required.",
		"Ms. Ngoc will answer. Docker is required.":                "Docker is required.",
		"Yêu cầu Docker. Liên hệ chị Ngoc để biết thêm.":           "Yêu cầu Docker.",
		"Yêu cầu Docker. Anh Minh phụ trách tuyển dụng.":           "Yêu cầu Docker.",
		"Linux required. DM me for the full description.":          "Linux required.",
		"Know Linux, HR: Mai Tran":                                 "Know Linux",
		"HR: Mai Tran | Location: Hanoi":                           "Location: Hanoi",
		"Hiring manager: Mai Tran":                                 "",
		"Talent Acquisition: Mai Tran - Senior Partner":            "",
		"Người phụ trách: chị Ngoc":                                "",
		"Người phụ trách: Trần Thị Mai":                            "",
		"Contact person: MAI TRAN":                                 "",
		"Recruiter : Mai":                                          "",
		"Zalo: ngoc_hr":                                            "",
		"Telegram: @ngoc":                                          "",
		"Skype: ngoc.hr":                                           "",
		"Phone: 3822 1234 ext 5":                                   "",
		"Email: mai@example.com":                                   "",
		"HR:\nMai Tran\nRequirements":                              "Requirements",
		"Requirements\n\n- Linux":                                  "Requirements\n\n- Linux",
	} {
		if got := corpus.Scrub(in); got != want {
			t.Errorf("Scrub(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestScrubRemovesPhoneNumbers(t *testing.T) {
	for _, number := range []string{
		"+84 900 000 000", "0900 000 000", "0900.000.000", "84 900 000 000", "84900000000",
		"(84) 28 3822 1234", "(+84) 28 3822 1234", "1-800-555-0199", "1 (212) 555-0199", "1.800.555.0199",
		"(212) 555-0199", "(212)555-0199", "0900–000–000", "0900 – 000 – 000", "1–800–555–0199",
		"212 – 555 – 0199", "+84‑900‑000‑000",
	} {
		got := corpus.Scrub("Know Linux. Ring " + number + " today.")
		if strings.ContainsAny(got, "0123456789") || !strings.Contains(got, "Know Linux.") {
			t.Errorf("%q was left: %q", number, got)
		}
	}
	// Two numbers with a dash between are both removed.
	if got := corpus.Scrub("Ring 0900 000 000 - 0900 111 111"); strings.ContainsAny(got, "0123456789") {
		t.Errorf("two numbers: %q", got)
	}
}

// The block LinkedIn pastes has names on lines of their own, and ends where the
// ad goes on.
func TestScrubPeopleBlock(t *testing.T) {
	in := "Meet the hiring team\nDuc Pham\n• 3rd+\nSenior Talent Partner\nMessage\nAbout the job\nLinux"
	if got := corpus.Scrub(in); got != "About the job\nLinux" {
		t.Errorf("got %q", got)
	}
	for _, rest := range []string{"- Kubernetes", "You will run our Kubernetes clusters every day."} {
		if got := corpus.Scrub("Meet the hiring team\nDuc Pham\n" + rest); got != rest {
			t.Errorf("got %q, want %q", got, rest)
		}
	}
}

func FuzzScrub(f *testing.F) {
	f.Add("HR: Mai. Call +84 900 000 000 – 0900 111 111; contact Bao")
	f.Add("- \n.\n(| ! ? …")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 1<<12 {
			t.Skip()
		}
		// Whatever is removed once stays removed.
		once := corpus.Scrub(s)
		if twice := corpus.Scrub(once); len(twice) > len(once) {
			t.Errorf("Scrub grew %q into %q", once, twice)
		}
	})
}

// An ad may be 1 MB, and some arrive as one line. The limit allows for the race
// detector, and is far under the minute that work growing with the square of a
// line's length took.
func TestScrubALongLine(t *testing.T) {
	for _, part := range []string{"a. ", "email: x ", "phone: x ", "HR: x ", "liên hệ chị x ", "tiếng Anh Tốt liên hệ ", "contact Bao ", "1 ", "0900 - "} {
		line := strings.Repeat(part, 200_000/len(part))
		start := time.Now()
		corpus.Scrub(line)
		if took := time.Since(start); took > 10*time.Second {
			t.Errorf("%q repeated took %s", part, took)
		}
	}
}
