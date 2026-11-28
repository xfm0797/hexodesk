package core

import (
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type testEmitter struct {
	mu    sync.Mutex
	logs  []LogEntry
	tasks []TaskInfo
}

func (e *testEmitter) EmitLog(entry LogEntry) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.logs = append(e.logs, entry)
}
func (e *testEmitter) EmitTask(info TaskInfo) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.tasks = append(e.tasks, info)
}

func TestRunnerSuccessAndLogs(t *testing.T) {
	emitter := &testEmitter{}
	r := NewRunner(emitter)
	id := "test-success"
	if runtime.GOOS == "windows" {
		_, err := r.Run(id, "测试", "", "cmd", []string{"/C", "echo hello-hexodesk"})
		if err != nil {
			t.Fatal(err)
		}
	} else {
		_, err := r.Run(id, "测试", "", "sh", []string{"-c", "echo hello-hexodesk"})
		if err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		detail, ok := r.GetTask(id)
		if ok && detail.Info.Status != TaskRunning {
			if detail.Info.Status != TaskSuccess {
				t.Fatalf("status=%s", detail.Info.Status)
			}
			found := false
			for _, l := range detail.Logs {
				if strings.Contains(l.Message, "hello-hexodesk") {
					found = true
				}
			}
			if !found {
				t.Error("stdout not captured")
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("task did not finish")
}

func TestRunnerCancel(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell sleep differs on Windows")
	}
	emitter := &testEmitter{}
	r := NewRunner(emitter)
	id := "test-cancel"
	_, err := r.Run(id, "长任务", "", "sh", []string{"-c", "sleep 30"})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	if err := r.Cancel(id); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		detail, ok := r.GetTask(id)
		if ok && detail.Info.Status == TaskCancelled {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("task was not cancelled")
}

func TestRunnerClearCompleted(t *testing.T) {
	r := NewRunner(&testEmitter{})
	_, err := r.Run("a", "A", "", "true", nil)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	r.ClearCompleted()
	if _, ok := r.GetTask("a"); ok {
		t.Error("completed task not cleared")
	}
}
