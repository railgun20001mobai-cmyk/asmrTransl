package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
)

// aboutPage tells what the app is, which version it is and where it comes
// from.
func aboutPage(st *State) {
	layout.PageHeader("关于", layout.PageHeaderOptions{
		Subtitle: func() string { return "离线 AI 视频字幕生成与翻译工具。" },
	})

	layout.Section("asmrTransl", func() {
		layout.Card(func() {
			layout.Stack(3, func() {
				layout.Inline(2, func() {
					typography.Title("asmrTransl 聆译")
					display.Version(appVersion)
				})
				typography.Paragraph("从视频下载、音频提取、听写打轴、字幕翻译到视频合成与字幕总结，" +
					"一站式完成；界面由 MyGo 原生绘制，组件来自 CrychicUI。")
				layout.Inline(2, func() {
					typography.ExternalLink("项目主页", "https://github.com/railgun20001mobai-cmyk/asmrTransl", typography.ExternalLinkOptions{})
					typography.ExternalLink("原版 VoiceTransl", "https://github.com/shinnpuru/VoiceTransl", typography.ExternalLinkOptions{})
					typography.ExternalLink("CrychicUI", "https://github.com/ELY-Open-Source/CrychicUI", typography.ExternalLinkOptions{})
				})
			})
		})
	})

	layout.Section("数据", func() {
		layout.Card(func() {
			layout.Stack(2, func() {
				typography.Caption("设置、词典、日志与缓存都在程序数据目录里。")
				layout.Inline(2, func() {
					button.Ghost("打开数据目录", func() { st.OpenPath(st.svc.DataDir()) })
					button.Ghost("打开程序目录", func() { st.OpenPath(st.svc.AppDir()) })
				})
			})
		})
	})

	layout.Section("声明", func() {
		layout.Card(func() {
			layout.Stack(2, func() {
				typography.Caption("本软件仅供学习交流使用，不得用于商业用途。翻译结果不保证准确，" +
					"使用本软件即代表自行承担相关风险。")
			})
		})
	})
}

// appVersion is the version the app reports.
const appVersion = "1.0.0"
