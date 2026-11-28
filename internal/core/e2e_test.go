package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestE2ERealHexoSite 需要本机安装 hexo-cli，通过 HEXODESK_E2E=1 开启。
// 覆盖：hexo init → 站点校验 → 文章 CRUD → 配置修改 → hexo generate。
func TestE2ERealHexoSite(t *testing.T) {
	if os.Getenv("HEXODESK_E2E") != "1" {
		t.Skip("set HEXODESK_E2E=1 to run real Hexo integration test")
	}
	hexo, err := exec.LookPath("hexo")
	if err != nil {
		t.Skip("hexo CLI not installed")
	}

	parent := t.TempDir()
	siteDir := filepath.Join(parent, "blog")
	cmd := exec.Command(hexo, "init", "blog")
	cmd.Dir = parent
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("hexo init failed: %v\n%s", err, out)
	}
	t.Logf("hexo init output: %s", string(out)[:min(len(out), 300)])

	info, err := InspectSite(siteDir)
	if err != nil || !info.Valid {
		t.Fatalf("InspectSite failed: %+v err=%v", info, err)
	}
	t.Logf("site: title=%q theme=%q posts=%d", info.Title, info.Theme, info.PostCount)

	rel, err := CreatePost(siteDir, PostRequest{
		Title: "端到端测试", Slug: "e2e-post", Date: "2026-11-28 10:00:00",
		Tags: []string{"测试"}, Categories: []string{"技术"}, Content: "# 你好 HexoDesk",
	})
	if err != nil {
		t.Fatal(err)
	}
	posts, err := ListPosts(siteDir, false)
	if err != nil || len(posts) < 1 {
		t.Fatalf("ListPosts: %v err=%v", posts, err)
	}
	post, err := ReadPost(siteDir, rel)
	if err != nil || !strings.Contains(post.Content, "你好 HexoDesk") {
		t.Fatalf("ReadPost failed: %+v err=%v", post, err)
	}

	store := NewConfigStore(siteDir)
	form, err := store.Form()
	if err != nil {
		t.Fatal(err)
	}
	form.Title = "HexoDesk E2E"
	form.Author = "Tester"
	if err := store.Update(form); err != nil {
		t.Fatal(err)
	}
	form2, _ := store.Form()
	if form2.Title != "HexoDesk E2E" || form2.Author != "Tester" {
		t.Fatalf("config update failed: %+v", form2)
	}

	// 运行 hexo generate（site-local hexo 可能尚未安装，使用全局 CLI）。
	gen := exec.Command(hexo, "generate")
	gen.Dir = siteDir
	genOut, err := gen.CombinedOutput()
	if err != nil {
		t.Fatalf("hexo generate failed: %v\n%s", err, genOut)
	}
	if !pathExists(filepath.Join(siteDir, "public", "index.html")) {
		t.Fatal("public/index.html not generated")
	}
	generated, _ := os.ReadFile(filepath.Join(siteDir, "public", "index.html"))
	if !strings.Contains(string(generated), "HexoDesk E2E") {
		t.Error("generated site does not contain new title")
	}
	t.Log(fmt.Sprintf("E2E OK: %s, generated %d bytes", rel, len(generated)))
	time.Sleep(10 * time.Millisecond)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
