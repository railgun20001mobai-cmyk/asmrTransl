package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/motion"
	"github.com/egoist/mygo/ui"
)

// The app's motion standard, in one place.
//
// Every animation comes from CrychicUI's motion components and MyGo's
// transitions, so the whole app moves the same way and a change of feel
// is made here once. MyGo paces animation frames at the display's
// refresh rate (120 Hz and above on high-refresh screens) and solves
// transitions by wall-clock time, so the same motion looks the same at
// 60 Hz and at 120 Hz.
//
// The pieces in use:
//   - enterPage: a page slides in from below as it is shown.
//   - motion.Stagger: rows of a list arrive one after another.
//   - motion.ScrollReveal: rows rise in as they scroll into view.
//   - kit.Arrive: one card rises in as it first shows, in grids.
//   - kit.Press / kit.Lift, owned by the CrychicUI buttons and cards.

// enterPage slides a page in from below as it is shown.
func enterPage(content func()) ui.Element {
	return motion.SlideIn(motion.SlideInOptions{From: motion.Bottom}, content)
}
