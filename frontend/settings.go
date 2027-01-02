package frontend

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var settingsTabs = []struct {
	label string
	icon  *ui.SVG
}{
	{"通用", icSliders},
	{"外观", icAppearance},
	{"存储", icStorage},
	{"翻译", icKey},
	{"高级", icBolt},
}

var accentChoices = []struct {
	hex  string
	name string
}{
	{"#007aff", "蓝色"},
	{"#5856d6", "靛蓝"},
	{"#af52de", "紫色"},
	{"#ff375f", "粉色"},
	{"#30b0c7", "青色"},
	{"#8e8e93", "石墨"},
}

func settingGroup(title string) ui.Element {
	return ui.Box().Style(s.Padding(13, 15, 7, 15), s.Direction(s.Vertical)).Children(func() {
		txt(title, s.FontSize(10), s.FontWeight(s.Semibold), s.LetterSpacing(0.4), s.TextColor(colLabel3))
	})
}

func settingRow(title, desc string, control func(), first bool) ui.Element {
	row := ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(24),
		s.Padding(11, 15), s.MinHeight(48), s.Width(s.Fill),
	)
	if !first {
		row.Style(s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep))
	}
	row.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			txt(title, s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(colLabel))
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(9.5), s.LineHeight(1.5), s.TextColor(colLabel3), s.MaxWidth(440))
			}
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.End), s.Gap(7), s.Shrink(0)).Children(control)
	})
	return row
}

func selectInSetting(sel *ui.Signal[string], label string, choices func() []choice, width float32) ui.Element {
	attrs := []s.Attr{s.Height(27), s.FontSize(10.5), s.Radius(7), s.MinWidth(128)}
	if width > 0 {
		attrs = append(attrs, s.Width(width))
	}
	return selectView(sel, label, choices, attrs...)
}

func settingsPage(a *App) {
	pageHeader("设置", "外观、存储与默认行为。修改会自动保存。", func() {
		ghostBtn("重置外观", nil, a.resetAppearance)
	})

	// Section tabs sit under the header as a segmented strip, the same
	// shape the tools page uses, so every page keeps a single column.
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Margin(0, 0, 14, 0), s.Wrap(true)).Children(func() {
		parts := ui.SegmentedBase(a.SettingsTab)
		parts.Group.Label("设置分类").Style(
			s.Direction(s.Horizontal), s.Background(colFill), s.Radius(8), s.Padding(2), s.Gap(2),
		)
		parts.Group.Children(func() {
			for i, t := range settingsTabs {
				idx := i
				t := t
				el := parts.Segment()
				el.Label(t.label)
				el.Style(
					s.Height(26), s.Padding(0, 12), s.Radius(6), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
					s.Gap(5), s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(colLabel2), s.Cursor(s.CursorPointer),
					ui.Animate(&ui.Transition{Animation: animFast}),
					s.Hover(s.TextColor(colLabel)),
					s.Checked(s.Background(colRaise), s.TextColor(colLabel), s.FontWeight(s.Semibold),
						s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.12)})),
				)
				el.Children(func() {
					ui.Icon(t.icon).Style(
						s.Width(12), s.Height(12),
						s.Opacity(func() float32 {
							if a.SettingsTab.Get() == idx {
								return 1
							}
							return 0.8
						}),
					)
					ui.Text(t.label)
				})
			}
		})
		ui.Spacer()
		ui.Box().Style(s.Height(18), s.Padding(0, 7), s.Radius(9), s.Background(colFill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			txt("自动保存", s.FontSize(10), s.TextColor(colLabel3))
		})
	})

	panel := panelBox(s.Width(s.Fill), s.Overflow(s.Clip))
	panel.Children(func() {
		// 0. General
		ui.Show(func() bool { return a.SettingsTab.Get() == 0 }, func() {
			settingGroup("任务")
			settingRow("配置自动保存", "任务设置、模型选择与词典会自动保存到程序数据目录（程序旁的 data/）里的 webui.json 与 dict/。", func() {
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Icon(icCheck).Style(s.Width(11), s.Height(11), s.TextColor(colGreen))
					txt("已启用", s.FontSize(9.5), s.TextColor(colLabel3))
				})
			}, true)
			settingRow("完成后关机", "仅在全部任务成功时执行；失败或取消不会关机。", func() {
				switchView(a.AutoShutdown, "完成后关机")
			}, false)
			settingRow("详细日志", "记录子进程原始输出，排查问题时使用；日志量会明显增加。", func() {
				switchView(a.Verbose, "详细日志")
			}, false)
			noteBox(icLock, "API Key 保存在程序数据目录的 webui.json 中，不会上传；分享设置文件时请留意。")
		})

		// 1. Appearance
		ui.Show(func() bool { return a.SettingsTab.Get() == 1 }, func() {
			settingGroup("外观")
			settingRow("主题", "跟随系统时，会响应 Windows 的浅色与深色设置。", func() {
				segmentedString(a.ThemeMode, "主题", []string{"auto", "light", "dark"}, []string{"跟随系统", "浅色", "深色"}, false)
			}, true)
			settingRow("强调色", "用于按钮、选中项与进度。", func() {
				ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
					for _, c := range accentChoices {
						c := c
						b := ui.ButtonBase().Label(c.name).OnClick(func() { a.setAccent(c.hex) })
						b.Style(
							s.Width(22), s.Height(22), s.Radius(11), s.Align(s.Center), s.Justify(s.Center),
							s.Cursor(s.CursorPointer),
							ui.Animate(&ui.Transition{Animation: animFast}),
							s.BorderWidth(1.5),
							s.BorderColor(func() s.Color {
								if strings.EqualFold(a.Accent.Get(), c.hex) {
									return s.Hex(c.hex)
								}
								return s.Transparent
							}),
							s.Hover(s.Scale(1.12)),
						)
						b.Children(func() {
							ui.Box().Style(s.Width(14), s.Height(14), s.Radius(7), s.Background(s.Hex(c.hex)),
								s.Shadow(s.BoxShadow{Blur: 0, Spread: 0, Color: s.RGBA(0, 0, 0, 0.16), Inset: true}))
						})
					}
				})
			}, false)
			settingRow("减少透明度", "关闭侧边栏与工具栏的毛玻璃效果，提升文字可读性。", func() {
				switchView(a.ReduceTransparency, "减少透明度")
			}, false)
			settingRow("界面语言", "界面仅提供简体中文；后台任务日志与界面语言一致。", func() {
				pathField(func() string { return "简体中文" }, s.MaxWidth(200), s.Font(fontUI), s.FontSize(10.5))
			}, false)
		})

		// 2. Storage
		ui.Show(func() bool { return a.SettingsTab.Get() == 2 }, func() {
			settingGroup("位置")
			settingRow("输出目录", "字幕与视频默认输出到这里；勾选「使用输入目录」时会改到源文件旁边。", func() {
				pathField(func() string { return outputTargetLabel(a) }, s.Width(230), s.MaxWidth(230))
				smallSecondary("更改", a.changeOutputDir)
				smallGhost("打开", func() { a.openPath("output") })
			}, true)
			settingRow("程序数据目录", "配置、词典、日志与缓存都放在这里（程序文件夹下的 data/）。", func() {
				pathField(func() string { return orDash(a.Paths.Get()["data"], "—") }, s.Width(230), s.MaxWidth(230))
				smallSecondary("打开", func() { a.openPath("data") })
			}, false)
			settingRow("模型根目录", "ffmpeg、crispasr、llama、separate 所在目录；默认指向已安装的 VoiceTransl，可在配置文件中修改。", func() {
				pathField(func() string { return orDash(a.Paths.Get()["models"], "—") }, s.Width(230), s.MaxWidth(230))
				smallSecondary("打开", func() { a.openPath("models") })
			}, false)
			settingRow("模型目录", "crispasr/ 放听写与对齐模型，llama/ 放本地翻译模型，separate/ 放 UVR 模型。", func() {
				smallSecondary("听写", func() { a.openPath("crispasr") })
				smallSecondary("翻译", func() { a.openPath("llama") })
				smallSecondary("分离", func() { a.openPath("separate") })
			}, false)
			settingGroup("维护")
			settingRow("缓存与中间文件", "删除程序数据目录 data/cache 下的切片与临时文件，不影响已输出的字幕。", func() {
				smallSecondary("清理…", a.clearCache)
			}, true)
			settingRow("运行日志", "命令输出会同时写入 logs/webui.log，便于排查失败原因。", func() {
				smallSecondary("打开日志", func() { a.openPath("log") })
			}, false)
			noteBox(icStorage, "配置、词典与日志保存在程序文件夹的 data/，产出默认写入同级的 output/；模型与外部程序可指向任意目录，移动或覆盖程序都不会丢失设置。")
		})

		// 3. Translation
		ui.Show(func() bool { return a.SettingsTab.Get() == 3 }, func() {
			settingGroup("方式")
			settingRow("翻译方式", "未选中的一组会停用，任务只使用当前方式。", func() {
				segmentedString(a.TranslatorMode, "翻译方式", []string{"local", "online"}, []string{"本地模型", "在线接口"}, false)
			}, true)

			local := func() bool { return a.TranslatorMode.Get() == "local" }
			onlineBlock := ui.Column().Style(s.Direction(s.Vertical), s.When(local, s.Opacity(0.42))).IgnoreInput(local)
			onlineBlock.Children(func() {
				settingGroup("在线接口")
				settingRow("接口类型", "内置常用服务商，也可以用 custom 填写任意 OpenAI 兼容地址。", func() {
					selectInSetting(a.OnlineTranslator, "接口类型", func() []choice { return choicesOf(a.Opts.Get().OnlineTranslators) }, 0)
				}, true)
				settingRow("API 地址", "custom 模式必填；内置服务商留空时使用默认地址。", func() {
					textInputReactive(a.APIAddress, "API 地址", func() string {
						addr, _ := onlineExampleFor(a.OnlineTranslator.Get())
						return addr
					}, s.Width(220), s.FontSize(11))
				}, false)
				settingRow("默认模型", "用于在线翻译与字幕总结。", func() {
					textInputReactive(a.APIModel, "默认模型", func() string {
						_, model := onlineExampleFor(a.OnlineTranslator.Get())
						return model
					}, s.Width(220), s.FontSize(11))
				}, false)
				settingRow("代理地址", "访问在线接口与下载视频时使用；留空为直连。", func() {
					textInput(a.Proxy, "代理地址", "http://127.0.0.1:7890", s.Width(220), s.FontSize(11))
				}, false)
				settingRow("API Key", "保存在程序数据目录的 webui.json；界面默认隐藏。", func() {
					key := ui.Row().Style(
						s.Height(29), s.Padding(0, 8), s.Radius(7), s.Background(colCard2),
						s.BorderWidth(0.5), s.BorderColor(colSepStrong), s.Direction(s.Horizontal), s.Align(s.Center),
						s.Gap(6), s.MinWidth(220), s.FocusWithin(s.BorderColor(s.Palette.Accent)),
					)
					key.Children(func() {
						in := ui.TextInput(a.APIKey)
						in.Label("API Key")
						in.Placeholder("sk-...")
						in.Password(func() bool { return !a.RevealKey.Get() })
						in.Style(s.Grow(1), s.MinWidth(0), s.Height(27), s.Padding(0), s.BorderWidth(0),
							s.Background(s.Transparent), s.FontSize(10.5), s.TextColor(colLabel))
						iconBtn(icEye, "显示或隐藏 API Key", func() {
							a.RevealKey.Update(func(v bool) bool { return !v })
						}, 22)
					})
					smallSecondary("测试连接", func() { a.testModel("online", "在线接口") })
				}, false)
			})

			localBlock := ui.Column().Style(s.Direction(s.Vertical), s.When(func() bool { return !local() }, s.Opacity(0.42))).IgnoreInput(func() bool { return !local() })
			localBlock.Children(func() {
				settingGroup("本地翻译")
				settingRow("翻译器", "Sakura 适合日语；PLaMo 为专用翻译模型；llamacpp 可接通用 GGUF 模型。", func() {
					selectInSetting(a.LocalTranslator, "翻译器", func() []choice { return choicesOf(a.Opts.Get().LocalTranslators) }, 0)
				}, true)
				settingRow("本地模型", "从 llama/ 文件夹读取 .gguf 文件。", func() {
					selectInSetting(a.SakuraFile, "本地模型", func() []choice { return choicesOf(a.Opts.Get().SakuraModels) }, 0)
					smallSecondary("测试", func() { a.testModel("local", "本地翻译") })
				}, false)
				settingRow("GPU 层数", "100 表示全部卸载到 GPU；显存不足时调低。", func() {
					textInput(a.SakuraMode, "GPU 层数", "100", s.Width(96), s.FontSize(11))
				}, false)
				settingRow("模型目录", "放入 .gguf 后点「刷新列表」。", func() {
					smallSecondary("打开 llama/", func() { a.openPath("llama") })
					smallGhost("刷新列表", a.refreshModels)
				}, false)
			})
		})

		// 4. Advanced
		ui.Show(func() bool { return a.SettingsTab.Get() == 4 }, func() {
			settingGroup("性能")
			settingRow("并发翻译", "0 为串行；在线接口建议 2–4，本地模型建议 1。", func() {
				stepperView(a.Concurrency, 0, 20, 1, "并发翻译")
			}, true)
			settingRow("分段处理长音频", "按设定时长切分，降低显存峰值。", func() {
				switchView(a.Segment, "分段处理长音频")
				stepperView(a.SegmentMinutes, 1, 20, 1, "分段时长")
			}, false)
			settingRow("字幕字体", "用于硬字幕合成；软字幕保留字体名称。", func() {
				selectInSetting(a.Font, "字幕字体", func() []choice { return choicesOf(a.Opts.Get().Fonts) }, 0)
			}, false)
			settingGroup("模型行为")
			settingRow("听写后端", "必须与 crispasr/ 中的听写模型兼容。", func() {
				selectInSetting(a.Backend, "听写后端", func() []choice { return choicesOf(a.Opts.Get().Backends) }, 0)
			}, true)
			settingRow("启用思考链", "仅对支持的翻译模型生效；会明显增加耗时与显存占用。", func() {
				switchView(a.Thinking, "启用思考链")
			}, false)
			settingGroup("启动参数")
			ui.Column().Style(s.Direction(s.Vertical), s.Padding(11, 15, 12, 15), s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep)).Children(func() {
				txt("CrispASR 追加参数", s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(colLabel))
				txt("会传给 crispasr 子进程，留空使用默认值。", s.FontSize(9.5), s.LineHeight(1.5), s.TextColor(colLabel3), s.Margin(2, 0, 6, 0))
				textArea(a.ASRParams, "CrispASR 追加参数", "", s.MinHeight(72), s.MaxHeight(140), s.Font(fontMono), s.FontSize(10.5))
			})
			ui.Column().Style(s.Direction(s.Vertical), s.Padding(11, 15, 12, 15), s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep)).Children(func() {
				txt("llama.cpp 追加参数", s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(colLabel))
				txt("会传给 llama-server，留空使用默认值。", s.FontSize(9.5), s.LineHeight(1.5), s.TextColor(colLabel3), s.Margin(2, 0, 6, 0))
				textArea(a.LlamaParams, "llama.cpp 追加参数", "", s.MinHeight(64), s.MaxHeight(120), s.Font(fontMono), s.FontSize(10.5))
			})
			noteBox(icBolt, "这些设置只影响下一次任务；正在运行的任务会继续使用启动时的配置。")
		})
	})
}
