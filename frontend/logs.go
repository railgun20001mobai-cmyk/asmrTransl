package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/dashboard"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	"github.com/egoist/mygo/ui"
)

// logsPage shows the whole log with a level filter.
func logsPage(st *State) {
	layout.Stack(4, func() {
		pageHead("日志", "运行日志同时写入日志文件，方便事后查看。", func() {
			button.Ghost("打开日志文件", st.OpenLogFile)
			button.Ghost("清空", st.ClearLogs)
		})

		twoPane(
			func() {
				mainColumn(func() {
					sectionCard("terminal", "运行日志", "新的日志会自动滚动到末尾。", func() {
						logView(st, 520)
					})
				})
			},
			func() {
				railColumn(func() {
					railCard("filter", "过滤", func() {
						layout.Stack(3, func() {
							labeled("日志级别", "只显示所选级别及以上的日志。", func() {
								choice.Dropdown("日志级别", labelsOf(logFilters), st.LogFilter)
							})
							choice.ToggleRow("详细日志", "记录调试级别的输出。", st.VerboseLog)
							layout.Inline(2, func() {
								button.Ghost("清空", st.ClearLogs)
								button.Ghost("打开日志文件", st.OpenLogFile)
							})
						})
					})
					logLevelShare(st)
				})
			},
		)
	})
}

// logLevelShare breaks the log down by level.
func logLevelShare(st *State) {
	shares := func() []dashboard.Share {
		lines := st.Logs.Get()
		if len(lines) == 0 {
			return nil
		}
		counts := [4]int{}
		for _, l := range lines {
			if int(l.Level) < len(counts) {
				counts[l.Level]++
			}
		}
		labels := [4]struct{ Name, Icon string }{
			{"调试", "bug"},
			{"信息", "info"},
			{"警告", "triangle-alert"},
			{"错误", "circle-x"},
		}
		out := make([]dashboard.Share, 0, 4)
		for i, c := range counts {
			if c == 0 {
				continue
			}
			out = append(out, dashboard.Share{
				ID:    labels[i].Name,
				Name:  labels[i].Name,
				Icon:  labels[i].Icon,
				Share: float64(c) / float64(len(lines)),
			})
		}
		return out
	}
	ui.Show(func() bool { return len(shares()) > 0 }, func() {
		dashboard.Traffic(shares, dashboard.TrafficOptions{Title: "级别分布"})
	}, func() {
		railCard("globe", "级别分布", func() {
			typography.Caption("开始处理后，这里会按级别显示日志的占比。")
		})
	})
}
