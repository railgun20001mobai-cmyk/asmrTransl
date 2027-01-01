package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
)

type featureItem struct {
	ID, Icon, Title, Text string
}

var appFeatures = []featureItem{
	{"fetch", "download", "下载与提取", "粘贴视频链接或 BV 号下载，用 ffmpeg 提取音频与人声。"},
	{"asr", "mic", "听写打轴", "本地 CrispASR（Qwen3-ASR 与强制对齐）或在线转写接口。"},
	{"translate", "languages", "翻译与术语", "OpenAI 兼容接口或本地 llama-server，术语表与前后替换全程生效。"},
	{"separate", "audio-lines", "人声分离", "处理前先分离人声，让听写更干净。"},
	{"synth", "captions", "字幕合成", "硬字幕烧进画面，软字幕由播放器开关，也可给音频配上图片。"},
	{"summary", "sparkles", "字幕总结", "用同一套在线接口把长字幕整理成摘要。"},
}

// aboutPage tells what the app is, which version it is and where it comes
// from.
func aboutPage(st *State) {
	layout.Stack(4, func() {
		pageHead("关于", "离线 AI 视频字幕生成与翻译工具。", nil)

		twoPane(
			func() {
				mainColumn(func() {
					layout.Card(func() {
						layout.Stack(3, func() {
							layout.Inline(2, func() {
								display.Logo("subtitles", "asmrTransl")
								display.Version(appVersion)
							})
							typography.Lead("从视频下载、音频提取、听写打轴、字幕翻译到视频合成与字幕总结，一站式完成。")
							typography.Paragraph("界面由 MyGo 原生绘制，没有 HTML、JavaScript 或 WebView；所有页面与组件来自 CrychicUI，动效统一由 MyGo 的帧循环驱动。")
						})
					})

					layout.Section("能做什么", func() {
						layout.AutoGrid(float32(240), appFeatures, func(f featureItem) string { return f.ID }, func(f featureItem) {
							layout.Card(func() {
								display.Feature(f.Icon, f.Title, f.Text)
							})
						})
					})
				})
			},
			func() {
				railColumn(func() {
					railCard("link", "相关链接", func() {
						layout.Stack(3, func() {
							typography.ExternalLink("项目主页", "https://github.com/railgun20001mobai-cmyk/asmrTransl", typography.ExternalLinkOptions{})
							typography.ExternalLink("原版 VoiceTransl", "https://github.com/shinnpuru/VoiceTransl", typography.ExternalLinkOptions{})
							typography.ExternalLink("CrychicUI 组件库", "https://github.com/ELY-Open-Source/CrychicUI", typography.ExternalLinkOptions{})
							typography.ExternalLink("MyGo 框架", "https://github.com/egoist/mygo", typography.ExternalLinkOptions{})
						})
					})
					railCard("folder-open", "数据", func() {
						layout.Stack(3, func() {
							kv("数据目录", func() string { return st.svc.DataDir() })
							layout.Inline(2, func() {
								button.TextButton("打开数据目录", func() { st.OpenPath(st.svc.DataDir()) })
								button.TextButton("打开程序目录", func() { st.OpenPath(st.svc.AppDir()) })
							})
						})
					})
					railCard("info", "声明", func() {
						layout.Stack(2, func() {
							typography.Caption("本软件仅供学习交流使用，不得用于商业用途。翻译结果不保证准确，使用本软件即代表自行承担相关风险。")
							typography.Caption("许可：GPL-3.0-or-later")
						})
					})
				})
			},
		)
	})
}

// appVersion is the version the app reports.
const appVersion = "1.2.0"
