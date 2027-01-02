package frontend

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func choicesOf(list []Opt) []choice {
	out := make([]choice, 0, len(list))
	for _, o := range list {
		out = append(out, choice{value: o.Value, label: o.Label})
	}
	return out
}

func langChoices(list []Opt) []choice {
	out := make([]choice, 0, len(list))
	for _, o := range list {
		label := o.Label
		if i := strings.Index(label, "("); i > 0 {
			label = strings.TrimSpace(label[:i])
		}
		code := o.Value
		if list2 := strings.TrimPrefix(strings.TrimSuffix(o.Label, ")"), "("); false {
			_ = list2
		}
		if i := strings.LastIndex(o.Label, "("); i >= 0 && strings.HasSuffix(o.Label, ")") {
			code = o.Label[i+1 : len(o.Label)-1]
		}
		out = append(out, choice{value: o.Value, label: label, code: strings.ToUpper(code)})
	}
	return out
}

func workbenchPage(a *App) {
	pageHeader("工作台", "把视频、音频或字幕拖进来，剩下的交给 asmrTransl。", func() {
		secondaryBtn("导入文件", icPlus, func() { a.importQueue("core") })
	})

	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(18), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Direction(s.Vertical), s.Gap(14)).Children(func() {
			dropzone(a)
			queuePanel(a)
		})
		taskInspector(a)
	})
	linkDialog(a)
}

func dropzone(a *App) {
	over := ui.NewSignal(false)
	zone := ui.Column().Style(
		s.MinHeight(148), s.Padding(20, 18), s.Radius(14), s.Background(colCard),
		s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(colSepStrong),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(20, 32, 52, 0.04)}, s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(20, 32, 52, 0.045)}),
		ui.Animate(&ui.Transition{Animation: animFast, Colors: true}),
		s.Enter(s.Opacity(0), s.Y(6)),
		s.Hover(s.BorderColor(s.Palette.Accent.Alpha(0.42))),
		s.Dynamic(func() s.Attr {
			if over.Get() {
				return s.Of(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.06)), s.Y(-1))
			}
			return s.Attr{}
		}),
	)
	zone.Label("选择文件，或粘贴视频链接").OnClick(func() { a.importQueue("core") })
	zone.OnFileDragOver(over.Set)
	zone.OnFileDrop(func(files []string) {
		over.Set(false)
		a.addPaths(files)
	})
	zone.Children(func() {
		ui.Box().Style(
			s.Width(38), s.Height(38), s.Radius(11), s.Background(accentSoft()),
			s.Align(s.Center), s.Justify(s.Center), s.Margin(0, 0, 9, 0),
		).Children(func() {
			ui.Icon(icDown).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
		})
		txt("选择文件，或粘贴视频链接", s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(colLabel))
		txt("MP4、MKV、WAV、MP3、SRT · 支持 YouTube / Bilibili", s.FontSize(10.5), s.TextColor(colLabel3), s.Margin(3, 0, 0, 0))
		ui.Row().Style(s.Gap(7), s.Align(s.Center), s.Margin(11, 0, 0, 0)).Children(func() {
			smallSecondary("选择文件…", func() { a.importQueue("core") })
			link := ghostBtn("从链接导入", icLink, func() {
				a.LinkDraft.Set("")
				a.LinkOpen.Set(true)
			})
			link.Style(s.Height(25), s.Padding(0, 9), s.FontSize(10.5), s.Radius(6), s.Gap(5))
		})
	})
}

func linkDialog(a *App) {
	ui.Dialog(a.LinkOpen, func(panel ui.Element) {
		panel.Label("从链接导入").Style(
			s.Width(420), s.Padding(0), s.Radius(14), s.Background(colRaise), s.BorderWidth(0.5), s.BorderColor(colSep),
			s.Overflow(s.Clip), s.Shadow(s.BoxShadow{Y: 20, Blur: 55, Color: s.RGBA(20, 32, 52, 0.20)}),
		)
		ui.Column().Style(s.Direction(s.Vertical)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Padding(13, 15, 4, 15)).Children(func() {
				txt("从链接导入", s.FontSize(13), s.FontWeight(s.Semibold), s.Grow(1))
				iconBtn(icX, "关闭", func() { a.LinkOpen.Set(false) }, 24)
			})
			ui.Column().Style(s.Padding(6, 15, 15, 15)).Children(func() {
				txt("每行粘贴一个 YouTube、Bilibili 链接或 BV 号。解析完成后会加入队列，不会立即开始。",
					s.FontSize(10.5), s.LineHeight(1.55), s.TextColor(colLabel2))
				area := textArea(a.LinkDraft, "视频链接", "https://www.bilibili.com/video/BV1…\nhttps://www.youtube.com/watch?v=…",
					s.Height(100), s.MinHeight(0), s.Font(fontMono), s.FontSize(10.5))
				area.Style(s.Margin(10, 0, 0, 0))
			})
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Justify(s.End), s.Align(s.Center), s.Gap(7),
				s.Padding(11, 15), s.Background(colCard2), s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep),
			).Children(func() {
				secondaryBtn("取消", nil, func() { a.LinkOpen.Set(false) })
				confirm := ui.ButtonBase().Label("解析并添加").OnClick(func() {
					var urls []string
					for _, line := range strings.Split(a.LinkDraft.Peek(), "\n") {
						line = strings.TrimSpace(line)
						if line != "" {
							urls = append(urls, line)
						}
					}
					if len(urls) == 0 {
						return
					}
					a.LinkOpen.Set(false)
					a.LinkDraft.Set("")
					a.addPaths(urls)
				})
				confirm.Style(btnPrimary, s.Height(29), s.Padding(0, 14), s.FontSize(11.5), s.Width(s.Auto))
				confirm.Children(func() { ui.Text("解析并添加") })
			})
		})
	})
}

func taskInspector(a *App) {
	box := panelBox(s.Width(286), s.Shrink(0)).Label("任务设置")
	box.Children(func() {
		panelHead("任务设置", func() {
			ui.Spacer()
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Icon(icCheck).Style(s.Width(11), s.Height(11), s.TextColor(colGreen))
				txt("已自动保存", s.FontSize(9.5), s.TextColor(colLabel3))
			})
		})
		ui.Column().Style(s.Direction(s.Vertical), s.Padding(13, 14, 14, 14)).Children(func() {
			field("处理方式", "", func() {
				segmentedString(a.Mode, "处理方式", []string{"both", "asr", "mt"}, []string{"听写 + 翻译", "仅听写", "仅翻译"}, true)
			})
			field("听写语言", "", func() {
				selectView(a.SrcLang, "听写语言", func() []choice {
					return langChoices(a.Opts.Get().SrcLangs)
				}, s.Width(s.Fill))
			})
			disabled := func() bool { return a.Mode.Get() == "mt" }
			sliderDisabled := func() bool { return a.Mode.Get() == "mt" || a.ASRUseParam.Get() }
			lenField := field("听写句子长度", "默认沿用参数文件", func() {
				ui.Column().Style(s.Direction(s.Vertical), s.Gap(4)).Children(func() {
					row := ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(9), s.Height(31)).Children(func() {
						ui.Slider(a.ASRLength, 0, 120).Label("听写句子长度（字）").Style(s.Grow(1), s.MinWidth(0))
						ui.Text(func() string {
							if a.ASRUseParam.Get() {
								return "参数文件"
							}
							v := int(a.ASRLength.Get() + 0.5)
							if v == 0 {
								return "沿用参数"
							}
							return fmt.Sprintf("约 %d 字", v)
						}).Style(s.MinWidth(46), s.TextAlign(s.End), s.FontSize(10), s.TextColor(colLabel2), s.NoWrap(true))
					})
					row.Style(s.When(sliderDisabled, s.Opacity(0.45))).IgnoreInput(sliderDisabled)
					advRow("沿用参数文件", "关闭后按滑条数值传 --max-len", func() {
						switchView(a.ASRUseParam, "沿用参数文件")
					})
				})
			})
			lenField.Style(s.When(disabled, s.Opacity(0.55))).IgnoreInput(disabled)

			tgtField := field("翻译为", "", func() {
				selectView(a.TgtLang, "翻译为", func() []choice {
					return langChoices(a.Opts.Get().TgtLangs)
				}, s.Width(s.Fill))
			})
			isASR := func() bool { return a.Mode.Get() == "asr" }
			tgtField.Style(s.When(isASR, s.Opacity(0.45))).IgnoreInput(isASR)

			field("输出内容", "", func() {
				segmentedString(a.OutputTarget, "输出内容", []string{"原文", "目标", "双语"}, []string{"原文", "译文", "双语"}, true)
			})
			field("字幕格式", "", func() {
				segmentedString(a.OutputType, "字幕格式", []string{"SRT", "LRC"}, []string{"SRT", "LRC"}, true)
			})

			advanced(a)
			engineRow(a)
			ui.Text(func() string { return estimateText(a) }).
				Style(s.FontSize(9.5), s.TextColor(colLabel3), s.TextAlign(s.Center), s.LineHeight(1.45), s.Margin(11, 0, 6, 0))
			startBtn := ui.ButtonBase().OnClick(a.startOrCancel)
			startBtn.Label("开始处理或取消")
			startBtn.Style(
				s.Width(s.Fill), s.Height(34), s.Radius(9), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
				s.FontSize(12), s.FontWeight(s.Semibold), s.Cursor(s.CursorPointer),
				ui.Animate(&ui.Transition{Animation: animFast}),
				s.Dynamic(func() s.Attr {
					if a.Running.Get() {
						return s.Of(s.Background(s.Transparent), s.TextColor(colRed), s.FontWeight(s.Semibold),
							s.Hover(s.Background(colRedSoft)))
					}
					return s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Hex("#ffffff")),
						s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.10)}),
						s.Hover(s.Background(s.Palette.AccentHover)),
						s.When(disabledStart(a), s.Opacity(0.48), s.Cursor(s.CursorDefault)))
				}),
			)
			startBtn.Children(func() {
				ui.Text(func() string {
					if a.Cancelling.Get() {
						return "正在取消…"
					}
					if a.Running.Get() {
						return "取消任务"
					}
					return "开始处理"
				})
			})
		})
	})
}

func disabledStart(a *App) bool {
	if a.Running.Get() {
		return false
	}
	for _, f := range a.Queue.Get() {
		if f.Status == "waiting" || f.Status == "failed" {
			return false
		}
	}
	return true
}

func advanced(a *App) {
	ui.Column().Style(
		s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep), s.Margin(2, 0, 0, 0), s.Padding(9, 0, 0, 0),
		s.Direction(s.Vertical),
	).Children(func() {
		head := ui.ButtonBase().Label("高级选项").OnClick(func() {
			a.AdvancedOpen.Update(func(open bool) bool { return !open })
		})
		head.FocusRing(false)
		head.Style(
			s.Height(24), s.Padding(0), s.Radius(5), s.Background(s.Transparent), s.Width(s.Fill),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(colLabel2), s.Cursor(s.CursorPointer),
		)
		head.Children(func() {
			ui.Text("高级选项")
			ui.Icon(icChevron).Style(
				s.Width(12), s.Height(12), s.TextColor(colLabel3),
				s.Rotate(func() float32 {
					if a.AdvancedOpen.Get() {
						return 180
					}
					return 0
				}),
				ui.Animate(&ui.Transition{Animation: animFast, Pose: true}),
			)
		})
		ui.Show(a.AdvancedOpen, func() {
			ui.Column().Style(
				s.Direction(s.Vertical), s.Gap(9), s.Padding(5, 0, 2, 0),
				ui.Animate(&ui.Transition{Animation: animFast}),
				s.Enter(s.Collapse(true), s.Opacity(0)),
				s.Exit(s.Collapse(true), s.Opacity(0)),
			).Children(func() {
				advStepperRow("并发翻译", "0 为串行；在线接口可提高吞吐", a.Concurrency, 0, 20, 1, "并发翻译")
				advSwitchRow("长音频分段", "超过设定时长自动切分", a.Segment, "长音频分段")
				advStepperRow("分段时长", "1–20 分钟", a.SegmentMinutes, 1, 20, 1, "分段时长")
				advSwitchRow("使用输入目录", "字幕输出到源文件旁边", a.UseInputDir, "使用输入目录")
				advSwitchRow("完成后关机", "仅在全部任务成功后执行", a.AutoShutdown, "完成后关机")
				advSwitchRow("不保留原始字幕", "翻译完成后删除听写生成的原文 .srt", a.DiscardOriginal, "不保留原始字幕")
				advSwitchRow("以目标语言命名字幕", "输出 xxx.zh.srt，而非 xxx.tg.srt", a.NameByTargetLang, "以目标语言命名字幕")
				advSwitchRow("允许同时运行多个实例", "下次启动生效；默认单实例", a.AllowMultiInstance, "允许同时运行多个实例")
			})
		})
	})
}

func advRow(lbl, hint string, control func()) ui.Element {
	return ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			txt(lbl, s.FontSize(10.5), s.TextColor(colLabel2), s.NoWrap(true))
			txt(hint, s.FontSize(9), s.LineHeight(1.2), s.TextColor(colLabel3))
		})
		control()
	})
}

func advStepperRow(lbl, hint string, sig *ui.Signal[float64], lo, hi, step float64, label string) {
	advRow(lbl, hint, func() { stepperView(sig, lo, hi, step, label) })
}

func advSwitchRow(lbl, hint string, sig *ui.Signal[bool], label string) {
	advRow(lbl, hint, func() { switchView(sig, label) })
}

func engineRow(a *App) {
	ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(9, 10), s.Radius(9),
		s.Background(colCard2), s.BorderWidth(0.5), s.BorderColor(colSep), s.Margin(10, 0, 0, 0),
	).Children(func() {
		ui.Box().Style(
			s.Width(26), s.Height(26), s.Radius(7), s.Background(accentSoft()),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(icCpu).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(func() string { t, _, _ := a.engineInfo(); return t }).
				Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colLabel), s.SingleLine(true))
			ui.Text(func() string { _, sub, _ := a.engineInfo(); return sub }).
				Style(s.FontSize(9), s.TextColor(colLabel3), s.SingleLine(true))
		})
		textBtn("更改", func() { a.Page.Set("models") })
	})
}

func estimateText(a *App) string {
	if a.Running.Get() {
		if a.Cancelling.Get() {
			return "正在取消当前任务…"
		}
		return "正在处理 · 进度会实时显示在队列中"
	}
	n := len(a.Queue.Get())
	if n == 0 {
		return "添加文件后即可开始"
	}
	switch a.Mode.Get() {
	case "asr":
		return "仅生成原文时间轴 · 不调用翻译模型"
	case "mt":
		return "仅翻译已有字幕 · 跳过听写"
	default:
		return fmt.Sprintf("%d 个文件 · 全部在本地完成", n)
	}
}
