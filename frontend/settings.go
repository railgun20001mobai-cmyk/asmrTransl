package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

// settingsPage holds what the whole app shares: output, concurrency,
// appearance, logs and the paths of the external programs.
func settingsPage(st *State) {
	layout.PageHeader("设置", layout.PageHeaderOptions{
		Subtitle: func() string { return "改动会自动保存。" },
	})

	layout.Section("通用", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				input.TextField("输出文件夹", st.OutputDir, input.TextFieldOptions{
					Placeholder: "留空则写入程序数据目录下的 output",
				})
				layout.Inline(2, func() {
					button.Outline("更改…", st.PickOutputDir)
					button.Ghost("打开输出文件夹", st.OpenOutputDir)
				})
				labeled("同时处理的任务数", "队列里同时运行的任务数量。", func() {
					input.NumberField("同时处理的任务数", st.Concurrency, input.NumberFieldOptions{
						Min:  1,
						Max:  8,
						Step: 1,
					})
				})
				labeled("外观", "跟随系统，或固定为浅色、深色。", func() {
					choice.Segments("外观", labelsOf(themes), st.Theme)
				})
			})
		})
	})

	layout.Section("日志", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				choice.ToggleRow("详细日志", "记录调试级别的输出。", st.VerboseLog)
				labeled("默认过滤", "日志页与控制台默认显示的级别。", func() {
					choice.Segments("默认过滤", labelsOf(logFilters), st.LogFilter)
				})
				layout.Inline(2, func() {
					button.Ghost("打开日志文件", st.OpenLogFile)
				})
			})
		})
	})

	layout.Section("总结", func() {
		layout.Card(func() {
			layout.Stack(2, func() {
				typography.Caption("字幕总结默认使用的提示词。")
				input.AutoTextArea(st.SummarizePrompt, input.AutoTextAreaOptions{
					MinLines:    4,
					MaxLines:    12,
					Placeholder: "总结提示词",
				})
			})
		})
	})

	layout.Section("外部程序路径", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				typography.Caption("留空时按“模型目录 → 程序目录 → 系统 PATH”查找。")
				ui.For(func() []tools.Kind {
					return []tools.Kind{tools.FFmpeg, tools.FFprobe, tools.YTDLP, tools.ASR, tools.Llama, tools.Separate}
				}, func(k tools.Kind) string { return string(k) }, func(k tools.Kind) {
					input.TextField(k.Label(), st.ToolPaths[k], input.TextFieldOptions{
						Placeholder: "留空自动查找",
					})
				})
				button.Ghost("刷新状态", st.RefreshModels)
			})
		})
	})
}
