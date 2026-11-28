//go:build windows

package core

import (
	"context"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// buildCommand 处理 Windows 上 .cmd/.bat 必须通过 cmd.exe 执行的问题，
// 并创建独立进程组以便整组取消。
func buildCommand(ctx context.Context, bin string, args []string) *exec.Cmd {
	resolved := bin
	if p, err := exec.LookPath(bin); err == nil {
		resolved = p
	}
	var cmd *exec.Cmd
	ext := strings.ToLower(filepath.Ext(resolved))
	// Windows 的 npm/hexo 都是 .cmd 脚本，必须通过 cmd.exe 执行。
	if ext == ".cmd" || ext == ".bat" {
		all := append([]string{"/C", resolved}, args...)
		cmd = exec.CommandContext(ctx, "cmd.exe", all...)
	} else {
		cmd = exec.CommandContext(ctx, bin, args...)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	return cmd
}

func killProcess(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	// /T 杀死子进程树，/F 强制结束。
	_ = exec.Command("taskkill", "/PID", strconv.Itoa(cmd.Process.Pid), "/T", "/F").Run()
}
