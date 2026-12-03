// Package controls provides compact, theme-independent Asuka Web layouts.
package controls

import (
	"github.com/egoist/asuka/fonts"
	"github.com/egoist/asuka/ui"
)

// Split keeps supporting content and actions aligned on the same horizontal axis.
// The leading side can wrap long content while the trailing action remains legible.
func Split(leading, trailing ui.Node) ui.Node {
	return ui.Row(ui.Style{Gap: 8, Align: ui.AlignCenter, Justify: ui.JustifySpaceBetween},
		ui.Column(ui.Style{Grow: 1, Shrink: 1, MinWidth: ui.Pt(0)}, leading),
		trailing,
	)
}

// Flow keeps related controls on one line when space permits.
func Flow(children ...ui.Node) ui.Node {
	return ui.Row(ui.Style{Gap: 8, Align: ui.AlignCenter, Wrap: true}, children...)
}

// ActionStyle keeps primary actions prominent and secondary actions compact.
func ActionStyle(size float32, variant ui.ButtonVariant, ink, surface, control ui.Color) ui.Style {
	style := ui.Style{
		Font:      fonts.System(size).Weighted(fonts.Semibold),
		MinHeight: ui.Pt(36), Color: ink, CornerRadius: 10,
		Padding: ui.Symmetric(4, 12),
	}
	switch variant {
	case ui.ButtonFilled:
		style.MinHeight = ui.Pt(44)
		style.Background = ink
		style.Color = surface
	case ui.ButtonGray:
		style.Background = control
	}
	return style
}
