package frontend

import (
	"path/filepath"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/dashboard"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

// modelsPage sets up speech recognition, translation and separation.
func modelsPage(st *State) {
	layout.Stack(4, func() {
		pageHead("模型", "模型从模型目录读取，默认指向已安装的 VoiceTransl；在线接口需要地址与密钥。", func() {
			button.Ghost("刷新列表", st.RefreshModels)
		})

		twoPane(
			func() {
				mainColumn(func() {
					asrCard(st)
					translateCard(st)
					separateCard(st)
				})
			},
			func() {
				railColumn(func() {
					toolsStatusWidget(st)
					modelDirCard(st)
				})
			},
		)
	})
}

func asrCard(st *State) {
	sectionCard("mic", "听写", "本地模型由 CrispASR 运行，不联网；在线接口需要兼容 OpenAI 的转写地址与密钥。", func() {
		layout.Stack(3, func() {
			labeled("听写方式", "", func() {
				choice.Segments("听写方式", labelsOf(asrModes), st.ASRMode)
			})
			ui.DynamicOn(st.ASRMode.Get, func(mode string) {
				if valueOf(asrModes, mode) == "online" {
					layout.Stack(3, func() {
						fields(460,
							cell("endpoint", func() {
								input.TextField("接口地址", st.APIBaseURL, input.TextFieldOptions{
									Placeholder: "https://api.openai.com/v1",
									Help:        "需要兼容 OpenAI 的音频转写接口。",
								})
							}),
							cell("key", func() {
								input.PasswordField("API Key", st.APIKey, input.PasswordFieldOptions{
									Placeholder: "sk-…",
								})
							}),
						)
						input.TextField("听写模型", st.ASRONlineModel, input.TextFieldOptions{
							Placeholder: "whisper-1",
							Help:        "接口需返回带时间轴的分段。",
						})
					})
					return
				}
				layout.Stack(3, func() {
					fields(460,
						cell("asrModel", func() {
							modelPicker(st, "听写模型", st.ASRModels, st.ASRModel, tools.ASR)
						}),
						cell("aligner", func() {
							modelPicker(st, "对齐模型", st.ASRAligners, st.ASRAligner, tools.ASR)
						}),
					)
					modelPicker(st, "听写后端", st.ASRBackends, st.ASRBackend, tools.ASR)
					labeled("听写参数模板", "占位符与原版一致，通常保持默认即可。", func() {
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
}

func translateCard(st *State) {
	sectionCard("languages", "翻译", "本地模型由程序拉起 llama-server；在线接口兼容 OpenAI。", func() {
		layout.Stack(3, func() {
			labeled("翻译方式", "", func() {
				choice.Segments("翻译方式", labelsOf(translatorModes), st.TranslatorMode)
			})
			ui.DynamicOn(st.TranslatorMode.Get, func(mode string) {
				if valueOf(translatorModes, mode) == "local" {
					layout.Stack(3, func() {
						fields(460,
							cell("localModel", func() {
								modelPicker(st, "本地模型", st.LlamaModels, st.LocalModel, tools.Llama)
							}),
							cell("gpu", func() {
								labeled("GPU 层数", "0 表示全部放在内存里。", func() {
									input.NumberField("GPU 层数", st.GPULayers, input.NumberFieldOptions{
										Min:  0,
										Max:  200,
										Step: 1,
									})
								})
							}),
						)
						labeled("翻译参数模板", "", func() {
							input.AutoTextArea(st.LlamaArgs, input.AutoTextAreaOptions{
								MinLines:    2,
								MaxLines:    8,
								Placeholder: "llama.cpp 参数模板",
							})
						})
					})
					return
				}
				layout.Stack(3, func() {
					fields(460,
						cell("endpoint", func() {
							input.TextField("接口地址", st.APIBaseURL, input.TextFieldOptions{
								Placeholder: "https://api.openai.com/v1",
							})
						}),
						cell("model", func() {
							input.TextField("模型名称", st.APIModel, input.TextFieldOptions{
								Placeholder: "gpt-4o-mini",
							})
						}),
					)
					input.PasswordField("API Key", st.APIKey, input.PasswordFieldOptions{
						Placeholder: "sk-…",
					})
				})
			})
			fields(460,
				cell("batch", func() {
					labeled("每批行数", "一次发给模型的字幕行数。", func() {
						input.NumberField("每批行数", st.BatchSize, input.NumberFieldOptions{
							Min:  1,
							Max:  64,
							Step: 1,
						})
					})
				}),
				cell("temp", func() {
					labeled("温度", "越高译文越自由，越低越稳定。", func() {
						choice.ValueSlider("温度", st.Temperature, 0, 2, choice.ValueSliderOptions{
							Step:   0.1,
							Format: "%.1f",
						})
					})
				}),
			)
			labeled("代理", "留空则使用系统代理设置。", func() {
				input.TextField("代理", st.Proxy, input.TextFieldOptions{
					Placeholder: "http://127.0.0.1:7890",
				})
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
}

func separateCard(st *State) {
	sectionCard("audio-lines", "人声分离", "处理前分离人声时使用这里的模型与参数。", func() {
		layout.Stack(3, func() {
			modelPicker(st, "分离模型", st.SeparateModels, st.SeparateModel, tools.Separate)
			labeled("分离参数模板", "", func() {
				input.AutoTextArea(st.SeparateArgs, input.AutoTextAreaOptions{
					MinLines:    2,
					MaxLines:    6,
					Placeholder: "分离程序参数模板",
				})
			})
		})
	})
}

// toolsStatusWidget shows whether each external program was found.
func toolsStatusWidget(st *State) {
	services := func() []dashboard.Service {
		statuses := st.ToolStatuses.Get()
		out := make([]dashboard.Service, 0, len(statuses))
		for _, s := range statuses {
			status := dashboard.Down
			detail := ""
			if s.Available {
				status = dashboard.Up
				detail = filepath.Base(s.Path)
			}
			out = append(out, dashboard.Service{ID: string(s.Kind), Name: s.Label, Detail: detail, Status: status})
		}
		return out
	}
	ui.Show(func() bool { return len(services()) > 0 }, func() {
		dashboard.StatusGrid(services, dashboard.StatusGridOptions{
			Title:  "外部程序",
			AllUp:  "全部就绪",
			Issue:  "%d 项未找到",
			Issues: "%d 项未找到",
			States: [3]string{"可用", "降级", "未找到"},
		})
	}, func() {
		railCard("server", "外部程序", func() {
			typography.Caption("正在检查外部程序…")
		})
	})
}

func modelDirCard(st *State) {
	railCard("folder-open", "模型目录", func() {
		layout.Stack(3, func() {
			typography.Caption("模型暂时直接读取已安装的 VoiceTransl；换成自己的文件夹时在设置的模型目录里改。")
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
}

func dirRow(st *State, label, path string, kind tools.Kind) {
	ui.Column().BaseStyle(s.Gap(1)).Children(func() {
		layout.Inline(2, func() {
			typography.Title(label)
			button.TextButton("打开", func() { st.OpenModelDir(kind) })
		})
		typography.Truncate(path)
	})
}

// modelPicker shows a dropdown of the models found, or how to add them
// when there are none.
func modelPicker(st *State, label string, list *ui.Signal[[]string], selected *ui.Signal[string], kind tools.Kind) {
	ui.Show(func() bool { return len(list.Get()) > 0 }, func() {
		labeled(label, "", func() { choice.Dropdown(label, list, selected) })
	}, func() {
		layout.Stack(1, func() {
			typography.Caption("未找到" + label + "：把模型文件放到模型目录后点“刷新列表”。")
			button.TextButton("打开模型文件夹", func() { st.OpenModelDir(kind) })
		})
	})
}
