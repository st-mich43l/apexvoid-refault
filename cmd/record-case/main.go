// Command record-case starts a broken lab, runs the commands of its case and
// saves what they printed. With --check it saves nothing and fails when a
// command no longer works or a recorded fact no longer holds.
//
// Run it from the root of the repository, through scripts/record-case.sh.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/docker"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/record"
)

// A lab that has just started gets this long to show its facts.
const patience = 2 * time.Minute

func main() {
	check := flag.Bool("check", false, "compare with the saved recording and write nothing")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: record-case [--check] <lab>")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, flag.Arg(0), *check); err != nil {
		fmt.Fprintln(os.Stderr, "record-case:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, id string, check bool) (err error) {
	if err := docker.Preflight(ctx); err != nil {
		return err
	}
	labs, err := lab.LoadAll(os.DirFS("."))
	if err != nil {
		return err
	}
	var l *lab.Lab
	for _, one := range labs {
		if one.ID == id {
			l = one
		}
	}
	if l == nil {
		return fmt.Errorf("there is no lab %q", id)
	}
	c, err := record.Load(l)
	if err != nil {
		return err
	}
	if c == nil {
		return fmt.Errorf("labs/%s/case/case.json does not exist", id)
	}
	saved := filepath.Join("labs", id, "case", "recording.json")

	temp, err := os.MkdirTemp("", "refault-record-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	// Its own project name, so that a learner's running lab is never touched.
	project := docker.Project{Name: "record-refault-" + id, Dir: filepath.Join(temp, "workspace"), Out: os.Stderr}
	if err := l.Unpack(project.Dir); err != nil {
		return err
	}
	existing, err := project.Output(ctx, "ps", "--all", "--quiet")
	if err != nil {
		return err
	}
	if existing != "" {
		return fmt.Errorf("the Compose project %s already has containers: another recording is running or was left behind", project.Name)
	}
	defer func() { err = errors.Join(err, project.Remove(context.WithoutCancel(ctx))) }()
	if err := project.Up(ctx); err != nil {
		return err
	}
	if check {
		return verify(ctx, l, c, project, saved)
	}

	fmt.Fprintf(os.Stderr, "Letting the lab run for %d seconds.\n", c.SettleSeconds)
	select {
	case <-time.After(time.Duration(c.SettleSeconds) * time.Second):
	case <-ctx.Done():
		return ctx.Err()
	}
	r, err := record.Take(ctx, l, c, project, time.Now)
	if err != nil {
		return err
	}
	if err := record.Verify(l, c, r); err != nil {
		return err
	}
	text, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(saved, append(text, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Println("Recorded", saved)
	return nil
}

// verify holds both the saved recording and a fresh one to the facts. Times,
// ids and the length of logs differ from run to run; facts and values do not.
func verify(ctx context.Context, l *lab.Lab, c *record.Case, project docker.Project, saved string) error {
	text, err := os.ReadFile(saved)
	if err != nil {
		return err
	}
	var old record.Recording
	if err := json.Unmarshal(text, &old); err != nil {
		return err
	}
	if err := record.Verify(l, c, old); err != nil {
		return fmt.Errorf("the saved recording: %w", err)
	}
	for deadline := time.Now().Add(patience); ; time.Sleep(5 * time.Second) {
		fresh, err := record.Take(ctx, l, c, project, time.Now)
		if err == nil {
			err = record.Verify(l, c, fresh)
		}
		if err == nil && !maps.Equal(fresh.Expected, old.Expected) {
			err = fmt.Errorf("the measured values are now %v, and %v were recorded", fresh.Expected, old.Expected)
		}
		if err == nil {
			fmt.Printf("%s: %d commands run, and the recorded facts hold.\n", l.ID, len(c.Items))
			return nil
		}
		if ctx.Err() != nil || time.Now().After(deadline) {
			return err
		}
	}
}
