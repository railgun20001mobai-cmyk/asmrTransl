package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

// settingsPage holds what the whole app shares: output, concurrency,
// appearance, logs and the paths of the external programs.
func settingsPage(st *State) {
	layout.Stack(4, func() {
		pageHead("设置", "改动会自动保存。", func() {
			button.Ghost("打开数据目录", func() { st.OpenPath(st.svc.DataDir()) })
		})

		twoPane(
			func() {
				mainColumn(func() {
					sectionCard("settings", "通用", "外观、并发与输出位置。", func() {
						layout.Stack(3, func() {
							fields(460,
								cell("theme", func() {
									labeled("外观", "跟随系统，或固定为浅色、深色。", func() {
										choice.Segments("外观", labelsOf(themes), st.Theme)
									})
								}),
								cell("concurrency", func() {
									labeled("同时处理的任务数", "队列里同时运行的任务数量。", func() {
										input.NumberField("同时处理的任务数", st.Concurrency, input.NumberFieldOptions{
											Min:  1,
											Max:  8,
											Step: 1,
										})
									})
								}),
							)
							input.TextField("输出文件夹", st.OutputDir, input.TextFieldOptions{
								Placeholder: "留空则写入程序数据目录下的 output",
								Help:        "处理结果会写到这个文件夹。",
							})
							layout.Inline(2, func() {
								button.Outline("更改…", st.PickOutputDir)
								button.Ghost("打开输出文件夹", st.OpenOutputDir)
							})
						})
					})

					sectionCard("terminal", "日志", "日志页与控制台默认显示的级别。", func() {
						layout.Stack(3, func() {
							choice.ToggleRow("详细日志", "记录调试级别的输出。", st.VerboseLog)
							labeled("默认过滤", "", func() {
								choice.Segments("默认过滤", labelsOf(logFilters), st.LogFilter)
							})
							layout.Inline(2, func() {
								button.Ghost("打开日志文件", st.OpenLogFile)
							})
						})
					})

					sectionCard("sparkles", "字幕总结", "字幕总结默认使用的提示词。", func() {
						input.AutoTextArea(st.SummarizePrompt, input.AutoTextAreaOptions{
							MinLines:    4,
							MaxLines:    12,
							Placeholder: "总结提示词",
						})
					})

					layout.Pane("外部程序路径", st.PathsOpen, func() {
						layout.Stack(3, func() {
							typography.Caption("留空时按“模型目录 → 程序目录 → 系统 PATH”查找。")
							for i := 0; i < len(toolKinds); i += 2 {
								a, b := toolKinds[i], toolKinds[min(i+1, len(toolKinds)-1)]
								if a == b {
									toolPathField(st, a)
									continue
								}
								fields(460,
									cell(string(a), func() { toolPathField(st, a) }),
									cell(string(b), func() { toolPathField(st, b) }),
								)
							}
							layout.Inline(2, func() {
								button.Ghost("刷新状态", st.RefreshModels)
							})
						})
					})
				})
			},
			func() {
				railColumn(func() {
					railCard("folder-open", "模型目录", func() {
						layout.Stack(3, func() {
							dirs := st.svc.ModelDirs()
							for _, d := range []struct {
								Label string
								Path  string
								Kind  tools.Kind
							}{
								{"crispasr", dirs["crispasr"], tools.ASR},
								{"llama", dirs["llama"], tools.Llama},
								{"separate", dirs["separate"], tools.Separate},
								{"ffmpeg", dirs["ffmpeg"], tools.FFmpeg},
							} {
								dirRow(st, d.Label, d.Path, d.Kind)
							}
						})
					})
					railCard("database", "数据位置", func() {
						layout.Stack(3, func() {
							kv("用户数据", func() string { return st.svc.DataDir() })
							layout.Inline(2, func() {
								button.TextButton("打开数据目录", func() { st.OpenPath(st.svc.DataDir()) })
								button.TextButton("打开日志文件", st.OpenLogFile)
							})
						})
					})
					railCard("info", "关于", func() {
						layout.Inline(2, func() {
							display.Logo("subtitles", "asmrTransl")
							display.Version(appVersion)
						})
						typography.Caption("仅供学习交流使用，遵循 GPL-3.0 许可。")
					})
				})
			},
		)
	})
}

var toolKinds = []tools.Kind{tools.FFmpeg, tools.FFprobe, tools.YTDLP, tools.ASR, tools.Llama, tools.Separate}

func toolPathField(st *State, k tools.Kind) {
	input.TextField(k.Label(), st.ToolPaths[k], input.TextFieldOptions{
		Placeholder: "留空自动查找",
	})
}
