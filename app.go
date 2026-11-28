package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/hexodesk/hexodesk/internal/core"
)

const appVersion = "1.0.0"

// StartResult 携带异步任务的 ID 与相关目标路径。
type StartResult struct {
	TaskID string `json:"taskId"`
	Target string `json:"target"`
}

// ConfigPayload 把表单与原始 YAML 合并为一个返回值，
// 因为 Wails 的方法绑定最多只支持「一个值 + 一个 error」。
type ConfigPayload struct {
	Form core.ConfigForm `json:"form"`
	Raw  string          `json:"raw"`
}

// ServerState 描述本地预览服务的当前状态。
type ServerState struct {
	Running bool   `json:"running"`
	TaskID  string `json:"taskId"`
	Port    int    `json:"port"`
	URL     string `json:"url"`
}

// App 是暴露给前端的服务门面：所有方法返回普通数据或中文错误，
// 前端不接触任何命令行细节。
type App struct {
	ctx           context.Context
	runner        *core.Runner
	store         *core.Store
	site          core.SiteInfo
	mu            sync.Mutex
	serverTaskID  string
	browserOpened bool
	pending       map[string]func()
}

type appEmitter struct{ app *App }

func (e *appEmitter) EmitLog(entry core.LogEntry) { e.app.emitLog(entry) }
func (e *appEmitter) EmitTask(info core.TaskInfo) { e.app.emitTask(info) }

func NewApp() *App {
	store, err := core.NewStore()
	if err != nil {
		store = nil
	}
	a := &App{store: store, pending: map[string]func(){}}
	a.runner = core.NewRunner(&appEmitter{app: a})
	return a
}

// --- 生命周期 -------------------------------------------------------------

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if a.store == nil {
		if store, err := core.NewStore(); err == nil {
			a.store = store
		}
	}
}

func (a *App) shutdown(_ context.Context) {
	a.runner.CancelAll()
}

func (a *App) beforeClose(_ context.Context) bool {
	a.runner.CancelAll()
	return false
}

func (a *App) emitLog(entry core.LogEntry) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "task:log", entry)
	}
	// 预览服务启动后自动打开浏览器（只打开一次）。
	a.mu.Lock()
	isServer := entry.TaskID == a.serverTaskID
	opened := a.browserOpened
	a.mu.Unlock()
	if isServer && !opened && strings.Contains(entry.Message, "http://") {
		start := strings.Index(entry.Message, "http://")
		rest := entry.Message[start:]
		end := strings.IndexAny(rest, " \t")
		if end > 0 {
			rest = rest[:end]
		}
		if settings := a.settings(); settings.OpenBrowser {
			runtime.BrowserOpenURL(a.ctx, rest)
			a.mu.Lock()
			a.browserOpened = true
			a.mu.Unlock()
		}
	}
}

func (a *App) emitTask(info core.TaskInfo) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "task:status", info)
	}
	if info.Status != core.TaskSuccess {
		return
	}
	a.mu.Lock()
	fn := a.pending[info.ID]
	delete(a.pending, info.ID)
	if info.ID == a.serverTaskID {
		// server 是长驻任务，保持 taskID 以便停止。
	} else {
		a.serverTaskID = ""
	}
	a.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// --- 通用辅助 -------------------------------------------------------------

func (a *App) settings() core.Settings {
	if a.store == nil {
		return core.Settings{ServerPort: 4000, OpenBrowser: true, AutoRefresh: true, Locale: "zh-CN"}
	}
	return a.store.Settings()
}

func (a *App) requireSite() (core.SiteInfo, error) {
	a.mu.Lock()
	site := a.site
	a.mu.Unlock()
	if site.Path == "" || !site.Valid {
		return core.SiteInfo{}, errors.New("请先打开一个 Hexo 站点")
	}
	return site, nil
}

func (a *App) startTask(name, dir, bin string, args []string) string {
	id := a.runner.NewTaskID()
	_, err := a.runner.Run(id, name, dir, bin, args)
	if err != nil {
		return ""
	}
	return id
}

func fmtErr(format string, args ...interface{}) error {
	return fmt.Errorf(format, args...)
}

// --- 依赖与环境 -----------------------------------------------------------

// DetectDependencies 返回 Node.js / npm / Hexo 的安装状态。
func (a *App) DetectDependencies() core.DependencyStatus {
	return core.DetectDependencies()
}

// InstallGuidance 返回中文安装指引。
func (a *App) InstallGuidance() string { return core.InstallGuidance() }

// AppVersion 返回应用版本。
func (a *App) AppVersion() string { return appVersion }

// InstallHexo 异步执行 npm install -g hexo-cli。
func (a *App) InstallHexo() (string, error) {
	npm, args := core.InstallHexoCommand()
	if !core.DetectDependencies().NpmInstalled {
		return "", errors.New("未找到 npm，请先安装 Node.js")
	}
	return a.startTask("安装 Hexo CLI", "", npm, args), nil
}

// OpenDirectoryDialog 弹出系统目录选择框。
func (a *App) OpenDirectoryDialog(title string) (string, error) {
	if strings.TrimSpace(title) == "" {
		title = "选择目录"
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: title})
}

// OpenInFileManager 用系统文件管理器打开目录。
func (a *App) OpenInFileManager(path string) error { return core.OpenInFileManager(path) }

// OpenURL 用系统浏览器打开链接。
func (a *App) OpenURL(url string) error {
	runtime.BrowserOpenURL(a.ctx, url)
	return nil
}

// Quit 退出应用。
func (a *App) Quit() { runtime.Quit(a.ctx) }

// --- 站点管理 -------------------------------------------------------------

// CreateSite 调用 hexo init 创建新站点，返回异步任务与目标目录。
func (a *App) CreateSite(parentDir, name string) (StartResult, error) {
	target, err := core.PrepareSiteDir(parentDir, name)
	if err != nil {
		return StartResult{}, err
	}
	hexo, err := core.FindHexoBinary("")
	if err != nil {
		return StartResult{}, errors.New("未找到 Hexo CLI，请先安装 hexo-cli")
	}
	id := a.startTask("新建站点", parentDir, hexo, []string{"init", name})
	if id == "" {
		return StartResult{}, errors.New("无法启动新建站点任务，请检查依赖")
	}
	// 只有 hexo init 成功后才写入最近站点，避免失败时留下无效记录。
	a.mu.Lock()
	a.pending[id] = func() {
		if info, err := core.InspectSite(target); err == nil {
			a.site = info
			a.store.TouchSite(info.Path, info.Name, info.Title)
		}
	}
	a.mu.Unlock()
	return StartResult{TaskID: id, Target: target}, nil
}

// ValidateSitePath 仅校验目录，不切换当前站点。
func (a *App) ValidateSitePath(path string) (core.SiteInfo, error) {
	return core.InspectSite(path)
}

// OpenSite 校验并切换当前站点。
func (a *App) OpenSite(path string) (core.SiteInfo, error) {
	info, err := core.InspectSite(path)
	if err != nil {
		return core.SiteInfo{}, err
	}
	a.mu.Lock()
	a.site = info
	a.mu.Unlock()
	if a.store != nil {
		a.store.TouchSite(info.Path, info.Name, info.Title)
	}
	return info, nil
}

// CurrentSite 返回当前站点；未打开时 Valid 为 false。
func (a *App) CurrentSite() core.SiteInfo {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.site
}

// CloseSite 关闭当前站点。
func (a *App) CloseSite() {
	a.mu.Lock()
	a.site = core.SiteInfo{}
	a.mu.Unlock()
}

// ListRecentSites 返回最近打开的站点。
func (a *App) ListRecentSites() []core.RecentSite {
	if a.store == nil {
		return []core.RecentSite{}
	}
	return a.store.Recent()
}

// RemoveRecentSite 从最近列表中移除一项。
func (a *App) RemoveRecentSite(path string) {
	if a.store != nil {
		a.store.RemoveRecent(path)
	}
}

// --- 文章与草稿 -----------------------------------------------------------

// ListPosts 列出文章或草稿。
func (a *App) ListPosts(draft bool) ([]core.Post, error) {
	site, err := a.requireSite()
	if err != nil {
		return nil, err
	}
	return core.ListPosts(site.Path, draft)
}

// ReadPost 读取文章全文。
func (a *App) ReadPost(relPath string) (*core.Post, error) {
	site, err := a.requireSite()
	if err != nil {
		return nil, err
	}
	post, err := core.ReadPost(site.Path, relPath)
	if err != nil {
		return nil, err
	}
	post.Content = cleanContent(post.Content)
	return post, nil
}

func cleanContent(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// CreatePost 新建文章或草稿。
func (a *App) CreatePost(req core.PostRequest) (string, error) {
	site, err := a.requireSite()
	if err != nil {
		return "", err
	}
	path, err := core.CreatePost(site.Path, req)
	if err != nil {
		return "", err
	}
	return path, nil
}

// SavePost 保存文章内容。
func (a *App) SavePost(relPath, content string) error {
	site, err := a.requireSite()
	if err != nil {
		return err
	}
	return core.SavePost(site.Path, relPath, cleanContent(content))
}

// DeletePost 删除文章。
func (a *App) DeletePost(relPath string) error {
	site, err := a.requireSite()
	if err != nil {
		return err
	}
	return core.DeletePost(site.Path, relPath)
}

// PublishDraft 直接把草稿移动到已发布目录。
func (a *App) PublishDraft(relPath string) (string, error) {
	site, err := a.requireSite()
	if err != nil {
		return "", err
	}
	return core.PublishDraft(site.Path, relPath)
}

// PublishDraftWithHexo 通过 hexo publish 命令发布草稿（异步）。
func (a *App) PublishDraftWithHexo(relPath string) (string, error) {
	site, err := a.requireSite()
	if err != nil {
		return "", err
	}
	post, err := core.ReadPost(site.Path, relPath)
	if err != nil {
		return "", err
	}
	hexo, err := core.HexoForSite(site.Path)
	if err != nil {
		return "", errors.New("未找到 Hexo CLI，无法调用 hexo publish")
	}
	slug := post.Slug
	if slug == "" {
		slug = post.Title
	}
	id := a.runner.NewTaskID()
	_, err = a.runner.Run(id, "发布草稿", site.Path, hexo, core.PublishArgs(slug))
	if err != nil {
		return "", fmtErr("启动发布任务失败: %v", err)
	}
	return id, nil
}

// --- 站点配置 -------------------------------------------------------------

// GetConfig 返回表单数据与原始 YAML。
func (a *App) GetConfig() (ConfigPayload, error) {
	site, err := a.requireSite()
	if err != nil {
		return ConfigPayload{}, err
	}
	store := core.NewConfigStore(site.Path)
	form, err := store.Form()
	if err != nil {
		return ConfigPayload{}, fmtErr("读取配置失败: %v", err)
	}
	raw, err := store.Raw()
	if err != nil {
		return ConfigPayload{}, fmtErr("读取配置失败: %v", err)
	}
	return ConfigPayload{Form: form, Raw: raw}, nil
}

// SaveConfig 以表单方式更新 _config.yml，保留其余配置与注释。
func (a *App) SaveConfig(form core.ConfigForm) error {
	site, err := a.requireSite()
	if err != nil {
		return err
	}
	if err := core.NewConfigStore(site.Path).Update(form); err != nil {
		return err
	}
	a.refreshSite()
	return nil
}

// SaveConfigRaw 保存原始 YAML（写前校验合法性）。
func (a *App) SaveConfigRaw(raw string) error {
	site, err := a.requireSite()
	if err != nil {
		return err
	}
	if err := core.NewConfigStore(site.Path).WriteRaw(raw); err != nil {
		return err
	}
	a.refreshSite()
	return nil
}

// ValidateDeployConfig 在部署前检查配置完整性。
func (a *App) ValidateDeployConfig() ([]string, error) {
	site, err := a.requireSite()
	if err != nil {
		return nil, err
	}
	form, err := core.NewConfigStore(site.Path).Form()
	if err != nil {
		return nil, err
	}
	return core.ValidateDeploy(form), nil
}

func (a *App) refreshSite() {
	a.mu.Lock()
	path := a.site.Path
	a.mu.Unlock()
	if path == "" {
		return
	}
	if info, err := core.InspectSite(path); err == nil {
		a.mu.Lock()
		a.site = info
		a.mu.Unlock()
	}
}

// --- 主题与插件 -----------------------------------------------------------

// ListPackages 列出已安装主题与插件。
func (a *App) ListPackages() (core.Packages, error) {
	site, err := a.requireSite()
	if err != nil {
		return core.Packages{}, err
	}
	return core.ListPackages(site.Path)
}

// InstallPackage 异步安装 npm 包；asTheme 为 true 时成功后自动切换主题。
func (a *App) InstallPackage(name string, asTheme bool) (string, error) {
	site, err := a.requireSite()
	if err != nil {
		return "", err
	}
	if err := core.ValidatePackageName(name); err != nil {
		return "", err
	}
	id := a.runner.NewTaskID()
	_, err = a.runner.Run(id, "安装 "+name, site.Path, "npm", core.InstallPackageArgs(name))
	if err != nil {
		return "", fmtErr("启动安装任务失败: %v", err)
	}
	if asTheme {
		theme := core.NormalizeThemeName(name)
		a.mu.Lock()
		a.pending[id] = func() {
			_ = a.UseTheme(theme)
		}
		a.mu.Unlock()
	}
	return id, nil
}

// UninstallPackage 异步卸载 npm 包。
func (a *App) UninstallPackage(name string) (string, error) {
	site, err := a.requireSite()
	if err != nil {
		return "", err
	}
	if err := core.ValidatePackageName(name); err != nil {
		return "", err
	}
	id := a.runner.NewTaskID()
	_, err = a.runner.Run(id, "卸载 "+name, site.Path, "npm", core.UninstallPackageArgs(name))
	if err != nil {
		return "", fmtErr("启动卸载任务失败: %v", err)
	}
	return id, nil
}

// UseTheme 修改 _config.yml 中的 theme 项。
func (a *App) UseTheme(name string) error {
	site, err := a.requireSite()
	if err != nil {
		return err
	}
	store := core.NewConfigStore(site.Path)
	form, err := store.Form()
	if err != nil {
		return err
	}
	form.Theme = core.NormalizeThemeName(name)
	if err := store.Update(form); err != nil {
		return err
	}
	a.refreshSite()
	return nil
}

// --- 构建 / 预览 / 部署 ----------------------------------------------------

func (a *App) hexoForCurrentSite() (core.SiteInfo, string, error) {
	site, err := a.requireSite()
	if err != nil {
		return core.SiteInfo{}, "", err
	}
	hexo, err := core.HexoForSite(site.Path)
	if err != nil {
		return core.SiteInfo{}, "", errors.New("未找到 Hexo CLI，请检查依赖状态")
	}
	return site, hexo, nil
}

// Generate 异步执行 hexo generate。
func (a *App) Generate() (string, error) {
	site, hexo, err := a.hexoForCurrentSite()
	if err != nil {
		return "", err
	}
	return a.startTask("生成静态文件", site.Path, hexo, core.GenerateArgs()), nil
}

// Clean 异步执行 hexo clean。
func (a *App) Clean() (string, error) {
	site, hexo, err := a.hexoForCurrentSite()
	if err != nil {
		return "", err
	}
	return a.startTask("清理缓存", site.Path, hexo, core.CleanArgs()), nil
}

// StartServer 异步启动本地预览服务。
func (a *App) StartServer(port int) (string, error) {
	site, hexo, err := a.hexoForCurrentSite()
	if err != nil {
		return "", err
	}
	a.mu.Lock()
	if a.serverTaskID != "" && a.runner.IsRunning(a.serverTaskID) {
		a.mu.Unlock()
		return "", errors.New("预览服务已经在运行，请先停止")
	}
	a.mu.Unlock()
	id := a.runner.NewTaskID()
	if port <= 0 {
		port = a.settings().ServerPort
	}
	_, err = a.runner.Run(id, "本地预览", site.Path, hexo, core.ServerArgs(port))
	if err != nil {
		return "", fmtErr("启动预览失败: %v", err)
	}
	a.mu.Lock()
	a.serverTaskID = id
	a.browserOpened = false
	a.mu.Unlock()
	return id, nil
}

// StopServer 停止本地预览服务。
func (a *App) StopServer() error {
	a.mu.Lock()
	id := a.serverTaskID
	a.mu.Unlock()
	if id == "" {
		return errors.New("当前没有运行中的预览服务")
	}
	if err := a.runner.Cancel(id); err != nil {
		return err
	}
	a.mu.Lock()
	a.serverTaskID = ""
	a.mu.Unlock()
	return nil
}

// ServerStatus 返回当前预览服务状态。
func (a *App) ServerStatus() ServerState {
	a.mu.Lock()
	id := a.serverTaskID
	a.mu.Unlock()
	if id == "" {
		return ServerState{}
	}
	port := 0
	if detail, ok := a.runner.GetTask(id); ok {
		for _, arg := range strings.Fields(detail.Info.Command) {
			if len(arg) > 2 && arg[:2] == "-p" {
				port = atoiSafe(arg[2:])
			}
		}
	}
	state := ServerState{Running: a.runner.IsRunning(id), TaskID: id, Port: port}
	if port > 0 {
		state.URL = fmt.Sprintf("http://localhost:%d", port)
	}
	return state
}

func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// Deploy 异步执行 hexo deploy，部署前校验配置。
func (a *App) Deploy() (string, error) {
	site, hexo, err := a.hexoForCurrentSite()
	if err != nil {
		return "", err
	}
	form, err := core.NewConfigStore(site.Path).Form()
	if err != nil {
		return "", err
	}
	if problems := core.ValidateDeploy(form); len(problems) > 0 {
		return "", errors.New("部署配置不完整：" + strings.Join(problems, "；"))
	}
	return a.startTask("部署站点", site.Path, hexo, core.DeployArgs()), nil
}

// --- 任务与日志 -----------------------------------------------------------

// ListTasks 返回任务历史。
func (a *App) ListTasks() []core.TaskInfo { return a.runner.ListTasks() }

// GetTask 返回任务详情与日志。
func (a *App) GetTask(taskID string) (core.TaskDetail, error) {
	detail, ok := a.runner.GetTask(taskID)
	if !ok {
		return core.TaskDetail{}, errors.New("任务记录不存在或已被清空")
	}
	return detail, nil
}

// CancelTask 取消任务。
func (a *App) CancelTask(taskID string) error { return a.runner.Cancel(taskID) }

// ClearTaskHistory 清空已结束的任务记录。
func (a *App) ClearTaskHistory() { a.runner.ClearCompleted() }

// --- 设置 -----------------------------------------------------------------

// GetSettings 返回应用设置。
func (a *App) GetSettings() core.Settings { return a.settings() }

// SaveSettings 保存应用设置。
func (a *App) SaveSettings(v core.Settings) error {
	if a.store == nil {
		return errors.New("无法访问用户配置目录")
	}
	return a.store.SaveSettings(v)
}
