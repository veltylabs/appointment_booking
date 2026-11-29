//go:build !wasm

package stories

import (
	"time"

	"webtyp.com/apptest"
)

// DeskBooksFreeSlotWithNewPatient: la recepción reserva una hora libre con un paciente nuevo creado en el mismo paso.
var DeskBooksFreeSlotWithNewPatient = apptest.Story[Given]{
	ID:   "H-BOOKING-01",
	Says: "La recepción reserva una hora libre con un paciente nuevo creado en el mismo paso",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		nextMon := nextWeekday(time.Monday)
		g.OpenDay(admin, int(time.Monday), "08:00", "18:00")
		g.AddSpecialty(admin, "md", "Medicina general")
		g.AddService(admin, "MD001", "Consulta médica", "25000")
		g.AddProfessional(admin, "12345678-5", "Dra. Ana Rojas", "Medicina general")
		EnableFirstServiceForStaff(admin, "30")
		EnableStaffDay(admin, int(time.Monday))

		OpenBookingToSlots(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas")
		PickCalendarDate(admin, nextMon.Format("2006-01-02"))
		admin.Find(clsChip).WithText("09:00").Click()

		g.FillNewPatientInStep(admin, "11222333-9", "Camila Soto", "+56912345678", "camila@ejemplo.cl")

		// Paso 5 (Resumen): continuar crea la reserva.
		admin.Find(clsFlowAction).WithText(textContinue).Click()
		// Paso 6 (Confirmación): confirmar la reserva.
		admin.Find(clsFlowAction).WithText(textConfirmBooking).Click()
		admin.ExpectPageText(textBookingDone)
	},
}

func nextWeekday(wd time.Weekday) time.Time {
	now := time.Now().UTC()
	days := (int(wd) - int(now.Weekday()) + 7) % 7
	if days == 0 {
		days = 7
	}
	return now.AddDate(0, 0, days)
}
