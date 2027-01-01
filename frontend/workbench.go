package frontend

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/dashboard"
	"github.com/ELY-Open-Source/CrychicUI/files"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/overlay"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// workbenchPage is where a run is set up and started.
func workbenchPage(st *State) {
	layout.Stack(4, func() {
		pageHead("工作台", "选择文件或粘贴链接，设置听写与翻译，然后开始处理。", func() {
			button.Outline("从链接导入", func() { st.LinkOpen.Set(true) })
			button.Solid("开始处理", st.StartRun)
		})

		workbenchBanner(st)

		twoPane(
			func() {
				mainColumn(func() {
					inputCard(st)
					settingsCard(st)
					advancedPane(st)
					outputCard(st)
				})
			},
			func() {
				railColumn(func() {
					planCard(st)
					queueWidget(st)
					recentWidget(st)
				})
			},
		)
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

// workbenchBanner greets the user with the state of the setup: how many
// inputs wait, what the run will do and how the queue is doing.
func workbenchBanner(st *State) {
	summary := func() string {
		inputs := len(st.Inputs.Get())
		if inputs == 0 {
			return "把视频、音频或字幕拖到下方，或从链接导入；参数会自动保存。"
		}
		return fmt.Sprintf("已准备 %d 个输入 · %s · 翻译为%s · 输出%s %s",
			inputs,
			labelOf(modes, valueOf(modes, st.Mode.Get())),
			shortLabel(targetLanguages, valueOf(targetLanguages, st.TargetLanguage.Get())),
			labelOf(contents, valueOf(contents, st.OutputContent.Get())),
			labelOf(formats, valueOf(formats, st.SubtitleFormat.Get())),
		)
	}
	stats := func() []dashboard.BannerStat {
		_, running, done, waiting := st.Counts()
		return []dashboard.BannerStat{
			{ID: "inputs", Label: "待处理输入", Value: strconv.Itoa(len(st.Inputs.Get()))},
			{ID: "running", Label: "进行中", Value: strconv.Itoa(running)},
			{ID: "waiting", Label: "等待", Value: strconv.Itoa(waiting)},
			{ID: "done", Label: "已完成", Value: strconv.Itoa(done)},
		}
	}
	dashboard.WelcomeBanner("开始一次新的处理", summary, dashboard.WelcomeBannerOptions{
		Icon:  "languages",
		Stats: stats,
	})
}

func inputCard(st *State) {
	sectionCard("upload", "输入来源", "支持本地音频、视频与字幕文件，也可以粘贴视频链接或 BV 号。", func() {
		files.Dropzone("输入文件", st.Inputs, files.DropzoneOptions{
			Prompt: "把文件拖到这里",
			Detail:  "音频、视频与字幕文件都可以，也可以在下面逐行填写路径或链接",
			One:     "已添加 %d 个文件",
			Many:    "已添加 %d 个文件",
		})
		input.ListField("文件或链接", st.Inputs, input.ListFieldOptions{
			Add:  "添加一行",
			Item: "文件路径或链接",
		})
		layout.Inline(2, func() {
			button.Outline("选择文件…", st.PickInputs)
			button.Outline("从链接导入", func() { st.LinkOpen.Set(true) })
			button.Ghost("清空", func() { st.Inputs.Set(nil) })
		})
	})
}

func settingsCard(st *State) {
	sectionCard("sliders-horizontal", "任务设置", "听写与翻译可以只做其中一步；改动会自动保存。", func() {
		layout.Stack(3, func() {
			labeled("处理方式", "", func() {
				choice.Segments("处理方式", labelsOf(modes), st.Mode)
			})
			fields(460,
				cell("asrLang", func() {
					labeled("听写语言", "音频里说的话是什么语言。", func() {
						choice.Dropdown("听写语言", labelsOf(asrLanguages), st.ASRLanguage)
					})
				}),
				cell("targetLang", func() {
					labeled("翻译为", "译文的目标语言。", func() {
						choice.Dropdown("翻译为", labelsOf(targetLanguages), st.TargetLanguage)
					})
				}),
			)
			fields(460,
				cell("sentence", func() {
					labeled("听写句子长度", "0 表示沿用参数文件里的设置。", func() {
						input.NumberField("听写句子长度", st.SentenceLength, input.NumberFieldOptions{
							Min:  0,
							Max:  200,
							Step: 1,
						})
					})
				}),
				cell("format", func() {
					labeled("字幕格式", "SRT 适合视频，LRC 适合音频。", func() {
						choice.Segments("字幕格式", labelsOf(formats), st.SubtitleFormat)
					})
				}),
			)
			labeled("输出内容", "字幕文件里写原文、译文还是两者都要。", func() {
				choice.Segments("输出内容", labelsOf(contents), st.OutputContent)
			})
			ui.Divider()
			layout.Stack(1, func() {
				choice.ToggleRow("输出到输入文件所在目录", "不勾选时写入下面设置的输出文件夹。", st.UseInputDir)
				choice.ToggleRow("清理中间文件", "处理完成后删除缓存里的音频与临时字幕。", st.CleanIntermediate)
				choice.ToggleRow("处理前先做人声分离", "需要先在模型页选择分离模型。", st.SeparateInRun)
			})
		})
	})
}

func advancedPane(st *State) {
	layout.Pane("高级选项 · 命令模板", st.AdvancedOpen, func() {
		layout.Stack(3, func() {
			typography.Caption("占位符与原版一致，可按需要改写；通常保持默认即可。")
			labeled("听写参数模板", "", func() {
				input.AutoTextArea(st.ASRArgs, input.AutoTextAreaOptions{
					MinLines:    3,
					MaxLines:    10,
					Placeholder: "CrispASR 参数模板",
				})
			})
			labeled("翻译参数模板", "", func() {
				input.AutoTextArea(st.LlamaArgs, input.AutoTextAreaOptions{
					MinLines:    2,
					MaxLines:    8,
					Placeholder: "llama.cpp 参数模板",
				})
			})
		})
	})
}

func outputCard(st *State) {
	sectionCard("folder-open", "输出位置", "", func() {
		layout.Stack(3, func() {
			input.TextField("输出文件夹", st.OutputDir, input.TextFieldOptions{
				Placeholder: "留空则写入程序数据目录下的 output",
				Help:        "处理结果会写到这个文件夹；留空时写入数据目录下的 output。",
			})
			layout.Inline(2, func() {
				button.Outline("更改…", st.PickOutputDir)
				button.Ghost("打开输出文件夹", st.OpenOutputDir)
			})
		})
	})
}

// planCard summarizes what the current settings will do.
func planCard(st *State) {
	railCard("list-checks", "当前方案", func() {
		layout.Stack(3, func() {
			kv("处理方式", func() string { return labelOf(modes, valueOf(modes, st.Mode.Get())) })
			kv("语言", func() string {
				return shortLabel(asrLanguages, valueOf(asrLanguages, st.ASRLanguage.Get())) +
					" → " + shortLabel(targetLanguages, valueOf(targetLanguages, st.TargetLanguage.Get()))
			})
			kv("输出", func() string {
				return labelOf(contents, valueOf(contents, st.OutputContent.Get())) +
					" · " + labelOf(formats, valueOf(formats, st.SubtitleFormat.Get()))
			})
			kv("输出位置", func() string {
				if st.UseInputDir.Get() {
					return "输入文件所在目录"
				}
				if dir := strings.TrimSpace(st.OutputDir.Get()); dir != "" {
					return dir
				}
				return "默认输出目录"
			})
		})
	})
}

func queueWidget(st *State) {
	waiting := func() float64 {
		_, _, _, w := st.Counts()
		return float64(w)
	}
	running := func() float64 {
		_, r, _, _ := st.Counts()
		return float64(r)
	}
	dashboard.Queue(waiting, running, dashboard.QueueOptions{
		Title:   "任务队列",
		Waiting: "等待",
		Running: "运行中",
	})
}

func recentWidget(st *State) {
	dashboard.ActivityFeed(func() []dashboard.Activity {
		entries := st.History.Get()
		out := make([]dashboard.Activity, 0, 6)
		for i := len(entries) - 1; i >= 0 && len(out) < 6; i-- {
			e := entries[i]
			out = append(out, dashboard.Activity{
				ID:    e.ID,
				Text:  e.Title + " · " + stateLabelOf(e.State),
				Time:  e.FinishedAt.Format("01-02 15:04"),
				Icon:  historyIconOf(e.Kind),
			})
		}
		return out
	}, dashboard.ActivityFeedOptions{Title: "最近完成", Empty: "还没有完成的记录"})
}

func historyIconOf(kind string) string {
	switch kind {
	case "separate":
		return "mic"
	case "clip":
		return "scissors"
	case "synth":
		return "captions"
	case "audio":
		return "audio-lines"
	case "summarize":
		return "sparkles"
	default:
		return "list-checks"
	}
}

// kv is a small labelled value of the rail.
func kv(label string, value func() string) ui.Element {
	return ui.Column().BaseStyle(s.Gap(1)).Children(func() {
		typography.Caption(label)
		ui.Text(value).ContentTransition(ui.ContentTransition{}).Style(s.FontWeight(s.Medium))
	})
}

// shortLabel drops the language code from a label ("简体中文 zh-CN").
func shortLabel(list []pick, value string) string {
	label := labelOf(list, value)
	if i := strings.Index(label, " "); i > 0 {
		return label[:i]
	}
	return label
}
