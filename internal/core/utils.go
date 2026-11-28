package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const timeLayout = "2006-01-02 15:04:05"

func nowString() string {
	return time.Now().Format(timeLayout)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// safeSlug 把任意标题转换成可作为文件名的 slug，保留中英文与数字。
func safeSlug(input string) string {
	input = strings.TrimSpace(strings.ToLower(input))
	if input == "" {
		return "untitled"
	}
	re := regexp.MustCompile(`[^\p{L}\p{N}]+`)
	s := re.ReplaceAllString(input, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "untitled"
	}
	return s
}

// validateSlug 阻止路径穿越与非法文件名。
func validateSlug(slug string) error {
	if strings.TrimSpace(slug) == "" {
		return errors.New("文件名不能为空")
	}
	if slug == "." || slug == ".." || strings.ContainsAny(slug, `/\`) {
		return errors.New("文件名不能包含路径分隔符")
	}
	if strings.ContainsAny(slug, ":*?\"<>|") {
		return errors.New("文件名包含系统不允许的字符")
	}
	return nil
}

func readTextFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// writeTextFileAtomic 先写临时文件再原子替换，避免中途断电导致文件损坏。
func writeTextFileAtomic(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".hexodesk-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// --- front matter ---------------------------------------------------------

type frontMatter struct {
	Title      string   `yaml:"title"`
	Date       string   `yaml:"date"`
	Tags       []string `yaml:"tags,omitempty"`
	Categories []string `yaml:"categories,omitempty"`
}

// buildFrontMatter 生成合法且顺序稳定的 YAML front matter。
func buildFrontMatter(req PostRequest) (string, error) {
	date := strings.TrimSpace(req.Date)
	if date == "" {
		date = nowString()
	}
	fm := frontMatter{
		Title:      firstNonEmpty(req.Title, req.Slug, "未命名文章"),
		Date:       date,
		Tags:       req.Tags,
		Categories: req.Categories,
	}
	b, err := yaml.Marshal(&fm)
	if err != nil {
		return "", err
	}
	return "---\n" + string(b) + "---\n\n", nil
}

// parseFrontMatter 从 Markdown 文本中解析出标题、日期、标签与分类。
// 对格式异常的文件保持宽容：返回空字段而不是报错。
func parseFrontMatter(content string) (title, date string, tags, categories []string) {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return
	}
	block := strings.Join(lines[1:end], "\n")

	var node yaml.Node
	if err := yaml.Unmarshal([]byte(block), &node); err != nil {
		return
	}
	if len(node.Content) == 0 || node.Content[0].Kind != yaml.MappingNode {
		return
	}
	m := node.Content[0]
	for i := 0; i+1 < len(m.Content); i += 2 {
		key := strings.ToLower(strings.TrimSpace(m.Content[i].Value))
		val := m.Content[i+1]
		switch key {
		case "title":
			title = scalarToString(val)
		case "date":
			date = scalarToString(val)
		case "tags":
			tags = append(tags, toStringSlice(val)...)
		case "categories":
			categories = append(categories, toStringSlice(val)...)
		}
	}
	return
}

func scalarToString(n *yaml.Node) string {
	if n == nil {
		return ""
	}
	if n.Kind == yaml.ScalarNode {
		return strings.TrimSpace(n.Value)
	}
	return strings.TrimSpace(n.Value)
}

func toStringSlice(n *yaml.Node) []string {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.ScalarNode {
		v := scalarToString(n)
		if v == "" {
			return nil
		}
		return []string{v}
	}
	if n.Kind == yaml.SequenceNode {
		out := make([]string, 0, len(n.Content))
		for _, item := range n.Content {
			if v := scalarToString(item); v != "" {
				out = append(out, v)
			}
		}
		return out
	}
	return nil
}

// dedupe 去重并保持顺序。
func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// parseCSVList 接受界面中逗号 / 中文逗号分隔的输入。
func parseCSVList(input string) []string {
	input = strings.ReplaceAll(input, "，", ",")
	parts := strings.Split(input, ",")
	return dedupe(parts)
}

// quoted 用 YAML 规则安全地 quoting 一个字符串（保留在原始模式提示里）。
func quoted(s string) string {
	b, _ := yaml.Marshal(s)
	return strings.TrimSpace(string(b))
}

func containsString(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func ensureDir(path string) error {
	return os.MkdirAll(path, 0o755)
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func fmtErr(format string, args ...interface{}) error {
	return errors.New(fmt.Sprintf(format, args...))
}

func jsonUnmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}
