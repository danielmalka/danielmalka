package feed

import (
	"os"
	"strings"
	"testing"
)

func TestParseAndReplace(t *testing.T) {
	f, err := os.Open("testdata/rss.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	posts, err := Parse(f, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 || posts[0].Title != "Primeiro [post]" || posts[1].Title != "Segundo" {
		t.Fatalf("posts: %+v", posts)
	}
	in := "a\n" + StartMarker + "\n- old\n" + EndMarker + "\nz\n"
	out, err := ReplaceBlock(in, posts)
	if err != nil {
		t.Fatal(err)
	}
	want := "a\n" + StartMarker + "\n- [Primeiro \\[post\\]](https://example.com/1): Resumo com \\*estrela\\* e negrito.\n- [Segundo](https://example.com/2)\n" + EndMarker + "\nz\n"
	if out != want {
		t.Errorf("got:\n%s\nwant:\n%s", out, want)
	}
	again, _ := ReplaceBlock(out, posts)
	if again != out {
		t.Error("ReplaceBlock is not idempotent")
	}
}

func TestErrors(t *testing.T) {
	if _, err := Parse(strings.NewReader("<rss><channel></channel></rss>"), 5); err == nil {
		t.Error("empty feed should fail")
	}
	if _, err := Parse(strings.NewReader("nope"), 5); err == nil {
		t.Error("bad xml should fail")
	}
	if _, err := ReplaceBlock("no markers", []Post{{Title: "a", Link: "b"}}); err == nil {
		t.Error("missing markers should fail")
	}
}

func TestSummarize(t *testing.T) {
	long := strings.Repeat("palavra ", 30)
	got := summarize(long, 160)
	if !strings.HasSuffix(got, "palavra…") || len([]rune(got)) > 161 {
		t.Errorf("long: %q", got)
	}
	if got := summarize("<p>a &amp; b</p>", 160); got != "a & b" {
		t.Errorf("tags: %q", got)
	}
	if got := summarize("curto", 160); got != "curto" {
		t.Errorf("short: %q", got)
	}
}
