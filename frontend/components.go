package frontend

import (
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Button variants.

var (
	btnBase = s.Of(
		s.Height(29), s.Padding(0, 12), s.Radius(8),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
		s.FontSize(11.5), s.FontWeight(s.Medium), s.NoWrap(true),
		s.Cursor(s.CursorPointer),
		ui.Animate(&ui.Transition{Animation: animFast}),
	)
	btnGhost = s.Of(btnBase,
		s.Background(s.Transparent), s.TextColor(colLabel2),
		s.Hover(s.Background(colHover), s.TextColor(colLabel)),
	)
	btnSecondary = s.Of(btnBase,
		s.Background(colFill), s.TextColor(colLabel),
		s.BorderWidth(0.5), s.BorderColor(colSepStrong),
		s.Hover(s.Background(colFill2)),
	)
	btnPrimary = s.Of(btnBase,
		s.Background(s.Palette.Accent), s.TextColor(s.Hex("#ffffff")), s.FontWeight(s.Semibold),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.10)}),
		s.Hover(s.Background(s.Palette.AccentHover)),
		s.Pressed(s.Background(s.Palette.AccentPressed)),
		s.Disabled(s.Opacity(0.48)),
	)
	btnSmall    = s.Of(s.Height(25), s.Padding(0, 9), s.FontSize(10.5), s.Radius(6))
	btnBlock    = s.Of(s.Width(s.Fill), s.Height(34), s.Radius(9), s.FontSize(12))
	btnTextBase = s.Of(
		s.Padding(3, 5), s.Radius(5), s.Background(s.Transparent), s.TextColor(colLabel3),
		s.FontSize(10.5), s.Cursor(s.CursorPointer), s.NoWrap(true),
		ui.Animate(&ui.Transition{Animation: animFast}),
		s.Hover(s.Background(colHover), s.TextColor(colLabel)),
	)
	btnIconBase = s.Of(
		s.Width(28), s.Height(28), s.Radius(7), s.Background(s.Transparent), s.TextColor(colLabel2),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		ui.Animate(&ui.Transition{Animation: animFast}),
		s.Hover(s.Background(colHover), s.TextColor(colLabel)),
		s.Pressed(s.Opacity(0.75)),
	)
)

type btnOption struct {
	small bool
	block bool
	attrs []s.Attr
}

func makeBtn(label string, svg *ui.SVG, onClick func(), base s.Attr, opt *btnOption) ui.Element {
	b := ui.ButtonBase().Label(label)
	if onClick != nil {
		b.OnClick(onClick)
	}
	attrs := []s.Attr{base}
	size := 14.0
	if opt != nil {
		if opt.small {
			attrs = append(attrs, btnSmall)
			size = 13
		}
		if opt.block {
			attrs = append(attrs, btnBlock)
		}
		attrs = append(attrs, opt.attrs...)
	}
	b.Style(attrs...)
	b.Children(func() {
		if svg != nil {
			ui.Icon(svg).Style(s.Width(size), s.Height(size))
		}
		if label != "" {
			ui.Text(label)
		}
	})
	return b
}

func ghostBtn(label string, svg *ui.SVG, onClick func(), attrs ...s.Attr) ui.Element {
	return makeBtn(label, svg, onClick, btnGhost, &btnOption{attrs: attrs})
}

func secondaryBtn(label string, svg *ui.SVG, onClick func(), attrs ...s.Attr) ui.Element {
	return makeBtn(label, svg, onClick, btnSecondary, &btnOption{attrs: attrs})
}

func smallSecondary(label string, onClick func(), attrs ...s.Attr) ui.Element {
	return makeBtn(label, nil, onClick, btnSecondary, &btnOption{small: true, attrs: attrs})
}

func smallGhost(label string, onClick func(), attrs ...s.Attr) ui.Element {
	return makeBtn(label, nil, onClick, btnGhost, &btnOption{small: true, attrs: attrs})
}

func primaryBtn(label string, onClick func(), block bool, attrs ...s.Attr) ui.Element {
	return makeBtn(label, nil, onClick, btnPrimary, &btnOption{block: block, attrs: attrs})
}

func textBtn(label string, onClick func()) ui.Element {
	b := ui.ButtonBase().Label(label).OnClick(onClick)
	b.Style(btnTextBase)
	b.Children(func() { ui.Text(label) })
	return b
}

func iconBtn(svg *ui.SVG, label string, onClick func(), size float32, attrs ...s.Attr) ui.Element {
	b := ui.ButtonBase().Label(label)
	if onClick != nil {
		b.OnClick(onClick)
	}
	base := []s.Attr{btnIconBase}
	if size > 0 && size != 28 {
		base = append(base, s.Width(size), s.Height(size))
	}
	base = append(base, attrs...)
	b.Style(base...)
	b.Children(func() { ui.Icon(svg).Style(s.Width(16), s.Height(16)) })
	return b
}

func txt(text string, attrs ...s.Attr) ui.Element {
	return ui.Text(text).Style(attrs...)
}

func heading(text string, size float32, weight s.Weight, attrs ...s.Attr) ui.Element {
	a := []s.Attr{s.Font(fontDsp), s.FontSize(size), s.FontWeight(weight), s.LineHeight(1.15), s.LetterSpacing(-0.5), s.TextColor(colLabel)}
	return ui.Text(text).Style(append(a, attrs...)...)
}

func pageHeader(title, desc string, actions func()) ui.Element {
	return ui.Row().Style(pageHead).Children(func() {
		ui.Column().Style(s.Gap(0), s.MinWidth(0)).Children(func() {
			heading(title, 26, s.Bold).Style(s.LetterSpacing(-0.8))
			if desc != "" {
				txt(desc, pageDesc, s.Margin(6, 0, 0, 0))
			}
		})
		if actions != nil {
			ui.Row().Style(s.Gap(7), s.Align(s.Center), s.Padding(3, 0, 0, 0), s.NoShrink(true)).Children(actions)
		}
	})
}

// Segmented controls use SegmentedBase with the web page's pill look.
func segmentedParts(sel *ui.Signal[int], label string, names []string, fill bool, dense bool, build func(i int)) ui.Element {
	n := len(names)
	parts := ui.SegmentedBase(sel)
	g := parts.Group
	g.Label(label)
	root := []s.Attr{
		s.Direction(s.Horizontal), s.Background(colFill), s.Radius(8), s.Padding(2), s.Gap(2),
	}
	if fill {
		root = append(root, s.Width(s.Fill), s.Align(s.Stretch))
	}
	g.Style(root...)
	g.Children(func() {
		for i := 0; i < n; i++ {
			idx := i
			seg := []s.Attr{
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(4),
				s.Cursor(s.CursorPointer),
				s.FontWeight(s.Medium), s.TextColor(colLabel2),
				s.Hover(s.TextColor(colLabel)),
				s.Checked(
					s.Background(colRaise), s.TextColor(colLabel), s.FontWeight(s.Semibold),
					s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.12)}),
				),
				ui.Animate(&ui.Transition{Animation: animFast}),
			}
			if dense {
				seg = append(seg, s.Height(21), s.Padding(0, 7), s.Radius(5), s.FontSize(9.5))
			} else {
				seg = append(seg, s.Height(25), s.Padding(0, 7), s.Radius(6), s.FontSize(10.5))
			}
			if fill {
				seg = append(seg, s.Grow(1), s.Basis(0))
			}
			el := parts.Segment()
			if idx < len(names) {
				el.Label(names[idx])
			}
			el.Style(seg...)
			el.Children(func() {
				if build != nil {
					build(idx)
				}
			})
		}
	})
	return g
}

func segmentedView(sel *ui.Signal[int], label string, items []string, fill bool) ui.Element {
	return segmentedParts(sel, label, items, fill, false, func(i int) {
		ui.Text(items[i])
	})
}

// Dropdown built on SelectBase so the trigger carries the web page's
// double label (name + code) and the popup has the same row style.

type choice struct {
	value string
	label string
	code  string
}

var (
	selectTriggerStyle = s.Of(
		s.Height(31), s.Padding(0, 9), s.Radius(8),
		s.Background(colCard2), s.BorderWidth(0.5), s.BorderColor(colSepStrong),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.TextColor(colLabel),
		s.Cursor(s.CursorPointer),
		ui.Animate(&ui.Transition{Animation: animFast}),
		s.Hover(s.BorderColor(s.Palette.Accent.Alpha(0.38)), s.Background(colCard)),
	)
	selectPopupStyle = s.Of(
		s.Padding(4), s.Radius(10), s.Background(colRaise), s.BorderWidth(0.5), s.BorderColor(colSep),
		s.MinWidth(190), s.Shadow(s.BoxShadow{Y: 18, Blur: 48, Color: ColPopShadow()}),
		// The popup layer clamps its height to the room left in the window.
		// Without scroll overflow, a long list (CrispASR backends, fonts)
		// would draw past the panel and off-screen instead of scrolling.
		s.Overflow(s.Scroll),
	)
	selectItemStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Height(29), s.Padding(0, 9), s.Radius(7),
		s.FontSize(11), s.TextColor(colLabel), s.Cursor(s.CursorPointer),
		s.Focused(s.Background(accentSoft())),
		s.Checked(s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold)),
	)
)

// ColPopShadow returns the popup shadow colour.
func ColPopShadow() s.Color { return s.LightDark(s.RGBA(20, 32, 52, 0.20), s.RGBA(0, 0, 0, 0.55)) }

func selectView(sel *ui.Signal[string], label string, choices func() []choice, attrs ...s.Attr) ui.Element {
	parts := ui.SelectBase(sel)
	tr := parts.Trigger
	tr.Label(label)
	tr.Style(append([]s.Attr{selectTriggerStyle}, attrs...)...)
	tr.Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(func() string {
				for _, c := range choices() {
					if c.value == sel.Get() {
						return c.label
					}
				}
				return "—"
			}).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.NoWrap(true))
			ui.Text(func() string {
				for _, c := range choices() {
					if c.value == sel.Get() {
						return c.code
					}
				}
				return ""
			}).Style(s.FontSize(9.5), s.TextColor(colLabel3), s.NoWrap(true))
		})
		ui.Spacer()
		ui.Icon(icChevron).Style(s.Width(13), s.Height(13), s.TextColor(colLabel3))
	})
	parts.Popup(func(p ui.Element) {
		p.Style(selectPopupStyle)
		for _, c := range choices() {
			c := c
			it := parts.Item(c.value)
			it.Label(strings.TrimSpace(c.label + " " + c.code))
			it.Style(selectItemStyle)
			it.Children(func() {
				ui.Text(c.label).Style(s.Grow(1), s.SingleLine(true))
				if c.code != "" {
					ui.Text(c.code).Style(s.FontSize(9.5), s.TextColor(colLabel3))
				}
				ui.Icon(icCheck).Style(s.Dynamic(func() s.Attr {
					if sel.Get() == c.value {
						return s.Of(s.Width(13), s.Height(13), s.TextColor(s.Palette.Accent))
					}
					return s.Of(s.Width(13), s.Height(13), s.Opacity(0))
				}))
			})
		}
	})
	return tr
}

// Switch is the web page's small pill toggle.
func switchView(sig *ui.Signal[bool], label string) ui.Element {
	sw := ui.SwitchBase(sig)
	sw.Label(label)
	sw.Style(
		s.Width(34), s.Height(21), s.Radius(99), s.Background(colFill2),
		s.Checked(s.Background(s.Palette.Accent)),
		ui.Animate(&ui.Transition{Animation: animSmooth}),
		s.Cursor(s.CursorPointer),
	)
	knob := s.Of(
		s.Position(s.Absolute), s.Left(2), s.Top(2), s.Width(17), s.Height(17), s.Radius(9),
		s.Background(s.Hex("#ffffff")),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.24)}),
		s.X(func() float32 {
			if sig.Get() {
				return 13
			}
			return 0
		}),
		ui.Animate(&ui.Transition{Animation: animSpring, Pose: true}),
	)
	sw.Children(func() { ui.Box().Style(knob) })
	return sw
}

// Stepper is the − value ＋ numeric control.
func stepperView(val *ui.Signal[float64], lo, hi, step float64, label string) ui.Element {
	box := s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(27), s.Radius(7),
		s.Background(colCard2), s.BorderWidth(0.5), s.BorderColor(colSepStrong), s.Overflow(s.Clip),
	)
	stepBtn := s.Of(
		s.Width(24), s.Height(27), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(colLabel2), s.FontSize(12),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colHover)),
	)
	return ui.Row().Label(label).Style(box).Children(func() {
		minus := ui.ButtonBase().Label("减少").OnClick(func() {
			val.Update(func(v float64) float64 { return math.Max(lo, v-step) })
		})
		minus.Style(stepBtn)
		minus.Children(func() { ui.Text("−") })
		ui.Text(func() string { return strconv.FormatInt(int64(math.Round(val.Get())), 10) }).
			Style(s.Width(38), s.TextAlign(s.Center), s.FontSize(11), s.TextColor(colLabel))
		plus := ui.ButtonBase().Label("增加").OnClick(func() {
			val.Update(func(v float64) float64 { return math.Min(hi, v+step) })
		})
		plus.Style(stepBtn)
		plus.Children(func() { ui.Text("＋") })
	})
}

// Input sty

var (
	inputStyle = s.Of(
		s.Height(31), s.Padding(0, 9), s.Radius(8),
		s.Background(colCard2), s.BorderWidth(0.5), s.BorderColor(colSepStrong),
		s.FontSize(11), s.TextColor(colLabel),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)),
		ui.Animate(&ui.Transition{Animation: animFast}),
	)
	textAreaStyle = s.Of(
		s.MinHeight(96), s.Padding(9, 10), s.Radius(9),
		s.Background(colCard2), s.BorderWidth(0.5), s.BorderColor(colSepStrong),
		s.FontSize(11), s.LineHeight(1.6), s.TextColor(colLabel),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)),
		ui.Animate(&ui.Transition{Animation: animFast}),
	)
	toolInputStyle = s.Of(inputStyle, s.FontSize(11), s.MinWidth(150))
)

func textInput(sig *ui.Signal[string], label, placeholder string, attrs ...s.Attr) *ui.TextInputElement {
	return textInputReactive(sig, label, func() string { return placeholder }, attrs...)
}

// textInputReactive builds a text field whose placeholder follows a
// function, for fields whose hint depends on another setting.
func textInputReactive(sig *ui.Signal[string], label string, placeholder func() string, attrs ...s.Attr) *ui.TextInputElement {
	t := ui.TextInput(sig)
	t.Label(label)
	t.Placeholder(placeholder)
	t.Style(append([]s.Attr{inputStyle}, attrs...)...)
	return t
}

func textArea(sig *ui.Signal[string], label, placeholder string, attrs ...s.Attr) *ui.TextAreaElement {
	t := ui.TextArea(sig)
	t.Label(label)
	t.Placeholder(placeholder)
	t.Style(append([]s.Attr{textAreaStyle}, attrs...)...)
	return t
}

// Field stacks a label above its control.
func field(label string, hint string, control func()) ui.Element {
	return ui.Column().Style(s.Gap(5), s.Margin(0, 0, 12, 0)).Children(func() {
		ui.Row().Style(s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(8)).Children(func() {
			txt(label, fieldLabel)
			if hint != "" {
				txt(hint, s.FontSize(9.5), s.FontWeight(s.Regular), s.TextColor(colLabel3))
			}
		})
		control()
	})
}

// Panel helpers.
func panelBox(attrs ...s.Attr) ui.Element {
	return ui.Column().Style(append([]s.Attr{cardStyle}, attrs...)...)
}

func panelHead(title string, extra func()) ui.Element {
	return ui.Row().Style(
		s.Height(42), s.Padding(0, 14), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colSep),
	).Children(func() {
		txt(title, s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(colLabel))
		if extra != nil {
			extra()
		}
	})
}

func countPill(text string) ui.Element {
	return ui.Box().Style(
		s.Height(18), s.Padding(0, 7), s.Radius(9), s.Background(colFill),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		txt(text, s.FontSize(10), s.TextColor(colLabel3))
	})
}

func noteBox(svg *ui.SVG, text string, attrs ...s.Attr) ui.Element {
	base := []s.Attr{
		s.Gap(7), s.Padding(9, 11), s.Margin(10, 15, 13, 15), s.Radius(8),
		s.Background(accentSoft()), s.Align(s.Start),
	}
	base = append(base, attrs...)
	return ui.Row().Style(base...).Children(func() {
		ui.Icon(svg).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.Accent), s.Margin(1, 0, 0, 0))
		ui.Text(text).Style(s.FontSize(9.5), s.LineHeight(1.5), s.TextColor(colLabel2), s.Grow(1))
	})
}

func dot(color s.Color, size float32) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size/2), s.Background(color))
}

// statusBadge is the small status pill in model cards. Its colour and
// label follow the shared readiness signals.
func statusBadge(ok func() bool, text func() string) ui.Element {
	row := ui.Row().Style(
		s.Height(18), s.Padding(0, 6), s.Radius(9), s.Gap(4), s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			if ok() {
				return s.Of(s.Background(colGreenSoft), s.TextColor(colGreen))
			}
			return s.Of(s.Background(colRedSoft), s.TextColor(colRed))
		}),
	)
	row.Children(func() {
		ui.Box().Style(
			s.Width(4), s.Height(4), s.Radius(2),
			s.Background(func() s.Color {
				if ok() {
					return colGreen
				}
				return colRed
			}),
		)
		ui.Text(text).Style(s.FontSize(9), s.FontWeight(s.Semibold), s.NoWrap(true))
	})
	return row
}

// segmentedString binds a string setting to SegmentedBase's int index.
func segmentedString(sig *ui.Signal[string], label string, values, labels []string, fill bool) ui.Element {
	idx := ui.NewSignal(indexOf(values, sig.Peek()))
	ui.Watch(func() string { return sig.Get() }, func(now, _ string) {
		i := indexOf(values, now)
		if idx.Peek() != i {
			idx.Set(i)
		}
	})
	ui.Watch(func() int { return idx.Get() }, func(now, _ int) {
		if now >= 0 && now < len(values) && values[now] != sig.Peek() {
			sig.Set(values[now])
		}
	})
	return segmentedParts(idx, label, labels, fill, false, func(i int) {
		ui.Text(labels[i])
	})
}

func indexOf(list []string, v string) int {
	for i, s := range list {
		if s == v {
			return i
		}
	}
	if len(list) > 0 {
		return 0
	}
	return -1
}
