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
