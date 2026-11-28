//go:build !windows

package core

import (
	"context"
	"os/exec"
	"syscall"
)

// buildCommand 在 Unix 上为进程创建独立进程组，
// 这样取消任务时可以一次性杀死 npm/node 派生的所有子进程。
func buildCommand(ctx context.Context, bin string, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return cmd
}

func killProcess(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	// 负 PID 表示整个进程组。
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}
