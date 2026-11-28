package core

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ListPosts 列出已发布文章或草稿，按日期倒序。
func ListPosts(sitePath string, draft bool) ([]Post, error) {
	dir := filepath.Join(sitePath, "source", "_posts")
	if draft {
		dir = filepath.Join(sitePath, "source", "_drafts")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Post{}, nil
		}
		return nil, fmtErr("读取文章目录失败: %v", err)
	}
	posts := make([]Post, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".md") {
			continue
		}
		abs := filepath.Join(dir, e.Name())
		content, err := readTextFile(abs)
		if err != nil {
			continue
		}
		title, date, tags, categories := parseFrontMatter(content)
		slug := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		if title == "" {
			title = slug
		}
		if date == "" {
			if stat, e := os.Stat(abs); e == nil {
				date = stat.ModTime().Format(timeLayout)
			}
		}
		modified := ""
		if stat, e := os.Stat(abs); e == nil {
			modified = stat.ModTime().Format(timeLayout)
		}
		posts = append(posts, Post{
			Path:       filepath.ToSlash(filepath.Join("source", subDir(draft), e.Name())),
			Slug:       slug,
			Title:      title,
			Date:       date,
			Tags:       tags,
			Categories: categories,
			Draft:      draft,
			Content:    content,
			Modified:   modified,
		})
	}
	sort.SliceStable(posts, func(i, j int) bool { return posts[i].Date > posts[j].Date })
	return posts, nil
}

func subDir(draft bool) string {
	if draft {
		return "_drafts"
	}
	return "_posts"
}

// ReadPost 读取单篇文章。
func ReadPost(sitePath, relPath string) (*Post, error) {
	abs, isDraft, err := resolveArticlePath(sitePath, relPath)
	if err != nil {
		return nil, err
	}
	content, err := readTextFile(abs)
	if err != nil {
		return nil, fmtErr("读取文章失败: %v", err)
	}
	title, date, tags, categories := parseFrontMatter(content)
	name := filepath.Base(abs)
	slug := strings.TrimSuffix(name, filepath.Ext(name))
	if title == "" {
		title = slug
	}
	modified := ""
	if stat, e := os.Stat(abs); e == nil {
		modified = stat.ModTime().Format(timeLayout)
	}
	return &Post{
		Path:       filepath.ToSlash(relPath),
		Slug:       slug,
		Title:      title,
		Date:       date,
		Tags:       tags,
		Categories: categories,
		Draft:      isDraft,
		Content:    content,
		Modified:   modified,
	}, nil
}

// CreatePost 直接生成带 front matter 的 Markdown 文件。
// 相比 hexo new 更可控：中文标题不会出现在文件名里，且无需等待 CLI 启动。
func CreatePost(sitePath string, req PostRequest) (string, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return "", errors.New("请填写文章标题")
	}
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = safeSlug(title)
	}
	slug = strings.TrimSuffix(slug, ".md")
	if err := validateSlug(slug); err != nil {
		return "", err
	}
	dir := filepath.Join(sitePath, "source", subDir(req.Draft))
	if err := ensureDir(dir); err != nil {
		return "", fmtErr("创建文章目录失败: %v", err)
	}
	target := filepath.Join(dir, slug+".md")
	if pathExists(target) {
		return "", fmtErr("文件 “%s.md” 已存在，请更换文件名", slug)
	}
	fm, err := buildFrontMatter(req)
	if err != nil {
		return "", fmtErr("生成 front matter 失败: %v", err)
	}
	body := strings.TrimSpace(req.Content)
	if body == "" {
		body = "在这里开始写作吧。"
	}
	content := fm + body + "\n"
	if err := writeTextFileAtomic(target, content); err != nil {
		return "", fmtErr("写入文章失败: %v", err)
	}
	return filepath.ToSlash(filepath.Join("source", subDir(req.Draft), slug+".md")), nil
}

// SavePost 保存编辑后的 Markdown 原文（不做任何改写，避免破坏用户内容）。
func SavePost(sitePath, relPath, content string) error {
	abs, _, err := resolveArticlePath(sitePath, relPath)
	if err != nil {
		return err
	}
	if err := writeTextFileAtomic(abs, content); err != nil {
		return fmtErr("保存文章失败: %v", err)
	}
	return nil
}

// DeletePost 删除文章或草稿。
func DeletePost(sitePath, relPath string) error {
	abs, _, err := resolveArticlePath(sitePath, relPath)
	if err != nil {
		return err
	}
	if err := os.Remove(abs); err != nil {
		return fmtErr("删除文章失败: %v", err)
	}
	return nil
}

// PublishDraft 把草稿移动到 source/_posts，效果等同于 hexo publish。
func PublishDraft(sitePath, relPath string) (string, error) {
	abs, isDraft, err := resolveArticlePath(sitePath, relPath)
	if err != nil {
		return "", err
	}
	if !isDraft {
		return "", errors.New("该文件不是草稿")
	}
	name := filepath.Base(abs)
	postsDir := filepath.Join(sitePath, "source", "_posts")
	if err := ensureDir(postsDir); err != nil {
		return "", err
	}
	target := filepath.Join(postsDir, name)
	if pathExists(target) {
		return "", fmtErr("已存在同名文章 “%s”，无法发布", name)
	}
	if err := os.Rename(abs, target); err != nil {
		return "", fmtErr("发布草稿失败: %v", err)
	}
	return filepath.ToSlash(filepath.Join("source", "_posts", name)), nil
}

// DraftTitle 返回草稿的标题，供 hexo publish 命令使用。
func DraftTitle(sitePath, relPath string) (string, error) {
	post, err := ReadPost(sitePath, relPath)
	if err != nil {
		return "", err
	}
	return post.Title, nil
}

// HexoNewArgs 生成 hexo new 命令参数，保留给需要使用 CLI 的场景。
func HexoNewArgs(req PostRequest) []string {
	args := []string{"new"}
	if req.Draft {
		args = append(args, "draft")
	}
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = firstNonEmpty(req.Title, "untitled")
	}
	return append(args, slug)
}

// resolveArticlePath 把相对路径限制在 source/_posts 与 source/_drafts 之内，
// 防止通过界面参数读写站点外的任意文件。
func resolveArticlePath(sitePath, relPath string) (string, bool, error) {
	root, err := filepath.Abs(sitePath)
	if err != nil {
		return "", false, fmtErr("站点路径无效: %v", err)
	}
	if filepath.IsAbs(relPath) {
		return "", false, errors.New("文章路径必须是相对路径")
	}
	clean := filepath.Clean(relPath)
	abs := filepath.Join(root, clean)
	// 真正的边界检查由下面的 isWithin 完成：
	// 仅用 strings.HasPrefix(clean, "..") 会误伤 "..draft.md" 这类合法文件名。
	postsDir := filepath.Join(root, "source", "_posts")
	draftsDir := filepath.Join(root, "source", "_drafts")
	if isWithin(abs, postsDir) {
		return abs, false, nil
	}
	if isWithin(abs, draftsDir) {
		return abs, true, nil
	}
	return "", false, errors.New("文章路径超出站点范围")
}

func isWithin(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
