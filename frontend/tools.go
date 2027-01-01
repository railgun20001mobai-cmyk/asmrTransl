package frontend

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var toolTabs = []struct {
	label string
	icon  *ui.SVG
}{
	{"人声分离", icWave},
	{"视频切片", icScissors},
	{"字幕合成", icSub},
	{"音频合成", icAudio},
	{"字幕总结", icText},
}

func toolFileBox(a *App, icon *ui.SVG, title, hint string, sig *ui.Signal[[]string], onPick func()) ui.Element {
	b := ui.ButtonBase().Label(title)
	b.OnClick(onPick)
	b.Style(
		s.Width(s.Fill), s.MinHeight(104), s.Padding(14), s.Radius(9), s.Background(colCard2),
		s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(colSepStrong),
		s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Gap(4),
		s.Cursor(s.CursorPointer),
		ui.Animate(&ui.Transition{Animation: animFast}),
		s.Hover(s.BorderColor(s.Palette.Accent.Alpha(0.4)), s.Background(s.Palette.Accent.Alpha(0.04))),
	)
	b.Children(func() {
		ui.Icon(icon).Style(s.Width(19), s.Height(19), s.Opacity(0.6), s.Margin(0, 0, 2, 0))
		txt(title, s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colLabel2), s.TextAlign(s.Center))
		txt(hint, s.FontSize(10.5), s.LineHeight(1.5), s.TextColor(colLabel3), s.TextAlign(s.Center))
		ui.Row().Style(s.Direction(s.Horizontal), s.Wrap(true), s.Justify(s.Center), s.Gap(5), s.Margin(5, 0, 0, 0)).Children(func() {
			ui.Show(func() bool { return len(sig.Get()) == 0 }, func() {
				ui.Box().Style(s.Background(colFill), s.Radius(5), s.Padding(2, 6)).Children(func() {
					txt("未选择文件", s.FontSize(9.5), s.TextColor(colLabel2))
				})
			}, func() {
				ui.For(sig, func(p string) string { return p }, func(p string) {
					ui.Box().Style(s.Background(colFill), s.Radius(5), s.Padding(2, 6)).Children(func() {
						ui.Text(baseName(p)).Style(s.FontSize(9.5), s.TextColor(colLabel2), s.NoWrap(true))
					})
				})
			})
		})
	})
	return b
}

func toolField(label, hint string, control func()) ui.Element {
	return ui.Column().Style(s.Gap(5), s.MinWidth(0), s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			txt(label, fieldLabel)
			if hint != "" {
				txt(hint, s.FontSize(9.5), s.FontWeight(s.Regular), s.TextColor(colLabel3))
			}
		})
		control()
	})
}

func toolPair(left, right func()) ui.Element {
	return ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(10), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Direction(s.Vertical)).Children(left)
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Direction(s.Vertical)).Children(right)
	})
}

func pathField(value func() string, attrs ...s.Attr) ui.Element {
	base := []s.Attr{
		s.Height(27), s.Padding(0, 8), s.Radius(7), s.Background(colCard2),
		s.BorderWidth(0.5), s.BorderColor(colSepStrong), s.Direction(s.Horizontal), s.Align(s.Center), s.MinWidth(0),
	}
	base = append(base, attrs...)
	return ui.Row().Style(base...).Children(func() {
		ui.Text(value).Style(s.Font(fontMono), s.FontSize(9.5), s.TextColor(colLabel2), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
	})
}

func (a *App) toolBody(children func()) ui.Element {
	return ui.Column().Style(s.Padding(14), s.Direction(s.Vertical)).Children(children)
}

func (a *App) toolAction(label string, icon *ui.SVG, onClick func(), note string) ui.Element {
	return ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(9), s.Margin(13, 0, 0, 0)).Children(func() {
		makeBtn(label, icon, onClick, btnPrimary, nil)
		txt(note, s.FontSize(9.5), s.LineHeight(1.5), s.TextColor(colLabel3), s.Grow(1), s.MinWidth(0))
	})
}

func (a *App) toolSide(title, desc string, rows []kvDef, foot func()) ui.Element {
	side := panelBox(s.Width(300), s.Shrink(0), s.Padding(14))
	side.Children(func() {
		txt(title, s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(colLabel), s.Margin(0, 0, 7, 0))
		ui.Text(desc).Style(s.FontSize(10), s.LineHeight(1.6), s.TextColor(colLabel3), s.Margin(0, 0, 10, 0))
		ui.Column().Style(s.Direction(s.Vertical), s.Gap(6), s.Margin(0, 0, 10, 0)).Children(func() {
			for _, r := range rows {
				kvLine(r.label, r.value)
			}
		})
		if foot != nil {
			foot()
		}
	})
	return side
}

func (a *App) toolPane(index int, main func(), side func()) {
	ui.Show(func() bool { return a.ToolTab.Get() == index }, func() {
		ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(14), s.Width(s.Fill),
			s.Enter(s.Opacity(0), s.Y(4)),
			ui.Animate(&ui.Transition{Animation: animSmooth}),
		).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Direction(s.Vertical)).Children(main)
			side()
		})
	})
}

func toolsPage(a *App) {
	pageHeader("工具", "视频切片、人声分离、字幕与音频合成都在本机完成；字幕总结通过在线接口生成。", nil)

	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Margin(0, 0, 14, 0), s.Wrap(true)).Children(func() {
		parts := ui.SegmentedBase(a.ToolTab)
		parts.Group.Label("工具").Style(
			s.Direction(s.Horizontal), s.Background(colFill), s.Radius(8), s.Padding(2), s.Gap(2),
		)
		parts.Group.Children(func() {
			for i, t := range toolTabs {
				idx := i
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
							if a.ToolTab.Get() == idx {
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
			ui.Text(func() string {
				if a.ToolTab.Get() == 4 {
					return "在线接口"
				}
				return "本机处理"
			}).Style(s.FontSize(10), s.TextColor(colLabel3))
		})
	})

	// 0. 人声分离
	a.toolPane(0, func() {
		p := panelBox()
		p.Children(func() {
			panelHead("人声分离", func() { countPill("UVR · MDX-Net") })
			a.toolBody(func() {
				toolFileBox(a, icAudio, "选择音频或视频", "MP4、MKV、WAV、MP3 · 可批量处理", a.ToolSep, func() { a.pickToolFiles(a.ToolSep, "media") })
				ui.Box().Style(s.Margin(12, 0, 0, 0)).Children(func() {
					toolPair(func() {
						toolField("分离模型", "", func() {
							selectView(a.UVRModel, "分离模型", func() []choice { return choicesOf(a.Opts.Get().UVRModels) }, s.Width(s.Fill))
						})
					}, func() {
						toolField("输出", "", func() {
							pathField(func() string { return "人声 + 伴奏" }, s.Width(s.Fill), s.MaxWidth(s.Auto))
						})
					})
				})
				a.toolAction("开始分离", icPlay, a.startSeparate, "输出 *_vocals.wav 与 *_instrumental.wav")
			})
		})
	}, func() {
		a.toolSide("使用说明", "分离结果可直接加入工作台做听写。去除背景音乐与人声以外的声源，通常能明显减少错字。", []kvDef{
			{"模型", func() string { return "MDX-Net ONNX" }},
			{"目录", func() string { return "separate/" }},
		}, func() {
			ui.Row().Style(s.Gap(8), s.Direction(s.Horizontal)).Children(func() {
				smallSecondary("打开模型文件夹", func() { a.openPath("separate") }, s.Grow(1), s.Justify(s.Center))
				ghostSmallIcon("刷新列表", icRefresh, a.refreshModels)
			})
		})
	})

	// 1. 视频切片
	a.toolPane(1, func() {
		p := panelBox()
		p.Children(func() {
			panelHead("视频切片", func() { countPill("按时间截取") })
			a.toolBody(func() {
				toolFileBox(a, icFilm, "选择视频文件", "MP4、MKV、MOV · 可批量处理", a.ToolClip, func() { a.pickToolFiles(a.ToolClip, "video") })
				ui.Box().Style(s.Margin(12, 0, 0, 0)).Children(func() {
					toolPair(func() {
						toolField("开始时间", "时:分:秒.毫秒", func() {
							textInput(a.ClipStart, "切片开始时间", "", s.Width(s.Fill), s.Font(fontMono))
						})
					}, func() {
						toolField("结束时间", "需晚于开始时间", func() {
							textInput(a.ClipEnd, "切片结束时间", "", s.Width(s.Fill), s.Font(fontMono))
						})
					})
				})
				a.toolAction("开始切片", icPlay, a.startClip, "同一组起止时间会应用到本批次的所有视频。")
			})
		})
	}, func() {
		a.toolSide("时间与输出", "按时间点精确截取，适合提取片头、片段或单集高潮。开始与结束时间都包含毫秒。", []kvDef{
			{"时间格式", func() string { return "00:12:30.500" }},
			{"编码", func() string { return "H.264 · AAC" }},
			{"输出", func() string { return "*_clip.mp4" }},
		}, nil)
	})

	// 2. 字幕合成
	a.toolPane(2, func() {
		p := panelBox()
		p.Children(func() {
			panelHead("字幕合成", func() { countPill("视频 / 音频") })
			a.toolBody(func() {
				toolPair(func() {
					toolField("视频文件", "", func() {
						toolFileBox(a, icFilm, "选择视频", "MP4、MKV · 可批量", a.ToolSynthVideo, func() { a.pickToolFiles(a.ToolSynthVideo, "video") })
					})
				}, func() {
					toolField("字幕文件", "", func() {
						toolFileBox(a, icSub, "选择字幕", "SRT · 与视频按顺序一一对应", a.ToolSynthSrt, func() { a.pickToolFiles(a.ToolSynthSrt, "subtitle") })
					})
				})
				ui.Box().Style(s.Margin(10, 0, 0, 0)).Children(func() {
					toolPair(func() {
						toolField("字幕类型", "", func() {
							segmentedString(a.SubtitleType, "字幕类型", []string{"硬字幕", "软字幕"}, []string{"硬字幕", "软字幕"}, true)
						})
					}, func() {
						toolField("字幕字体", "", func() {
							selectView(a.Font, "字幕字体", func() []choice { return choicesOf(a.Opts.Get().Fonts) }, s.Width(s.Fill))
						})
					})
				})
				a.toolAction("开始合成", icPlay, a.startSynth, "软字幕封装为轨道，硬字幕会重新编码视频。")
			})
		})
	}, func() {
		a.toolSide("说明", "硬字幕会烧进画面，兼容性最好；软字幕保留文本轨道，可随时开关，但部分播放器不显示。", []kvDef{
			{"视频编码", func() string { return "H.264 · CRF 18" }},
			{"音频", func() string { return "直接复制" }},
			{"输出", func() string { return "*_subtitled.mp4" }},
		}, nil)
	})

	// 3. 音频合成
	a.toolPane(3, func() {
		p := panelBox()
		p.Children(func() {
			panelHead("音频合成", func() { countPill("音频 + 封面") })
			a.toolBody(func() {
				toolFileBox(a, icAudio, "选择音频与图片", "WAV、MP3、FLAC + PNG、JPG · 数量需一致", a.ToolAudio, func() { a.pickToolFiles(a.ToolAudio, "audioimage") })
				ui.Box().Style(s.Margin(12, 0, 0, 0)).Children(func() {
					toolPair(func() {
						toolField("配对方式", "", func() {
							pathField(func() string { return "按文件名排序后一一对应" }, s.Width(s.Fill), s.MaxWidth(s.Auto))
						})
					}, func() {
						toolField("本批数量", "", func() {
							pathField(func() string {
								var audios, images int
								for _, p := range a.ToolAudio.Get() {
									if mediaIsImage(p) {
										images++
									} else if mediaIsAudio(p) {
										audios++
									}
								}
								return fmt.Sprintf("%d 段音频 · %d 张图片", audios, images)
							}, s.Width(s.Fill), s.MaxWidth(s.Auto))
						})
					})
				})
				a.toolAction("合成视频", icPlay, a.startAudio, "图片会循环铺满音频时长；数量不一致时不会开始。")
			})
		})
	}, func() {
		a.toolSide("使用说明", "把每段音频和一张封面图合成为 MP4，适合电台、播客或静态画面的音频节目。", []kvDef{
			{"支持音频", func() string { return "WAV · MP3 · FLAC" }},
			{"支持图片", func() string { return "PNG · JPG · JPEG" }},
			{"输出", func() string { return "*_synth.mp4" }},
		}, nil)
	})

	// 4. 字幕总结
	a.toolPane(4, func() {
		p := panelBox()
		p.Children(func() {
			panelHead("字幕总结", func() { countPill("纯文本") })
			a.toolBody(func() {
				toolField("总结提示词", "", func() {
					textArea(a.SummarizePrompt, "总结提示词", "请为以下内容创建一个带有时间戳（mm:ss 格式）的粗略摘要，不多于 10 个事件。请关注关键事件和重要时刻。",
						s.Width(s.Fill), s.MinHeight(88), s.MaxHeight(150))
				})
				ui.Box().Style(s.Margin(10, 0, 0, 0)).Children(func() {
					toolFileBox(a, icSub, "选择字幕或文本文件", "SRT、ASS、VTT、TXT · 可批量", a.ToolSum, func() { a.pickToolFiles(a.ToolSum, "subtitle") })
				})
				ui.Box().Style(s.Margin(12, 0, 0, 0)).Children(func() {
					toolPair(func() {
						toolField("使用模型", "", func() {
							pathField(func() string {
								if v := strings.TrimSpace(a.APIModel.Get()); v != "" {
									return v
								}
								return "跟随在线接口"
							}, s.Width(s.Fill), s.MaxWidth(s.Auto), s.Font(fontUI), s.FontSize(10.5))
						})
					}, func() {
						toolField("输出", "", func() {
							pathField(func() string { return "输入文件名.summary.txt" }, s.Width(s.Fill), s.MaxWidth(s.Auto), s.Font(fontUI), s.FontSize(10.5))
						})
					})
				})
				a.toolAction("开始总结", icPlay, a.startSummarize, "摘要会保留 mm:ss 时间戳，最多列出 10 个关键事件。")
			})
		})
	}, func() {
		a.toolSide("提示", "总结固定使用「设置 → 翻译 → 在线接口」中的地址、模型与 API Key；本地翻译模型不参与总结。", []kvDef{
			{"默认模型", func() string {
				if v := strings.TrimSpace(a.APIModel.Get()); v != "" {
					return v
				}
				return "跟随在线接口"
			}},
			{"输入", func() string { return "字幕或纯文本" }},
			{"输出", func() string { return "*.summary.txt" }},
		}, func() {
			smallSecondary("配置在线接口", func() {
				a.Page.Set("settings")
				a.SettingsTab.Set(3)
			})
		})
	})
}

func ghostSmallIcon(label string, icon *ui.SVG, onClick func()) ui.Element {
	return makeBtn(label, icon, onClick, btnGhost, &btnOption{small: true, attrs: []s.Attr{s.Grow(1), s.Justify(s.Center)}})
}
