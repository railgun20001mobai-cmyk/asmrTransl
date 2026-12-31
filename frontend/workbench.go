package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/files"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/overlay"
	"github.com/ELY-Open-Source/CrychicUI/typography"
)

// workbenchPage is where a run is set up and started.
func workbenchPage(st *State) {
	layout.PageHeader("工作台", layout.PageHeaderOptions{
		Subtitle: func() string { return "选择文件或粘贴链接，设置听写与翻译，然后开始处理。" },
	})

	layout.Section("输入", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				files.Dropzone("输入文件", st.Inputs, files.DropzoneOptions{
					Prompt: "把文件拖到这里",
					Detail:  "支持音频、视频与字幕文件；也可以在下面逐行填写路径或链接",
					One:     "已添加 %d 个文件",
					Many:    "已添加 %d 个文件",
				})
				input.ListField("文件或链接", st.Inputs, input.ListFieldOptions{
					Add:  "添加一行",
					Item: "文件路径或链接",
				})
				layout.Inline(2, func() {
					button.Solid("选择文件…", st.PickInputs)
					button.Outline("从链接导入", func() { st.LinkOpen.Set(true) })
					button.Ghost("清空", func() { st.Inputs.Set(nil) })
				})
			})
		})
	})

	layout.Section("任务设置", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				labeled("处理方式", "听写与翻译可以只做其中一步。", func() {
					choice.Segments("处理方式", labelsOf(modes), st.Mode)
				})
				labeled("听写语言", "音频里说的话是什么语言。", func() {
					choice.Dropdown("听写语言", labelsOf(asrLanguages), st.ASRLanguage)
				})
				labeled("听写句子长度", "0 表示沿用参数文件里的设置。", func() {
					input.NumberField("听写句子长度", st.SentenceLength, input.NumberFieldOptions{
						Min:  0,
						Max:  200,
						Step: 1,
					})
				})
				labeled("翻译为", "译文的目标语言。", func() {
					choice.Dropdown("翻译为", labelsOf(targetLanguages), st.TargetLanguage)
				})
				labeled("输出内容", "字幕文件里写原文、译文还是两者都要。", func() {
					choice.Segments("输出内容", labelsOf(contents), st.OutputContent)
				})
				labeled("字幕格式", "SRT 适合视频，LRC 适合音频。", func() {
					choice.Segments("字幕格式", labelsOf(formats), st.SubtitleFormat)
				})
				choice.ToggleRow("输出到输入文件所在目录", "不勾选时写入下面的输出文件夹。", st.UseInputDir)
				choice.ToggleRow("清理中间文件", "处理完成后删除缓存里的音频与临时字幕。", st.CleanIntermediate)
				choice.ToggleRow("处理前先做人声分离", "需要先在模型页选择分离模型。", st.SeparateInRun)
			})
		})
	})

	layout.Section("高级选项", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				typography.Caption("命令模板里的占位符与原版一致，可按需要改写。")
				input.AutoTextArea(st.ASRArgs, input.AutoTextAreaOptions{
					MinLines:    3,
					MaxLines:    10,
					Placeholder: "CrispASR 参数模板",
				})
				input.AutoTextArea(st.LlamaArgs, input.AutoTextAreaOptions{
					MinLines:    2,
					MaxLines:    8,
					Placeholder: "llama.cpp 参数模板",
				})
			})
		})
	})

	layout.Section("输出", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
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
	})

	layout.Section("开始", func() {
		layout.Inline(2, func() {
			button.Solid("开始处理", st.StartRun)
			button.Ghost("查看队列", func() { st.Page.Set("任务队列") })
		})
	})

	overlay.PromptDialog("从链接导入", st.LinkDraft, st.LinkOpen, overlay.PromptDialogOptions{
		Label:  "视频链接或 BV 号",
		Cancel: "取消",
		Submit: "添加",
		OnAction: func(string) {
			st.AddLink()
		},
	})
}
