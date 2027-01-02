package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/jobs/corpus"
	"github.com/st-mich43l/apexvoid-refault/internal/jobs/extract"
	"github.com/st-mich43l/apexvoid-refault/internal/jobs/fetch"
)

const usage = `refault-jobs collects job ads, and keeps them in ~/.refault-jobs.

  refault-jobs fetch [--source <name>] [--board <name>] [--boards <file>]
  refault-jobs add [--file <path>] [--site <name>] [--title <t>] [--employer <e>]
                   [--location <l>] [--seen <yyyy-mm-dd>] [--role <id>]
  refault-jobs list [--role <id>] [--region <id>]
  refault-jobs remove <id>
  refault-jobs prune --older-than 180d`

// The largest ad taken from a file or the keyboard.
const largest = 1 << 20

// typedLimit is the length in bytes at which a terminal cuts a typed or pasted
// line, without a word. Linux keeps 4,095 bytes. macOS keeps about 1,024, which
// has not been measured here. Both are rounded down, because refusing a line
// that was whole costs a second try, and saving a cut one loses part of an ad.
func typedLimit(system string) int {
	if system == "darwin" {
		return 1022
	}
	return 4094
}

// cutByTerminal reports a line long enough to have lost its end.
func (a *app) cutByTerminal(text string) error {
	for _, line := range strings.Split(text, "\n") {
		if len(strings.TrimSuffix(line, "\r")) >= a.line {
			return fmt.Errorf("a pasted line reached %d bytes, where the terminal cuts it off. Nothing was saved. Put the ad in a file and use --file, or pipe it in", a.line)
		}
	}
	return nil
}

type boards interface {
	Postings(context.Context, fetch.Board) ([]corpus.Ad, error)
}

type app struct {
	in       io.Reader
	out      io.Writer
	terminal bool // Whether a person is typing.
	line     int  // Where the terminal cuts a typed line.
	home     string
	titles   *extract.Titles
	boards   boards
	now      func() time.Time
}

func (a *app) run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		fmt.Fprintln(a.out, usage)
		return nil
	}
	commands := map[string]func(context.Context, *corpus.Store, []string) error{
		"fetch": a.fetch, "add": a.add, "list": a.list, "remove": a.remove, "prune": a.prune,
	}
	command, ok := commands[args[0]]
	if !ok {
		return fmt.Errorf("%q is not a command\n%s", args[0], usage)
	}
	store, err := corpus.Open(a.home, a.titles)
	if err != nil {
		return err
	}
	return command(ctx, store, args[1:])
}

func flags(name string) *flag.FlagSet {
	set := flag.NewFlagSet(name, flag.ContinueOnError)
	set.SetOutput(io.Discard)
	return set
}

func parse(set *flag.FlagSet, args []string) error {
	if err := set.Parse(args); err != nil || set.NArg() > 0 {
		return errors.New(usage)
	}
	return nil
}

func (a *app) fetch(ctx context.Context, store *corpus.Store, args []string) error {
	set := flags("fetch")
	source, board := set.String("source", "", ""), set.String("board", "", "")
	file := set.String("boards", "jobs/boards.json", "")
	if err := parse(set, args); err != nil {
		return err
	}
	data, err := os.ReadFile(*file)
	if err != nil {
		return fmt.Errorf("%w. Run it from the repository, or give --boards", err)
	}
	all, err := fetch.LoadBoards(data)
	if err != nil {
		return err
	}
	all = slices.DeleteFunc(all, func(b fetch.Board) bool {
		return (*source != "" && b.Source != *source) || (*board != "" && b.Board != *board)
	})
	if len(all) == 0 {
		return errors.New("no board matches")
	}
	var saved, unchanged, skipped, failed int
	var dropped []string
	blocked := map[string]bool{}
	for _, b := range all {
		name := b.Source + " " + b.Board
		if blocked[b.Source] {
			fmt.Fprintf(a.out, "%s: not asked, because %s refused access\n", name, b.Source)
			failed++
			continue
		}
		ads, err := a.boards.Postings(ctx, b)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			blocked[b.Source] = errors.Is(err, fetch.ErrBlocked)
			fmt.Fprintf(a.out, "%s: failed: %s\n", name, printable(err.Error()))
			failed++
			continue
		}
		var kept, added, bad int
		var why error
		for _, ad := range ads {
			if a.titles.Role(ad.Title) == "" {
				skipped++
				dropped = append(dropped, ad.Title)
				continue
			}
			result, err := store.Save(ad, a.now())
			switch {
			case err != nil:
				bad, why = bad+1, err
			case result == corpus.Unchanged:
				kept, unchanged = kept+1, unchanged+1
			default:
				kept, added, saved = kept+1, added+1, saved+1
			}
		}
		fmt.Fprintf(a.out, "%s: %d of %d ads are for a role, %d new or changed", name, kept, len(ads), added)
		if bad > 0 {
			skipped += bad
			fmt.Fprintf(a.out, ", %d could not be saved (%s)", bad, printable(why.Error()))
		}
		fmt.Fprintln(a.out)
	}
	fmt.Fprintf(a.out, "\nSaved %d, unchanged %d, skipped %d, failed boards %d.\n", saved, unchanged, skipped, failed)
	if sample := closest(dropped, 30); len(sample) > 0 {
		fmt.Fprintf(a.out, "\nSome titles that were dropped, nearest misses first. Check them against jobs/titles.json:\n")
		for _, title := range sample {
			fmt.Fprintf(a.out, "  %s\n", printable(title))
		}
	}
	for source, refused := range blocked {
		if refused {
			return fmt.Errorf("%s refused access. Do not try to get round it", source)
		}
	}
	return nil
}

var near = regexp.MustCompile(`(?i)devops|reliab|platform|infrastructure|cloud|architect|voice|sip|system|network|operations|release|kỹ sư`)

// closest picks dropped titles that could be mistakes, then any others.
func closest(titles []string, n int) []string {
	sort.Strings(titles)
	titles = slices.Compact(titles)
	slices.SortStableFunc(titles, func(a, b string) int {
		x, y := near.MatchString(a), near.MatchString(b)
		switch {
		case x == y:
			return 0
		case x:
			return -1
		}
		return 1
	})
	// Spread the sample over the near misses instead of one letter of them.
	first := 0
	for first < len(titles) && near.MatchString(titles[first]) {
		first++
	}
	if first <= n {
		return titles[:min(n, len(titles))]
	}
	var sample []string
	for i := range n {
		sample = append(sample, titles[i*first/n])
	}
	return sample
}

// printable keeps text from a board from steering the terminal.
func printable(s string) string {
	return strings.Join(strings.Fields(extract.Clean(s)), " ")
}

func (a *app) add(_ context.Context, store *corpus.Store, args []string) error {
	set := flags("add")
	file, site := set.String("file", "", ""), set.String("site", "manual", "")
	title, employer := set.String("title", "", ""), set.String("employer", "", "")
	location, seen := set.String("location", "", ""), set.String("seen", "", "")
	role := set.String("role", "", "")
	if err := parse(set, args); err != nil {
		return err
	}
	if !regexp.MustCompile(`^[a-z0-9-]+$`).MatchString(*site) {
		return errors.New("--site takes small letters, digits and hyphens, such as linkedin")
	}
	given := map[string]bool{}
	set.Visit(func(f *flag.Flag) { given[f.Name] = true })

	in := bufio.NewReader(a.in)
	if *file == "" && !a.terminal {
		for _, name := range []string{"title", "employer", "location"} {
			if !given[name] {
				return fmt.Errorf("the ad is read from standard input, so --%s has to be given as an option", name)
			}
		}
	}
	var typed []string // What was typed in answer to a question.
	ask := func(name, question string, value *string) {
		if given[name] || (*file == "" && !a.terminal) {
			return
		}
		fmt.Fprint(a.out, question+": ")
		line, _ := in.ReadString('\n')
		*value = strings.TrimSpace(line)
		typed = append(typed, line)
	}
	ask("title", "Title", title)
	ask("employer", "Employer", employer)
	ask("location", "Location, with ; between several", location)
	ask("seen", "Date seen (yyyy-mm-dd, Enter for today)", seen)

	day := a.now()
	if *seen != "" {
		var err error
		if day, err = time.Parse(corpus.DateLayout, *seen); err != nil || day.After(a.now()) {
			return fmt.Errorf("%q is not a date up to today, as yyyy-mm-dd", *seen)
		}
	}
	if *role != "" {
		if !a.titles.Has(*role) {
			return fmt.Errorf("%q is not a role. See interviews/roles.json", *role)
		}
	} else if a.titles.Role(*title) == "" {
		return fmt.Errorf("the title %q is not one of the five roles. Nothing was saved. If it is one, say which with --role", printable(*title))
	}

	var source io.Reader = in
	if *file != "" {
		f, err := os.Open(*file)
		if err != nil {
			return err
		}
		defer f.Close()
		source = f
	} else if a.terminal {
		fmt.Fprintln(a.out, "Paste the ad, then press Ctrl+D on a line of its own:")
	}
	text, err := io.ReadAll(io.LimitReader(source, largest+1))
	if err != nil {
		return err
	}
	if len(text) > largest {
		return errors.New("that is more than 1 MB, which is not one ad")
	}
	if a.terminal {
		if *file == "" {
			typed = append(typed, string(text))
		}
		if err := a.cutByTerminal(strings.Join(typed, "\n")); err != nil {
			return err
		}
	}

	var places []corpus.Location
	for _, name := range strings.Split(*location, ";") {
		if name = strings.TrimSpace(name); name != "" {
			places = append(places, corpus.Location{Name: name})
		}
	}
	// The same ad pasted again is the same ad, whatever day it is.
	ad := corpus.Ad{Source: corpus.Manual, Board: *site, Employer: *employer, Title: *title, Role: *role, Locations: places, Text: string(text)}
	ad.SourceID = corpus.EmployerKey(*employer) + "-" + corpus.ID(*site, printable(*title), printable(corpus.Scrub(string(text))))
	result, err := store.Save(ad, day)
	if err != nil {
		return err
	}
	verb := map[corpus.Result]string{corpus.New: "Saved", corpus.Updated: "Updated", corpus.Unchanged: "Already had"}[result]
	fmt.Fprintf(a.out, "%s ad %s.\n", verb, corpus.ID(ad.Source, ad.Board, ad.SourceID))
	return nil
}

// roleOf is what the maintainer said, or else what the title says.
func (a *app) roleOf(ad corpus.Ad) string {
	if ad.Role != "" {
		return ad.Role
	}
	return a.titles.Role(ad.Title)
}

func (a *app) list(_ context.Context, store *corpus.Store, args []string) error {
	set := flags("list")
	role, region := set.String("role", "", ""), set.String("region", "", "")
	if err := parse(set, args); err != nil {
		return err
	}
	ads, err := store.Ads()
	if err != nil {
		return err
	}
	table := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "ID\tTitle\tEmployer\tRole\tLevel\tRegion\tAge")
	shown, employers := 0, map[string]bool{}
	for _, ad := range ads {
		var regions []string
		for _, l := range ad.Locations {
			if !slices.Contains(regions, l.Region) {
				regions = append(regions, l.Region)
			}
		}
		if len(regions) == 0 {
			regions = []string{extract.Other}
		}
		sort.Strings(regions)
		is := a.roleOf(ad)
		if (*role != "" && is != *role) || (*region != "" && !slices.Contains(regions, *region)) {
			continue
		}
		age := "?"
		if at, err := time.Parse(corpus.DateLayout, orElse(ad.Posted, ad.FirstSeen)); err == nil {
			age = strconv.Itoa(max(0, int(a.now().Sub(at).Hours()/24))) + "d"
		}
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", ad.ID, cut(ad.Title, 60), cut(ad.Employer, 24), orElse(is, "-"), a.titles.Level(ad.Title, ad.Text), strings.Join(regions, ", "), age)
		shown++
		employers[corpus.EmployerKey(ad.Employer)] = true
	}
	if err := table.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(a.out, "\n%d ads from %d employers.\n", shown, len(employers))
	return nil
}

func orElse(value, other string) string {
	if value != "" {
		return value
	}
	return other
}

func cut(s string, n int) string {
	runes := []rune(printable(s))
	if len(runes) <= n {
		return string(runes)
	}
	return string(runes[:n-1]) + "…"
}

func (a *app) remove(_ context.Context, store *corpus.Store, args []string) error {
	if len(args) != 1 {
		return errors.New(usage)
	}
	n, err := store.Remove(args[0])
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Removed ad %s (%d posting(s)). A fetched ad comes back while its board still lists it.\n", args[0], n)
	return nil
}

func (a *app) prune(_ context.Context, store *corpus.Store, args []string) error {
	set := flags("prune")
	older := set.String("older-than", "", "")
	if err := parse(set, args); err != nil {
		return err
	}
	days, err := strconv.Atoi(strings.TrimSuffix(*older, "d"))
	if err != nil || days <= 0 || !strings.HasSuffix(*older, "d") {
		return errors.New("say how old in days, such as --older-than 180d")
	}
	n, err := store.Prune(a.now().AddDate(0, 0, -days))
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Deleted %d posting(s) not seen for %d days.\n", n, days)
	return nil
}
