// Command refault-jobs collects job ads for the maintainer of Refault. It is not
// part of the learner's command. docs/jobs.md says what it may keep and where.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/jobs/extract"
	"github.com/st-mich43l/apexvoid-refault/internal/jobs/fetch"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	app, err := newApp()
	if err == nil {
		err = app.run(ctx, os.Args[1:])
	}
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "refault-jobs:", err)
		os.Exit(1)
	}
}

func newApp() (*app, error) {
	titles, err := loadTitles()
	if err != nil {
		return nil, err
	}
	home, err := jobsHome()
	if err != nil {
		return nil, err
	}
	info, err := os.Stdin.Stat()
	terminal := err == nil && info.Mode()&os.ModeCharDevice != 0
	return &app{in: os.Stdin, out: os.Stdout, terminal: terminal, line: typedLimit(runtime.GOOS), home: home, titles: titles, boards: fetch.New(), now: time.Now}, nil
}

func loadTitles() (*extract.Titles, error) {
	var roles []struct {
		ID string `json:"id"`
	}
	data, err := refault.Interviews.ReadFile("interviews/roles.json")
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &roles); err != nil {
		return nil, err
	}
	var ids []string
	for _, r := range roles {
		ids = append(ids, r.ID)
	}
	return extract.LoadTitles(refault.TitleRules, ids)
}

// jobsHome is ~/.refault-jobs, or REFAULT_JOBS_HOME.
func jobsHome() (string, error) {
	home := os.Getenv("REFAULT_JOBS_HOME")
	if home == "" {
		user, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(user, ".refault-jobs"), nil
	}
	home, err := filepath.Abs(home)
	if err != nil {
		return "", err
	}
	// Ads must never end up in a repository.
	for dir := home; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return "", fmt.Errorf("REFAULT_JOBS_HOME is inside the repository at %s, and ads must stay outside one", dir)
		}
		if dir == filepath.Dir(dir) {
			return home, nil
		}
	}
}
