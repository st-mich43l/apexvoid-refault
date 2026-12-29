package cli

// Proves that a Kubernetes cluster works inside the lab format, with the lab in
// testdata/cluster, which learners never see. It needs real Docker:
//
//	REFAULT_CLUSTER_TEST=1 go test -v -count=1 -run Cluster ./internal/cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

const proofID = "cluster-proof"

// Settings of the whole computer that a Kubernetes node would like to change.
var hostSettings = []string{
	"vm/overcommit_memory", "vm/panic_on_oom", "kernel/panic", "kernel/panic_on_oops",
	"kernel/keys/root_maxkeys", "kernel/keys/root_maxbytes", "net/netfilter/nf_conntrack_max",
}

func readSettings(t *testing.T) string {
	t.Helper()
	var all strings.Builder
	for _, name := range hostSettings {
		b, _ := os.ReadFile("/proc/sys/" + name) // Not every computer has each one.
		all.WriteString(name + "=" + strings.TrimSpace(string(b)) + "\n")
	}
	return all.String()
}

func TestCluster(t *testing.T) {
	if os.Getenv("REFAULT_CLUSTER_TEST") == "" {
		t.Skip("set REFAULT_CLUSTER_TEST=1 to run a real cluster")
	}
	home := t.TempDir()
	t.Setenv("REFAULT_HOME", home)
	ctx := context.Background()

	refault := func(input string, args ...string) (string, error) {
		var out bytes.Buffer
		a := &App{In: strings.NewReader(input), Out: &out, Version: "test", catalogue: os.DirFS("testdata/cluster")}
		began := time.Now()
		err := a.Run(ctx, args)
		t.Logf("$ refault %s   (%.0fs, input %q)\n%s", strings.Join(args, " "), time.Since(began).Seconds(), input, out.String())
		return out.String(), err
	}
	ok := func(input string, args ...string) string {
		out, err := refault(input, args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return out
	}
	docker := func(args ...string) string {
		out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("docker %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	const project = "label=com.docker.compose.project=refault-" + proofID
	leftBehind := func() string {
		return docker("ps", "--all", "--quiet", "--filter", project) +
			docker("volume", "ls", "--quiet", "--filter", project) +
			docker("network", "ls", "--quiet", "--filter", project)
	}
	defer func() {
		if t.Failed() { // Say why, before the containers are removed.
			for _, name := range []string{"refault-" + proofID, "verify-refault-" + proofID} {
				out, _ := exec.Command("docker", "logs", "--tail", "60", name+"-cluster-1").CombinedOutput()
				t.Logf("log of %s:\n%s", name, out)
			}
		}
		refault("y\n", "stop")
	}()

	before := readSettings(t)
	t.Logf("computer: %s/%s, %d CPUs, Docker %s", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(),
		docker("version", "--format", "{{.Server.Version}}"))
	wants(t, ok("", "list"), "2000 MB of memory", "wide permissions")

	// Nothing starts until the learner agrees.
	wants(t, ok("n\n", "start", proofID), "wide permissions", "Nothing was started.")
	if left := leftBehind(); left != "" {
		t.Fatalf("something was started without consent: %s", left)
	}

	ok("y\n", "start", proofID) // The first start also builds the images.
	ok("", "stop")
	if left := leftBehind(); left != "" {
		t.Fatalf("stop left something behind: %s", left)
	}

	began := time.Now()
	if out := ok("", "start", proofID); strings.Contains(out, "Start it?") {
		t.Error("asked a second time")
	}
	ready := time.Since(began)
	t.Logf("MEASURE ready after %.0fs with the images built", ready.Seconds())
	if ready > 90*time.Second {
		t.Errorf("the cluster took %v to be ready; the limit is 90s", ready)
	}

	if out, err := refault("", "check"); err == nil {
		t.Fatalf("the broken system passed:\n%s", out)
	}
	wants(t, ok("", "answer", "reason", "OOMKilled"), "Right.")

	solution, err := os.ReadFile("testdata/cluster/labs/" + proofID + "/solution/manifests/shop.yaml")
	if err != nil {
		t.Fatal(err)
	}
	set(t, home+"/labs/"+proofID+"/manifests", "shop.yaml", string(solution))
	wants(t, ok("", "check"), "All checks passed.")

	script, err := os.ReadFile("testdata/cluster/mechanisms.sh")
	if err != nil {
		t.Fatal(err)
	}
	mechanisms := docker("compose", "--project-name", "refault-"+proofID, "--project-directory", home+"/labs/"+proofID,
		"--file", home+"/labs/"+proofID+"/compose.yaml", "exec", "-T", "shell", "sh", "-c", string(script))
	t.Logf("mechanisms:\n%s", mechanisms)
	wants(t, mechanisms, "liveness: restarts=", "the fixed version is running", "does not finish", "OOMKilled",
		"preloaded image", "1 ready address", "logs: readable", "internet: not reachable")

	ids := strings.Fields(docker("ps", "--quiet", "--filter", project))
	t.Logf("MEASURE memory:\n%s", docker(append([]string{"stats", "--no-stream", "--format", "{{.Name}} {{.MemUsage}}"}, ids...)...))
	t.Logf("MEASURE memory peak of the node: %s", docker("exec", "refault-"+proofID+"-cluster-1", "sh", "-c",
		"awk '{printf \"%d MiB of %s\", $1/1048576, \"the 1900 MiB limit\"}' /sys/fs/cgroup/memory.peak"))
	t.Logf("MEASURE disk used by the cluster's volumes: %s", docker("exec", "refault-"+proofID+"-cluster-1", "sh", "-c",
		"du -shc /var/lib/rancher/k3s /var/lib/kubelet /var/lib/cni /var/log 2>/dev/null | tail -n 1 | cut -f1"))
	t.Logf("MEASURE image: %s", docker("image", "ls", "--format", "{{.Repository}} {{.Size}}", "refault-"+proofID+"-cluster"))

	ok("", "reset", "--yes")
	if out, err := refault("", "check"); err == nil {
		t.Fatalf("reset did not bring back the broken system:\n%s", out)
	}
	ok("", "stop")
	if left := leftBehind(); left != "" {
		t.Fatalf("stop left something behind: %s", left)
	}

	wants(t, ok("", "verify-lab", proofID), "== lab verified")

	if after := readSettings(t); after != before {
		t.Errorf("the computer's settings changed.\nbefore:\n%s\nafter:\n%s", before, after)
	} else {
		t.Logf("computer settings unchanged:\n%s", after)
	}
}
