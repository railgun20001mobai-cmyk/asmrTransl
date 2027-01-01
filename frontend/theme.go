// Package frontend is the native MyGo interface of asmrTransl.
//
// The pages follow the web interface the app used to embed in a WebView:
// the same eight sections, the same visual tokens, the same copy and the
// same small motions, drawn by MyGo's GPU renderer instead of a browser.
package frontend

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	fontUI   = "Segoe UI Variable Text, Segoe UI, Microsoft YaHei UI, Microsoft YaHei, sans-serif"
	fontDsp  = "Segoe UI Variable Display, Segoe UI, Microsoft YaHei UI, Microsoft YaHei, sans-serif"
	fontMono = "Cascadia Mono, Consolas, monospace"
)

// Colours of the web design tokens. Each pair follows the window theme
// through s.LightDark, so a theme switch needs no rebinding.
var (
	colWindowBg  = s.LightDark(s.Hex("#eef1f7"), s.Hex("#16171a"))
	colTitlebar  = s.LightDark(s.Hex("#f5f7fd"), s.Hex("#25262b"))
	colSidebar   = s.LightDark(s.Hex("#f1f4fc"), s.Hex("#222327"))
	colContent   = s.LightDark(s.Hex("#f5f5f7"), s.Hex("#1c1c1e"))
	colCard      = s.LightDark(s.Hex("#ffffff"), s.Hex("#2c2c2e"))
	colCard2     = s.LightDark(s.Hex("#fbfbfd"), s.Hex("#28282a"))
	colRaise     = s.LightDark(s.Hex("#ffffff"), s.Hex("#3a3a3c"))
	colLabel     = s.LightDark(s.Hex("#1d1d1f"), s.Hex("#f5f5f7"))
	colLabel2    = s.LightDark(s.Hex("#6e6e73"), s.Hex("#a1a1a6"))
	colLabel3    = s.LightDark(s.Hex("#8e8e93"), s.Hex("#8e8e93"))
	colSep       = s.LightDark(s.RGBA(60, 60, 67, 0.10), s.RGBA(255, 255, 255, 0.085))
	colSepStrong = s.LightDark(s.RGBA(60, 60, 67, 0.18), s.RGBA(255, 255, 255, 0.16))
	colFill      = s.LightDark(s.RGBA(118, 118, 128, 0.10), s.RGBA(120, 120, 128, 0.20))
	colFill2     = s.LightDark(s.RGBA(118, 118, 128, 0.18), s.RGBA(120, 120, 128, 0.30))
	colHover     = s.LightDark(s.RGBA(0, 0, 0, 0.035), s.RGBA(255, 255, 255, 0.045))
	colGreen     = s.LightDark(s.Hex("#34c759"), s.Hex("#30d158"))
	colGreenSoft = s.LightDark(s.RGBA(52, 199, 89, 0.13), s.RGBA(48, 209, 88, 0.14))
	colRed       = s.LightDark(s.Hex("#ff3b30"), s.Hex("#ff453a"))
	colRedSoft   = s.LightDark(s.RGBA(255, 59, 48, 0.11), s.RGBA(255, 69, 58, 0.14))
	colOrange    = s.LightDark(s.Hex("#ff9f0a"), s.Hex("#ff9f0a"))
	colPurple    = s.LightDark(s.Hex("#af52de"), s.Hex("#bf5af2"))
	colShadow    = s.LightDark(s.RGBA(20, 32, 52, 0.06), s.RGBA(0, 0, 0, 0.25))
	colTrack     = s.LightDark(s.RGBA(60, 60, 67, 0.09), s.RGBA(255, 255, 255, 0.10))
)

func accentSoft() s.Color { return s.Palette.Accent.Alpha(0.11) }

// Motion tokens, shared by every animated surface. The durations mirror
// the web page's --t-fast, --t-smooth and sidebar highlight.
var (
	animFast   = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}
	animSmooth = ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.EaseOut}
	animSpring = ui.Animation{Duration: 420 * time.Millisecond, Ease: ui.EaseOut}
	animNav    = ui.Animation{Duration: 190 * time.Millisecond, Ease: ui.CubicBezier(0.2, 0, 0, 1)}
)

// buildTheme returns a MyGo theme carrying the web page's palette.
func buildTheme(dark bool, accentHex string) *ui.Theme {
	var t ui.Theme
	if dark {
		t = *ui.DarkTheme()
	} else {
		t = *ui.LightTheme()
	}
	accent := s.Hex("#007aff")
	if dark {
		accent = s.Hex("#0a84ff")
	}
	if accentHex != "" {
		if c, err := s.ParseHex(accentHex); err == nil {
			accent = c
		}
	}
	t.Dark = dark
	t.Font = fontUI
	t.FontSize = 11.5
	t.Spacing = 4
	t.Radius = 8
	t.BorderStrong = colSepStrong
	t.FocusRingWidth = 2
	t.FocusRingOffset = 1
	t.ScrollbarWidth = 8
	t.Accent = accent
	t.Focus = accent.Alpha(0.40)
	t.Selection = accent.Alpha(0.26)
	if dark {
		t.Background = s.Hex("#1c1c1e")
		t.Surface = s.Hex("#2c2c2e")
		t.SurfaceHover = s.Hex("#353538")
		t.SurfacePressed = s.Hex("#3f3f43")
		t.Border = s.RGBA(255, 255, 255, 0.16)
		t.Text = s.Hex("#f5f5f7")
		t.TextMuted = s.Hex("#a1a1a6")
		t.AccentHover = s.Hex("#2090ff")
		t.AccentPressed = s.Hex("#0070e0")
		t.AccentText = s.Hex("#ffffff")
		t.Danger = s.Hex("#ff453a")
		t.Success = s.Hex("#30d158")
		t.Warning = s.Hex("#ff9f0a")
		t.Scrollbar = s.RGBA(255, 255, 255, 0.22)
		t.Inverse = s.Hex("#f5f5f7")
		t.InverseText = s.Hex("#1d1d1f")
	} else {
		t.Background = s.Hex("#f5f5f7")
		t.Surface = s.Hex("#ffffff")
		t.SurfaceHover = s.Hex("#f4f4f7")
		t.SurfacePressed = s.Hex("#e8e8ed")
		t.Border = s.RGBA(60, 60, 67, 0.18)
		t.Text = s.Hex("#1d1d1f")
		t.TextMuted = s.Hex("#6e6e73")
		t.AccentHover = s.Hex("#1a8cff")
		t.AccentPressed = s.Hex("#0066d6")
		t.AccentText = s.Hex("#ffffff")
		t.Danger = s.Hex("#ff3b30")
		t.Success = s.Hex("#34c759")
		t.Warning = s.Hex("#ff9f0a")
		t.Scrollbar = s.RGBA(118, 118, 128, 0.28)
		t.Inverse = s.Hex("#1d1d1f")
		t.InverseText = s.Hex("#ffffff")
	}
	return &t
}

// Shared static styles.
var (
	cardStyle = s.Of(
		s.Background(colCard),
		s.BorderWidth(0.5),
		s.BorderColor(colSep),
		s.Radius(14),
		s.Shadow(
			s.BoxShadow{Y: 1, Blur: 2, Color: colShadow},
			s.BoxShadow{Y: 10, Blur: 28, Color: colShadow},
		),
	)
	card2Style = s.Of(s.Background(colCard2), s.BorderWidth(0.5), s.BorderColor(colSep), s.Radius(10))
	rowStyle   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7))
	colStyle   = s.Of(s.Direction(s.Vertical))
	centerCol  = s.Of(s.Align(s.Center), s.Justify(s.Center))
)

// Field label above a control (11px, semibold).
var fieldLabel = s.Of(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colLabel2), s.LineHeight(1.3))

var (
	pageHead = s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(20), s.Margin(0, 0, 20, 0))
	pageH1   = s.Of(s.Font(fontDsp), s.FontSize(26), s.FontWeight(s.Bold), s.LineHeight(1.1), s.LetterSpacing(-0.7), s.TextColor(colLabel))
	pageDesc = s.Of(s.FontSize(12.5), s.LineHeight(1.45), s.TextColor(colLabel2))
)
