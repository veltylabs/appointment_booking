package buildassets

import (
	"github.com/veltylabs/appointment_booking/ui"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// scheduleCSS es el chrome de la pestaña "Schedule".
func scheduleCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.ScheduleView{}).
		Root(
			widgetstyle.Fill(),
		).
		Part(ui.PartHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}

// serviceConfigCSS es el chrome de la pestaña "Services".
func serviceConfigCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.ServiceConfigView{}).
		Root(
			widgetstyle.Fill(),
		).
		Part(ui.PartServiceHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}

// bookingFlowCSS es la reserva en 6 pasos: columna con aire, error y aviso
// visibles, formularios en columna, botón principal y panel final.
func bookingFlowCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.BookingFlow{}).
		// KeepSize: dentro del panel con scroll del shell, la reserva crece con
		// su contenido; si se encogiera, el calendario taparía los pasos de abajo.
		Root(widgetstyle.Stack(widgetstyle.Space4), widgetstyle.Pad(widgetstyle.Space4), widgetstyle.KeepSize()).
		Part(ui.PartFlowStep, widgetstyle.Stack(widgetstyle.Space3)).
		Part(ui.PartFlowError, widgetstyle.As(widgetstyle.DangerWash), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartFlowNotice, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartFlowField, widgetstyle.Stack(widgetstyle.Space1)).
		Part(ui.PartFlowCheck, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartFlowInput, widgetstyle.As(widgetstyle.Field), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.PadInline(widgetstyle.Space3), widgetstyle.ControlBox()).
		Part(ui.PartFlowActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartFlowAction, widgetstyle.Button(widgetstyle.Primary)).
		When(widget.Busy, ui.PartFlowAction, widgetstyle.As(widgetstyle.Inactive)).
		Part(ui.PartFlowTitle, widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartFlowFinal, widgetstyle.Stack(widgetstyle.Space3), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space4)).
		Stylesheet()
}

// reservationsCSS es el estilo de la pantalla «Reservations» del mesón.
func reservationsCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.ReservationsView{}).
		Root(widgetstyle.Stack(widgetstyle.Space4), widgetstyle.Pad(widgetstyle.Space4), widgetstyle.KeepSize()).
		Part(ui.PartResToolbar, widgetstyle.Row(widgetstyle.Space3), widgetstyle.CenterContent()).
		Part(ui.PartResList, widgetstyle.Stack(widgetstyle.Space2)).
		Part(ui.PartResRow, widgetstyle.Row(widgetstyle.Space3), widgetstyle.CenterContent(), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space3)).
		Part(ui.PartResInfo, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.Grow()).
		Part(ui.PartResTime, widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartResMeta, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartResStatus, widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartResActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartResAction, widgetstyle.Button(widgetstyle.Subtle)).
		Part(ui.PartResEmpty, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartResError, widgetstyle.As(widgetstyle.DangerWash), widgetstyle.FontSize(widgetstyle.TextSm)).
		Stylesheet()
}

// RenderCSS lo ejecuta sitec al construir: las cuatro hojas del paquete ui en una.
func RenderCSS() *css.Stylesheet {
	return css.NewStylesheet(scheduleCSS(), serviceConfigCSS(), bookingFlowCSS(), reservationsCSS())
}
