package frontend

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type kvDef struct {
	label string
	value func() string
}

func kvLine(label string, value func() string) ui.Element {
	return ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12),
		s.MinHeight(21.5), s.Width(s.Fill),
	).Children(func() {
		txt(label, s.FontSize(10.5), s.TextColor(colLabel3), s.NoWrap(true))
		ui.Text(value).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(colLabel2), s.Grow(1), s.MinWidth(0), s.TextAlign(s.End), s.SingleLine(true))
	})
}

func modelCard(icon *ui.SVG, tone string, title, sub string, ok func() bool, badgeText func() string, lines []kvDef, foot func()) ui.Element {
	var icoBg, icoFg s.Color
	switch tone {
	case "green":
		icoBg, icoFg = colGreenSoft, colGreen
	case "purple":
		icoBg, icoFg = colPurple.Alpha(0.12), colPurple
	case "orange":
		icoBg, icoFg = colOrange.Alpha(0.13), colOrange
	default:
		icoBg, icoFg = accentSoft(), s.Palette.Accent
	}
	card := ui.Column().Style(
		cardStyle, s.Padding(15), s.Grow(1), s.Basis(0), s.MinWidth(0),
		ui.Animate(&ui.Transition{Animation: animSmooth, Pose: true, Shadow: true}),
		s.Hover(s.Y(-1), s.Shadow(
			s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(20, 32, 52, 0.05)},
			s.BoxShadow{Y: 14, Blur: 34, Color: s.RGBA(20, 32, 52, 0.07)},
		)),
	)
	card.Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(11)).Children(func() {
			ui.Box().Style(
				s.Width(36), s.Height(36), s.Radius(10), s.Background(icoBg), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(icon).Style(s.Width(18), s.Height(18), s.TextColor(icoFg))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				txt(title, s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(colLabel), s.NoWrap(true))
				txt(sub, s.FontSize(10), s.TextColor(colLabel3), s.SingleLine(true))
			})
			statusBadge(ok, badgeText)
		})
		ui.Column().Style(
			s.Margin(12, 0, 0, 0), s.Padding(11, 0, 0, 0), s.Direction(s.Vertical), s.Gap(0),
			s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep),
		).Children(func() {
			for _, ln := range lines {
				kvLine(ln.label, ln.value)
			}
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Margin(12, 0, 0, 0)).Children(func() {
			foot()
		})
	})
	return card
}

func modelsPage(a *App) {
	pageHeader("模型", "听写、对齐与翻译都在本机完成，也可以接入在线接口。", func() {
		ghostBtn("刷新列表", icRefresh, a.refreshModels)
		ghostBtn("打开模型目录", icFolder, func() { a.openPath("models") })
	})

	models := func() Readiness { return a.readiness() }

	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(13), s.Width(s.Fill)).Children(func() {
		modelCard(icWave, "blue", "听写模型", "CrispASR · GGUF",
			func() bool { return models().ASRReady },
			func() string {
				if models().ASRReady {
					return "就绪"
				}
				return "缺失"
			},
			[]kvDef{
				{"当前文件", func() string { return orDash(models().ASRModel, "未找到模型") }},
				{"听写后端", func() string { return orDash(a.Backend.Get(), "—") }},
				{"目录", func() string { return "crispasr/" }},
			},
			func() {
				smallSecondary("测试听写", func() { a.testModel("asr", "听写") })
				ui.Spacer()
				textBtn("打开模型文件夹", func() { a.openPath("crispasr") })
			})
		modelCard(icChart, "green", "强制对齐", "Qwen3 Forced Aligner",
			func() bool { return models().AlignerReady },
			func() string {
				if models().AlignerReady {
					return "就绪"
				}
				return "缺失"
			},
			[]kvDef{
				{"当前文件", func() string { return orDash(models().Aligner, "未找到模型") }},
				{"用途", func() string { return "生成逐字时间轴" }},
				{"目录", func() string { return "crispasr/" }},
			},
			func() {
				smallSecondary("打开模型文件夹", func() { a.openPath("crispasr") })
				ui.Spacer()
				textBtn("选择模型", func() {
					a.openPath("crispasr")
					a.toast("把对齐模型放入 crispasr/ 后点「刷新列表」")
				})
			})
	})

	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(13), s.Width(s.Fill), s.Margin(13, 0, 0, 0)).Children(func() {
		modelCard(icLanguage, "purple", "翻译模型", "本地或在线接口",
			func() bool { return models().MTReady },
			func() string { return models().MTBadge },
			[]kvDef{
				{"当前模式", func() string {
					if models().Local {
						return "本地模型"
					}
					return "在线接口"
				}},
				{"当前模型", func() string {
					r := models()
					if r.Local {
						return orDash(r.LocalMt, "未找到模型")
					}
					return orDash(r.APIModel, "—")
				}},
				{"接口", func() string {
					r := models()
					if r.Local {
						return "llama.cpp · 本机"
					}
					return orDash(a.APIAddress.Get(), orDash(a.OnlineTranslator.Get(), "—"))
				}},
			},
			func() {
				smallSecondary("测试翻译", func() {
					if models().Local {
						a.testModel("local", "本地翻译")
					} else {
						a.testModel("online", "在线接口")
					}
				})
				ui.Spacer()
				textBtn("连接设置", func() {
					a.Page.Set("settings")
					a.SettingsTab.Set(3)
				})
			})
		modelCard(icSliders, "orange", "人声分离", "MDX-Net · UVR",
			func() bool { return strings.TrimSpace(a.UVRModel.Get()) != "" },
			func() string {
				if strings.TrimSpace(a.UVRModel.Get()) != "" {
					return "就绪"
				}
				return "缺失"
			},
			[]kvDef{
				{"当前文件", func() string { return orDash(a.UVRModel.Get(), "未找到模型") }},
				{"用途", func() string { return "提取人声 / 伴奏" }},
				{"目录", func() string { return "separate/" }},
			},
			func() {
				smallSecondary("打开模型文件夹", func() { a.openPath("separate") })
				ui.Spacer()
				textBtn("刷新列表", a.refreshModels)
			})
	})

	// VRAM-based suggestions (links only; the app never downloads models).
	vramPanel := panelBox(s.Margin(14, 0, 0, 0))
	vramPanel.Children(func() {
		panelHead("显存建议", func() {
			ui.Text(func() string {
				g := a.Runtime.Get().GPU
				if !g.OK {
					return "未检测到 NVIDIA 显卡"
				}
				return fmt.Sprintf("%s · %d MB", g.Name, g.TotalMB)
			}).Style(s.FontSize(9.5), s.TextColor(colLabel3), s.SingleLine(true), s.MaxWidth(360), s.TextAlign(s.End))
		})
		ui.Column().Style(s.Direction(s.Vertical), s.Padding(13, 15, 14, 15)).Children(func() {
			ui.Text(func() string {
				g := a.Runtime.Get().GPU
				if !g.OK {
					return "未检测到 NVIDIA 显卡（nvidia-smi 不可用），无法根据显存给出组合建议；仍可使用在线接口或手动放置本地模型。"
				}
				if g.TotalMB < 7000 {
					return fmt.Sprintf("检测到 %s，总显存 %d MB（约 %.1f GB）。显存低于 7 GB，难以在本地运行 7B 翻译模型；建议使用在线接口，或自行选择更轻量的模型。", g.Name, g.TotalMB, float64(g.TotalMB)/1024)
				}
				if g.TotalMB < 11000 {
					return fmt.Sprintf("检测到 %s，总显存 %d MB（约 %.1f GB），当前空闲 %d MB。14B 模型需要约 11 GB 以上，这里给出可放下的 7B 量化组合；点击链接在浏览器打开下载，程序不会自动下载，下载后放入对应目录并点「刷新列表」。建议保持串行翻译，程序会在听写前自动释放常驻翻译模型。", g.Name, g.TotalMB, float64(g.TotalMB)/1024, g.FreeMB)
				}
				return fmt.Sprintf("检测到 %s，总显存 %d MB（约 %.1f GB），当前空闲 %d MB。以下组合按整卡显存给出建议；点击链接在浏览器打开下载，程序不会自动下载，下载后放入对应目录并点「刷新列表」。", g.Name, g.TotalMB, float64(g.TotalMB)/1024, g.FreeMB)
			}).Style(s.FontSize(10.5), s.LineHeight(1.55), s.TextColor(colLabel2))
			ui.Show(func() bool {
				g := a.Runtime.Get().GPU
				return g.OK && g.TotalMB >= 7000
			}, func() {
				ui.Column().Style(s.Direction(s.Vertical), s.Margin(8, 0, 0, 0)).Children(func() {
					// The GPU total does not change while the window is
					// open, so the row list is built once; presence badges
					// stay reactive through their own bindings.
					for _, rec := range a.Runtime.Peek().Recommendations {
						rec := rec
						ui.Row().Style(
							s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.MinHeight(30),
							s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep), s.Padding(4, 0, 0, 0),
						).Children(func() {
							ui.Text(rec.Role).Style(s.Width(56), s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(colLabel2), s.NoWrap(true))
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
								ui.Text(rec.File).Style(s.FontSize(10.5), s.Font(fontMono), s.TextColor(colLabel), s.SingleLine(true))
								ui.Text(rec.Folder+" · "+rec.Size).Style(s.FontSize(9), s.TextColor(colLabel3), s.SingleLine(true))
							})
							// Fixed-width slots keep the badges and the download
							// links in straight columns; both start at the left
							// of their slot instead of drifting with the
							// button widths.
							ui.Box().Style(s.Width(62), s.Shrink(0), s.Direction(s.Horizontal), s.Align(s.Center)).Children(func() {
								statusBadge(func() bool {
									for _, item := range a.Runtime.Get().Recommendations {
										if item.File == rec.File {
											return item.Present
										}
									}
									return rec.Present
								}, func() string {
									for _, item := range a.Runtime.Get().Recommendations {
										if item.File == rec.File && item.Present {
											return "已就绪"
										}
									}
									return "未找到"
								})
							})
							ui.Row().Style(
								s.Width(172), s.Shrink(0), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Gap(8),
							).Children(func() {
								if rec.URL != "" {
									textBtn(downloadLabel(rec.URL), func() { a.openExternal(rec.URL) })
								}
								if rec.BackupURL != "" {
									textBtn(downloadLabel(rec.BackupURL), func() { a.openExternal(rec.BackupURL) })
								}
							})
						})
					}
				})
			})
		})
	})

	// Backend and command rows.
	lower := panelBox(s.Margin(14, 0, 0, 0))
	lower.Children(func() {
		settingRow("听写后端", "必须与听写模型兼容；切换后模型会重新加载。", func() {
			selectView(a.Backend, "听写后端", func() []choice {
				return choicesOf(a.Opts.Get().Backends)
			}, s.Width(220))
		}, true)
		settingRow("命令参数", "追加到 CrispASR 与 llama.cpp 的启动参数，留空则使用默认值。", func() {
			smallSecondary("编辑…", func() {
				a.CommandASR.Set(a.ASRParams.Peek())
				a.CommandLlama.Set(a.LlamaParams.Peek())
				a.CommandOpen.Set(true)
			})
		}, false)
	})

	// Runtime summary.
	rt := func() Runtime { return a.Runtime.Get() }
	ui.Row().Style(
		s.Direction(s.Horizontal), s.Gap(1), s.Background(colSep), s.BorderWidth(0.5), s.BorderColor(colSep),
		s.Radius(12), s.Overflow(s.Clip), s.Margin(14, 0, 0, 0), s.Width(s.Fill),
	).Children(func() {
		hwCell("CrispASR 运行时", func() string {
			if rt().CrispASRExe {
				return "已安装"
			}
			return "缺失"
		}, "crispasr/crispasr.exe")
		hwCell("llama.cpp 运行时", func() string {
			if rt().LlamaExe {
				return "已安装"
			}
			return "缺失"
		}, "llama/llama-server.exe")
		hwCell("模型文件", func() string {
			r := rt()
			total := r.ASRModelCount + r.AlignerCount + r.UVRModelCount + r.SakuraModelCnt
			if total == 0 {
				return "未找到模型"
			}
			return fmt.Sprintf("%d 个模型文件", total)
		}, "听写 + 对齐 + 翻译")
	})

	commandDialog(a)
}

func hwCell(label string, value func() string, small string) ui.Element {
	return ui.Column().Style(s.Grow(1), s.Basis(0), s.Background(colCard), s.Padding(13, 15), s.Gap(4)).Children(func() {
		txt(label, s.FontSize(9.5), s.TextColor(colLabel3))
		ui.Text(value).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(colLabel))
		txt(small, s.FontSize(9.5), s.TextColor(colLabel3))
	})
}

func commandDialog(a *App) {
	ui.Dialog(a.CommandOpen, func(panel ui.Element) {
		panel.Label("命令模板").Style(
			s.Width(560), s.Padding(0), s.Radius(14), s.Background(colRaise), s.BorderWidth(0.5), s.BorderColor(colSep),
			s.Overflow(s.Clip), s.Shadow(s.BoxShadow{Y: 20, Blur: 55, Color: s.RGBA(20, 32, 52, 0.20)}),
		)
		ui.Column().Style(s.Direction(s.Vertical)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Padding(13, 15, 4, 15)).Children(func() {
				txt("命令模板", s.FontSize(13), s.FontWeight(s.Semibold), s.Grow(1))
				iconBtn(icX, "关闭", func() { a.CommandOpen.Set(false) }, 24)
			})
			ui.Column().Style(s.Padding(6, 15, 15, 15), s.Direction(s.Vertical)).Children(func() {
				txt("参数会直接传给子进程；不知道用途时请保持默认。CrispASR 支持 $crispasr_executable、$backend、$model_file、$aligner_file、$language、$output_file、$input_file 等占位符。",
					s.FontSize(10.5), s.LineHeight(1.55), s.TextColor(colLabel2), s.Margin(0, 0, 10, 0))
				field("CrispASR 参数", "", func() {
					textArea(a.CommandASR, "CrispASR 参数", "", s.MinHeight(96), s.Font(fontMono), s.FontSize(10.5))
				})
				field("llama.cpp 参数", "", func() {
					textArea(a.CommandLlama, "llama.cpp 参数", "", s.MinHeight(64), s.Font(fontMono), s.FontSize(10.5))
				}).Style(s.Margin(0))
			})
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Justify(s.End), s.Align(s.Center), s.Gap(7),
				s.Padding(11, 15), s.Background(colCard2), s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep),
			).Children(func() {
				secondaryBtn("取消", nil, func() { a.CommandOpen.Set(false) })
				primaryBtn("保存", func() {
					a.ASRParams.Set(a.CommandASR.Peek())
					a.LlamaParams.Set(a.CommandLlama.Peek())
					a.CommandOpen.Set(false)
					a.toast("启动参数已保存")
				}, false, s.Width(s.Auto), s.Padding(0, 14), s.Height(29), s.FontSize(11.5))
			})
		})
	})
}

func orDash(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

// downloadLabel names the button after the page a link opens.
func downloadLabel(url string) string {
	lower := strings.ToLower(url)
	switch {
	case strings.Contains(lower, "modelscope.cn"):
		return "魔搭下载页"
	case strings.Contains(lower, "hf-mirror.com"):
		return "hf-mirror"
	case strings.Contains(lower, "huggingface.co"):
		return "HuggingFace"
	default:
		return "打开下载页"
	}
}
