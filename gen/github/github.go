// Package github is a minimal GraphQL client (net/http, no SDK).
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

// DefaultURL is the public GraphQL endpoint.
const DefaultURL = "https://api.github.com/graphql"

// Client talks to the GraphQL API. The token is never logged or printed.
type Client struct {
	HTTP  *http.Client
	URL   string
	Token string
}

// Day is one calendar cell.
type Day struct {
	Date    string `json:"date"`
	Count   int    `json:"contributionCount"`
	Level   string `json:"contributionLevel"`
	Weekday int    `json:"weekday"`
}

// Lang is one language and the bytes of code written in it.
type Lang struct {
	Name  string
	Bytes int
}

// topLangs is how many languages the langs card shows.
const topLangs = 5

// Release is the latest release of a featured repository; zero when it has none.
type Release struct {
	Tag  string
	Date string // YYYY-MM-DD, as published
}

// Profile is everything the generator needs from the API.
type Profile struct {
	Total      int
	Langs      []Lang // top languages across public repos, by bytes
	Weeks      [][]Day
	DevHarness Release
	Palco      Release
}

// repositories(first:100) is enough for this profile; shortcut: no pagination, add it past 100 public repos.
const query = `query($login:String!,$from:DateTime!,$to:DateTime!){
  user(login:$login){
    repositories(privacy:PUBLIC,ownerAffiliations:OWNER,isFork:false,first:100){nodes{
      languages(first:10,orderBy:{field:SIZE,direction:DESC}){edges{size node{name}}}}}
    contributionsCollection(from:$from,to:$to){contributionCalendar{
    totalContributions weeks{contributionDays{date contributionCount contributionLevel weekday}}}}}
  dh:repository(owner:$login,name:"dev-harness"){latestRelease{tagName publishedAt}}
  palco:repository(owner:$login,name:"palco"){latestRelease{tagName publishedAt}}
}`

type featured struct {
	Rel *struct {
		Tag string `json:"tagName"`
		At  string `json:"publishedAt"`
	} `json:"latestRelease"`
}

func (f *featured) release() (r Release) {
	if f == nil || f.Rel == nil {
		return r
	}
	r.Tag = f.Rel.Tag
	if len(f.Rel.At) >= 10 {
		r.Date = f.Rel.At[:10]
	}
	return r
}

type response struct {
	Data struct {
		User *struct {
			Repos struct {
				Nodes []struct {
					Langs struct {
						Edges []struct {
							Size int `json:"size"`
							Node struct {
								Name string `json:"name"`
							} `json:"node"`
						} `json:"edges"`
					} `json:"languages"`
				} `json:"nodes"`
			} `json:"repositories"`
			CC struct {
				Cal struct {
					Total int `json:"totalContributions"`
					Weeks []struct {
						Days []Day `json:"contributionDays"`
					} `json:"weeks"`
				} `json:"contributionCalendar"`
			} `json:"contributionsCollection"`
		} `json:"user"`
		DH    *featured `json:"dh"`
		Palco *featured `json:"palco"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// Fetch loads the profile data for login over [from, to].
func (c *Client) Fetch(ctx context.Context, login string, from, to time.Time) (*Profile, error) {
	if c.Token == "" {
		return nil, errors.New("github: GITHUB_TOKEN is not set")
	}
	body, _ := json.Marshal(map[string]any{
		"query": query,
		"variables": map[string]string{
			"login": login,
			"from":  from.UTC().Format(time.RFC3339),
			"to":    to.UTC().Format(time.RFC3339),
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github: request failed: %w", scrub(err))
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github: HTTP %d", resp.StatusCode)
	}
	var r response
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("github: bad response: %w", err)
	}
	if len(r.Errors) > 0 {
		return nil, fmt.Errorf("github: %s", r.Errors[0].Message)
	}
	if r.Data.User == nil {
		return nil, fmt.Errorf("github: user %q not found", login)
	}
	p := &Profile{Total: r.Data.User.CC.Cal.Total}
	for _, w := range r.Data.User.CC.Cal.Weeks {
		p.Weeks = append(p.Weeks, w.Days)
	}
	u := r.Data.User
	bytesBy := map[string]int{}
	for _, n := range u.Repos.Nodes {
		for _, e := range n.Langs.Edges {
			bytesBy[e.Node.Name] += e.Size
		}
	}
	for name, b := range bytesBy {
		p.Langs = append(p.Langs, Lang{name, b})
	}
	// Bytes desc, then name: map order must not leak into the output.
	sort.Slice(p.Langs, func(i, j int) bool {
		if p.Langs[i].Bytes != p.Langs[j].Bytes {
			return p.Langs[i].Bytes > p.Langs[j].Bytes
		}
		return p.Langs[i].Name < p.Langs[j].Name
	})
	if len(p.Langs) > topLangs {
		p.Langs = p.Langs[:topLangs]
	}
	p.DevHarness, p.Palco = r.Data.DH.release(), r.Data.Palco.release()
	return p, nil
}

// scrub drops the URL from transport errors so nothing request-specific leaks.
func scrub(err error) error {
	var ue interface{ Unwrap() error }
	if errors.As(err, &ue) && ue.Unwrap() != nil {
		return ue.Unwrap()
	}
	return err
}
