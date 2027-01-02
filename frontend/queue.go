package frontend

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var stageNames = []string{"提取", "听写", "翻译", "合成"}

type queueCounts struct {
	All, Running, Done, Waiting, Failed int
}

func countQueue(a *App) queueCounts {
	var c queueCounts
	for _, f := range a.Queue.Get() {
		c.All++
		switch f.Status {
		case "running":
			c.Running++
		case "done":
			c.Done++
		case "failed":
			c.Failed++
		default:
			c.Waiting++
		}
	}
	return c
}

func queueSummary(a *App) string {
	c := countQueue(a)
	if c.All == 0 {
		return "队列是空的"
	}
	if c.Done == c.All {
		return fmt.Sprintf("%d 个已完成", c.Done)
	}
	rest := ""
	switch {
	case c.Running > 0:
		rest = fmt.Sprintf("%d 个进行中", c.Running)
	case c.Failed > 0:
		rest = fmt.Sprintf("%d 个未完成", c.Failed)
	default:
		rest = fmt.Sprintf("%d 个等待", c.Waiting)
	}
	return fmt.Sprintf("%d 个已完成 · %s", c.Done, rest)
}

func outputTargetLabel(a *App) string {
	if a.UseInputDir.Get() {
		return "源文件旁边（使用输入目录）"
	}
	if v := strings.TrimSpace(a.OutDir.Get()); v != "" {
		return v
	}
	if v := a.DefaultOutput.Get(); v != "" {
		return v
	}
	return "—"
}

func queuePanel(a *App) {
	box := panelBox()
	box.Label("任务队列")
	box.Children(func() {
		panelHead("队列", func() {
			ui.Box().Style(
				s.Height(18), s.Padding(0, 7), s.Radius(9), s.Background(colFill),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Text(func() string { return fmt.Sprintf("%d 个文件", len(a.Queue.Get())) }).
					Style(s.FontSize(10), s.TextColor(colLabel3))
			})
			ui.Spacer()
			textBtn("清理中间文件", a.clearCache)
			textBtn("全部清空", a.clearQueue)
		})
		ui.Show(func() bool { return len(a.Queue.Get()) == 0 }, func() {
			emptyQueue("队列是空的")
		}, func() {
			ui.ScrollView().Style(s.MaxHeight(352), s.MinHeight(0)).Children(func() {
				ui.For(a.Queue, func(f QueueFile) int { return f.ID }, func(f QueueFile) {
					queueRowView(a, f, false)
				})
			})
		})
		ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10),
			s.Padding(9, 14), s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep),
		).Children(func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(3), s.MinWidth(0)).Children(func() {
				txt("输出到", s.FontSize(10.5), s.TextColor(colLabel3), s.NoWrap(true))
				ui.Text(func() string { return outputTargetLabel(a) }).
					Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colLabel2), s.SingleLine(true), s.MinWidth(0))
				textBtn("更改", a.changeOutputDir)
			})
			ui.Text(func() string { return queueSummary(a) }).
				Style(s.FontSize(10.5), s.TextColor(colLabel3), s.NoShrink(true))
		})
	})
}

func emptyQueue(msg string) ui.Element {
	return ui.Column().Style(s.Padding(34, 18), s.Align(s.Center), s.Justify(s.Center), s.Gap(3)).Children(func() {
		ui.Icon(icQueue).Style(s.Width(24), s.Height(24), s.Opacity(0.45), s.Margin(0, 0, 5, 0))
		txt(msg, s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(colLabel2))
		txt("拖入文件或点击上方「选择文件」开始。", s.FontSize(11), s.TextColor(colLabel3))
	})
}

func thumbBg(kind string) s.Color {
	switch kind {
	case "audio":
		return s.LightDark(s.Hex("#f5edff"), s.Hex("#332640"))
	case "sub":
		return s.LightDark(s.Hex("#e9f8ef"), s.Hex("#1e392b"))
	default:
		return s.LightDark(s.Hex("#eaf3ff"), s.Hex("#20344b"))
	}
}

func thumbFg(kind string) s.Color {
	switch kind {
	case "audio":
		return s.LightDark(s.Hex("#8e3fc3"), s.Hex("#d8b0f5"))
	case "sub":
		return s.LightDark(s.Hex("#1c7d45"), s.Hex("#8ee3ad"))
	default:
		return s.LightDark(s.Hex("#0a63cf"), s.Hex("#8ec5ff"))
	}
}

func thumbIcon(kind string) *ui.SVG {
	switch kind {
	case "audio":
		return icAudio
	case "sub":
		return icSub
	default:
		return icFilm
	}
}

func stageState(f QueueFile, i int) string {
	if f.Status == "done" {
		return "done"
	}
	if f.Status == "running" {
		if i < f.Stage {
			return "done"
		}
		if i == f.Stage {
			return "active"
		}
	}
	return ""
}

func statusLook(a *App, f QueueFile) (text string, fg, bg s.Color, withDot bool) {
	switch {
	case a.Cancelling.Get() && f.Status == "running":
		return "正在取消…", s.Palette.Accent, accentSoft(), true
	case f.Status == "done":
		return "已完成", colGreen, colGreenSoft, true
	case f.Status == "running":
		stage := "处理"
		if f.Stage >= 0 && f.Stage < len(stageNames) {
			stage = stageNames[f.Stage]
		}
		return fmt.Sprintf("%s %d%%", stage, f.Progress), s.Palette.Accent, accentSoft(), true
	case f.Status == "failed":
		return "未完成", colRed, colRedSoft, true
	default:
		return "等待", colLabel2, colFill, false
	}
}

func statusChip(a *App, f QueueFile) ui.Element {
	row := ui.Row().Style(
		s.Height(20), s.Padding(0, 8), s.Radius(10), s.Gap(4), s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			_, _, bg, _ := statusLook(a, f)
			return s.Background(bg)
		}),
	)
	row.Children(func() {
		ui.Show(func() bool {
			_, _, _, withDot := statusLook(a, f)
			return withDot
		}, func() {
			ui.Box().Style(
				s.Width(4), s.Height(4), s.Radius(2),
				s.Dynamic(func() s.Attr {
					_, fg, _, _ := statusLook(a, f)
					return s.Background(fg)
				}),
			)
		})
		ui.Text(func() string {
			text, _, _, _ := statusLook(a, f)
			return text
		}).Style(
			s.FontSize(10), s.FontWeight(s.Medium), s.NoWrap(true),
			s.Dynamic(func() s.Attr {
				_, fg, _, _ := statusLook(a, f)
				return s.TextColor(fg)
			}),
		)
	})
	return row
}

func queueRowView(a *App, f QueueFile, large bool) {
	row := ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(11), s.Padding(10, 14), s.Width(s.Fill),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colSep),
		ui.Animate(&ui.Transition{Animation: animFast}),
		s.Hover(s.Background(colHover)),
	)
	row.Children(func() {
		ui.Box().Style(
			s.Width(54), s.Height(35), s.Radius(7), s.Background(thumbBg(f.Type)),
			s.Align(s.Center), s.Justify(s.Center), s.Shrink(0),
		).Children(func() {
			ui.Icon(thumbIcon(f.Type)).Style(s.Width(18), s.Height(18), s.TextColor(thumbFg(f.Type)))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Direction(s.Vertical)).Children(func() {
			ui.Text(f.Name).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(colLabel), s.SingleLine(true))
			meta := fmt.Sprintf("%s · %s", dirName(f.Path), map[string]string{"audio": "音频", "sub": "字幕"}[f.Type])
			if f.Type == "video" || f.Type == "" {
				meta = fmt.Sprintf("%s · 视频", dirName(f.Path))
			}
			ui.Text(meta).Style(s.FontSize(10.5), s.TextColor(colLabel3), s.SingleLine(true), s.Margin(2, 0, 0, 0))
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true), s.Margin(5, 0, 0, 0)).Children(func() {
				for i, name := range stageNames {
					st := stageState(f, i)
					col := colLabel3
					weight := s.Regular
					dotCol := colFill2
					switch st {
					case "done":
						col = colLabel2
						dotCol = colGreen
					case "active":
						col = s.Palette.Accent
						weight = s.Semibold
						dotCol = s.Palette.Accent
					}
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(3.5)).Children(func() {
						ui.Box().Style(s.Width(3.5), s.Height(3.5), s.Radius(2), s.Background(dotCol))
						txt(name, s.FontSize(10), s.FontWeight(weight), s.TextColor(col), s.NoWrap(true))
					})
				}
			})
			ui.Box().Style(
				s.Height(3), s.Width(s.Fill), s.Radius(99), s.Background(colFill), s.Margin(7, 0, 0, 0), s.Overflow(s.Clip),
			).Children(func() {
				ui.Box().Style(
					s.Height(3), s.Radius(99),
					s.Width(s.Percent(float32(f.Progress))),
					s.Background(func() s.Color {
						if f.Status == "done" {
							return colGreen
						}
						return s.Palette.Accent
					}),
				)
			})
		})
		ui.Column().Style(s.Direction(s.Vertical), s.Align(s.End), s.Gap(3), s.Shrink(0)).Children(func() {
			statusChip(a, f)
			open := ui.NewSignal(false)
			more := iconBtn(icMore, "更多操作", func() { open.Set(!open.Peek()) }, 22)
			ui.Popover(more, open, func(panel ui.Element) {
				panel.Style(
					s.Width(176), s.Padding(4), s.Radius(9), s.Background(colRaise), s.BorderWidth(0.5), s.BorderColor(colSep),
					s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(20, 32, 52, 0.18)}),
					// Same safeguard as the select popup: the layer clamps its
					// height to the window, so a short window scrolls the menu
					// instead of drawing past the panel.
					s.Overflow(s.Scroll),
				)
				ui.Column().Style(s.Direction(s.Vertical), s.Gap(1)).Children(func() {
					if f.Status == "done" {
						queueMenuItem("打开输出目录", icFolder, false, false, func() {
							open.Set(false)
							a.openPath("output")
						})
					}
					if f.Status == "done" || f.Status == "failed" {
						queueMenuItem("重新加入队列", icRetry, false, false, func() {
							open.Set(false)
							retryQueueFile(a, f.ID)
						})
					}
					if f.Status == "running" {
						queueMenuItem("取消整个任务", icX, false, false, func() {
							open.Set(false)
							a.requestCancel()
						})
					}
					if f.Status != "waiting" {
						ui.Box().Style(s.Height(0.5), s.Background(colSep), s.Margin(4, 2, 4, 2))
					}
					queueMenuItem("从队列移除", icTrash, true, a.Running.Peek() && f.Status == "running", func() {
						open.Set(false)
						if a.Running.Peek() {
							a.toast("任务运行中，暂不能修改队列")
							return
						}
						removeQueueFile(a, f.ID)
					})
				})
			})
		})
	})
}

func queueMenuItem(label string, icon *ui.SVG, danger bool, disabled bool, onClick func()) ui.Element {
	b := ui.ButtonBase().Label(label).OnClick(onClick)
	fg := colLabel
	if danger {
		fg = colRed
	}
	b.Style(
		s.Height(28), s.Padding(0, 8), s.Radius(6), s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Gap(7), s.Background(s.Transparent), s.FontSize(11), s.TextColor(fg), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colHover)),
		s.When(disabled, s.Opacity(0.4)),
	)
	b.Disabled(disabled)
	b.Children(func() {
		ui.Icon(icon).Style(s.Width(13), s.Height(13), s.Opacity(0.7))
		ui.Text(label).Style(s.Grow(1), s.MinWidth(0))
	})
	return b
}

func retryQueueFile(a *App, id int) {
	if a.Running.Peek() {
		a.toast("任务运行中，暂不能修改队列")
		return
	}
	a.Queue.Update(func(files []QueueFile) []QueueFile {
		out := slices.Clone(files)
		for i := range out {
			if out[i].ID == id {
				out[i].Status, out[i].Progress, out[i].Stage = "waiting", 0, 0
			}
		}
		return out
	})
	a.syncQueue()
	a.toast("已重新加入队列")
}

func removeQueueFile(a *App, id int) {
	a.Queue.Update(func(files []QueueFile) []QueueFile {
		out := make([]QueueFile, 0, len(files))
		for _, f := range files {
			if f.ID != id {
				out = append(out, f)
			}
		}
		return out
	})
	a.syncQueue()
}

func queuePage(a *App) {
	pageHeader("任务队列", "查看每个文件的处理阶段、耗时与输出位置。", func() {
		secondaryBtn("添加文件", icPlus, func() { a.importQueue("core") })
	})

	// Filter bar.
	cnt := func() queueCounts { return countQueue(a) }
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Margin(0, 0, 12, 0)).Children(func() {
		filterLabels := []string{"全部", "进行中", "已完成", "等待"}
		filter := segmentedParts(a.QueueFilter, "筛选任务", filterLabels, false, false, func(i int) {
			labels := filterLabels
			ui.Text(labels[i])
			ui.Text(func() string {
				c := cnt()
				switch i {
				case 0:
					return fmt.Sprintf("%d", c.All)
				case 1:
					return fmt.Sprintf("%d", c.Running)
				case 2:
					return fmt.Sprintf("%d", c.Done)
				default:
					return fmt.Sprintf("%d", c.Waiting)
				}
			}).Style(s.FontSize(9), s.TextColor(colLabel3))
		})
		_ = filter
		ui.Spacer()
		searchInline(a.QueueQuery, "搜索文件名", "搜索文件名")
	})

	box := panelBox()
	box.Label("任务列表")
	box.Children(func() {
		filtered := ui.NewMemoFunc(func() []QueueFile {
			files := a.Queue.Get()
			f := a.QueueFilter.Get()
			q := strings.ToLower(strings.TrimSpace(a.QueueQuery.Get()))
			out := make([]QueueFile, 0, len(files))
			for _, it := range files {
				switch f {
				case 1:
					if it.Status != "running" {
						continue
					}
				case 2:
					if it.Status != "done" {
						continue
					}
				case 3:
					if it.Status != "waiting" {
						continue
					}
				}
				if q != "" && !strings.Contains(strings.ToLower(it.Name), q) && !strings.Contains(strings.ToLower(it.Path), q) {
					continue
				}
				out = append(out, it)
			}
			return out
		}, func(x, y []QueueFile) bool {
			if len(x) != len(y) {
				return false
			}
			for i := range x {
				if x[i] != y[i] {
					return false
				}
			}
			return true
		})
		ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
			emptyQueue("没有匹配的任务")
		}, func() {
			ui.Column().Style(s.Direction(s.Vertical)).Children(func() {
				ui.For(filtered, func(f QueueFile) int { return f.ID }, func(f QueueFile) {
					queueRowView(a, f, true)
				})
			})
		})
		ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Padding(10, 13), s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep),
		).Children(func() {
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				txt("共", s.FontSize(10), s.TextColor(colLabel3))
				ui.Textf("%d", ui.NewMemo(func() int { return len(filtered.Get()) })).
					Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(colLabel2))
				txt("个任务", s.FontSize(10), s.TextColor(colLabel3))
			})
			txt("失败任务会保留中间文件，便于续跑", s.FontSize(10), s.TextColor(colLabel3))
		})
	})
}

func searchInline(sig *ui.Signal[string], label, placeholder string) ui.Element {
	return ui.Row().Style(
		s.Height(28), s.Padding(0, 9), s.Radius(7), s.Background(colCard),
		s.BorderWidth(0.5), s.BorderColor(colSepStrong),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.MinWidth(190),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)),
	).Children(func() {
		ui.Icon(icSearch).Style(s.Width(13), s.Height(13), s.TextColor(colLabel3))
		in := ui.TextInput(sig)
		in.Label(label)
		in.Placeholder(placeholder)
		in.FocusRing(false)
		in.Style(s.Grow(1), s.MinWidth(0), s.Height(26), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.FontSize(11), s.TextColor(colLabel))
	})
}
