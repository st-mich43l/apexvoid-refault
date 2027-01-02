package fetch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/jobs/corpus"
)

// Board is one employer's job board.
type Board struct {
	Source string `json:"source"`
	Board  string `json:"board"`
}

// A board's name goes into an address, so nothing else may be in it.
var token = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// LoadBoards reads and validates jobs/boards.json.
func LoadBoards(data []byte) ([]Board, error) {
	var boards []Board
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&boards); err != nil {
		return nil, fmt.Errorf("boards: %w", err)
	}
	seen := map[Board]bool{}
	for _, b := range boards {
		if _, ok := sources[b.Source]; !ok || !token.MatchString(b.Board) || seen[b] {
			return nil, fmt.Errorf("boards: %q of %q has an unknown source or a bad name, or is listed twice", b.Board, b.Source)
		}
		seen[b] = true
	}
	return boards, nil
}

// Postings downloads every published ad of a board. The ads have no role yet,
// and their text is as the employer wrote it.
func (c *Client) Postings(ctx context.Context, b Board) ([]corpus.Ad, error) {
	base, ok := c.base[b.Source]
	if !ok || !token.MatchString(b.Board) {
		return nil, fmt.Errorf("unknown source or bad board name")
	}
	if b.Source == "greenhouse" {
		return c.greenhouse(ctx, base, b)
	}
	return c.lever(ctx, base, b)
}

func (c *Client) greenhouse(ctx context.Context, base string, b Board) ([]corpus.Ad, error) {
	body, err := c.get(ctx, base+"/v1/boards/"+b.Board+"/jobs?content=true")
	if err != nil {
		return nil, err
	}
	var answer struct {
		Jobs []struct {
			ID             int64  `json:"id"`
			Title          string `json:"title"`
			CompanyName    string `json:"company_name"`
			Content        string `json:"content"`
			FirstPublished string `json:"first_published"`
			Location       struct {
				Name string `json:"name"`
			} `json:"location"`
		} `json:"jobs"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return nil, fmt.Errorf("the answer is not the expected JSON: %w", err)
	}
	var ads []corpus.Ad
	for _, j := range answer.Jobs {
		content := j.Content
		// The HTML arrives with its own marks written as entities.
		if !strings.Contains(content, "<") {
			content = html.UnescapeString(content)
		}
		ads = append(ads, corpus.Ad{
			Source: b.Source, Board: b.Board, SourceID: strconv.FormatInt(j.ID, 10),
			Employer: orElse(j.CompanyName, b.Board), Title: j.Title,
			Locations: places(false, strings.FieldsFunc(j.Location.Name, func(r rune) bool { return r == ';' || r == '|' })),
			Posted:    day(j.FirstPublished), Text: plain(content),
		})
	}
	return ads, nil
}

// The number of ads asked of Lever at a time, and the most pages read.
const (
	page  = 50
	pages = 200
)

func (c *Client) lever(ctx context.Context, base string, b Board) ([]corpus.Ad, error) {
	var ads []corpus.Ad
	for n := range pages {
		body, err := c.get(ctx, fmt.Sprintf("%s/v0/postings/%s?mode=json&skip=%d&limit=%d", base, b.Board, n*page, page))
		if err != nil {
			return nil, err
		}
		var answer []struct {
			ID            string `json:"id"`
			Text          string `json:"text"`
			Description   string `json:"description"`
			Additional    string `json:"additional"`
			CreatedAt     int64  `json:"createdAt"`
			WorkplaceType string `json:"workplaceType"`
			Categories    struct {
				Location     string   `json:"location"`
				AllLocations []string `json:"allLocations"`
			} `json:"categories"`
			Lists []struct {
				Text    string `json:"text"`
				Content string `json:"content"`
			} `json:"lists"`
		}
		if err := json.Unmarshal(body, &answer); err != nil {
			return nil, fmt.Errorf("the answer is not the expected JSON: %w", err)
		}
		for _, j := range answer {
			// A list has its heading apart from its items.
			whole := j.Description
			for _, l := range j.Lists {
				whole += "<h3>" + l.Text + "</h3><ul>" + l.Content + "</ul>"
			}
			names := j.Categories.AllLocations
			if len(names) == 0 {
				names = []string{j.Categories.Location}
			}
			posted := ""
			if j.CreatedAt > 0 {
				posted = time.UnixMilli(j.CreatedAt).UTC().Format(corpus.DateLayout)
			}
			ads = append(ads, corpus.Ad{
				Source: b.Source, Board: b.Board, SourceID: j.ID, Employer: b.Board, Title: j.Text,
				Locations: places(j.WorkplaceType == "remote", names), Posted: posted,
				Text: plain(whole + "<div>" + j.Additional + "</div>"),
			})
		}
		if len(answer) < page {
			return ads, nil
		}
	}
	return ads, nil
}

func places(remote bool, names []string) []corpus.Location {
	var list []corpus.Location
	for _, name := range names {
		if name = strings.TrimSpace(name); name != "" {
			list = append(list, corpus.Location{Name: name, Remote: remote})
		}
	}
	// A remote job with no place named is still remote.
	if len(list) == 0 && remote {
		list = []corpus.Location{{Name: "Remote", Remote: true}}
	}
	return list
}

func orElse(value, other string) string {
	if strings.TrimSpace(value) != "" {
		return value
	}
	return other
}

// day keeps the date of a time, and nothing when there is none.
func day(value string) string {
	if at, err := time.Parse(time.RFC3339, value); err == nil {
		return at.Format(corpus.DateLayout)
	}
	return ""
}
