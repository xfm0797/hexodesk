package core

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// IsHexoSite 判断一个目录是否为 Hexo 站点。
// 主判据是 _config.yml；同时参考 package.json / source 目录给出更准确的结果。
func IsHexoSite(dir string) (bool, string) {
	if strings.TrimSpace(dir) == "" {
		return false, "目录不能为空"
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return false, "目录不存在或不是文件夹"
	}
	if !pathExists(filepath.Join(dir, "_config.yml")) {
		return false, "目录中缺少 _config.yml，不是 Hexo 站点根目录"
	}
	if !pathExists(filepath.Join(dir, "package.json")) {
		return false, "目录中缺少 package.json，可能不是完整的 Hexo 站点"
	}
	return true, ""
}

// InspectSite 读取站点信息。
func InspectSite(dir string) (SiteInfo, error) {
	ok, reason := IsHexoSite(dir)
	if !ok {
		return SiteInfo{Path: dir, Valid: false, Reason: reason}, fmtErr("%s", reason)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	info := SiteInfo{Path: abs, Name: filepath.Base(abs), Valid: true}

	form, err := NewConfigStore(abs).Form()
	if err == nil {
		info.Title = form.Title
		info.Subtitle = form.Subtitle
		info.Author = form.Author
		info.Theme = form.Theme
	}
	info.Version = readPackageVersion(filepath.Join(abs, "package.json"))
	info.PostCount, info.DraftCount = countPosts(abs)
	return info, nil
}

// PrepareSiteDir 校验新建站点的父目录与站点名，返回目标完整路径。
func PrepareSiteDir(parentDir, name string) (string, error) {
	if strings.TrimSpace(parentDir) == "" {
		return "", errors.New("请选择站点存放位置")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("请填写站点名称")
	}
	if name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return "", errors.New("站点名称不能包含路径分隔符")
	}
	if strings.ContainsAny(name, `:*?"<>|`) {
		return "", errors.New("站点名称包含系统不允许的字符")
	}
	abs, err := filepath.Abs(parentDir)
	if err != nil {
		return "", err
	}
	target := filepath.Join(abs, name)
	if pathExists(target) {
		return "", fmtErr("目录 “%s” 已存在，请选择其他名称或位置", target)
	}
	if err := ensureDir(abs); err != nil {
		return "", fmtErr("无法创建父目录: %v", err)
	}
	return target, nil
}

func countPosts(sitePath string) (int, int) {
	posts, _ := countMarkdown(filepath.Join(sitePath, "source", "_posts"))
	drafts, _ := countMarkdown(filepath.Join(sitePath, "source", "_drafts"))
	return posts, drafts
}

func countMarkdown(dir string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".md") {
			n++
		}
	}
	return n, nil
}

func readPackageVersion(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if err := jsonUnmarshal(b, &pkg); err != nil {
		return ""
	}
	return pkg.Version
}

// OpenInFileManager 用系统文件管理器打开目录。
func OpenInFileManager(path string) error {
	if !pathExists(path) {
		return fmtErr("目录不存在: %s", path)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		return fmtErr("无法打开文件管理器: %v", err)
	}
	go cmd.Wait()
	return nil
}
