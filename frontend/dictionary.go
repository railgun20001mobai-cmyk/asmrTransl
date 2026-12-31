package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/navigation"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	"github.com/egoist/mygo/ui"
)

// dictionaryPage edits the glossary, the replacements before and after
// translation, and the extra prompt.
func dictionaryPage(st *State) {
	layout.PageHeader("词典", layout.PageHeaderOptions{
		Subtitle: func() string { return "术语表会随请求发给模型；替换与校正在本地生效。" },
	})

	layout.Section("内容", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				navigation.PillTabs("词典分页", labelsOf(dictTabs), st.DictTab)
				ui.DynamicOn(st.DictTab.Get, func(tab string) {
					switch tab {
					case "翻译前替换":
						input.KeyValueField(st.Pre, input.KeyValueFieldOptions{
							Add:   "添加一条替换",
							Key:   "原文",
							Value: "替换为",
						})
					case "翻译后校正":
						input.KeyValueField(st.Post, input.KeyValueFieldOptions{
							Add:   "添加一条校正",
							Key:   "译文",
							Value: "改为",
						})
					case "提示词":
						layout.Stack(2, func() {
							typography.Caption("这里的文字会作为补充要求附在每次翻译请求后面。")
							input.AutoTextArea(st.Prompt, input.AutoTextAreaOptions{
								MinLines:    6,
								MaxLines:    20,
								Placeholder: "例如：人名保持原文；语气偏口语化。",
							})
						})
					default:
						input.KeyValueField(st.Glossary, input.KeyValueFieldOptions{
							Add:   "添加一个术语",
							Key:   "原文术语",
							Value: "译名",
						})
					}
				})
			})
		})
	})

	layout.Section("保存", func() {
		layout.Inline(2, func() {
			button.Solid("保存词典", st.SaveDictNow)
			button.Ghost("打开词典目录", st.OpenDictDir)
		})
	})
}
