package frontend

import (
	"fmt"
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var navNames = map[string]string{
	"workbench": "工作台", "queue": "任务队列", "dictionary": "词典", "models": "模型",
	"tools": "工具", "logs": "日志", "settings": "设置", "about": "关于",
}

var pageOrder = []string{"workbench", "queue", "dictionary", "models", "tools", "logs", "settings", "about"}

type navItemDef struct {
	id    string
	label string
	icon  *ui.SVG
}

type navGroupDef struct {
	title string
	items []navItemDef
}

var navGroups = []navGroupDef{
	{"工作区", []navItemDef{{"workbench", "工作台", icHome}, {"queue", "任务队列", icQueue}}},
	{"资源", []navItemDef{{"dictionary", "词典", icBook}, {"models", "模型", icCpu}}},
	{"工具", []navItemDef{{"tools", "分离 · 合成 · 总结", icSliders}, {"logs", "日志", icConsole}}},
	{"系统", []navItemDef{{"settings", "设置", icGear}, {"about", "关于", icInfo}}},
}

const (
	navSectionH = 27.5
	navItemH    = 31.0
	navGap      = 1.0
)

// navTop is the offset of a nav item inside the nav column.
func navTop(target string) float32 {
	y := float32(0)
	first := true
	for _, g := range navGroups {
		if !first {
			y += navGap
		}
		first = false
		y += navSectionH
		for _, it := range g.items {
			y += navGap
			if it.id == target {
				return y
			}
			y += navItemH
		}
	}
	return 0
}

func gutterX(w float32) float32 {
	if w < 860 {
		return 16
	}
	if w < 1180 {
		return 22
	}
	return 28
}

func sideGutter(w float32) float32 {
	if w < 860 {
		return 8
	}
	return 11
}

func sidebarW(w float32) float32 {
	if w < 860 {
		return 70
	}
	if w < 1180 {
		return 224
	}
	return 248
}

// Root is the window's only view.
func Root(a *App) {
	c := ui.Current()
	a.ctx = c
	size := c.Size()

	// Match the web page's crisp CSS sizes: the former WebView zoomed the
	// page by round(scale)/scale, so its CSS pixels were larger than DIPs
	// on fractional displays. The same factor keeps native text and
	// controls the same physical size.
	if scale := ui.Untrack(func() float32 { return c.Scale().Get() }); scale > 0 {
		z := float32(math.Round(float64(scale))) / scale
		if z > 0 && math.Abs(float64(z-1)) > 0.002 {
			c.SetZoom(z)
		}
	}

	ui.Effect(func() {
		a.applyTheme(c, a.ThemeMode.Get(), a.Accent.Get())
	})
	ui.Watch(func() string {
		return a.ThemeMode.Get() + "\x00" + a.Accent.Get() + "\x00" + fmt.Sprint(a.ReduceTransparency.Get())
	}, func(now, was string) {
		if was != "" && now != was {
			a.savePrefs()
		}
	})
	a.installAutoSave(c)
	// Local model and translator stay matched in both directions, like
	// the fork's dropdown pairing. Both values come from saved settings on
	// load, so the watches only act after the user changes one side.
	ui.Watch(func() string { return a.LocalTranslator.Get() }, func(now, was string) {
		if now != was && was != "" {
			a.matchModelForTranslator()
		}
	})
	ui.Watch(func() string { return a.SakuraFile.Get() }, func(now, was string) {
		if now != was && was != "" {
			a.matchTranslatorForModel()
		}
	})
	a.startPolling(c)

	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		a.Page.Set("workbench")
		if a.searchInput.Valid() {
			a.searchInput.Focus()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyL, func() {
		a.ConsoleOpen.Update(func(open bool) bool { return !open })
	})
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.Page.Set("settings") })

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical), s.Background(colWindowBg),
		s.Overflow(s.Clip),
	).Children(func() {
		titlebar(a, c, size)
		ui.Row().Style(
			s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Stretch),
		).Children(func() {
			sidebar(a, c, size)
			mainArea(a, c, size)
		})
	})
}

func (a *App) applyTheme(c *ui.Context, mode, accent string) {
	light := buildTheme(false, accent)
	dark := buildTheme(true, accent)
	switch mode {
	case "dark":
		c.SetTheme(dark)
	case "light":
		c.SetTheme(light)
	default:
		c.SetThemes(light, dark)
	}
}

func (a *App) effectiveDark() bool {
	switch a.ThemeMode.Get() {
	case "dark":
		return true
	case "light":
		return false
	}
	if a.ctx != nil {
		return a.ctx.Theme().Dark
	}
	return false
}

// ── title bar ──

func titlebar(a *App, c *ui.Context, size ui.Reader[ui.Size]) {
	ui.Row().Style(
		s.Height(52), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
		s.Background(colTitlebar),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colSep),
		s.Dynamic(func() s.Attr {
			w := size.Get().Width
			return s.Padding(0, gutterX(w), 0, sideGutter(w))
		}),
	).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7), s.MinWidth(0)).Children(func() {
			txt("asmrTransl", s.FontSize(12.5), s.FontWeight(s.Semibold), s.LetterSpacing(-0.1), s.TextColor(colLabel), s.NoWrap(true))
			ui.Text(func() string {
				name := navNames[a.Page.Get()]
				if name == "" {
					name = "工作台"
				}
				return "— " + name
			}).Style(s.FontSize(12.5), s.FontWeight(s.Regular), s.TextColor(colLabel3), s.NoWrap(true))
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.Margin(0, 6, 0, 0)).Children(func() {
				ui.Box().Style(
					s.Width(6), s.Height(6), s.Radius(3),
					s.Background(func() s.Color {
						if !missingText(a) {
							return colGreen
						}
						if a.onlineTranslationMissing() {
							return colOrange
						}
						return colRed
					}),
					s.Shadow(s.BoxShadow{Blur: 3, Spread: 3, Color: colGreenSoft}),
				)
				ui.Text(func() string {
					if !missingText(a) {
						return "引擎就绪"
					}
					if a.onlineTranslationMissing() {
						return "未配置在线翻译"
					}
					return "缺少模型文件"
				}).Style(s.FontSize(10.5), s.TextColor(colLabel2), s.NoWrap(true))
			})
			themeBtn := ui.ButtonBase().Label("切换外观").OnClick(a.toggleTopTheme)
			themeBtn.Style(btnIconBase)
			themeBtn.Children(func() {
				ui.Show(func() bool { return a.effectiveDark() }, func() {
					ui.Icon(icSun).Style(s.Width(16), s.Height(16))
				}, func() {
					ui.Icon(icMoon).Style(s.Width(16), s.Height(16))
				})
			})
		})
	})
}

// missingText reports whether any model needed by the current mode is
// missing, using the shared readiness.
func missingText(a *App) bool {
	_, _, missing := a.engineInfo()
	return missing
}

// ── sidebar ──

func sidebar(a *App, c *ui.Context, size ui.Reader[ui.Size]) {
	ui.Column().Style(
		s.Height(s.Fill), s.MinHeight(0), s.Direction(s.Vertical), s.Background(colSidebar),
		s.BorderWidth(0, 0.5, 0, 0), s.BorderColor(colSep),
		s.Dynamic(func() s.Attr {
			w := size.Get().Width
			return s.Of(s.Width(sidebarW(w)), s.Padding(12, sideGutter(w), 11, sideGutter(w)))
		}),
	).Children(func() {
		searchBox(a, size)
		navList(a, size)
		ui.Spacer()
		sidebarFoot(a, size)
	})
}

func searchBox(a *App, size ui.Reader[ui.Size]) {
	ui.Show(func() bool { return size.Get().Width >= 860 }, func() {
		box := ui.Row().Style(
			s.Height(30), s.Padding(0, 8), s.Radius(8), s.Background(colFill),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6),
			s.Margin(1, 0, 10, 0),
			s.Hover(s.Background(colFill2)),
			ui.Animate(&ui.Transition{Animation: animFast}),
		)
		box.Children(func() {
			ui.Icon(icSearch).Style(s.Width(13), s.Height(13), s.TextColor(colLabel3))
			in := ui.TextInput(a.GlobalSearch)
			in.Label("搜索设置、文件")
			in.Placeholder("搜索设置、文件")
			in.FocusRing(false)
			in.Style(
				s.Grow(1), s.MinWidth(0), s.Height(26), s.Padding(0), s.BorderWidth(0),
				s.Background(s.Transparent), s.FontSize(11.5), s.TextColor(colLabel),
			)
			in.OnSubmit(func() {
				q := strings.TrimSpace(a.GlobalSearch.Peek())
				if q == "" {
					return
				}
				a.QueueQuery.Set(strings.ToLower(q))
				a.Page.Set("queue")
			})
			in.Ref(&a.searchInput)
			ui.Box().Style(
				s.Background(colCard), s.Radius(4), s.Padding(1, 4), s.BorderWidth(0.5), s.BorderColor(colSepStrong),
			).Children(func() {
				txt("Ctrl+K", s.FontSize(9.5), s.TextColor(colLabel3), s.NoWrap(true))
			})
		})
	})
}

func navList(a *App, size ui.Reader[ui.Size]) {
	var accum float32
	wrap := ui.Box().Style(s.Width(s.Fill), s.Direction(s.Vertical))
	wrap.OnScroll(func(ev ui.ScrollEvent) bool {
		_, dy := ev.Distance()
		if dy == 0 || ev.Mods&ui.Ctrl != 0 {
			return false
		}
		if accum != 0 && (accum > 0) != (dy > 0) {
			accum = 0
		}
		accum += dy
		if math.Abs(float64(accum)) < 40 {
			return true
		}
		step := 1
		if accum < 0 {
			step = -1
		}
		accum = 0
		cur := slices.Index(pageOrder, a.Page.Peek())
		if cur < 0 {
			cur = 0
		}
		next := (cur + step + len(pageOrder)) % len(pageOrder)
		a.Page.Set(pageOrder[next])
		return true
	})
	wrap.Children(func() {
		nav := ui.Column().Style(s.Direction(s.Vertical), s.Gap(1), s.MinHeight(0), s.Overflow(s.Clip), s.Width(s.Fill))
		nav.Children(func() {
			// Sliding highlight draws under the rows; rows paint after it.
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(navItemH), s.Radius(7),
				s.Background(accentSoft()), s.ZIndex(0),
				s.Y(func() float32 { return navTop(a.Page.Get()) }),
				ui.Animate(&ui.Transition{Animation: animNav, Pose: true}),
			).PassThrough(true)

			narrow := func() bool { return size.Get().Width < 860 }
			for _, g := range navGroups {
				ui.Show(func() bool { return !narrow() }, func() {
					ui.Box().Style(s.Height(navSectionH), s.Padding(10, 0, 4, 0), s.AlignSelf(s.Stretch)).Children(func() {
						txt(g.title, s.FontSize(10), s.FontWeight(s.Semibold), s.LetterSpacing(0.45), s.TextColor(colLabel3))
					})
				})
				for _, it := range g.items {
					it := it
					active := func() bool { return a.Page.Get() == it.id }
					btn := ui.ButtonBase().Label(it.label).OnClick(func() { a.Page.Set(it.id) })
					btn.FocusRing(false)
					btn.Style(
						s.Height(navItemH), s.Padding(0, 9), s.Radius(7), s.Direction(s.Horizontal), s.Align(s.Center),
						s.Gap(8), s.Background(s.Transparent),
						ui.Animate(&ui.Transition{Animation: animFast}),
						s.Dynamic(func() s.Attr {
							if narrow() {
								return s.Of(s.Justify(s.Center), s.Padding(0, 0), s.TextColor(s.Palette.Accent))
							}
							if active() {
								return s.Of(s.Justify(s.Start), s.Padding(0, 9), s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold))
							}
							return s.Of(s.Justify(s.Start), s.Padding(0, 9), s.TextColor(colLabel), s.FontWeight(s.Regular), s.Hover(s.Background(colHover)))
						}),
					)
					btn.Children(func() {
						ui.Icon(it.icon).Style(
							s.Width(16), s.Height(16),
							s.Opacity(func() float32 {
								if active() {
									return 1
								}
								return 0.64
							}),
						)
						ui.Show(func() bool { return !narrow() }, func() {
							ui.Text(it.label).Style(s.FontSize(12.5), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						})
						if it.id == "workbench" || it.id == "queue" {
							ui.Show(func() bool { return !narrow() }, func() {
								badgeBox := ui.Box().Style(
									s.MinWidth(18), s.Height(17), s.Padding(0, 5), s.Radius(9),
									s.Align(s.Center), s.Justify(s.Center),
									s.Background(func() s.Color {
										if active() {
											return s.Palette.Accent.Alpha(0.16)
										}
										return colFill
									}),
								)
								badgeBox.Children(func() {
									ui.Textf("%d", ui.NewMemo(func() int { return len(a.Queue.Get()) })).
										Style(s.FontSize(10), s.TextColor(colLabel2))
								})
							})
						}
					})
				}
			}
		})
	})
}

func sidebarFoot(a *App, size ui.Reader[ui.Size]) {
	ui.Column().Style(s.Direction(s.Vertical), s.Gap(8), s.Padding(10, 0, 0, 0)).Children(func() {
		// Engine card.
		ui.Show(func() bool { return size.Get().Width >= 860 }, func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(9), s.Padding(9, 10), s.Radius(10),
				s.Background(colCard), s.BorderWidth(0.5), s.BorderColor(colSep),
				s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(20, 32, 52, 0.03)}),
			).Children(func() {
				ui.Box().Style(
					s.Width(7), s.Height(7), s.Radius(4), s.NoShrink(true),
					s.Background(func() s.Color {
						if !missingText(a) {
							return colGreen
						}
						if a.onlineTranslationMissing() {
							return colOrange
						}
						return colRed
					}),
					s.Shadow(s.BoxShadow{Blur: 4, Spread: 3.5, Color: colGreenSoft}),
				)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(func() string { t, _, _ := a.engineInfo(); return t }).
						Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colLabel), s.SingleLine(true))
					ui.Text(func() string { _, sub, _ := a.engineInfo(); return sub }).
						Style(s.FontSize(9.5), s.TextColor(colLabel3), s.SingleLine(true))
				})
				pill := ui.Box().Style(
					s.Padding(2, 4), s.Radius(5), s.BorderWidth(0.5), s.BorderColor(colSepStrong), s.NoShrink(true),
				)
				pill.Children(func() {
					ui.Text(func() string {
						if !missingText(a) {
							return "就绪"
						}
						if a.onlineTranslationMissing() {
							return "未配置"
						}
						return "缺少模型"
					}).Style(s.FontSize(9), s.TextColor(colLabel3), s.NoWrap(true))
				})
			})
		})
		// Output folder: the one global shortcut.
		out := ui.ButtonBase().Label("输出文件夹").OnClick(func() { a.openPath("output") })
		out.Style(
			s.Height(26), s.Padding(0), s.Radius(6), s.Background(s.Transparent),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7),
			s.TextColor(colLabel3), s.FontSize(10.5), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(colHover), s.TextColor(colLabel2)),
			ui.Animate(&ui.Transition{Animation: animFast}),
		)
		out.Children(func() {
			ui.Icon(icFolder).Style(s.Width(13), s.Height(13), s.NoShrink(true))
			ui.Show(func() bool { return size.Get().Width >= 860 }, func() { ui.Text("输出文件夹") })
		})
		ui.Show(func() bool { return size.Get().Width >= 860 }, func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				txt("asmrTransl", s.FontSize(9), s.TextColor(colLabel3))
				ui.Text(a.Version).Style(s.FontSize(9), s.TextColor(colLabel3))
			})
		})
	})
}

// ── main column ──

func mainArea(a *App, c *ui.Context, size ui.Reader[ui.Size]) {
	ui.Column().Style(
		s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Direction(s.Vertical), s.Background(colContent),
	).Children(func() {
		ui.ScrollView().Style(
			s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
			s.Dynamic(func() s.Attr {
				g := gutterX(size.Get().Width)
				return s.Padding(24, g, 26, g)
			}),
		).Children(func() {
			ui.DynamicOn(func() string { return a.Page.Get() }, func(page string) {
				ui.Column().Style(
					s.Width(s.Fill), s.MaxWidth(1180), s.AlignSelf(s.Center),
					s.Enter(s.Opacity(0), s.Y(7)),
					ui.Animate(&ui.Transition{Animation: animSmooth}),
				).Children(func() {
					pageView(a, page)
				})
			})
		})
		consoleView(a, c, size)
	})
}

func consoleView(a *App, c *ui.Context, size ui.Reader[ui.Size]) {
	ui.Column().Style(
		s.Direction(s.Vertical), s.Shrink(0), s.Radius(11), s.Overflow(s.Clip),
		s.Background(colCard), s.BorderWidth(0.5), s.BorderColor(colSep),
		s.Shadow(s.BoxShadow{Y: -1, Blur: 0, Spread: 0, Color: colSep}, s.BoxShadow{Y: 8, Blur: 24, Color: s.LightDark(s.RGBA(20, 32, 52, 0.06), s.RGBA(0, 0, 0, 0.25))}),
		s.Dynamic(func() s.Attr {
			g := gutterX(size.Get().Width)
			return s.Margin(0, g, 16, g)
		}),
	).Children(func() {
		style := s.Of(
			s.Height(33), s.Width(s.Fill), s.Padding(0, 11), s.Background(s.Transparent),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(colHover)),
		)
		bar := ui.ButtonBase().Label("控制台").OnClick(func() {
			a.ConsoleOpen.Update(func(open bool) bool { return !open })
		})
		bar.Style(style)
		bar.Children(func() {
			ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(colGreen))
			txt("控制台", s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colLabel2), s.NoWrap(true))
			ui.Text(a.ConsoleText).Style(s.FontSize(9.5), s.TextColor(colLabel3), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			ui.Row().Style(s.Background(colFill), s.Radius(8), s.Padding(1, 5), s.Align(s.Center)).Children(func() {
				ui.Textf("%d", ui.NewMemo(func() int { return len(a.Logs.Get()) })).
					Style(s.FontSize(9), s.TextColor(colLabel3))
			})
			ui.Icon(icChevron).Style(
				s.Width(12), s.Height(12), s.TextColor(colLabel3), s.NoShrink(true),
				s.Rotate(func() float32 {
					if a.ConsoleOpen.Get() {
						return 180
					}
					return 0
				}),
				ui.Animate(&ui.Transition{Animation: animSmooth, Pose: true}),
			)
		})

		ui.Show(a.ConsoleOpen, func() {
			body := ui.Column().Style(
				s.Height(154), s.MinHeight(0), s.Direction(s.Vertical), s.Overflow(s.Clip),
				s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep),
				ui.Animate(&ui.Transition{Animation: animSmooth}),
				s.Enter(s.Collapse(true), s.Opacity(0)),
				s.Exit(s.Collapse(true), s.Opacity(0)),
			)
			body.Children(func() {
				// Tools row.
				ui.Row().Style(
					s.Height(30), s.Padding(0, 10), s.Gap(6), s.Align(s.Center), s.Shrink(0),
					s.Background(colCard2), s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colSep),
				).Children(func() {
					segmentedParts(a.ConsoleTab, "日志类型", []string{"运行", "详细日志"}, false, true, func(i int) {
						if i == 0 {
							ui.Text("运行")
						} else {
							ui.Text("详细日志")
						}
					})
					ui.Spacer()
					ui.Select(a.ConsoleLevel, []string{"ALL", "INFO+", "WARNING+", "ERROR+"}).
						Label("日志级别").Style(s.Height(22), s.FontSize(9.5), s.Width(84))
					textBtn("清空", func() {
						a.Logs.Set(nil)
						a.ConsoleText.Set("日志已清空")
					})
					textBtn("打开日志文件", func() { a.openPath("log") })
				})
				// Log stream.
				filtered := ui.NewMemoFunc(func() []LogEntry {
					return consoleEntries(a, a.ConsoleTab.Get(), a.ConsoleLevel.Get())
				}, slices.Equal)
				feed := ui.NewScrollState()
				ui.ScrollView().TrackScroll(feed).Style(
					s.Grow(1), s.MinHeight(0), s.Padding(7, 12, 10, 12),
					s.Background(colCard), s.Direction(s.Vertical), s.Gap(0),
				).Children(func() {
					ui.For(filtered, func(e LogEntry) string { return e.Time + "|" + e.Level + "|" + e.Msg }, func(e LogEntry) {
						logRow(e)
					})
				})
				ui.Watch(func() int { return len(a.Logs.Get()) }, func(_, _ int) {
					feed.ScrollTo(0, math.MaxFloat32)
				})
			})
		})
	})
}

func logRow(e LogEntry) ui.Element {
	col := colLabel3
	switch e.Class {
	case "ok":
		col = colGreen
	case "info":
		col = s.Palette.Accent
	case "warn":
		col = colOrange
	case "error":
		col = colRed
	case "dim":
		col = colLabel3
	}
	msg := colLabel2
	if e.Kind == "detail" {
		msg = colLabel2
	}
	return ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(9), s.Width(s.Fill),
	).Children(func() {
		ui.Text(e.Time).Style(s.Font(fontMono), s.FontSize(10), s.TextColor(colLabel3), s.NoWrap(true), s.LineHeight(1.75))
		ui.Text(e.Level).Style(s.Font(fontMono), s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(col), s.Width(42), s.NoShrink(true), s.LineHeight(1.75))
		ui.Text(e.Msg).Style(s.Font(fontMono), s.FontSize(10), s.TextColor(msg), s.Grow(1), s.MinWidth(0), s.LineHeight(1.75), s.BreakAll(true))
	})
}

func consoleEntries(a *App, tab int, level string) []LogEntry {
	logs := a.Logs.Get()
	out := make([]LogEntry, 0, len(logs))
	for _, e := range logs {
		if tab == 1 {
			if e.Kind != "detail" {
				continue
			}
		} else if e.Kind == "detail" {
			continue
		}
		if !levelPass(e.Class, level) {
			continue
		}
		out = append(out, e)
	}
	return out
}

func levelPass(cls string, level string) bool {
	switch strings.ToUpper(level) {
	case "ALL", "":
		return true
	case "INFO+", "INFO":
		return cls != "dim"
	case "WARNING+", "WARNING":
		return cls == "warn" || cls == "error"
	case "ERROR+", "ERROR":
		return cls == "error"
	}
	return true
}
