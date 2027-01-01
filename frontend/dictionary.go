package frontend

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func dictionaryPage(a *App) {
	pageHeader("词典", "统一术语译法；保存后从下一次任务开始生效。", func() {
		ghostBtn("打开词典目录", icFolder, func() { a.openPath("dict") })
		secondaryBtn("新建词条", icPlus, a.addTerm)
	})

	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Margin(0, 0, 12, 0)).Children(func() {
		segmentedView(a.DictTab, "词典内容", []string{"术语表", "翻译前替换", "翻译后校正", "提示词"}, false)
		ui.Spacer()
		ui.Box().Style(s.Height(18), s.Padding(0, 7), s.Radius(9), s.Background(colFill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(a.DictState).Style(s.FontSize(10), s.TextColor(colLabel3))
		})
	})

	dictPane := func(tab int, title, pill, headNote, help, saveLabel, savePath string, sig *ui.Signal[string], mono bool) {
		ui.Show(func() bool { return a.DictTab.Get() == tab }, func() {
			box := panelBox()
			box.Children(func() {
				panelHead(title, func() {
					countPill(pill)
					ui.Spacer()
					if headNote != "" {
						txt(headNote, s.FontSize(9.5), s.TextColor(colLabel3), s.NoWrap(true))
					}
				})
				ui.Column().Style(s.Padding(14), s.Direction(s.Vertical)).Children(func() {
					txt(help, s.FontSize(10), s.LineHeight(1.55), s.TextColor(colLabel3), s.Margin(0, 0, 10, 0))
					attrs := []s.Attr{s.MinHeight(250), s.MaxHeight(420)}
					if mono {
						attrs = append(attrs, s.Font(fontMono), s.FontSize(10.5))
					}
					textArea(sig, title, dictPlaceholder(tab), attrs...)
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(9), s.Margin(10, 0, 0, 0)).Children(func() {
						smallSecondary(saveLabel, a.saveDictionaries)
						txt(savePath, s.FontSize(9.5), s.TextColor(colLabel3))
					})
				})
			})
		})
	}

	dictPane(0, "术语表", "GPT 字典", "每行一条，原文与译文用 Tab 分隔",
		"写进这里的人名、地名与专有名词会作为术语表参与翻译，减少模型自由发挥。",
		"保存术语表", "保存到 dict/glossary.txt", a.DictGpt, true)
	dictPane(1, "翻译前替换", "作用于原文", "原文与替换文用 Tab 分隔",
		"在送入翻译前替换固定写法，适合统一人名与专有名词，避免模型改写。",
		"保存翻译前规则", "保存到 dict/pre.txt", a.DictBefore, true)
	dictPane(2, "翻译后校正", "作用于译文", "译文与校正文用 Tab 分隔",
		"在模型输出后统一校正译名，适合修正高频误译。",
		"保存翻译后规则", "保存到 dict/post.txt", a.DictAfter, true)

	ui.Show(func() bool { return a.DictTab.Get() == 3 }, func() {
		box := panelBox()
		box.Children(func() {
			panelHead("附加提示词", func() { countPill("翻译风格") })
			ui.Column().Style(s.Padding(14), s.Direction(s.Vertical)).Children(func() {
				txt("追加或覆盖翻译系统提示，用于语气、人称与风格约束。术语请优先写进术语表。",
					s.FontSize(10), s.LineHeight(1.55), s.TextColor(colLabel3), s.Margin(0, 0, 10, 0))
				textArea(a.ExtraPrompt, "附加提示词", "保持角色语气，口语化，避免书面腔。", s.MinHeight(250), s.MaxHeight(420))
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Margin(10, 0, 0, 0)).Children(func() {
					txt("提示词模式", s.FontSize(9.5), s.TextColor(colLabel3), s.NoWrap(true))
					segmentedString(a.PromptMode, "提示词处理方式", []string{"不修改", "追加", "覆盖"}, []string{"不修改", "追加", "覆盖"}, false)
					smallSecondary("保存提示词", a.saveDictionaries)
				})
			})
		})
	})
}

func dictPlaceholder(tab int) string {
	switch tab {
	case 0, 1:
		return "がっこう\t学校\n先輩\t前辈"
	case 2:
		return "電池\t电池\n先辈\t前辈"
	default:
		return "保持角色语气，口语化，避免书面腔。"
	}
}
