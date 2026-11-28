package core

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// DetectDependencies 检测 Node.js / npm / Hexo 是否可用。
// 检测过程完全异步于界面（由调用方在 goroutine 中执行），此处只做同步探测。
func DetectDependencies() DependencyStatus {
	status := DependencyStatus{Messages: []string{}}

	nodePath, err := exec.LookPath("node")
	if err != nil {
		status.Messages = append(status.Messages,
			"未找到 Node.js。请前往 https://nodejs.org/ 下载并安装 LTS 版本，安装后重启 HexoDesk。")
	} else {
		status.NodeInstalled = true
		status.NodePath = nodePath
		status.NodeVersion = versionOf(nodePath, "--version")
	}

	npmPath, err := exec.LookPath("npm")
	if err != nil {
		if runtime.GOOS == "windows" {
			status.Messages = append(status.Messages,
				"未找到 npm。请重新安装 Node.js（勾选 npm 组件），安装后重启 HexoDesk。")
		} else {
			status.Messages = append(status.Messages,
				"未找到 npm。请重新安装 Node.js（自带 npm），或执行 sudo apt install npm 后重启 HexoDesk。")
		}
	} else {
		status.NpmInstalled = true
		status.NpmVersion = versionOf(npmPath, "--version")
	}

	hexoPath, err := FindHexoBinary("")
	if err != nil || hexoPath == "" {
		status.Messages = append(status.Messages,
			"未找到 Hexo CLI。请在终端执行一次：npm install -g hexo-cli （也可在本应用首页点击“一键安装 Hexo”）。")
	} else {
		status.HexoInstalled = true
		status.HexoPath = hexoPath
		status.HexoVersion = versionOf(hexoPath, "--version")
	}

	status.Ready = status.NodeInstalled && status.NpmInstalled && status.HexoInstalled
	return status
}

func versionOf(bin string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return ""
	}
	v := strings.TrimSpace(string(out))
	lines := strings.Split(v, "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// FindHexoBinary 优先返回站点本地的 hexo（node_modules/.bin/hexo），
// 其次返回全局安装的 hexo CLI。sitePath 为空时只查找全局。
func FindHexoBinary(sitePath string) (string, error) {
	if sitePath != "" {
		local := filepath.Join(sitePath, "node_modules", ".bin", "hexo")
		if runtime.GOOS == "windows" {
			local += ".cmd"
		}
		if pathExists(local) {
			return local, nil
		}
	}
	if p, err := exec.LookPath("hexo"); err == nil {
		return p, nil
	}

	// 通过 npm prefix -g 推断全局 bin 目录，兼容未把 npm 全局目录加入 PATH 的情况。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "npm", "prefix", "-g").Output(); err == nil {
		prefix := strings.TrimSpace(string(out))
		if prefix != "" {
			candidates := []string{
				filepath.Join(prefix, "bin", "hexo"),
				filepath.Join(prefix, "hexo"),
				filepath.Join(prefix, "Hexo"),
			}
			if runtime.GOOS == "windows" {
				candidates = []string{filepath.Join(prefix, "hexo.cmd"), filepath.Join(prefix, "hexo.bat")}
			}
			for _, c := range candidates {
				if pathExists(c) {
					return c, nil
				}
			}
		}
	}

	// 常见用户级安装目录。
	if home, err := os.UserHomeDir(); err == nil {
		candidates := []string{
			filepath.Join(home, ".npm-global", "bin", "hexo"),
			filepath.Join(home, ".local", "bin", "hexo"),
		}
		if runtime.GOOS == "windows" {
			candidates = append(candidates, filepath.Join(home, "AppData", "Roaming", "npm", "hexo.cmd"))
		}
		for _, c := range candidates {
			if pathExists(c) {
				return c, nil
			}
		}
	}
	return "", fmtErr("未找到 Hexo CLI")
}

// InstallHexoCommand 返回安装全局 Hexo CLI 的命令与参数。
func InstallHexoCommand() (string, []string) {
	npm := "npm"
	if p, err := exec.LookPath("npm"); err == nil {
		npm = p
	}
	if runtime.GOOS == "windows" {
		return npm, []string{"install", "-g", "hexo-cli"}
	}
	// Linux/macOS 全局安装通常需要 sudo；由调用方根据环境决定是否提权。
	return npm, []string{"install", "-g", "hexo-cli"}
}

// InstallGuidance 返回面向用户的中文安装引导。
func InstallGuidance() string {
	var b strings.Builder
	b.WriteString("HexoDesk 依赖 Node.js 与 Hexo CLI，二者都不内置在安装包中。\n\n")
	b.WriteString("1) 安装 Node.js（含 npm）：https://nodejs.org/ 选择 LTS 版本。\n")
	b.WriteString("2) 安装 Hexo CLI：在终端执行 npm install -g hexo-cli\n")
	b.WriteString("3) macOS / Linux 若提示权限不足，请在命令前加 sudo。\n")
	b.WriteString("4) 安装完成后重启 HexoDesk，依赖状态会自动刷新。\n")
	return b.String()
}
