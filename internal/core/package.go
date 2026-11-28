package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type packageJSON struct {
	Name            string            `json:"name"`
	Description     string            `json:"description"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

// ListPackages 从 themes/ 目录与 package.json 汇总已安装的主题和插件。
func ListPackages(sitePath string) (Packages, error) {
	result := Packages{Themes: []PackageItem{}, Plugins: []PackageItem{}}

	form, _ := NewConfigStore(sitePath).Form()
	result.ActiveTheme = strings.TrimSpace(form.Theme)

	pkg := packageJSON{}
	b, err := os.ReadFile(filepath.Join(sitePath, "package.json"))
	if err == nil {
		_ = json.Unmarshal(b, &pkg)
	}

	themeSet := map[string]bool{}
	themeDir := filepath.Join(sitePath, "themes")
	if entries, err := os.ReadDir(themeDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			themeSet[e.Name()] = true
			result.Themes = append(result.Themes, PackageItem{
				Name:        e.Name(),
				Version:     readThemeVersion(filepath.Join(themeDir, e.Name())),
				Active:      e.Name() == result.ActiveTheme,
				Source:      "themes/",
				Description: themeDescription(e.Name()),
			})
		}
	}

	allDeps := map[string]string{}
	for k, v := range pkg.Dependencies {
		allDeps[k] = v
	}
	for k, v := range pkg.DevDependencies {
		if _, exists := allDeps[k]; !exists {
			allDeps[k] = v
		}
	}

	names := make([]string, 0, len(allDeps))
	for name := range allDeps {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		version := strings.TrimPrefix(strings.TrimPrefix(allDeps[name], "^"), "~")
		if strings.HasPrefix(name, "hexo-theme-") {
			short := strings.TrimPrefix(name, "hexo-theme-")
			if !themeSet[short] {
				result.Themes = append(result.Themes, PackageItem{
					Name: short, Version: version, Active: short == result.ActiveTheme,
					Source: "npm", Description: name,
				})
			}
			continue
		}
		result.Plugins = append(result.Plugins, PackageItem{
			Name: name, Version: version, Source: "package.json", Active: true,
		})
	}

	sort.SliceStable(result.Themes, func(i, j int) bool {
		if result.Themes[i].Active != result.Themes[j].Active {
			return result.Themes[i].Active
		}
		return result.Themes[i].Name < result.Themes[j].Name
	})
	return result, nil
}

func readThemeVersion(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return ""
	}
	var p struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return ""
	}
	return p.Version
}

func themeDescription(name string) string {
	known := map[string]string{
		"landscape":  "Hexo 默认主题",
		"next":       "简洁优雅的知名主题",
		"butterfly":  "功能丰富的流行主题",
		"fluid":      "Material Design 风格主题",
		"icarus":     "卡片式现代主题",
		"maupassant": "极简写作主题",
		"indigo":     "简约双栏主题",
	}
	return known[name]
}

// ValidatePackageName 校验 npm 包名，防止传入危险参数。
func ValidatePackageName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errInvalidPackageName("包名不能为空")
	}
	if strings.HasPrefix(name, "-") || strings.ContainsAny(name, " \t\n\r\"'|&$;`<>") {
		return errInvalidPackageName("包名包含非法字符")
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') &&
			!(r >= '0' && r <= '9') && !strings.ContainsRune("@._/-", r) {
			return errInvalidPackageName("包名只能包含字母、数字与 @._/-")
		}
	}
	return nil
}

type errInvalidPackageName string

func (e errInvalidPackageName) Error() string { return string(e) }

// InstallPackageArgs 生成 npm install 的参数。
func InstallPackageArgs(name string) []string {
	return []string{"install", name, "--save"}
}

// UninstallPackageArgs 生成 npm uninstall 的参数。
func UninstallPackageArgs(name string) []string {
	return []string{"uninstall", name, "--save"}
}

// NormalizeThemeName 把 hexo-theme-xxx 转换成配置里使用的 xxx。
func NormalizeThemeName(name string) string {
	return strings.TrimPrefix(strings.TrimSpace(name), "hexo-theme-")
}
