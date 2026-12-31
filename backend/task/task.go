// Package task keeps the queue of runs: which inputs wait, which one is
// being worked on, and what each one produced.
package task

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// State is where a task stands.
type State string

// The states a task goes through.
const (
	Waiting  State = "waiting"
	Running  State = "running"
	Done     State = "done"
	Failed   State = "failed"
	Canceled State = "canceled"
)

// Label names a state for the user.
func (s State) Label() string {
	switch s {
	case Waiting:
		return "等待"
	case Running:
		return "进行中"
	case Done:
		return "已完成"
	case Failed:
		return "失败"
	case Canceled:
		return "已取消"
	default:
		return string(s)
	}
}

// Task is one input being processed.
type Task struct {
	ID         string
	Input      string
	Title      string
	State      State
	Stage      string
	Progress   float64
	Message    string
	Outputs    []string
	Error      string
	StartedAt  time.Time
	FinishedAt time.Time
}

// Runner does the work of a task. It reports the stage, how far along it
// is from 0 to 1, and a short message, and returns the files it wrote.
type Runner func(ctx context.Context, t Task, report func(stage string, fraction float64, message string)) ([]string, error)

// Queue runs tasks, at most concurrency at a time.
type Queue struct {
	mu          sync.Mutex
	tasks       []*Task
	cancels     map[string]context.CancelFunc
	subs        map[int]func([]Task)
	nextSub     int
	concurrency int
	running     int
	seq         int
	runner      Runner
}

// NewQueue returns a queue that runs tasks with runner.
func NewQueue(concurrency int, runner Runner) *Queue {
	if concurrency < 1 {
		concurrency = 1
	}
	return &Queue{
		cancels:     map[string]context.CancelFunc{},
		subs:        map[int]func([]Task){},
		concurrency: concurrency,
		runner:      runner,
	}
}

// SetConcurrency changes how many tasks run at a time.
func (q *Queue) SetConcurrency(n int) {
	if n < 1 {
		n = 1
	}
	q.mu.Lock()
	q.concurrency = n
	q.mu.Unlock()
	q.pump()
}

// Concurrency is how many tasks may run at a time.
func (q *Queue) Concurrency() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.concurrency
}

// Add puts an input in the queue and starts it when there is room.
func (q *Queue) Add(input string) Task {
	input = strings.TrimSpace(input)
	q.mu.Lock()
	q.seq++
	t := &Task{
		ID:    fmt.Sprintf("t%d", q.seq),
		Input: input,
		Title: titleOf(input),
		State: Waiting,
	}
	q.tasks = append(q.tasks, t)
	snapshot := q.snapshotLocked()
	q.mu.Unlock()
	q.notify(snapshot)
	q.pump()
	return *t
}

func titleOf(input string) string {
	if strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://") {
		return input
	}
	return filepath.Base(input)
}

// Cancel stops a task: one that waits is dropped, one that runs is asked
// to stop.
func (q *Queue) Cancel(id string) {
	q.mu.Lock()
	var snapshot []Task
	for _, t := range q.tasks {
		if t.ID != id {
			continue
		}
		switch t.State {
		case Waiting:
			t.State = Canceled
			t.Message = "已取消"
			t.FinishedAt = time.Now()
		case Running:
			if cancel, ok := q.cancels[id]; ok {
				cancel()
			}
		}
	}
	snapshot = q.snapshotLocked()
	q.mu.Unlock()
	q.notify(snapshot)
}

// CancelAll stops every task that waits or runs.
func (q *Queue) CancelAll() {
	q.mu.Lock()
	now := time.Now()
	for _, t := range q.tasks {
		switch t.State {
		case Waiting:
			t.State = Canceled
			t.Message = "已取消"
			t.FinishedAt = now
		case Running:
			if cancel, ok := q.cancels[t.ID]; ok {
				cancel()
			}
		}
	}
	snapshot := q.snapshotLocked()
	q.mu.Unlock()
	q.notify(snapshot)
}

// ClearFinished drops the tasks that are done, failed or canceled.
func (q *Queue) ClearFinished() {
	q.mu.Lock()
	kept := q.tasks[:0]
	for _, t := range q.tasks {
		if t.State == Waiting || t.State == Running {
			kept = append(kept, t)
		}
	}
	q.tasks = kept
	snapshot := q.snapshotLocked()
	q.mu.Unlock()
	q.notify(snapshot)
}

// Remove drops one task that is not running.
func (q *Queue) Remove(id string) {
	q.mu.Lock()
	kept := q.tasks[:0]
	for _, t := range q.tasks {
		if t.ID == id && t.State != Running {
			continue
		}
		kept = append(kept, t)
	}
	q.tasks = kept
	snapshot := q.snapshotLocked()
	q.mu.Unlock()
	q.notify(snapshot)
}

// Tasks returns the tasks, oldest first.
func (q *Queue) Tasks() []Task {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.snapshotLocked()
}

func (q *Queue) snapshotLocked() []Task {
	out := make([]Task, 0, len(q.tasks))
	for _, t := range q.tasks {
		out = append(out, *t)
	}
	return out
}

// Counts returns how many tasks there are in all, and how many run, are
// done and wait.
func (q *Queue) Counts() (all, running, done, waiting int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, t := range q.tasks {
		all++
		switch t.State {
		case Running:
			running++
		case Waiting:
			waiting++
		case Done:
			done++
		}
	}
	return
}

// Subscribe calls fn with the whole queue whenever it changes, and
// returns the function that stops it.
func (q *Queue) Subscribe(fn func([]Task)) func() {
	q.mu.Lock()
	id := q.nextSub
	q.nextSub++
	q.subs[id] = fn
	snapshot := q.snapshotLocked()
	q.mu.Unlock()
	fn(snapshot)
	return func() {
		q.mu.Lock()
		delete(q.subs, id)
		q.mu.Unlock()
	}
}

func (q *Queue) notify(snapshot []Task) {
	q.mu.Lock()
	subs := make([]func([]Task), 0, len(q.subs))
	for _, fn := range q.subs {
		subs = append(subs, fn)
	}
	q.mu.Unlock()
	for _, fn := range subs {
		fn(snapshot)
	}
}

// pump starts waiting tasks while there is room.
func (q *Queue) pump() {
	q.mu.Lock()
	var started []*Task
	var ctxs []context.Context
	for _, t := range q.tasks {
		if q.running >= q.concurrency {
			break
		}
		if t.State != Waiting {
			continue
		}
		t.State = Running
		t.StartedAt = time.Now()
		t.Message = "准备"
		t.Progress = 0
		ctx, cancel := context.WithCancel(context.Background())
		q.cancels[t.ID] = cancel
		q.running++
		started = append(started, t)
		ctxs = append(ctxs, ctx)
	}
	snapshot := q.snapshotLocked()
	runner := q.runner
	q.mu.Unlock()
	if len(started) == 0 {
		return
	}
	q.notify(snapshot)
	for i, t := range started {
		go q.run(runner, t, ctxs[i])
	}
}

func (q *Queue) run(runner Runner, t *Task, ctx context.Context) {
	id := t.ID
	started := *t
	report := func(stage string, fraction float64, message string) {
		q.mu.Lock()
		for _, cur := range q.tasks {
			if cur.ID != id {
				continue
			}
			cur.Stage = stage
			cur.Progress = fraction
			if message != "" {
				cur.Message = message
			}
		}
		snapshot := q.snapshotLocked()
		q.mu.Unlock()
		q.notify(snapshot)
	}
	outputs, err := runner(ctx, started, report)

	q.mu.Lock()
	delete(q.cancels, id)
	q.running--
	for _, cur := range q.tasks {
		if cur.ID != id {
			continue
		}
		cur.FinishedAt = time.Now()
		switch {
		case err == nil:
			cur.State = Done
			cur.Progress = 1
			cur.Message = "完成"
			cur.Outputs = outputs
			cur.Stage = ""
		case ctx.Err() != nil:
			cur.State = Canceled
			cur.Message = "已取消"
			cur.Stage = ""
		default:
			cur.State = Failed
			cur.Message = "失败"
			cur.Error = err.Error()
			cur.Stage = ""
		}
	}
	snapshot := q.snapshotLocked()
	q.mu.Unlock()
	q.notify(snapshot)
	q.pump()
}
