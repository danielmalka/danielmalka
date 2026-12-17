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

// Stats are the headline numbers of the stats panel.
type Stats struct {
	Repos, Stars, Followers, Contribs, PRs, Issues int
}

// Lang is one language and the bytes of code written in it.
type Lang struct {
	Name  string
	Bytes int
}

// topLangs is how many languages the langs card shows.
const topLangs = 5

// Profile is everything the generator needs from the API.
type Profile struct {
	Total        int
	Stats        Stats
	Langs        []Lang // top languages across public repos, by bytes
	Weeks        [][]Day
	ReleaseTag   string
	ReleaseDate  string // YYYY-MM-DD, as published
	AgendadorDes string
	AgendadorLng string
}

// repositories(first:100) is enough for this profile; shortcut: no pagination, add it past 100 public repos.
const query = `query($login:String!,$from:DateTime!,$to:DateTime!){
  user(login:$login){followers{totalCount}
    repositories(privacy:PUBLIC,ownerAffiliations:OWNER,isFork:false,first:100){totalCount nodes{stargazerCount
      languages(first:10,orderBy:{field:SIZE,direction:DESC}){edges{size node{name}}}}}
    contributionsCollection(from:$from,to:$to){totalPullRequestContributions totalIssueContributions contributionCalendar{
    totalContributions weeks{contributionDays{date contributionCount contributionLevel weekday}}}}}
  dh:repository(owner:$login,name:"dev-harness"){latestRelease{tagName publishedAt}}
  ag:repository(owner:$login,name:"agendador-go"){description primaryLanguage{name}}
}`

type response struct {
	Data struct {
		User *struct {
			Followers struct {
				Total int `json:"totalCount"`
			} `json:"followers"`
			Repos struct {
				Total int `json:"totalCount"`
				Nodes []struct {
					Stars int `json:"stargazerCount"`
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
				PRs    int `json:"totalPullRequestContributions"`
				Issues int `json:"totalIssueContributions"`
				Cal    struct {
					Total int `json:"totalContributions"`
					Weeks []struct {
						Days []Day `json:"contributionDays"`
					} `json:"weeks"`
				} `json:"contributionCalendar"`
			} `json:"contributionsCollection"`
		} `json:"user"`
		DH *struct {
			Rel *struct {
				Tag string `json:"tagName"`
				At  string `json:"publishedAt"`
			} `json:"latestRelease"`
		} `json:"dh"`
		AG *struct {
			Desc string `json:"description"`
			Lang *struct {
				Name string `json:"name"`
			} `json:"primaryLanguage"`
		} `json:"ag"`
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
	p.Stats = Stats{Repos: u.Repos.Total, Followers: u.Followers.Total, Contribs: u.CC.Cal.Total,
		PRs: u.CC.PRs, Issues: u.CC.Issues}
	bytesBy := map[string]int{}
	for _, n := range u.Repos.Nodes {
		p.Stats.Stars += n.Stars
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
	if dh := r.Data.DH; dh != nil && dh.Rel != nil {
		p.ReleaseTag = dh.Rel.Tag
		if len(dh.Rel.At) >= 10 {
			p.ReleaseDate = dh.Rel.At[:10]
		}
	}
	if ag := r.Data.AG; ag != nil {
		p.AgendadorDes = ag.Desc
		if ag.Lang != nil {
			p.AgendadorLng = ag.Lang.Name
		}
	}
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
