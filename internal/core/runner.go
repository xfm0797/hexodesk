package core

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Emitter 由 GUI 层实现，用于把任务事件推送到前端。
type Emitter interface {
	EmitLog(entry LogEntry)
	EmitTask(info TaskInfo)
}

type taskRecord struct {
	info   TaskInfo
	logs   []LogEntry
	cancel context.CancelFunc
	cmd    *exec.Cmd
}

// Runner 负责异步执行外部命令，并把 stdout/stderr 实时推送给界面。
// 所有命令都通过它执行，UI 线程永远不会被阻塞。
type Runner struct {
	mu      sync.Mutex
	tasks   map[string]*taskRecord
	order   []string
	emitter Emitter
	seq     atomic.Int64
	logSeq  atomic.Int64
}

func NewRunner(emitter Emitter) *Runner {
	return &Runner{
		tasks:   map[string]*taskRecord{},
		emitter: emitter,
	}
}

// NewTaskID 生成唯一任务 ID。
func (r *Runner) NewTaskID() string {
	n := r.seq.Add(1)
	return fmt.Sprintf("task-%d-%d", time.Now().Unix(), n)
}

// Run 启动一个异步任务，立即返回任务 ID。
// dir 为空时使用当前工作目录；bin 可以是命令名或绝对路径。
func (r *Runner) Run(taskID, name, dir, bin string, args []string) (string, error) {
	if taskID == "" {
		taskID = r.NewTaskID()
	}
	display := bin
	if len(args) > 0 {
		display += " " + strings.Join(args, " ")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cmd := buildCommand(ctx, bin, args)
	cmd.Dir = dir

	record := &taskRecord{
		info: TaskInfo{
			ID:        taskID,
			Name:      name,
			Status:    TaskRunning,
			StartTime: nowString(),
			Command:   display,
		},
		cancel: cancel,
		cmd:    cmd,
	}

	r.mu.Lock()
	r.tasks[taskID] = record
	r.order = append(r.order, taskID)
	r.mu.Unlock()

	r.emitTask(record.info)
	r.emitLog(taskID, LogInfo, "执行命令: "+display)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		r.finish(record, TaskFailed, 1)
		return taskID, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		r.finish(record, TaskFailed, 1)
		return taskID, err
	}

	if err := cmd.Start(); err != nil {
		cancel()
		r.emitLog(taskID, LogError, "任务启动失败: "+err.Error())
		r.finish(record, TaskFailed, 1)
		return taskID, err
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go r.scan(taskID, stdout, LogStdout, &wg)
	go r.scan(taskID, stderr, LogStderr, &wg)

	go func() {
		waitErr := cmd.Wait()
		// 必须在下面清理用的 cancel() 之前判断，否则正常结束也会被误判为用户取消。
		userCancelled := ctx.Err() != nil
		wg.Wait()
		cancel()

		if userCancelled {
			r.emitLog(taskID, LogError, "任务已被用户取消")
			r.finish(record, TaskCancelled, -1)
			return
		}
		if waitErr != nil {
			code := 1
			if ee, ok := waitErr.(*exec.ExitError); ok {
				code = ee.ExitCode()
			}
			r.emitLog(taskID, LogError, fmt.Sprintf("任务失败（退出码 %d）", code))
			r.finish(record, TaskFailed, code)
			return
		}
		r.emitLog(taskID, LogSuccess, "任务执行成功")
		r.finish(record, TaskSuccess, 0)
	}()

	return taskID, nil
}

func (r *Runner) scan(taskID string, reader io.Reader, level LogLevel, wg *sync.WaitGroup) {
	defer wg.Done()
	scanner := bufio.NewScanner(reader)
	// 允许较长的单行输出（例如 npm 的堆栈信息）。
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if line == "" {
			continue
		}
		r.emitLog(taskID, level, line)
	}
}

func (r *Runner) finish(record *taskRecord, status TaskStatus, code int) {
	r.mu.Lock()
	record.info.Status = status
	record.info.EndTime = nowString()
	record.info.ExitCode = code
	info := record.info
	r.mu.Unlock()
	r.emitTask(info)
}

func (r *Runner) emitLog(taskID string, level LogLevel, message string) {
	entry := LogEntry{
		ID:      fmt.Sprintf("%s-%d", taskID, r.logSeq.Add(1)),
		TaskID:  taskID,
		Time:    time.Now().Format("15:04:05"),
		Level:   level,
		Message: message,
	}
	r.mu.Lock()
	if record := r.tasks[taskID]; record != nil {
		record.logs = append(record.logs, entry)
		if len(record.logs) > 4000 {
			record.logs = record.logs[len(record.logs)-4000:]
		}
	}
	r.mu.Unlock()
	if r.emitter != nil {
		r.emitter.EmitLog(entry)
	}
}

func (r *Runner) emitTask(info TaskInfo) {
	if r.emitter != nil {
		r.emitter.EmitTask(info)
	}
}

// Cancel 取消一个正在执行的任务。
func (r *Runner) Cancel(taskID string) error {
	r.mu.Lock()
	record, ok := r.tasks[taskID]
	r.mu.Unlock()
	if !ok {
		return fmtErr("任务不存在: %s", taskID)
	}
	if record.info.Status != TaskRunning {
		return fmtErr("该任务已经结束，无法取消")
	}
	if record.cancel != nil {
		record.cancel()
	}
	if record.cmd != nil && record.cmd.Process != nil {
		killProcess(record.cmd)
	}
	return nil
}

// CancelAll 取消全部进行中的任务（应用退出时调用）。
func (r *Runner) CancelAll() {
	r.mu.Lock()
	ids := make([]string, 0, len(r.tasks))
	for id, record := range r.tasks {
		if record.info.Status == TaskRunning {
			ids = append(ids, id)
		}
	}
	r.mu.Unlock()
	for _, id := range ids {
		_ = r.Cancel(id)
	}
}

// IsRunning 判断任务是否仍在执行。
func (r *Runner) IsRunning(taskID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.tasks[taskID]
	return ok && record.info.Status == TaskRunning
}

// ListTasks 按创建顺序返回任务概要（最新的在前）。
func (r *Runner) ListTasks() []TaskInfo {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]TaskInfo, 0, len(r.order))
	for i := len(r.order) - 1; i >= 0; i-- {
		if record, ok := r.tasks[r.order[i]]; ok {
			out = append(out, record.info)
		}
	}
	return out
}

// GetTask 返回任务详情（含日志）。
func (r *Runner) GetTask(taskID string) (TaskDetail, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.tasks[taskID]
	if !ok {
		return TaskDetail{}, false
	}
	logs := make([]LogEntry, len(record.logs))
	copy(logs, record.logs)
	return TaskDetail{Info: record.info, Logs: logs}, true
}

// ClearCompleted 清空已结束的任务历史。
func (r *Runner) ClearCompleted() {
	r.mu.Lock()
	defer r.mu.Unlock()
	newOrder := make([]string, 0, len(r.order))
	for _, id := range r.order {
		record, ok := r.tasks[id]
		if ok && record.info.Status == TaskRunning {
			newOrder = append(newOrder, id)
			continue
		}
		delete(r.tasks, id)
	}
	r.order = newOrder
}
