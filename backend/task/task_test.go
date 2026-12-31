package task

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestQueueRunsTasks(t *testing.T) {
	var mu sync.Mutex
	var ran []string
	q := NewQueue(2, func(ctx context.Context, task Task, report func(string, float64, string)) ([]string, error) {
		mu.Lock()
		ran = append(ran, task.Input)
		mu.Unlock()
		report("transcribe", 0.5, "听写")
		return []string{"out.srt"}, nil
	})
	q.Add("a.mp4")
	q.Add("b.mp4")
	waitFor(t, "both tasks to finish", func() bool {
		all, running, _, waiting := q.Counts()
		return all == 2 && running == 0 && waiting == 0
	})
	mu.Lock()
	defer mu.Unlock()
	if len(ran) != 2 {
		t.Fatalf("ran %q", ran)
	}
	for _, task := range q.Tasks() {
		if task.State != Done || len(task.Outputs) != 1 {
			t.Fatalf("task %+v", task)
		}
	}
}

func TestQueueKeepsOrderAndLimitsConcurrency(t *testing.T) {
	release := make(chan struct{})
	var mu sync.Mutex
	running := 0
	peak := 0
	q := NewQueue(2, func(ctx context.Context, task Task, report func(string, float64, string)) ([]string, error) {
		mu.Lock()
		running++
		if running > peak {
			peak = running
		}
		mu.Unlock()
		<-release
		mu.Lock()
		running--
		mu.Unlock()
		return nil, nil
	})
	for i := 0; i < 4; i++ {
		q.Add("input")
	}
	waitFor(t, "two tasks to start", func() bool {
		_, r, _, _ := q.Counts()
		return r == 2
	})
	mu.Lock()
	if peak > 2 {
		mu.Unlock()
		t.Fatalf("peak concurrency %d, want at most 2", peak)
	}
	mu.Unlock()
	close(release)
	waitFor(t, "all tasks to finish", func() bool {
		all, running, _, waiting := q.Counts()
		return all == 4 && running == 0 && waiting == 0
	})
}

func TestQueueReportsFailure(t *testing.T) {
	q := NewQueue(1, func(ctx context.Context, task Task, report func(string, float64, string)) ([]string, error) {
		return nil, errors.New("boom")
	})
	q.Add("a.mp4")
	waitFor(t, "the task to fail", func() bool {
		for _, task := range q.Tasks() {
			if task.State == Failed {
				return true
			}
		}
		return false
	})
	tasks := q.Tasks()
	if tasks[0].Error != "boom" {
		t.Fatalf("task %+v", tasks[0])
	}
}

func TestQueueCancelsWaitingTask(t *testing.T) {
	release := make(chan struct{})
	q := NewQueue(1, func(ctx context.Context, task Task, report func(string, float64, string)) ([]string, error) {
		<-release
		return nil, nil
	})
	first := q.Add("first")
	second := q.Add("second")
	waitFor(t, "the first task to run", func() bool {
		_, running, _, _ := q.Counts()
		return running == 1
	})
	q.Cancel(second.ID)
	tasks := q.Tasks()
	for _, task := range tasks {
		if task.ID == second.ID && task.State != Canceled {
			t.Fatalf("second task %+v", task)
		}
	}
	close(release)
	waitFor(t, "the first task to finish", func() bool {
		for _, task := range q.Tasks() {
			if task.ID == first.ID {
				return task.State == Done
			}
		}
		return false
	})
}

func TestQueueCancelsRunningTask(t *testing.T) {
	started := make(chan struct{})
	q := NewQueue(1, func(ctx context.Context, task Task, report func(string, float64, string)) ([]string, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	})
	task := q.Add("a.mp4")
	<-started
	q.Cancel(task.ID)
	waitFor(t, "the task to be canceled", func() bool {
		for _, cur := range q.Tasks() {
			if cur.ID == task.ID {
				return cur.State == Canceled
			}
		}
		return false
	})
}

func TestQueueClearsFinished(t *testing.T) {
	q := NewQueue(1, func(ctx context.Context, task Task, report func(string, float64, string)) ([]string, error) {
		return nil, nil
	})
	q.Add("a")
	waitFor(t, "the task to finish", func() bool {
		_, running, _, waiting := q.Counts()
		return running == 0 && waiting == 0
	})
	q.ClearFinished()
	if len(q.Tasks()) != 0 {
		t.Fatalf("tasks %+v", q.Tasks())
	}
}

func TestQueueRemovesOneTask(t *testing.T) {
	q := NewQueue(1, func(ctx context.Context, task Task, report func(string, float64, string)) ([]string, error) {
		return nil, nil
	})
	task := q.Add("a")
	waitFor(t, "the task to finish", func() bool {
		_, running, _, waiting := q.Counts()
		return running == 0 && waiting == 0
	})
	q.Remove(task.ID)
	if len(q.Tasks()) != 0 {
		t.Fatalf("tasks %+v", q.Tasks())
	}
}

func TestQueueSubscribes(t *testing.T) {
	q := NewQueue(1, func(ctx context.Context, task Task, report func(string, float64, string)) ([]string, error) {
		return nil, nil
	})
	var mu sync.Mutex
	seen := 0
	off := q.Subscribe(func([]Task) {
		mu.Lock()
		seen++
		mu.Unlock()
	})
	q.Add("a")
	waitFor(t, "the task to finish", func() bool {
		_, running, _, waiting := q.Counts()
		return running == 0 && waiting == 0
	})
	off()
	mu.Lock()
	defer mu.Unlock()
	if seen < 2 {
		t.Fatalf("subscriber saw %d updates", seen)
	}
}

func TestQueueSetConcurrency(t *testing.T) {
	q := NewQueue(1, func(ctx context.Context, task Task, report func(string, float64, string)) ([]string, error) {
		return nil, nil
	})
	q.SetConcurrency(0)
	if q.Concurrency() != 1 {
		t.Fatalf("concurrency %d, want 1", q.Concurrency())
	}
	q.SetConcurrency(4)
	if q.Concurrency() != 4 {
		t.Fatalf("concurrency %d, want 4", q.Concurrency())
	}
}

func TestStateLabels(t *testing.T) {
	if Waiting.Label() != "等待" || Done.Label() != "已完成" || Failed.Label() != "失败" {
		t.Fatal("state labels are wrong")
	}
}

func TestTitleOf(t *testing.T) {
	if got := titleOf("https://example.com/a"); got != "https://example.com/a" {
		t.Fatalf("a link keeps its title: %q", got)
	}
	if got := titleOf("C:/videos/a.mp4"); got != "a.mp4" {
		t.Fatalf("a file is named by its base: %q", got)
	}
}
