package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const apiBody = `{"data":{"user":{"contributionsCollection":{"contributionCalendar":{"totalContributions":2,"weeks":[
 {"contributionDays":[{"date":"2026-12-13","contributionCount":0,"contributionLevel":"NONE","weekday":0},
  {"date":"2026-12-14","contributionCount":2,"contributionLevel":"SECOND_QUARTILE","weekday":1}]}]}}},
 "dh":{"latestRelease":{"tagName":"v1.6.0","publishedAt":"2026-12-10T12:00:00Z"}},
 "palco":{"latestRelease":{"tagName":"v1.0.0","publishedAt":"2026-12-30T03:43:38Z"}}}}`

func opts(t *testing.T, only, api string) options {
	t.Helper()
	dir := t.TempDir()
	return options{only: only, content: "../profile/content.yaml", out: dir, readme: filepath.Join(dir, "README.md"),
		apiURL: api, feedURL: deadURL(), now: time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)}
}

func readAll(t *testing.T, dir string) map[string]string {
	t.Helper()
	m := map[string]string{}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		b, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		m[e.Name()] = string(b)
	}
	return m
}

func TestIdempotent(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "test-token")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, apiBody) }))
	defer srv.Close()
	const only = "header,opensource,heatmap"
	a, b := opts(t, only, srv.URL), opts(t, only, srv.URL)
	var out bytes.Buffer
	if code := build(a, &out, &out); code != 0 {
		t.Fatalf("first run exit %d: %s", code, out.String())
	}
	if code := build(a, &out, &out); code != 0 { // second run over the same dir
		t.Fatalf("second run exit %d", code)
	}
	if code := build(b, &out, &out); code != 0 {
		t.Fatalf("third run exit %d", code)
	}
	ra, rb := readAll(t, a.out), readAll(t, b.out)
	if len(ra) != 4 {
		t.Fatalf("want 4 svgs, got %d", len(ra))
	}
	for _, f := range []string{"opensource-devharness.svg", "opensource-palco.svg"} {
		if ra[f] == "" {
			t.Errorf("%s missing", f)
		}
	}
	if !strings.Contains(ra["opensource-palco.svg"], "v1.0.0 · 2026-12-30") {
		t.Error("palco card lacks the release chip")
	}
	for name, v := range ra {
		if rb[name] != v {
			t.Errorf("%s differs between runs", name)
		}
	}
}

const statsAPIBody = `{"data":{"user":{
 "repositories":{"nodes":[{"languages":{"edges":[{"size":100,"node":{"name":"Go"}}]}}]},
 "contributionsCollection":{"contributionCalendar":{"totalContributions":2,"weeks":[
 {"contributionDays":[{"date":"2026-12-13","contributionCount":0,"contributionLevel":"NONE","weekday":0},
  {"date":"2026-12-14","contributionCount":2,"contributionLevel":"SECOND_QUARTILE","weekday":1}]}]}}},
 "dh":null,"palco":null}}`

func TestNewCardsIdempotent(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "test-token")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, statsAPIBody) }))
	defer srv.Close()
	const only = "titles,buttons,langs,heatmap-3d"
	a, b := opts(t, only, srv.URL), opts(t, only, srv.URL)
	var out bytes.Buffer
	for _, o := range []options{a, a, b} {
		if code := build(o, &out, &out); code != 0 {
			t.Fatalf("exit %d: %s", code, out.String())
		}
	}
	ra, rb := readAll(t, a.out), readAll(t, b.out)
	for _, f := range []string{"title-sobre.svg", "title-contato.svg", "btn-curriculo.svg", "langs.svg", "heatmap-3d.svg"} {
		if ra[f] == "" || ra[f] != rb[f] {
			t.Errorf("%s missing or differs between runs", f)
		}
	}
	if len(ra) != 9+4+2 {
		t.Errorf("want 15 svgs, got %d", len(ra))
	}
}

func TestEmptyLangsKeepsPreviousSVG(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "test-token")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, apiBody) })) // no repos
	defer srv.Close()
	o := opts(t, "langs", srv.URL)
	_ = os.WriteFile(filepath.Join(o.out, "langs.svg"), []byte("OLD"), 0o644)
	var out bytes.Buffer
	if code := build(o, &out, &out); code == 0 || readAll(t, o.out)["langs.svg"] != "OLD" {
		t.Errorf("exit %d, langs.svg=%q", code, readAll(t, o.out)["langs.svg"])
	}
}

func TestFailureKeepsPreviousSVG(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "test-token")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(502) }))
	defer srv.Close()
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close() // refused connections, no network needed
	for _, api := range []string{srv.URL, dead.URL} {
		o := opts(t, "heatmap,opensource,posts", api)
		_ = os.WriteFile(filepath.Join(o.out, "heatmap.svg"), []byte("OLD"), 0o644)
		_ = os.WriteFile(o.readme, []byte("<!-- POSTS:START -->\nold\n<!-- POSTS:END -->\n"), 0o644)
		var out bytes.Buffer
		if code := build(o, &out, &out); code == 0 {
			t.Fatalf("api %s: exit 0, want != 0", api)
		}
		if got := readAll(t, o.out); got["heatmap.svg"] != "OLD" || got["README.md"] != "<!-- POSTS:START -->\nold\n<!-- POSTS:END -->\n" {
			t.Errorf("previous output was overwritten: %v", got)
		}
		if _, err := os.Stat(filepath.Join(o.out, "opensource-devharness.svg")); err == nil {
			t.Error("opensource SVG written despite failure")
		}
		if _, err := os.Stat(filepath.Join(o.out, "opensource-palco.svg")); err == nil {
			t.Error("palco SVG written despite failure")
		}
	}
}

func TestUnknownCard(t *testing.T) {
	var out bytes.Buffer
	if code := build(opts(t, "nope", ""), &out, &out); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
}

func deadURL() string {
	s := httptest.NewServer(http.NotFoundHandler())
	s.Close()
	return s.URL
}
