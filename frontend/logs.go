package frontend

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func clearLogs(a *App) {
	a.Logs.Set(nil)
	a.ConsoleText.Set("日志已清空")
}

func logsPage(a *App) {
	c := ui.Current()
	size := c.Size()

	pageHeader("日志", "实时输出、详细日志与失败原因都在这里。", func() {
		ghostBtn("打开日志文件", nil, func() { a.openPath("log") })
		ghostBtn("清空", nil, func() { clearLogs(a) })
	})

	box := panelBox()
	box.Label("运行日志")
	box.Children(func() {
		ui.Row().Style(
			s.Height(40), s.Padding(0, 14), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
			s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colSep),
		).Children(func() {
			txt("运行日志", s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(colLabel))
			ui.Box().Style(s.Height(18), s.Padding(0, 7), s.Radius(9), s.Background(colFill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(func() string {
					n := 0
					for _, e := range a.Logs.Get() {
						if levelPass(e.Class, a.LogLevel.Get()) {
							n++
						}
					}
					return itoa(n) + " 行"
				}).Style(s.FontSize(10), s.TextColor(colLabel3))
			})
			ui.Spacer()
			ui.Select(a.LogLevel, []string{"ALL", "INFO+", "WARNING+", "ERROR+"}).
				Label("日志级别").Style(s.Height(22), s.FontSize(9.5), s.Width(84))
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				txt("详细日志", s.FontSize(10), s.TextColor(colLabel3))
				switchView(a.Verbose, "详细日志")
			})
		})

		filtered := ui.NewMemoFunc(func() []LogEntry {
			logs := a.Logs.Get()
			level := a.LogLevel.Get()
			out := make([]LogEntry, 0, len(logs))
			for _, e := range logs {
				if levelPass(e.Class, level) {
					out = append(out, e)
				}
			}
			return out
		}, slices.Equal)

		feed := ui.NewScrollState()
		ui.ScrollView().TrackScroll(feed).Style(
			s.Height(func() float32 {
				h := size.Get().Height * 0.52
				return float32(math.Max(340, math.Min(560, float64(h))))
			}),
			s.Padding(9, 14, 12, 14), s.Background(colCard), s.Direction(s.Vertical),
		).Children(func() {
			ui.For(filtered, func(e LogEntry) string { return e.Time + "|" + e.Level + "|" + e.Msg }, func(e LogEntry) {
				logRow(e)
			})
		})
		ui.Watch(func() int { return len(a.Logs.Get()) }, func(_, _ int) {
			feed.ScrollTo(0, math.MaxFloat32)
		})

		ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Padding(10, 13), s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colSep),
		).Children(func() {
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				txt("日志文件：", s.FontSize(10), s.TextColor(colLabel3))
				ui.Text(func() string {
					if p := a.Paths.Get()["log"]; p != "" {
						return p
					}
					return "logs/webui.log"
				}).Style(s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(colLabel2), s.SingleLine(true))
			})
			txt("仅保留本次运行的输出 · 清空不影响文件", s.FontSize(10), s.TextColor(colLabel3), s.NoShrink(true))
		})
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
