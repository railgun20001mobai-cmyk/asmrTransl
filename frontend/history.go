package frontend

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/dashboard"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/history"
)

// historyPage is the board of finished runs: what ran, how it ended,
// what it wrote and how long it took.
func historyPage(st *State) {
	layout.Stack(4, func() {
		pageHead("历史看板", "每次处理结束都会记在这里：成功、失败与取消都留有输出和耗时。", func() {
			button.Ghost("清空历史", st.ClearHistory)
		})

		twoPane(
			func() {
				mainColumn(func() {
					historyKPIs(st)
					historyBoard(st)
				})
			},
			func() {
				railColumn(func() {
					historyFilters(st)
					historyKindShare(st)
				})
			},
		)
	})
}

// historyKPIs is the row of numbers over the board.
func historyKPIs(st *State) ui.Element {
	return dashboard.KPIGrid(func() []dashboard.KPI {
		entries := st.History.Get()
		done, failed := 0, 0
		total, n := 0.0, 0
		for _, e := range entries {
			switch e.State {
			case "done":
				done++
				if d := e.Duration(); d > 0 {
					total += d.Seconds()
					n++
				}
			case "failed":
				failed++
			}
		}
		avg := "0.0"
		if n > 0 {
			avg = fmt.Sprintf("%.1f", total/float64(n))
		}
		return []dashboard.KPI{
			{ID: "all", Label: "全部记录", Value: strconv.Itoa(len(entries)), Icon: "history"},
			{ID: "done", Label: "已完成", Value: strconv.Itoa(done), Icon: "circle-check"},
			{ID: "failed", Label: "失败", Value: strconv.Itoa(failed), Icon: "circle-x"},
			{ID: "avg", Label: "平均耗时", Value: avg + " 秒", Icon: "timer"},
		}
	})
}

func historyFilters(st *State) {
	railCard("filter", "筛选", func() {
		layout.Stack(3, func() {
			labeled("状态", "", func() {
				choice.Segments("状态", labelsOf(historyStates), st.HistoryState)
			})
			labeled("类型", "", func() {
				choice.Dropdown("类型", labelsOf(historyKinds), st.HistoryKind)
			})
			input.SearchInput(st.HistoryQuery, input.SearchInputOptions{
				Placeholder: "搜索标题、输入或输出路径",
			})
		})
	})
}

// historyKindShare is the mix of run types on one split bar.
func historyKindShare(st *State) {
	shares := func() []dashboard.Share {
		entries := st.History.Get()
		counts := map[string]int{}
		for _, e := range entries {
			counts[e.Kind]++
		}
		out := make([]dashboard.Share, 0, len(counts))
		for _, k := range historyKinds {
			if k.Value == "all" {
				continue
			}
			n := counts[k.Value]
			if n == 0 {
				continue
			}
			out = append(out, dashboard.Share{
				ID:    k.Value,
				Name:  k.Label,
				Icon:  historyIconOf(k.Value),
				Share: float64(n) / float64(len(entries)),
			})
		}
		return out
	}
	ui.Show(func() bool { return len(shares()) > 0 }, func() {
		dashboard.Traffic(shares, dashboard.TrafficOptions{Title: "类型分布"})
	}, func() {
		railCard("globe", "类型分布", func() {
			typography.Caption("完成一次处理或工具任务后，这里会显示各类任务的占比。")
		})
	})
}

func historyBoard(st *State) {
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

	ui.Show(func() bool { return len(shown.Get()) > 0 }, func() {
		layout.AutoGrid(float32(260), shown, func(e history.Entry) string { return e.ID }, func(e history.Entry) {
			historyCard(st, e)
		})
	}, func() {
		feedback.Notice("history", "还没有历史记录", "完成一次处理或工具任务后，记录会出现在这里。")
	})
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
	return layout.Card(func() {
		layout.Stack(2, func() {
			layout.Inline(2, func() {
				display.Badge(kindLabelOf(e.Kind), display.BadgeOptions{Variant: display.BadgeNeutral})
				display.Badge(stateLabelOf(e.State), display.BadgeOptions{Variant: stateBadgeOf(e.State)})
				typography.Caption(e.FinishedAt.Format("01-02 15:04"))
			})
			typography.Title(e.Title)
			typography.Truncate(e.Input)
			ui.Show(func() bool { return len(e.Outputs) > 0 }, func() {
				layout.Stack(1, func() {
					typography.Caption(fmt.Sprintf("输出 %d 个文件", len(e.Outputs)))
					ui.For(e.Outputs, func(path string) string { return path }, func(path string) {
						layout.Inline(2, func() {
							typography.Truncate(path)
							button.TextButton("打开", func() { st.OpenTaskOutput(path) })
						})
					})
				})
			})
			ui.Show(func() bool { return e.Error != "" }, func() {
				feedback.Alert(feedback.ToneDanger, "错误", e.Error)
			})
			typography.Caption("耗时 " + shortDuration(e.Duration()))
			ui.Show(func() bool { return e.Kind == "task" && e.Input != "" }, func() {
				button.TextButton("重新运行", func() { st.ReRun(e) })
			})
		})
	})
}
