// Package core 包含 HexoDesk 的全部业务能力。
// 该包不依赖任何 GUI 框架，可独立编译与单元测试。
package core

// DependencyStatus 描述运行环境的依赖检测结果。
type DependencyStatus struct {
	NodeInstalled bool     `json:"nodeInstalled"`
	NodeVersion   string   `json:"nodeVersion"`
	NodePath      string   `json:"nodePath"`
	NpmInstalled  bool     `json:"npmInstalled"`
	NpmVersion    string   `json:"npmVersion"`
	HexoInstalled bool     `json:"hexoInstalled"`
	HexoVersion   string   `json:"hexoVersion"`
	HexoPath      string   `json:"hexoPath"`
	Ready         bool     `json:"ready"`
	Messages      []string `json:"messages"`
}

// SiteInfo 是一个 Hexo 站点的基本信息。
type SiteInfo struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Title      string `json:"title"`
	Subtitle   string `json:"subtitle"`
	Author     string `json:"author"`
	Theme      string `json:"theme"`
	Version    string `json:"version"`
	PostCount  int    `json:"postCount"`
	DraftCount int    `json:"draftCount"`
	Valid      bool   `json:"valid"`
	Reason     string `json:"reason"`
}

// RecentSite 是最近打开的站点条目。
type RecentSite struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Title      string `json:"title"`
	LastOpened string `json:"lastOpened"`
}

// Post 表示一篇文章或草稿。
type Post struct {
	Path       string   `json:"path"` // 相对站点根目录的路径，例如 source/_posts/hello.md
	Slug       string   `json:"slug"` // 不含扩展名的文件名
	Title      string   `json:"title"`
	Date       string   `json:"date"`
	Tags       []string `json:"tags"`
	Categories []string `json:"categories"`
	Draft      bool     `json:"draft"`
	Content    string   `json:"content"`
	Modified   string   `json:"modified"`
}

// PostRequest 用于新建文章。
type PostRequest struct {
	Title      string   `json:"title"`
	Slug       string   `json:"slug"`
	Date       string   `json:"date"`
	Tags       []string `json:"tags"`
	Categories []string `json:"categories"`
	Draft      bool     `json:"draft"`
	Content    string   `json:"content"`
}

// ConfigForm 是 _config.yml 常用项的表单表示。
type ConfigForm struct {
	Title        string `json:"title"`
	Subtitle     string `json:"subtitle"`
	Description  string `json:"description"`
	Author       string `json:"author"`
	Language     string `json:"language"`
	URL          string `json:"url"`
	Root         string `json:"root"`
	Theme        string `json:"theme"`
	DeployType   string `json:"deployType"`
	DeployRepo   string `json:"deployRepo"`
	DeployBranch string `json:"deployBranch"`
}

// Packages 列出站点已安装的主题与插件。
type Packages struct {
	Themes      []PackageItem `json:"themes"`
	Plugins     []PackageItem `json:"plugins"`
	ActiveTheme string        `json:"activeTheme"`
}

// PackageItem 是一个主题或 npm 插件。
type PackageItem struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Active      bool   `json:"active"`
	Source      string `json:"source"` // theme / package.json
}

// TaskStatus 是任务生命周期状态。
type TaskStatus string

const (
	TaskRunning   TaskStatus = "running"
	TaskSuccess   TaskStatus = "success"
	TaskFailed    TaskStatus = "failed"
	TaskCancelled TaskStatus = "cancelled"
)

// TaskInfo 是任务的概要信息。
type TaskInfo struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Status    TaskStatus `json:"status"`
	StartTime string     `json:"startTime"`
	EndTime   string     `json:"endTime"`
	Command   string     `json:"command"`
	ExitCode  int        `json:"exitCode"`
}

// LogLevel 表示日志级别。
type LogLevel string

const (
	LogInfo    LogLevel = "info"
	LogStdout  LogLevel = "stdout"
	LogStderr  LogLevel = "stderr"
	LogError   LogLevel = "error"
	LogSuccess LogLevel = "success"
)

// LogEntry 是一条任务日志。
type LogEntry struct {
	ID      string   `json:"id"`
	TaskID  string   `json:"taskId"`
	Time    string   `json:"time"`
	Level   LogLevel `json:"level"`
	Message string   `json:"message"`
}

// TaskDetail 包含任务概要及其全部日志，用于历史回看。
type TaskDetail struct {
	Info TaskInfo   `json:"info"`
	Logs []LogEntry `json:"logs"`
}

// Settings 是应用级设置。
type Settings struct {
	LastSite    string `json:"lastSite"`
	ServerPort  int    `json:"serverPort"`
	OpenBrowser bool   `json:"openBrowser"`
	AutoRefresh bool   `json:"autoRefresh"`
	Locale      string `json:"locale"`
}
