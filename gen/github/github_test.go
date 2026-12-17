package github

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const okBody = `{"data":{
 "user":{"contributionsCollection":{"contributionCalendar":{"totalContributions":3,"weeks":[
  {"contributionDays":[{"date":"2026-12-13","contributionCount":0,"contributionLevel":"NONE","weekday":0},
                       {"date":"2026-12-14","contributionCount":3,"contributionLevel":"FOURTH_QUARTILE","weekday":1}]}]}}},
 "dh":{"latestRelease":{"tagName":"v1.6.0","publishedAt":"2026-12-10T12:00:00Z"}},
 "ag":{"description":"","primaryLanguage":{"name":"Go"}}}}`

func TestFetch(t *testing.T) {
	var gotAuth string
	var gotVars map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		b, _ := io.ReadAll(r.Body)
		var in struct{ Variables map[string]string }
		_ = json.Unmarshal(b, &in)
		gotVars = in.Variables
		io.WriteString(w, okBody)
	}))
	defer srv.Close()
	c := &Client{URL: srv.URL, Token: "secret-token"}
	p, err := c.Fetch(context.Background(), "danielmalka", time.Unix(0, 0), time.Unix(86400, 0))
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer secret-token" || gotVars["login"] != "danielmalka" {
		t.Errorf("auth=%q vars=%v", gotAuth, gotVars)
	}
	if p.Total != 3 || len(p.Weeks) != 1 || len(p.Weeks[0]) != 2 || p.Weeks[0][1].Level != "FOURTH_QUARTILE" {
		t.Errorf("calendar: %+v", p)
	}
	if p.ReleaseTag != "v1.6.0" || p.ReleaseDate != "2026-12-10" || p.AgendadorDes != "" || p.AgendadorLng != "Go" {
		t.Errorf("repos: %+v", p)
	}
}

func TestFetchErrors(t *testing.T) {
	cases := map[string]struct {
		status int
		body   string
		token  string
	}{
		"no token":  {200, okBody, ""},
		"http 401":  {401, `{"message":"Bad credentials"}`, "t"},
		"gql error": {200, `{"errors":[{"message":"boom"}]}`, "t"},
		"no user":   {200, `{"data":{"user":null}}`, "t"},
		"bad json":  {200, `not json`, "t"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			c := &Client{URL: srv.URL, Token: tc.token}
			_, err := c.Fetch(context.Background(), "x", time.Now(), time.Now())
			if err == nil {
				t.Fatal("expected error")
			}
			if strings.Contains(err.Error(), "Bearer") {
				t.Errorf("error leaks auth: %v", err)
			}
		})
	}
}

const statsBody = `{"data":{"user":{"followers":{"totalCount":7},
 "repositories":{"totalCount":9,"nodes":[
  {"stargazerCount":5,"languages":{"edges":[{"size":900,"node":{"name":"Go"}},{"size":100,"node":{"name":"Shell"}}]}},
  {"stargazerCount":2,"languages":{"edges":[{"size":300,"node":{"name":"Go"}},{"size":400,"node":{"name":"PHP"}},{"size":50,"node":{"name":"C"}},
    {"size":50,"node":{"name":"B"}},{"size":50,"node":{"name":"A"}},{"size":10,"node":{"name":"Z"}}]}}]},
 "contributionsCollection":{"totalPullRequestContributions":11,"totalIssueContributions":4,
  "contributionCalendar":{"totalContributions":321,"weeks":[]}}}}}`

func TestFetchStatsAndLangs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		for _, key := range []string{"followers", "stargazerCount", "languages", "totalPullRequestContributions", "totalIssueContributions"} {
			if !strings.Contains(string(b), key) {
				t.Errorf("query lacks %s", key)
			}
		}
		io.WriteString(w, statsBody)
	}))
	defer srv.Close()
	p, err := (&Client{URL: srv.URL, Token: "t"}).Fetch(context.Background(), "x", time.Unix(0, 0), time.Unix(1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Stats{Repos: 9, Stars: 7, Followers: 7, Contribs: 321, PRs: 11, Issues: 4}); p.Stats != want {
		t.Errorf("stats %+v, want %+v", p.Stats, want)
	}
	// Go 1200, PHP 400, Shell 100, then ties at 50 by name: A, B (C and Z cut).
	var names []string
	for _, l := range p.Langs {
		names = append(names, l.Name)
	}
	if got := strings.Join(names, ","); got != "Go,PHP,Shell,A,B" || p.Langs[0].Bytes != 1200 {
		t.Errorf("langs %v", p.Langs)
	}
}
