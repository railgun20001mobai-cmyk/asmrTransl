package frontend

import (
	"github.com/ELY-Open-Source/CrychicUI/form"
)

// labeled puts a visible label and help text on a control that names
// itself only for assistive technology, as the choice controls and the
// number field do.
func labeled(label, help string, control func()) {
	form.FieldGroup(label, form.FieldGroupOptions{Help: help}, control)
}
