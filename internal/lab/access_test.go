package lab

import (
	"io/fs"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	refault "github.com/st-mich43l/apexvoid-refault"
)

func TestNoLabTakesWidePermissionsWithoutSayingSo(t *testing.T) {
	ask := []string{
		"    privileged: true", "    cap_add: [SYS_ADMIN]", "    security_opt:", "    devices: []",
		"    pid: host", "    network_mode: \"host\"", "      - /var/run/docker.sock:/var/run/docker.sock",
	}
	harmless := []string{"    network_mode: service:api", "    # privileged: true is not used", "    read_only: true"}
	for _, line := range ask {
		if !widening.MatchString("services:\n  one:\n" + line + "\n") {
			t.Errorf("%q was not noticed", line)
		}
	}
	for _, line := range harmless {
		if widening.MatchString("services:\n  one:\n" + line + "\n") {
			t.Errorf("%q was taken for a wide permission", line)
		}
	}
}

// The proof that Kubernetes runs in a lab. Learners never see it.
var clusterProof = os.DirFS("../cli/testdata/cluster")

var memLimit = regexp.MustCompile(`(?m)^\s+mem_limit:\s*([0-9]+)m\b`)

// A lab with wide permissions states its real ceiling, and stays within 2 GB.
func TestElevatedLabsStateTheirLimits(t *testing.T) {
	for _, root := range []fs.FS{refault.Labs, clusterProof} {
		labs, err := LoadAll(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range labs {
			if !l.Elevated {
				continue
			}
			compose, err := l.Text("workspace/compose.yaml")
			if err != nil {
				t.Fatal(err)
			}
			total := 0
			for _, m := range memLimit.FindAllStringSubmatch(compose, -1) {
				mb, _ := strconv.Atoi(m[1])
				total += mb
			}
			services := strings.Count(compose, "\n    <<: *common")
			if got := len(memLimit.FindAllString(compose, -1)); got < services {
				t.Errorf("%s: %d services and %d memory limits", l.ID, services, got)
			}
			if l.Memory != total || total > 2048 {
				t.Errorf("%s: lab.json says %d MB, the limits add up to %d MB, and the most allowed is 2048", l.ID, l.Memory, total)
			}
		}
	}
}
