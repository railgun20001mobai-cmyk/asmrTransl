package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/data"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/navigation"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dictionaryPage edits the glossary, the replacements before and after
// translation, and the extra prompt.
func dictionaryPage(st *State) {
	layout.Stack(4, func() {
		pageHead("词典", "术语表会随请求发给模型；替换与校正在本地生效。", func() {
			button.Ghost("打开词典目录", st.OpenDictDir)
			button.Solid("保存词典", st.SaveDictNow)
		})

		twoPane(
			func() {
				mainColumn(func() {
					sectionCard("book-open", "词典内容", "在上方分页间切换，修改后点右上角的“保存词典”。", func() {
						layout.Stack(3, func() {
							navigation.PillTabs("词典分页", labelsOf(dictTabs), st.DictTab)
							ui.DynamicOn(st.DictTab.Get, func(tab string) {
								switch tab {
								case "翻译前替换":
									ruleEditor("原文", "替换为", st.Pre)
								case "翻译后校正":
									ruleEditor("译文", "改为", st.Post)
								case "提示词":
									layout.Stack(2, func() {
										typography.Caption("这里的文字会作为补充要求附在每次翻译请求后面。")
										input.AutoTextArea(st.Prompt, input.AutoTextAreaOptions{
											MinLines:    8,
											MaxLines:    20,
											Placeholder: "例如：人名保持原文；语气偏口语化。",
										})
									})
								default:
									ruleEditor("原文术语", "译名", st.Glossary)
								}
							})
						})
					})
				})
			},
			func() {
				railColumn(func() {
					data.StatList("词条统计", func() []data.Stat {
						return []data.Stat{
							{ID: "glossary", Label: "术语表", Value: int64(len(st.Glossary.Get())), Unit: "条"},
							{ID: "pre", Label: "翻译前替换", Value: int64(len(st.Pre.Get())), Unit: "条"},
							{ID: "post", Label: "翻译后校正", Value: int64(len(st.Post.Get())), Unit: "条"},
							{ID: "prompt", Label: "补充提示词", Value: int64(len([]rune(st.Prompt.Get()))), Unit: "字"},
						}
					})
					railCard("lightbulb", "它们怎样生效", func() {
						layout.Stack(3, func() {
							tipBlock("术语表", "原文术语与译名成对出现，翻译时随请求发给模型，适合人名、专有名词。")
							tipBlock("翻译前替换", "在送给翻译之前先把原文里的写法换掉，适合统一称呼或修正听写。")
							tipBlock("翻译后校正", "拿到译文后按规则再做一次替换，适合固定译名的收尾。")
							tipBlock("补充提示词", "附在每次翻译请求末尾的要求，例如语气、称呼或格式偏好。")
						})
					})
				})
			},
		)
	})
}

func ruleEditor(keyLabel, valueLabel string, rows *ui.Signal[[]input.KeyValueRow]) {
	input.KeyValueField(rows, input.KeyValueFieldOptions{
		Add:   "添加一条",
		Key:   keyLabel,
		Value: valueLabel,
	})
}

// tipBlock is a short explanation with a bold lead.
func tipBlock(title, text string) ui.Element {
	return ui.Column().BaseStyle(s.Gap(1)).Children(func() {
		ui.Text(title).Style(s.FontWeight(s.Bold))
		typography.Caption(text)
	})
}
