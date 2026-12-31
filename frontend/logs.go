package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
)

// logsPage shows the whole log with a level filter.
func logsPage(st *State) {
	layout.PageHeader("日志", layout.PageHeaderOptions{
		Subtitle: func() string { return "运行日志同时写入日志文件，方便事后查看。" },
	})

	layout.Section("过滤", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				labeled("日志级别", "只显示所选级别及以上的日志。", func() {
					choice.Segments("日志级别", labelsOf(logFilters), st.LogFilter)
				})
				choice.ToggleRow("详细日志", "记录调试级别的输出，排错时打开。", st.VerboseLog)
				layout.Inline(2, func() {
					button.Ghost("清空", st.ClearLogs)
					button.Ghost("打开日志文件", st.OpenLogFile)
				})
			})
		})
	})

	layout.Section("内容", func() {
		layout.Stack(2, func() {
			typography.Caption("新的日志会自动滚动到末尾。")
			logView(st, 420)
		})
	})
}
