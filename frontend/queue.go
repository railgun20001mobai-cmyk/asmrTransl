package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/task"
)

// queuePage shows the runs: what waits, what runs and what came out.
func queuePage(st *State) {
	layout.PageHeader("任务队列", layout.PageHeaderOptions{
		Subtitle: func() string { return "每个输入一个任务，按设置的并发数依次处理。" },
	})

	layout.Section("概况", func() {
		layout.Card(func() {
			layout.Inline(4, func() {
				display.Stat("全部", func() float64 { return float64(countAll(st)) })
				display.Stat("进行中", func() float64 { return float64(countOf(st, task.Running)) })
				display.Stat("等待", func() float64 { return float64(countOf(st, task.Waiting)) })
				display.Stat("已完成", func() float64 { return float64(countOf(st, task.Done)) })
			})
		})
	})

	layout.Section("任务", func() {
		layout.Stack(3, func() {
			layout.Inline(2, func() {
				button.Solid("添加文件…", st.PickInputs)
				button.Outline("取消全部", st.CancelAll)
				button.Ghost("清理已完成", st.ClearFinished)
			})
			ui.Show(func() bool { return len(st.Tasks.Get()) > 0 }, func() {
				layout.Stack(2, func() {
					ui.For(st.Tasks, func(t task.Task) string { return t.ID }, func(t task.Task) {
						taskRow(st, t)
					})
				})
			}, func() {
				feedback.Notice("list-checks", "队列是空的", "在工作台添加文件或链接后，任务会出现在这里。")
			})
		})
	})
}

func countAll(st *State) int { return len(st.Tasks.Get()) }

func countOf(st *State, state task.State) int {
	n := 0
	for _, t := range st.Tasks.Get() {
		if t.State == state {
			n++
		}
	}
	return n
}

func taskRow(st *State, t task.Task) {
	layout.Card(func() {
		layout.Stack(2, func() {
			layout.Inline(2, func() {
				typography.Title(t.Title)
				display.Badge(t.State.Label(), display.BadgeOptions{Variant: badgeOf(t.State)})
			})
			typography.Caption(t.Input)
			ui.Show(func() bool { return t.State == task.Running }, func() {
				feedback.ProgressBar(t.Message, func() float64 { return t.Progress })
			})
			ui.Show(func() bool { return t.State == task.Failed && t.Error != "" }, func() {
				feedback.Alert(feedback.ToneDanger, "处理失败", t.Error)
			})
			ui.Show(func() bool { return len(t.Outputs) > 0 }, func() {
				layout.Stack(1, func() {
					typography.Caption("输出文件")
					ui.For(func() []string { return t.Outputs }, func(path string) string { return path }, func(path string) {
						layout.Inline(2, func() {
							typography.Truncate(path)
							button.TextButton("打开所在文件夹", func() { st.OpenTaskOutput(path) })
						})
					})
				})
			})
			ui.Show(func() bool { return t.State == task.Running || t.State == task.Waiting }, func() {
				button.Ghost("取消", func() { st.svc.Queue().Cancel(t.ID) })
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
