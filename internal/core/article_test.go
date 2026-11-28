package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeSite(t *testing.T) string {
	t.Helper()
	dir := writeTestSite(t, sampleConfig)
	if err := ensureDir(filepath.Join(dir, "source", "_posts")); err != nil {
		t.Fatal(err)
	}
	if err := ensureDir(filepath.Join(dir, "source", "_drafts")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestArticleLifecycle(t *testing.T) {
	dir := makeSite(t)
	req := PostRequest{
		Title: "第一篇文章", Slug: "first-post", Date: "2026-11-28 09:00:00",
		Tags: []string{"Hexo"}, Categories: []string{"技术"}, Content: "# 正文\n\nHello",
	}
	rel, err := CreatePost(dir, req)
	if err != nil {
		t.Fatal(err)
	}
	if rel != "source/_posts/first-post.md" {
		t.Fatalf("unexpected path %s", rel)
	}
	posts, err := ListPosts(dir, false)
	if err != nil || len(posts) != 1 {
		t.Fatalf("posts=%v err=%v", posts, err)
	}
	if posts[0].Title != "第一篇文章" || len(posts[0].Tags) != 1 {
		t.Errorf("unexpected post: %+v", posts[0])
	}

	post, err := ReadPost(dir, rel)
	if err != nil || !strings.Contains(post.Content, "# 正文") {
		t.Fatalf("read failed: %+v err=%v", post, err)
	}

	if err := SavePost(dir, rel, strings.Replace(post.Content, "Hello", "World", 1)); err != nil {
		t.Fatal(err)
	}
	post, _ = ReadPost(dir, rel)
	if !strings.Contains(post.Content, "World") {
		t.Error("save did not persist")
	}

	if _, err := CreatePost(dir, req); err == nil {
		t.Error("duplicate slug should fail")
	}
	if err := DeletePost(dir, rel); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, rel)); !os.IsNotExist(err) {
		t.Error("file should be deleted")
	}
}

func TestDraftPublish(t *testing.T) {
	dir := makeSite(t)
	rel, err := CreatePost(dir, PostRequest{Title: "草稿", Slug: "draft-one", Draft: true})
	if err != nil {
		t.Fatal(err)
	}
	drafts, _ := ListPosts(dir, true)
	if len(drafts) != 1 || !drafts[0].Draft {
		t.Fatalf("draft list wrong: %+v", drafts)
	}

	published, err := PublishDraft(dir, rel)
	if err != nil {
		t.Fatal(err)
	}
	if published != "source/_posts/draft-one.md" {
		t.Fatalf("unexpected published path: %s", published)
	}
	if _, err := os.Stat(filepath.Join(dir, published)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, rel)); !os.IsNotExist(err) {
		t.Error("draft file should be moved")
	}
	posts, _ := ListPosts(dir, false)
	if len(posts) != 1 {
		t.Errorf("expected 1 post, got %d", len(posts))
	}
}

func TestResolveArticlePathBlocksTraversal(t *testing.T) {
	dir := makeSite(t)
	for _, bad := range []string{"../../etc/passwd", "/etc/passwd", "source/../outside.md"} {
		if _, _, err := resolveArticlePath(dir, bad); err == nil {
			t.Errorf("path %q should be rejected", bad)
		}
	}
	if _, _, err := resolveArticlePath(dir, "source/_posts/ok.md"); err != nil {
		t.Errorf("valid path rejected: %v", err)
	}
	// 文件名以 ".." 开头但仍在文章目录内，不应被误判为路径穿越。
	if _, _, err := resolveArticlePath(dir, "source/_posts/..draft.md"); err != nil {
		t.Errorf("valid filename rejected: %v", err)
	}
}

func TestHexoNewArgs(t *testing.T) {
	args := HexoNewArgs(PostRequest{Title: "标题", Slug: "my-slug", Draft: true})
	want := []string{"new", "draft", "my-slug"}
	if len(args) != len(want) {
		t.Fatalf("got %v", args)
	}
	for i := range want {
		if args[i] != want[i] {
			t.Errorf("got %v want %v", args, want)
		}
	}
}
