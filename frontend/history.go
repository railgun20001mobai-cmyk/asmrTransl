package frontend

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/history"
)

// historyPage is the board of finished runs: what ran, how it ended,
// what it wrote and how long it took.
func historyPage(st *State) {
	layout.PageHeader("历史看板", layout.PageHeaderOptions{
		Subtitle: func() string { return "每次处理结束都会记在这里：成功、失败与取消都留有输出和耗时。" },
	})

	layout.Section("概览", func() {
		layout.Card(func() {
			layout.Inline(4, func() {
				display.Stat("已完成", func() float64 { return float64(historyCount(st, "done")) })
				display.Stat("失败", func() float64 { return float64(historyCount(st, "failed")) })
				display.Stat("已取消", func() float64 { return float64(historyCount(st, "canceled")) })
				display.Stat("平均耗时（秒）", func() float64 { return historyAverageSeconds(st) })
			})
		})
	})

	layout.Section("筛选", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				labeled("状态", "按结果筛选记录。", func() {
					choice.Segments("状态", labelsOf(historyStates), st.HistoryState)
				})
				labeled("类型", "队列任务与各工具的运行都记在同一块看板上。", func() {
					choice.Segments("类型", labelsOf(historyKinds), st.HistoryKind)
				})
				input.SearchInput(st.HistoryQuery, input.SearchInputOptions{
					Placeholder: "搜索标题、输入或输出路径",
				})
				layout.Inline(2, func() {
					button.Ghost("清空历史", st.ClearHistory)
				})
			})
		})
	})

	shown := ui.NewMemoFunc(func() []history.Entry {
		stateFilter := valueOf(historyStates, st.HistoryState.Get())
		kindFilter := valueOf(historyKinds, st.HistoryKind.Get())
		query := strings.ToLower(strings.TrimSpace(st.HistoryQuery.Get()))
		all := st.History.Get()
		out := make([]history.Entry, 0, len(all))
		for i := len(all) - 1; i >= 0; i-- {
			e := all[i]
			if stateFilter != "all" && e.State != stateFilter {
				continue
			}
			if kindFilter != "all" && e.Kind != kindFilter {
				continue
			}
			if query != "" && !historyMatches(e, query) {
				continue
			}
			out = append(out, e)
		}
		return out
	}, nil)

	layout.Section("记录", func() {
		ui.Show(func() bool { return len(shown.Get()) > 0 }, func() {
			layout.AutoGrid(float32(340), shown, func(e history.Entry) string { return e.ID }, func(e history.Entry) {
				historyCard(st, e)
			})
		}, func() {
			feedback.Notice("history", "还没有历史记录", "完成一次处理或工具任务后，记录会出现在这里。")
		})
	})
}

func historyCount(st *State, state string) int {
	n := 0
	for _, e := range st.History.Get() {
		if e.State == state {
			n++
		}
	}
	return n
}

// historyAverageSeconds is the mean time a finished run took.
func historyAverageSeconds(st *State) float64 {
	total, n := 0.0, 0
	for _, e := range st.History.Get() {
		if e.State != "done" {
			continue
		}
		if d := e.Duration(); d > 0 {
			total += d.Seconds()
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return total / float64(n)
}

func historyMatches(e history.Entry, query string) bool {
	if strings.Contains(strings.ToLower(e.Title), query) || strings.Contains(strings.ToLower(e.Input), query) {
		return true
	}
	for _, out := range e.Outputs {
		if strings.Contains(strings.ToLower(out), query) {
			return true
		}
	}
	return false
}

func stateLabelOf(state string) string {
	switch state {
	case "done":
		return "已完成"
	case "failed":
		return "失败"
	case "canceled":
		return "已取消"
	default:
		return state
	}
}

func stateBadgeOf(state string) display.BadgeVariant {
	switch state {
	case "done":
		return display.BadgeSuccess
	case "failed":
		return display.BadgeDanger
	case "canceled":
		return display.BadgeWarning
	default:
		return display.BadgeNeutral
	}
}

func kindLabelOf(kind string) string {
	switch kind {
	case "task":
		return "队列任务"
	case "separate":
		return "人声分离"
	case "clip":
		return "视频切片"
	case "synth":
		return "字幕合成"
	case "audio":
		return "音频合成"
	case "summarize":
		return "字幕总结"
	default:
		return kind
	}
}

func shortDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	if d < time.Second {
		return fmt.Sprintf("%d 毫秒", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1f 秒", d.Seconds())
	}
	return fmt.Sprintf("%d 分 %d 秒", int(d.Minutes()), int(d.Seconds())%60)
}

// historyCard is one run on the board.
func historyCard(st *State, e history.Entry) ui.Element {
	return kit.Arrive(ui.Box(), kit.From{Y: 10, Fade: 1}, 0).Children(func() {
		layout.Card(func() {
			layout.Stack(2, func() {
				layout.Inline(2, func() {
					display.Badge(kindLabelOf(e.Kind), display.BadgeOptions{Variant: display.BadgeNeutral})
					display.Badge(stateLabelOf(e.State), display.BadgeOptions{Variant: stateBadgeOf(e.State)})
				})
				typography.Title(e.Title)
				typography.Truncate(e.Input)
				ui.Show(func() bool { return len(e.Outputs) > 0 }, func() {
					layout.Stack(1, func() {
						typography.Caption(fmt.Sprintf("输出 %d 个文件", len(e.Outputs)))
						ui.For(e.Outputs, func(path string) string { return path }, func(path string) {
							layout.Inline(2, func() {
								typography.Truncate(path)
								button.TextButton("打开所在文件夹", func() { st.OpenTaskOutput(path) })
							})
						})
					})
				})
				ui.Show(func() bool { return e.Error != "" }, func() {
					feedback.Alert(feedback.ToneDanger, "错误", e.Error)
				})
				typography.Caption("耗时 " + shortDuration(e.Duration()) + " · " + e.FinishedAt.Format("01-02 15:04"))
				ui.Show(func() bool { return e.Kind == "task" && e.Input != "" }, func() {
					layout.Inline(2, func() {
						button.TextButton("重新运行", func() { st.ReRun(e) })
					})
				})
			})
		})
	})
}
