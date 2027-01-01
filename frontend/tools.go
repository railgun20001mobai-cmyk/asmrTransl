package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/files"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/navigation"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/task"
)

// toolsPage runs one tool on files the user picks.
func toolsPage(st *State) {
	layout.Stack(4, func() {
		pageHead("工具", "人声分离、视频切片、字幕合成、音频合成与字幕总结。", func() {
			button.Ghost("打开输出文件夹", st.OpenOutputDir)
		})

		twoPane(
			func() {
				mainColumn(func() {
					sectionCard("wrench", "选择工具", "选好文件与参数后开始，进度会实时出现在右侧的运行记录里。", func() {
						layout.Stack(3, func() {
							navigation.PillTabs("工具", labelsOf(toolTabs), st.ToolTab)
							ui.DynamicOn(st.ToolTab.Get, func(tab string) { toolForm(st, valueOf(toolTabs, tab)) })
						})
					})
				})
			},
			func() {
				railColumn(func() {
					railCard("list-checks", "运行记录", func() {
						ui.Show(func() bool { return len(st.ToolJobs.Get()) > 0 }, func() {
							layout.Stack(2, func() {
								ui.For(st.ToolJobs, func(j app.ToolJob) string { return j.ID }, func(j app.ToolJob) {
									toolJobItem(st, j)
								})
								button.Ghost("清理记录", st.ClearTools)
							})
						}, func() {
							typography.Caption("还没有运行记录。选好文件后点开始，这里会显示每个工具的进度。")
						})
					})
					railCard("folder-open", "输出位置", func() {
						layout.Stack(2, func() {
							typography.Truncate(st.svc.OutputDir())
							button.Outline("打开输出文件夹", st.OpenOutputDir)
						})
					})
				})
			},
		)
	})
}

func toolForm(st *State, kind string) {
	layout.Stack(3, func() {
		files.Dropzone("工具输入文件", st.ToolInputs, files.DropzoneOptions{
			Prompt: "把文件拖到这里",
			Detail:  toolDropDetail(kind),
			One:     "已添加 %d 个文件",
			Many:    "已添加 %d 个文件",
		})
		input.ListField("文件", st.ToolInputs, input.ListFieldOptions{
			Add:  "添加一行",
			Item: "文件路径",
		})
		layout.Inline(2, func() {
			button.Outline("选择文件…", st.PickToolInputs)
			button.Ghost("清空", func() { st.ToolInputs.Set(nil) })
		})

		switch kind {
		case "clip":
			fields(460,
				cell("start", func() {
					labeled("开始时间", "格式为 时:分:秒.毫秒。", func() {
						input.TextField("开始时间", st.ClipStart, input.TextFieldOptions{
							Placeholder: "00:00:00.000",
						})
					})
				}),
				cell("end", func() {
					labeled("结束时间", "需要晚于开始时间。", func() {
						input.TextField("结束时间", st.ClipEnd, input.TextFieldOptions{
							Placeholder: "00:01:00.000",
						})
					})
				}),
			)
		case "synth":
			layout.Stack(3, func() {
				typography.Caption("字幕文件与视频按顺序一一对应。")
				input.ListField("字幕文件", st.ToolSubtitles, input.ListFieldOptions{
					Add:  "添加一行",
					Item: "字幕文件路径",
				})
				layout.Inline(2, func() {
					button.Outline("选择字幕…", st.PickToolSubtitles)
					button.Ghost("清空字幕", func() { st.ToolSubtitles.Set(nil) })
				})
				labeled("字幕类型", "硬字幕烧进画面；软字幕由播放器开关。", func() {
					choice.Segments("字幕类型", labelsOf(subtitleTypes), st.SubtitleType)
				})
				input.TextField("字幕字体", st.Font, input.TextFieldOptions{
					Placeholder: "留空使用播放器默认字体",
					Help:        "可填字体文件路径或字体名。",
				})
			})
		case "summarize":
			layout.Stack(2, func() {
				typography.Caption("总结使用在线接口的地址、密钥与模型（在模型页设置）。")
				input.AutoTextArea(st.ToolPrompt, input.AutoTextAreaOptions{
					MinLines:    4,
					MaxLines:    12,
					Placeholder: "留空则使用设置里的总结提示词",
				})
			})
		}

		layout.Inline(2, func() {
			button.Solid("开始"+labelOfTool(kind), func() { st.StartTool(app.ToolKind(kind)) })
			button.Ghost("打开输出文件夹", st.OpenOutputDir)
		})
	})
}

func toolDropDetail(kind string) string {
	switch kind {
	case "clip":
		return "选择要切片的视频文件，可批量处理"
	case "synth":
		return "选择视频文件；字幕文件在下面单独选择"
	case "audio":
		return "音频与图片数量需要一致，按文件名顺序配对"
	case "summarize":
		return "选择字幕或文本文件，可批量处理"
	default:
		return "选择音频或视频文件，可批量处理"
	}
}

func labelOfTool(kind string) string {
	for _, c := range toolTabs {
		if c.Value == kind {
			return c.Label
		}
	}
	return kind
}

func toolJobItem(st *State, j app.ToolJob) {
	ui.Column().BaseStyle(s.Gap(2)).Children(func() {
		layout.Inline(2, func() {
			typography.Title(j.Title)
			display.Badge(j.State.Label(), display.BadgeOptions{Variant: badgeOf(j.State)})
		})
		ui.Show(func() bool { return j.State == task.Running }, func() {
			feedback.ProgressBar(j.Message, func() float64 { return j.Progress })
		})
		ui.Show(func() bool { return j.State == task.Failed && j.Error != "" }, func() {
			feedback.Alert(feedback.ToneDanger, "运行失败", j.Error)
		})
		ui.Show(func() bool { return len(j.Outputs) > 0 }, func() {
			layout.Stack(1, func() {
				typography.Caption("输出文件")
				ui.For(func() []string { return j.Outputs }, func(path string) string { return path }, func(path string) {
					layout.Inline(2, func() {
						typography.Truncate(path)
						button.TextButton("打开", func() { st.OpenTaskOutput(path) })
					})
				})
			})
		})
		ui.Show(func() bool { return j.State == task.Running }, func() {
			layout.Inline(2, func() {
				button.Ghost("取消", func() { st.CancelTool(j.ID) })
			})
		})
		ui.Divider()
	})
}
