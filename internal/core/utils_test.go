package core

import (
	"strings"
	"testing"
)

func TestSafeSlug(t *testing.T) {
	cases := map[string]string{
		"Hello World": "hello-world",
		"我的 第一篇 博客":   "我的-第一篇-博客",
		"a/b\\c:d":    "a-b-c-d",
		"   ":         "untitled",
		"Hexo 1.0!":   "hexo-1-0",
	}
	for in, want := range cases {
		if got := safeSlug(in); got != want {
			t.Errorf("safeSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidateSlug(t *testing.T) {
	for _, bad := range []string{"", "..", "a/b", `a\b`, "a:b", "a|b"} {
		if err := validateSlug(bad); err == nil {
			t.Errorf("validateSlug(%q) should fail", bad)
		}
	}
	if err := validateSlug("my-post-1"); err != nil {
		t.Errorf("valid slug rejected: %v", err)
	}
}

func TestFrontMatterRoundTrip(t *testing.T) {
	req := PostRequest{
		Title:      "测试标题",
		Date:       "2026-11-28 10:00:00",
		Tags:       []string{"Hexo", "随笔"},
		Categories: []string{"技术"},
	}
	fm, err := buildFrontMatter(req)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(fm, "---\n") || !strings.Contains(fm, "title: 测试标题") {
		t.Fatalf("unexpected front matter: %s", fm)
	}
	title, date, tags, cats := parseFrontMatter(fm + "正文\n")
	if title != req.Title || date != req.Date {
		t.Errorf("title/date mismatch: %q %q", title, date)
	}
	if len(tags) != 2 || tags[0] != "Hexo" || len(cats) != 1 || cats[0] != "技术" {
		t.Errorf("tags/categories mismatch: %v %v", tags, cats)
	}
}

func TestParseFrontMatterFlowStyle(t *testing.T) {
	content := "---\ntitle: Hello\ntags: [a, b]\ncategories: c\n---\nbody"
	_, _, tags, cats := parseFrontMatter(content)
	if len(tags) != 2 || tags[1] != "b" {
		t.Errorf("flow tags failed: %v", tags)
	}
	if len(cats) != 1 || cats[0] != "c" {
		t.Errorf("scalar category failed: %v", cats)
	}
}

func TestParseCSVList(t *testing.T) {
	got := parseCSVList("Go, Hexo， 随笔,Go")
	want := []string{"Go", "Hexo", "随笔"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
		}
	}
}
