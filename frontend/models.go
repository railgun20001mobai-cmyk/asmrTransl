package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/data"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

// modelsPage sets up speech recognition, translation and separation.
func modelsPage(st *State) {
	layout.PageHeader("模型", layout.PageHeaderOptions{
		Subtitle: func() string { return "模型从模型目录读取，默认指向已安装的 VoiceTransl；在线接口需要地址与密钥。" },
	})

	layout.Section("听写", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				labeled("听写方式", "本地模型不联网；在线接口需要地址与密钥。", func() {
					choice.Segments("听写方式", labelsOf(asrModes), st.ASRMode)
				})
				ui.DynamicOn(st.ASRMode.Get, func(mode string) {
					if valueOf(asrModes, mode) == "online" {
						layout.Stack(3, func() {
							input.TextField("接口地址", st.APIBaseURL, input.TextFieldOptions{
								Placeholder: "https://api.openai.com/v1",
								Help:        "需要兼容 OpenAI 的音频转写接口。",
							})
							input.PasswordField("API Key", st.APIKey, input.PasswordFieldOptions{
								Placeholder: "sk-…",
							})
							input.TextField("听写模型", st.ASRONlineModel, input.TextFieldOptions{
								Placeholder: "whisper-1",
								Help:        "接口需返回带时间轴的分段。",
							})
						})
						return
					}
					layout.Stack(3, func() {
						modelPicker(st, "听写模型", st.ASRModels, st.ASRModel, tools.ASR)
						modelPicker(st, "对齐模型", st.ASRAligners, st.ASRAligner, tools.ASR)
						modelPicker(st, "听写后端", st.ASRBackends, st.ASRBackend, tools.ASR)
						input.AutoTextArea(st.ASRArgs, input.AutoTextAreaOptions{
							MinLines:    3,
							MaxLines:    10,
							Placeholder: "CrispASR 参数模板",
						})
					})
				})
			})
		})
	})

	layout.Section("翻译", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				labeled("翻译方式", "本地模型由程序拉起 llama-server。", func() {
					choice.Segments("翻译方式", labelsOf(translatorModes), st.TranslatorMode)
				})
				ui.DynamicOn(st.TranslatorMode.Get, func(mode string) {
					if valueOf(translatorModes, mode) == "local" {
						layout.Stack(3, func() {
							modelPicker(st, "本地模型", st.LlamaModels, st.LocalModel, tools.Llama)
							labeled("GPU 层数", "0 表示全部放在内存里。", func() {
								input.NumberField("GPU 层数", st.GPULayers, input.NumberFieldOptions{
									Min:  0,
									Max:  200,
									Step: 1,
								})
							})
							input.AutoTextArea(st.LlamaArgs, input.AutoTextAreaOptions{
								MinLines:    2,
								MaxLines:    8,
								Placeholder: "llama.cpp 参数模板",
							})
						})
						return
					}
					layout.Stack(3, func() {
						input.TextField("接口地址", st.APIBaseURL, input.TextFieldOptions{
							Placeholder: "https://api.openai.com/v1",
						})
						input.PasswordField("API Key", st.APIKey, input.PasswordFieldOptions{
							Placeholder: "sk-…",
						})
						input.TextField("模型名称", st.APIModel, input.TextFieldOptions{
							Placeholder: "gpt-4o-mini",
						})
					})
				})
				labeled("每批行数", "一次发给模型的字幕行数。", func() {
					input.NumberField("每批行数", st.BatchSize, input.NumberFieldOptions{
						Min:  1,
						Max:  64,
						Step: 1,
					})
				})
				labeled("温度", "越高译文越自由，越低越稳定。", func() {
					choice.ValueSlider("温度", st.Temperature, 0, 2, choice.ValueSliderOptions{
						Step:   0.1,
						Format: "%.1f",
					})
				})
				input.TextField("代理", st.Proxy, input.TextFieldOptions{
					Placeholder: "http://127.0.0.1:7890",
					Help:        "留空则使用系统代理设置。",
				})
				layout.Inline(2, func() {
					button.LoadingButton("测试翻译", st.Testing, st.TestTranslate)
					button.Ghost("刷新列表", st.RefreshModels)
				})
				ui.Show(func() bool { return st.TestResult.Get() != "" }, func() {
					typography.Caption(st.TestResult)
				})
			})
		})
	})

	layout.Section("人声分离", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				modelPicker(st, "分离模型", st.SeparateModels, st.SeparateModel, tools.Separate)
				input.AutoTextArea(st.SeparateArgs, input.AutoTextAreaOptions{
					MinLines:    2,
					MaxLines:    6,
					Placeholder: "分离程序参数模板",
				})
			})
		})
	})

	layout.Section("外部程序", func() {
		layout.Card(func() {
			layout.Stack(2, func() {
				typography.Caption("程序按“设置里的路径 → 模型目录 → 程序目录 → 系统 PATH”的顺序查找。")
				pairs := ui.NewMemoFunc(func() []data.Pair {
					statuses := st.ToolStatuses.Get()
					out := make([]data.Pair, 0, len(statuses))
					for _, s := range statuses {
						value := s.Path
						if !s.Available {
							value = "未找到"
						}
						out = append(out, data.Pair{Key: s.Label, Value: value})
					}
					return out
				}, nil)
				data.KVTable("外部程序", pairs, data.KVTableOptions{Copy: "复制路径"})
			})
		})
	})

	layout.Section("模型目录", func() {
		layout.Card(func() {
			layout.Stack(2, func() {
				typography.Caption("模型暂时直接读取已安装的 VoiceTransl；换成程序自己的文件夹时，在设置的模型目录里改。")
				dirs := st.svc.ModelDirs()
				pairs := []data.Pair{
					{Key: "crispasr", Value: dirs["crispasr"]},
					{Key: "llama", Value: dirs["llama"]},
					{Key: "separate", Value: dirs["separate"]},
					{Key: "ffmpeg", Value: dirs["ffmpeg"]},
				}
				data.KVTable("模型目录", pairs, data.KVTableOptions{Copy: "复制路径"})
				layout.Inline(2, func() {
					button.TextButton("打开 crispasr", func() { st.OpenModelDir(tools.ASR) })
					button.TextButton("打开 llama", func() { st.OpenModelDir(tools.Llama) })
					button.TextButton("打开 separate", func() { st.OpenModelDir(tools.Separate) })
					button.TextButton("打开 ffmpeg", func() { st.OpenModelDir(tools.FFmpeg) })
				})
			})
		})
	})
}

// modelPicker shows a dropdown of the models found, or how to add them
// when there are none.
func modelPicker(st *State, label string, list *ui.Signal[[]string], selected *ui.Signal[string], kind tools.Kind) {
	ui.Show(func() bool { return len(list.Get()) > 0 }, func() {
		labeled(label, "", func() { choice.Dropdown(label, list, selected) })
	}, func() {
		layout.Stack(2, func() {
			feedback.Notice("cpu", "未找到"+label, "把模型文件放到 "+st.svc.ModelDir(kind)+" 后点“刷新列表”。")
			button.Ghost("打开模型文件夹", func() { st.OpenModelDir(kind) })
		})
	})
}
