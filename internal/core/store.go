package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Store 保存应用设置与最近打开的站点列表（JSON 文件，位于系统用户配置目录）。
type Store struct {
	dir          string
	settingsPath string
	recentPath   string
}

func NewStore() (*Store, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		home, e := os.UserHomeDir()
		if e != nil {
			return nil, e
		}
		base = filepath.Join(home, ".config")
	}
	dir := filepath.Join(base, "HexoDesk")
	if err := ensureDir(dir); err != nil {
		return nil, err
	}
	return &Store{
		dir:          dir,
		settingsPath: filepath.Join(dir, "settings.json"),
		recentPath:   filepath.Join(dir, "recent-sites.json"),
	}, nil
}

func (s *Store) Dir() string { return s.dir }

func (s *Store) Settings() Settings {
	result := Settings{ServerPort: 4000, OpenBrowser: true, AutoRefresh: true, Locale: "zh-CN"}
	b, err := os.ReadFile(s.settingsPath)
	if err != nil {
		return result
	}
	if err := json.Unmarshal(b, &result); err != nil {
		return Settings{ServerPort: 4000, OpenBrowser: true, AutoRefresh: true, Locale: "zh-CN"}
	}
	if result.ServerPort <= 0 {
		result.ServerPort = 4000
	}
	return result
}

func (s *Store) SaveSettings(v Settings) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeTextFileAtomic(s.settingsPath, string(b))
}

func (s *Store) Recent() []RecentSite {
	b, err := os.ReadFile(s.recentPath)
	if err != nil {
		return []RecentSite{}
	}
	var list []RecentSite
	if err := json.Unmarshal(b, &list); err != nil {
		return []RecentSite{}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].LastOpened > list[j].LastOpened })
	if len(list) > 12 {
		list = list[:12]
	}
	return list
}

func (s *Store) TouchSite(path, name, title string) {
	list := s.Recent()
	out := make([]RecentSite, 0, len(list)+1)
	for _, item := range list {
		if filepath.Clean(item.Path) != filepath.Clean(path) {
			out = append(out, item)
		}
	}
	out = append([]RecentSite{{
		Path:       path,
		Name:       name,
		Title:      title,
		LastOpened: time.Now().Format(timeLayout),
	}}, out...)
	if len(out) > 12 {
		out = out[:12]
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return
	}
	_ = writeTextFileAtomic(s.recentPath, string(b))
	settings := s.Settings()
	settings.LastSite = path
	_ = s.SaveSettings(settings)
}

func (s *Store) RemoveRecent(path string) {
	list := s.Recent()
	out := make([]RecentSite, 0, len(list))
	for _, item := range list {
		if filepath.Clean(item.Path) != filepath.Clean(path) {
			out = append(out, item)
		}
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return
	}
	_ = writeTextFileAtomic(s.recentPath, string(b))
}
