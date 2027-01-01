package frontend

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/data"
	"github.com/ELY-Open-Source/CrychicUI/desktop"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// navGroups are the destinations of the sidebar, grouped by what a
// session does with them: create, keep assets, and tune the system.
func navGroups(st *State) []desktop.SourceGroup {
	_, running, _, waiting := st.Counts()
	return []desktop.SourceGroup{
		{ID: "create", Title: "创作", Items: []desktop.SourceItem{
			{ID: "工作台", Name: "工作台", Icon: "layout-dashboard"},
			{ID: "历史看板", Name: "历史看板", Icon: "history", Count: len(st.History.Get())},
			{ID: "任务队列", Name: "任务队列", Icon: "list-checks", Count: running + waiting},
		}},
		{ID: "assets", Title: "资产", Items: []desktop.SourceItem{
			{ID: "词典", Name: "词典", Icon: "book-open"},
			{ID: "模型", Name: "模型", Icon: "cpu"},
			{ID: "工具", Name: "工具", Icon: "wrench"},
		}},
		{ID: "system", Title: "系统", Items: []desktop.SourceItem{
			{ID: "日志", Name: "日志", Icon: "terminal"},
			{ID: "设置", Name: "设置", Icon: "settings"},
			{ID: "关于", Name: "关于", Icon: "info"},
		}},
	}
}

// Root is the window's view: the frame, the navigation and the page the
// user picked.
func Root(st *State) {
	c := ui.Current()
	st.Attach(c)
	feedback.Toaster(feedback.ToasterOptions{Close: "关闭"})

	// Settings are saved shortly after the user changes them.
	ui.Watch(st.SettingsFingerprint, func(now, was string) {
		if now == was {
			return
		}
		c.After(800*time.Millisecond, func() {
			if st.SettingsFingerprint() == now {
				_ = st.Save()
			}
		})
	})
	ui.Watch(st.Theme.Get, func(_, _ string) { st.ApplyTheme(c) })

	layout.AppFrame(
		func() { topBar(st) },
		func() {
			layout.SidebarLayout(st.SidebarOpen, func() { sideNav(st) }, func() { mainArea(st) })
		},
		func() { statusBar(st) },
	)
}

func topBar(st *State) {
	layout.Bar(
		func() {
			layout.Inline(2, func() {
				display.Logo("subtitles", "asmrTransl")
				display.Version(appVersion)
			})
		},
		func() { typography.Subtitle(st.Describe) },
		func() {
			button.IconButton("控制台", "panel-bottom", func() {
				st.ConsoleOpen.Update(func(open bool) bool { return !open })
			})
		},
	)
}

func sideNav(st *State) {
	layout.Stack(2, func() {
		groups := func() []desktop.SourceGroup { return navGroups(st) }
		desktop.SourceList(groups, st.Page)
	})
}

func mainArea(st *State) {
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			layout.ScrollArea(func() {
				layout.Container(layout.ContainerOptions{
					MaxWidth: kit.Rem(88),
				}, func() {
					ui.DynamicOn(st.Page.Get, func(page string) {
						enterPage(func() { pageOf(st, page) })
					})
				})
			})
		})
		layout.Pane("控制台", st.ConsoleOpen, func() { console(st) })
	})
}

func pageOf(st *State, page string) {
	switch page {
	case "历史看板":
		historyPage(st)
	case "任务队列":
		queuePage(st)
	case "词典":
		dictionaryPage(st)
	case "模型":
		modelsPage(st)
	case "工具":
		toolsPage(st)
	case "日志":
		logsPage(st)
	case "设置":
		settingsPage(st)
	case "关于":
		aboutPage(st)
	default:
		workbenchPage(st)
	}
}

func statusBar(st *State) {
	left := func() []desktop.StatusItem {
		_, running, _, waiting := st.Counts()
		tone := 0
		if running > 0 {
			tone = 1
		}
		return []desktop.StatusItem{
			{ID: "status", Icon: "activity", Text: st.Status.Get(), Tone: 0},
			{ID: "queue", Icon: "list-checks", Text: fmt.Sprintf("进行中 %d · 等待 %d", running, waiting), Tone: tone},
		}
	}
	right := func() []desktop.StatusItem {
		return []desktop.StatusItem{
			{ID: "history", Icon: "history", Text: fmt.Sprintf("历史 %d 条", len(st.History.Get())), Tone: 0},
			{ID: "version", Icon: "info", Text: "v" + appVersion, Tone: 0},
		}
	}
	desktop.StatusBar(left, right)
}

func console(st *State) {
	layout.Stack(2, func() {
		layout.Inline(2, func() {
			button.Ghost("清空日志", st.ClearLogs)
			button.Ghost("打开日志文件", st.OpenLogFile)
			button.Destructive("取消全部", st.CancelAll)
		})
		logView(st, 200)
	})
}

// logView shows the log lines that pass the filter.
func logView(st *State, height float32) {
	shown := ui.NewMemoFunc(func() []data.LogLine {
		filter := valueOf(logFilters, st.LogFilter.Get())
		all := st.Logs.Get()
		out := make([]data.LogLine, 0, len(all))
		for _, line := range all {
			if passesFilter(line.Level, filter) {
				out = append(out, line)
			}
		}
		return out
	}, nil)
	ui.Show(func() bool { return len(shown.Get()) > 0 }, func() {
		data.LogList("日志", shown, data.LogListOptions{
			Height: height,
			Levels: [4]string{"调试", "信息", "警告", "错误"},
		})
	}, func() {
		feedback.Notice("terminal", "还没有日志", "开始处理后，这里会显示运行日志。")
	})
}

func passesFilter(level data.Level, filter string) bool {
	switch filter {
	case "INFO":
		return level >= data.LevelInfo
	case "WARNING":
		return level >= data.LevelWarn
	case "ERROR":
		return level >= data.LevelError
	default:
		return true
	}
}
