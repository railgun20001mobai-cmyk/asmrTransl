package frontend

import (
	_ "embed"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed icon.png
var iconPNG []byte

var appIcon, _ = ui.DecodeBitmap(iconPNG)

type linkCardDef struct {
	icon  *ui.SVG
	title string
	desc  string
	url   string
}

func sectionHead(title, desc string) ui.Element {
	return ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(16),
		s.Margin(26, 0, 10, 0), s.Width(s.Fill),
	).Children(func() {
		txt(title, s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(colLabel))
		txt(desc, s.FontSize(11), s.TextColor(colLabel3), s.TextAlign(s.End))
	})
}

func linkCard(c linkCardDef) ui.Element {
	var el ui.Element
	if c.url == "" {
		el = ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(12, 14), s.Radius(10),
			s.Background(colCard), s.BorderWidth(0.5), s.BorderColor(colSep), s.Grow(1), s.Basis(0), s.MinWidth(0),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(20, 32, 52, 0.04)}, s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(20, 32, 52, 0.045)}),
		)
	} else {
		b := ui.ButtonBase().Label(c.title).OnClick(func() {
			ui.Current().OpenURL(c.url)
		})
		b.Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(12, 14), s.Radius(10),
			s.Background(colCard), s.BorderWidth(0.5), s.BorderColor(colSep), s.Grow(1), s.Basis(0), s.MinWidth(0),
			s.Cursor(s.CursorPointer),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(20, 32, 52, 0.04)}, s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(20, 32, 52, 0.045)}),
			ui.Animate(&ui.Transition{Animation: animFast}),
			s.Hover(s.Y(-1), s.BorderColor(s.Palette.Accent.Alpha(0.26))),
		)
		el = b
	}
	el.Children(func() {
		ui.Box().Style(
			s.Width(30), s.Height(30), s.Radius(8), s.Background(colFill), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		).Children(func() {
			ui.Icon(c.icon).Style(s.Width(15), s.Height(15), s.TextColor(colLabel2))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			txt(c.title, s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(colLabel))
			ui.Text(c.desc).Style(s.FontSize(9.5), s.LineHeight(1.45), s.TextColor(colLabel3))
		})
		if c.url != "" {
			ui.Icon(icExternal).Style(s.Width(13), s.Height(13), s.TextColor(colLabel3))
		}
	})
	return el
}

func linkGrid(cards []linkCardDef) ui.Element {
	return ui.Column().Style(s.Direction(s.Vertical), s.Gap(10), s.Width(s.Fill)).Children(func() {
		for i := 0; i < len(cards); i += 2 {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(10), s.Width(s.Fill)).Children(func() {
				linkCard(cards[i])
				if i+1 < len(cards) {
					linkCard(cards[i+1])
				}
			})
		}
	})
}

func aboutPage(a *App) {
	pageHeader("关于", "本地优先的字幕生成与翻译工具：听写、翻译、合成都在这一个窗口里完成。", func() {
		ghostBtn("项目主页", icExternal, func() {
			a.openExternal("https://github.com/railgun20001mobai-cmyk/asmrTransl")
		})
	})

	hero := panelBox()
	hero.Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(16), s.Padding(20)).Children(func() {
			ui.Box().Style(
				s.Width(62), s.Height(62), s.Radius(15), s.Overflow(s.Clip), s.Background(colCard),
				s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(20, 32, 52, 0.06)},
					s.BoxShadow{Y: 8, Blur: 20, Color: s.Palette.Accent.Alpha(0.18)}),
			).Children(func() {
				ui.Image(appIcon).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				heading("asmrTransl", 21, s.Bold, s.LetterSpacing(-0.6))
				ui.Text("用 Go 与 MyGo 重写的 VoiceTransl：把视频、音频或字幕留在本机完成听写、术语翻译与字幕合成。模型可以离线运行，也可以接入兼容 OpenAI 的在线接口。").
					Style(s.FontSize(11.5), s.LineHeight(1.55), s.TextColor(colLabel2), s.MaxWidth(520), s.Margin(4, 0, 0, 0))
				ui.Row().Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(6), s.Margin(8, 0, 0, 0)).Children(func() {
					metaPill(a.Version.Peek())
					metaPill("GPL-3.0")
					metaPill("Go · MyGo · CrispASR · llama.cpp")
				})
			})
			secondaryBtn("开始使用", nil, func() { a.Page.Set("workbench") })
		})
	})

	sectionHead("能做什么", "按“工作台 → 任务队列 → 词典 → 模型 → 工具”的顺序使用。")
	linkGrid([]linkCardDef{
		{icWave, "听写与对齐", "CrispASR 本地 GGUF 模型，配合强制对齐生成逐字时间轴；支持“听写 + 翻译 / 仅听写 / 仅翻译”三种处理方式。", ""},
		{icLanguage, "翻译", "在线走兼容 OpenAI 的接口，内置常用服务商的地址映射，也可以用 custom 填任意地址；本地自动拉起 llama-server。术语表、前后替换与附加提示词都会生效。", ""},
		{icSub, "字幕与工具", "输出 SRT / LRC 的原文、译文或双语字幕；工具页提供人声分离、视频切片、硬字幕 / 软字幕合成、音频合成与字幕总结。", ""},
		{icQueue, "队列与设置", "批处理队列可取消、重试；并发翻译（0 为串行）、使用输入目录、完成后关机等选项按需开启。", ""},
	})

	sectionHead("使用提示", "第一次使用前看一眼，能少走些弯路。")
	linkGrid([]linkCardDef{
		{icCheck, "先用“模型”页确认就绪", "听写、强制对齐与翻译模型都在这一页；每张卡片带“测试”按钮，可以单独验证能否工作。", ""},
		{icFolder, "模型与外部程序可放在任意目录", "在“设置 → 存储”查看或打开模型根目录、交换 ffmpeg / yt-dlp 等程序位置，不必和程序放在一起。", ""},
		{icStorage, "设置与词典随用户保存", "设置、词典与日志保存在程序文件夹的 data/，产出默认写到 output/，不占用系统盘；覆盖安装或移动程序都不会丢失。", ""},
		{icSub, "处理前后都能改字幕", "处理前可用词典做术语表与前后替换；仅翻译模式可直接读取已有字幕，工具页还能把字幕压进视频。", ""},
	})

	sectionHead("链接", "源码、反馈与上游项目。")
	linkGrid([]linkCardDef{
		{icBook, "本项目源码", "railgun20001mobai-cmyk / asmrTransl", "https://github.com/railgun20001mobai-cmyk/asmrTransl"},
		{icInfo, "问题反馈", "提交 issue 说明问题与复现步骤", "https://github.com/railgun20001mobai-cmyk/asmrTransl/issues"},
		{icHeart, "上游项目", "shinnpuru / VoiceTransl", "https://github.com/shinnpuru/VoiceTransl"},
		{icLock, "许可证", "GNU GPL-3.0", "https://www.gnu.org/licenses/gpl-3.0.html"},
	})
	noteBox(icInfo, "asmrTransl 基于 VoiceTransl 重构并遵循 GPL-3.0：听写、对齐、翻译与 UVR 模型以及 ffmpeg、yt-dlp 等外部程序需自行准备，可在“设置”或“模型”页调整目录。",
		s.Margin(12, 0, 0, 0))
}

func metaPill(text string) ui.Element {
	return ui.Box().Style(s.Background(colFill), s.Radius(5), s.Padding(2, 6)).Children(func() {
		txt(text, s.FontSize(9.5), s.TextColor(colLabel3))
	})
}
