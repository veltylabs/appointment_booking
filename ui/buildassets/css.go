//go:build !wasm

package ui

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS es el chrome de la pestaña "Horario".
func (s *ScheduleView) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(s).
		Root(
			widgetstyle.Fill(),
		).
		Part(PartHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}

// RenderCSS es el chrome de la pestaña "Servicios".
func (s *ServiceConfigView) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(s).
		Root(
			widgetstyle.Fill(),
		).
		Part(PartServiceHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}

// RenderCSS es la reserva en 6 pasos: columna con aire, error y aviso
// visibles, formularios en columna, botón principal y panel final.
func (f *BookingFlow) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(f).
		// KeepSize: dentro del panel con scroll del shell, la reserva crece con
		// su contenido; si se encogiera, el calendario taparía los pasos de abajo.
		Root(widgetstyle.Stack(widgetstyle.Space4), widgetstyle.Pad(widgetstyle.Space4), widgetstyle.KeepSize()).
		Part(PartFlowStep, widgetstyle.Stack(widgetstyle.Space3)).
		Part(PartFlowError, widgetstyle.As(widgetstyle.DangerWash), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartFlowNotice, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartFlowField, widgetstyle.Stack(widgetstyle.Space1)).
		Part(PartFlowCheck, widgetstyle.Row(widgetstyle.Space2)).
		Part(PartFlowInput, widgetstyle.As(widgetstyle.Field), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.PadInline(widgetstyle.Space3), widgetstyle.ControlBox()).
		Part(PartFlowActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(PartFlowAction, widgetstyle.Button(widgetstyle.Primary)).
		When(widget.Busy, PartFlowAction, widgetstyle.As(widgetstyle.Inactive)).
		Part(PartFlowTitle, widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(PartFlowFinal, widgetstyle.Stack(widgetstyle.Space3), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space4)).
		Stylesheet()
}

// RenderCSS es el estilo de la pantalla «Reservas» del mesón.
func (v *ReservationsView) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(v).
		Root(widgetstyle.Stack(widgetstyle.Space4), widgetstyle.Pad(widgetstyle.Space4), widgetstyle.KeepSize()).
		Part(PartResToolbar, widgetstyle.Row(widgetstyle.Space3), widgetstyle.CenterContent()).
		Part(PartResList, widgetstyle.Stack(widgetstyle.Space2)).
		Part(PartResRow, widgetstyle.Row(widgetstyle.Space3), widgetstyle.CenterContent(), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space3)).
		Part(PartResInfo, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.Grow()).
		Part(PartResTime, widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(PartResMeta, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartResStatus, widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(PartResActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(PartResAction, widgetstyle.Button(widgetstyle.Subtle)).
		Part(PartResEmpty, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartResError, widgetstyle.As(widgetstyle.DangerWash), widgetstyle.FontSize(widgetstyle.TextSm)).
		Stylesheet()
}
