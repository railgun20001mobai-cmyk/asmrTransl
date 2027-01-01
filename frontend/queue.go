package frontend

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/task"
)

// lane is one column of the queue board.
type lane struct {
	ID, Title, Icon string
	Match           func(task.State) bool
}

var lanes = []lane{
	{ID: "waiting", Title: "等待中", Icon: "clock", Match: func(s task.State) bool { return s == task.Waiting }},
	{ID: "running", Title: "进行中", Icon: "play", Match: func(s task.State) bool { return s == task.Running }},
	{ID: "ended", Title: "已结束", Icon: "circle-check", Match: func(s task.State) bool {
		return s == task.Done || s == task.Failed || s == task.Canceled
	}},
}

// queuePage shows the runs as a board: what waits, what runs and what
// came out.
func queuePage(st *State) {
	layout.Stack(4, func() {
		pageHeadLive("任务队列", func() string {
			all, running, done, waiting := st.Counts()
			if all == 0 {
				return "每个输入一个任务，按设置的并发数依次处理。"
			}
			return fmt.Sprintf("共 %d 个任务 · 进行中 %d · 等待 %d · 已完成 %d", all, running, waiting, done)
		}, func() {
			button.Solid("添加文件…", st.PickInputs)
			button.Ghost("取消全部", st.CancelAll)
			button.Ghost("清理已完成", st.ClearFinished)
		})

		ui.Show(func() bool { return len(st.Tasks.Get()) > 0 }, func() {
			layout.Board(lanes, func(l lane) string { return l.ID }, func(l lane) {
				queueLane(st, l)
			})
		}, func() {
			feedback.Notice("list-checks", "队列是空的", "在工作台添加文件或链接后，任务会出现在这里。")
		})
	})
}

func queueLane(st *State, l lane) {
	tasks := func() []task.Task {
		out := []task.Task{}
		for _, t := range st.Tasks.Get() {
			if l.Match(t.State) {
				out = append(out, t)
			}
		}
		return out
	}
	layout.Stack(3, func() {
		layout.Inline(2, func() {
			cardHead(l.Icon, l.Title)
			display.Badge(func() string { return strconv.Itoa(len(tasks())) }, display.BadgeOptions{Variant: display.BadgeNeutral})
		})
		ui.Show(func() bool { return len(tasks()) > 0 }, func() {
			layout.Stack(2, func() {
				ui.For(tasks, func(t task.Task) string { return t.ID }, func(t task.Task) {
					taskCard(st, t)
				})
			})
		}, func() {
			ui.Divider()
			typography.Caption("暂无任务")
		})
	})
}

func taskCard(st *State, t task.Task) {
	layout.Card(func() {
		layout.Stack(2, func() {
			layout.Inline(2, func() {
				typography.Title(t.Title)
				display.Badge(t.State.Label(), display.BadgeOptions{Variant: badgeOf(t.State)})
			})
			typography.Truncate(t.Input)
			ui.Show(func() bool { return t.State == task.Running }, func() {
				feedback.ProgressBar(t.Message, func() float64 { return t.Progress })
			})
			ui.Show(func() bool { return t.State == task.Failed && t.Error != "" }, func() {
				feedback.Alert(feedback.ToneDanger, "处理失败", t.Error)
			})
			ui.Show(func() bool { return len(t.Outputs) > 0 }, func() {
				layout.Stack(1, func() {
					typography.Caption(fmt.Sprintf("输出 %d 个文件", len(t.Outputs)))
					ui.For(func() []string { return t.Outputs }, func(path string) string { return path }, func(path string) {
						layout.Inline(2, func() {
							typography.Truncate(path)
							button.TextButton("打开", func() { st.OpenTaskOutput(path) })
						})
					})
				})
			})
			ui.Show(func() bool { return t.State == task.Running || t.State == task.Waiting }, func() {
				layout.Inline(2, func() {
					button.Ghost("取消", func() { st.svc.Queue().Cancel(t.ID) })
				})
			})
		})
	})
}

func badgeOf(state task.State) display.BadgeVariant {
	switch state {
	case task.Running:
		return display.BadgeAccent
	case task.Done:
		return display.BadgeSuccess
	case task.Failed:
		return display.BadgeDanger
	case task.Canceled:
		return display.BadgeWarning
	default:
		return display.BadgeNeutral
	}
}
