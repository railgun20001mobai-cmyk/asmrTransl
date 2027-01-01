package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// railWidth is the width of the dashboard column on the right.
const railWidth = 288

// pageHead draws the page title, its subtitle and the actions on one
// row, so that the main command of a page sits at its top right.
func pageHead(title, subtitle string, actions func()) {
	layout.PageHeader(title, layout.PageHeaderOptions{
		Subtitle: func() string { return subtitle },
		Actions:  actions,
	})
}

// pageHeadLive is pageHead with a subtitle that follows the state.
func pageHeadLive(title string, subtitle func() string, actions func()) {
	layout.PageHeader(title, layout.PageHeaderOptions{
		Subtitle: subtitle,
		Actions:  actions,
	})
}

// twoPane lays the working column on the left and the dashboard rail on
// the right. The rail is a fixed width so its widgets stay aligned from
// page to page; the main column takes the rest.
func twoPane(main, rail func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(main)
		ui.Column().Style(s.Width(railWidth), s.NoShrink(true)).Children(rail)
	})
}

// mainColumn stacks the cards of a page's working column.
func mainColumn(content func()) ui.Element {
	return ui.Column().BaseStyle(s.Gap(16)).Style(s.Width(s.Fill), s.MinWidth(0)).Children(content)
}

// railColumn stacks the dashboard widgets of the right rail.
func railColumn(content func()) ui.Element {
	return ui.Column().BaseStyle(s.Gap(16)).Style(s.Width(s.Fill)).Children(content)
}

// cardHead is the icon and title at the top of a card.
func cardHead(iconName, title string) ui.Element {
	return layout.Inline(2, func() {
		ui.Icon(icon.Must(iconName)).Style(s.Size(16, 16), s.TextColor(s.Palette.Accent))
		typography.Heading(title, 4)
	})
}

// railCard is a card of the dashboard rail with an icon and title.
func railCard(iconName, title string, body func()) ui.Element {
	return layout.Card(func() {
		layout.Stack(3, func() {
			cardHead(iconName, title)
			body()
		})
	})
}

// sectionCard is a card of the main column with an icon, title and a
// one-line explanation under the title.
func sectionCard(iconName, title, note string, body func()) ui.Element {
	return layout.Card(func() {
		layout.Stack(3, func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				cardHead(iconName, title)
				if note != "" {
					typography.Caption(note)
				}
			})
			body()
		})
	})
}

// fieldCell is one field of a responsive row.
type fieldCell struct {
	ID   string
	Draw func()
}

// cell names one field of a row.
func cell(id string, draw func()) fieldCell {
	return fieldCell{ID: id, Draw: draw}
}

// fields lays fields in equal columns that stack when the column is
// narrower than minWidth.
func fields(minWidth float32, list ...fieldCell) ui.Element {
	return layout.Responsive(minWidth, list,
		func(c fieldCell) string { return c.ID },
		func(c fieldCell) { c.Draw() })
}
