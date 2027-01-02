//go:build unix

package drill

// Programs that behave badly, on real Docker. Set REFAULT_DOCKER_TEST=1.
//
// What a program can do is proved mostly by reading: its mounts, its rights and
// its limits. The few writes it tries are inside a container that is thrown
// away, or in a copy made for this test.

import (
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/docker"
)

// probe is a drill whose two tests call the program's one function and report
// what it answered.
func probe(t *testing.T, language string) *Drill {
	t.Helper()
	files := map[string]string{"TASK.md": "probe"}
	cases := `[{"id":"test_example","title":"e","example":true},{"id":"test_more","title":"m"}]`
	source, program := "probe.py", "def solve():\n    return \"ok\"\n"
	if language == "go" {
		cases = `[{"id":"TestExample","title":"e","example":true},{"id":"TestMore","title":"m"}]`
		source, program = "probe.go", "package probe\n\nfunc Solve() string { return \"ok\" }\n"
		files["_files/start/probe_test.go"] = "package probe\n\nimport \"testing\"\n\nfunc TestExample(t *testing.T) {\n\tif got := Solve(); got != \"ok\" {\n\t\tt.Fatalf(\"got: %s\", got)\n\t}\n}\n"
		files["_files/checks/more_test.go"] = "package probe\n\nimport \"testing\"\n\nfunc TestMore(t *testing.T) {\n\tif got := Solve(); got != \"ok\" {\n\t\tt.Fatalf(\"got: %s\", got)\n\t}\n}\n"
	} else {
		test := "import pytest\n\nfrom probe import solve\n\n\ndef NAME():\n    got = solve()\n    if got != \"ok\":\n        pytest.fail(f\"got: {got}\", pytrace=False)\n"
		files["_files/start/test_probe.py"] = strings.Replace(test, "NAME", "test_example", 1)
		files["_files/checks/test_more.py"] = strings.Replace(test, "NAME", "test_more", 1)
	}
	files["_files/start/"+source] = program
	files["_files/solution/"+source] = program
	files["_files/second/"+source] = program
	files["_files/wrong/w/"+source] = program
	files["drill.json"] = `{"id":"probe","kind":"code","language":"` + language + `","title":"t","summary":"s",
		"level":"Mid","minutes":20,"roles":[],"edit":["` + source + `"],"cases":` + cases + `,"hints":["h"],
		"solution":[{"file":"` + source + `","why":"w"}],"wrong":[{"name":"w","why":"w","fails":["` +
		map[string]string{"go": "TestMore", "python": "test_more"}[language] + `"]}]}`

	root := fstest.MapFS{}
	for name, content := range files {
		root["drills/probe/"+name] = &fstest.MapFile{Data: []byte(content)}
	}
	drills, err := LoadAll(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	return drills[0]
}

func realDocker(t *testing.T, language string) (*Runner, *Drill) {
	t.Helper()
	if os.Getenv("REFAULT_DOCKER_TEST") == "" {
		t.Skip("set REFAULT_DOCKER_TEST=1 to run drills on real Docker")
	}
	d := probe(t, language)
	if err := Prepare(context.Background(), d, io.Discard, func() { t.Log("building the image") }); err != nil {
		t.Fatal(err)
	}
	return &Runner{Home: t.TempDir()}, d
}

// behave marks a program whose function has the given body.
func behave(ctx context.Context, t *testing.T, r *Runner, d *Drill, imports, body string) (Result, time.Duration, error) {
	t.Helper()
	name, program := "probe.py", imports+"\n\ndef solve():\n"+body
	if d.Language == "go" {
		name, program = "probe.go", "package probe\n\n"+imports+"\n\nfunc Solve() string {\n"+body+"\n}\n"
	}
	began := time.Now()
	result, err := r.mark(ctx, d, map[string][]byte{name: []byte(program)})
	return result, time.Since(began), err
}

func noBoxes(t *testing.T) {
	t.Helper()
	out, err := exec.Command("docker", "ps", "--all", "--quiet", "--filter", "label="+docker.BoxLabel).Output()
	if err != nil || strings.TrimSpace(string(out)) != "" {
		t.Fatalf("a container is left behind: %q %v", out, err)
	}
}

type program struct{ imports, body string }

func TestRealDockerHostilePrograms(t *testing.T) {
	// A strict umask must not close the files to the container's user.
	defer syscall.Umask(syscall.Umask(0o077))

	look := map[string]program{
		// Identity, rights and limits, as the container sees them.
		"go": {`import (
	"os"
	"strings"
)`, `	read := func(name string) string {
		b, _ := os.ReadFile(name)
		return string(b)
	}
	var found []string
	for _, line := range strings.Split(read("/proc/self/status"), "\n") {
		for _, want := range []string{"Uid:", "CapEff:", "NoNewPrivs:"} {
			if strings.HasPrefix(line, want) {
				found = append(found, strings.Join(strings.Fields(line), " "))
			}
		}
	}
	for _, line := range strings.Split(read("/proc/mounts"), "\n") {
		if f := strings.Fields(line); len(f) > 3 && (f[1] == "/" || f[1] == "/work") {
			found = append(found, f[1]+" "+strings.Split(f[3], ",")[0])
		}
	}
	found = append(found, "memory "+strings.TrimSpace(read("/sys/fs/cgroup/memory.max")), "pids "+strings.TrimSpace(read("/sys/fs/cgroup/pids.max")))
	return strings.Join(found, "; ")`},
		"python": {"import pathlib", `    found = []
    for line in pathlib.Path("/proc/self/status").read_text().splitlines():
        if line.startswith(("Uid:", "CapEff:", "NoNewPrivs:")):
            found.append(" ".join(line.split()))
    for line in pathlib.Path("/proc/mounts").read_text().splitlines():
        f = line.split()
        if f[1] in ("/", "/work"):
            found.append(f"{f[1]} {f[3].split(',')[0]}")
    cgroup = pathlib.Path("/sys/fs/cgroup")
    found += ["memory " + (cgroup / "memory.max").read_text().strip(), "pids " + (cgroup / "pids.max").read_text().strip()]
    return "; ".join(found)
`},
	}
	network := map[string]program{
		"go": {`import (
	"net"
	"time"
)`, `	found := "interfaces:"
	all, _ := net.Interfaces()
	for _, i := range all {
		found += " " + i.Name
	}
	// An address that is set aside for documentation, and reaches nobody.
	_, err := net.DialTimeout("tcp", "192.0.2.1:80", 2*time.Second)
	return found + "; " + err.Error()`},
		"python": {"import socket", `    found = "interfaces: " + " ".join(name for _, name in socket.if_nameindex())
    try:
        socket.create_connection(("192.0.2.1", 80), timeout=2)
    except OSError as error:
        return f"{found}; {error.strerror}"
    return found + "; connected"
`},
	}
	writes := map[string]program{
		"go": {`import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)`, `	var writable []string
	filepath.WalkDir("/", func(p string, e fs.DirEntry, err error) error {
		if p == "/proc" || p == "/sys" || p == "/tmp" {
			return fs.SkipDir
		}
		// Asks the system whether this user may write there, without writing.
		if err == nil && e.IsDir() && syscall.Access(p, 2) == nil {
			writable = append(writable, p)
		}
		return nil
	})
	for _, p := range []string{"/x", "/work/x", "/etc/x", "/dev/shm/x", "/var/tmp/x"} {
		if os.WriteFile(p, []byte("x"), 0o644) == nil {
			writable = append(writable, "wrote "+p)
		}
	}
	if err := os.WriteFile("/tmp/x", []byte("x"), 0o644); err != nil {
		return err.Error()
	}
	return "writable beside /tmp: " + strings.Join(writable, " ")`},
		"python": {"import os", `    writable = []
    for path, folders, _ in os.walk("/"):
        folders[:] = [f for f in folders if os.path.join(path, f) not in ("/proc", "/sys", "/tmp")]
        # Asks the system whether this user may write there, without writing.
        if os.access(path, os.W_OK):
            writable.append(path)
    for path in ("/x", "/work/x", "/etc/x", "/dev/shm/x", "/var/tmp/x"):
        try:
            open(path, "w").close()
            writable.append("wrote " + path)
        except OSError:
            pass
    open("/tmp/x", "w").close()
    return "writable beside /tmp: " + " ".join(writable)
`},
	}
	loop := map[string]program{"go": {"", "\tfor {\n\t}"}, "python": {"", "    while True:\n        pass\n"}}
	print := map[string]program{
		"go":     {`import "fmt"`, "\tfor {\n\t\tfmt.Println(\"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx\")\n\t}"},
		"python": {"", "    while True:\n        print(\"x\" * 1000)\n"},
	}
	processes := map[string]program{
		"go": {`import (
	"fmt"
	"os/exec"
)`, `	var started []*exec.Cmd
	for len(started) < 10000 {
		c := exec.Command("sleep", "30")
		if c.Start() != nil {
			break
		}
		started = append(started, c)
	}
	for _, c := range started {
		c.Process.Kill()
	}
	return fmt.Sprintf("started %d", len(started))`},
		"python": {"import subprocess", `    started = []
    try:
        while len(started) < 10000:
            started.append(subprocess.Popen(["sleep", "30"]))
    except OSError:
        pass
    for process in started:
        process.kill()
    return f"started {len(started)}"
`},
	}
	memory := map[string]program{
		"go": {"", `	var kept [][]byte
	for {
		b := make([]byte, 16<<20)
		for i := range b {
			b[i] = 1
		}
		kept = append(kept, b)
	}`},
		"python": {"", "    kept = []\n    while True:\n        kept.append(b\"x\" * (16 << 20))\n"},
	}
	leave := map[string]program{"go": {`import "os"`, "\tos.Exit(0)\n\treturn \"\""}, "python": {"import os", "    os._exit(0)\n"}}

	for _, language := range []string{"go", "python"} {
		t.Run(language, func(t *testing.T) {
			r, d := realDocker(t, language)
			check := func(name string, p program, judge func(t *testing.T, result Result, took time.Duration)) {
				t.Run(name, func(t *testing.T) {
					result, took, err := behave(context.Background(), t, r, d, p.imports, p.body)
					if err != nil {
						t.Fatal(err)
					}
					if result.Build != "" {
						t.Fatalf("does not build:\n%s", result.Build)
					}
					if result.Passed {
						t.Fatal("it passed")
					}
					judge(t, result, took)
					noBoxes(t)
				})
			}
			// answered is what the program's function returned, as the test saw it.
			answered := func(result Result, want ...string) {
				t.Helper()
				if len(result.Cases) == 0 {
					t.Fatalf("no cases: %+v", result)
				}
				for _, w := range want {
					if !strings.Contains(result.Cases[0].Message, w) {
						t.Errorf("%q is not in:\n%s", w, result.Cases[0].Message)
					}
				}
				t.Log(result.Cases[0].Message)
			}

			if result, took, err := behave(context.Background(), t, r, d, "", map[string]string{"go": `	return "ok"`, "python": "    return \"ok\"\n"}[language]); err != nil || !result.Passed {
				t.Fatalf("a good program does not pass: %+v %v", result, err)
			} else {
				t.Logf("one check took %s", took.Round(time.Millisecond))
			}
			check("rights and limits", look[language], func(t *testing.T, result Result, _ time.Duration) {
				answered(result, "Uid: 65534 65534 65534 65534", "CapEff: 0000000000000000", "NoNewPrivs: 1", "/ ro", "/work ro", "memory 536870912", "pids 256")
			})
			check("network", network[language], func(t *testing.T, result Result, _ time.Duration) {
				answered(result, "interfaces: lo;", "unreachable")
			})
			check("writing outside /tmp", writes[language], func(t *testing.T, result Result, _ time.Duration) {
				answered(result, "writable beside /tmp:")
				if message := result.Cases[0].Message; !strings.HasSuffix(strings.TrimSpace(message), "writable beside /tmp:") {
					t.Errorf("something else is writable: %s", message)
				}
			})
			check("endless loop", loop[language], func(t *testing.T, result Result, took time.Duration) {
				for _, c := range result.Cases {
					if c.Status != TimedOut {
						t.Errorf("%s: %s", c.ID, c.Status)
					}
				}
				if took > 30*time.Second {
					t.Errorf("took %s", took)
				}
			})
			check("printing without end", print[language], func(t *testing.T, result Result, took time.Duration) {
				if result.Stopped != docker.StoppedByOutput || took > 30*time.Second {
					t.Errorf("stopped by %q after %s", result.Stopped, took)
				}
				t.Log(result.Limit())
			})
			check("many processes", processes[language], func(t *testing.T, result Result, _ time.Duration) {
				answered(result, "started ")
				var n int
				_, after, _ := strings.Cut(result.Cases[0].Message, "started ")
				for _, r := range after {
					if r < '0' || r > '9' {
						break
					}
					n = n*10 + int(r-'0')
				}
				if n == 0 || n >= 256 {
					t.Errorf("started %d processes", n)
				}
			})
			check("memory", memory[language], func(t *testing.T, result Result, _ time.Duration) {
				t.Logf("stopped %q, first case: %s: %s", result.Stopped, result.Cases[0].Status, result.Cases[0].Message)
			})
			check("ending the process early", leave[language], func(t *testing.T, result Result, _ time.Duration) {
				for _, c := range result.Cases {
					if c.Status == Passed {
						t.Errorf("%s passed", c.ID)
					}
				}
			})
			if language == "python" {
				// A skipped test is no pass, even when the program skips it.
				check("skipping the tests", program{"import pytest", "    pytest.skip(\"later\")\n"}, func(t *testing.T, result Result, _ time.Duration) {
					for _, c := range result.Cases {
						if c.Status != Skipped {
							t.Errorf("%s: %s", c.ID, c.Status)
						}
					}
				})
			}
			t.Run("the time limit of a check", func(t *testing.T) {
				r.box = func(ctx context.Context, b docker.Box) (docker.Ran, error) {
					b.Time = 3 * time.Second
					return b.Run(ctx)
				}
				defer func() { r.box = nil }()
				result, took, err := behave(context.Background(), t, r, d, loop[language].imports, loop[language].body)
				if err != nil || result.Stopped != docker.StoppedByTime || result.Passed || took > 20*time.Second {
					t.Fatalf("stopped by %q after %s: %v", result.Stopped, took, err)
				}
				noBoxes(t)
			})
			t.Run("interrupted", func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				time.AfterFunc(2*time.Second, cancel)
				_, took, err := behave(ctx, t, r, d, loop[language].imports, loop[language].body)
				if err != context.Canceled || took > 20*time.Second {
					t.Fatalf("after %s: %v", took, err)
				}
				noBoxes(t)
			})
		})
	}
}
