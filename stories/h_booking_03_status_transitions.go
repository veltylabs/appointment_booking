//go:build !wasm

package stories

import (
	"time"

	bookingui "github.com/veltylabs/appointment_booking/ui"
	"webtyp.com/apptest"
	"webtyp.com/lang"
)

var (
	clsResRow     = bookingui.NameReservationsView.Class(bookingui.PartResRow)
	clsResStatus  = bookingui.NameReservationsView.Class(bookingui.PartResStatus)
	clsResAction  = bookingui.NameReservationsView.Class(bookingui.PartResAction)
	textConfirm   = lang.Translate("Confirm").String()
	textCancel    = lang.Translate("Cancel").String()
	textNoShow    = lang.Translate("No show").String()
	textPending   = lang.Translate("Pending").String()
	textConfirmed = lang.Translate("Confirmed").String()
	textCancelled = lang.Translate("Cancelled").String()
)

// StatusTransitionsUpdateTheList: confirmar, cancelar y «no asistió» cambian el estado visible en «Reservas».
var StatusTransitionsUpdateTheList = apptest.Story[Given]{
	ID:   "H-BOOKING-03",
	Says: "Confirmar, cancelar y «no asistió» cambian el estado que se ve en la lista",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		loc, err := time.LoadLocation(g.Timezone)
		if err != nil {
			loc = time.UTC
		}
		now := time.Now().In(loc)
		today := now.Format("2006-01-02")
		todayWD := int(now.Weekday())

		g.OpenDay(admin, todayWD, "08:00", "20:00")
		g.AddSpecialty(admin, "md", "Medicina general")
		g.AddService(admin, "MD001", "Consulta médica", "25000")
		g.AddProfessional(admin, "12345678-5", "Dra. Ana Rojas", "Medicina general")
		EnableFirstServiceForStaff(admin, "30")
		EnableStaffDay(admin, todayWD)
		g.AddPatient(admin, "11222333-9", "Camila Soto")
		g.AddPatient(admin, "22222222-2", "Pedro Lagos")

		// Dos reservas hoy en estado PENDING (sin confirmar en el paso 6).
		BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "09:00", "11222333-9", "Camila Soto", g.PickExistingPatientInStep, false)
		// Navega a otra pantalla y vuelve para iniciar una segunda reserva limpia.
		admin.OpenScreen(bookingui.ReservationsID)
		BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "09:30", "22222222-2", "Pedro Lagos", g.PickExistingPatientInStep, false)

		// En «Reservas»: ambas aparecen pendientes; confirmar -> confirmada -> no asistió; cancelar -> cancelada.
		admin.OpenScreen(bookingui.ReservationsID)

		camila := admin.Find(clsResRow).WithText("Camila Soto")
		camila.ExpectVisible()
		camila.Child(clsResStatus).WithText(textPending).ExpectVisible()

		// Confirmar a Camila Soto.
		camila.Child(clsResAction).WithText(textConfirm).Click()
		camila.Child(clsResStatus).WithText(textConfirmed).ExpectVisible()

		// Marcar «No asistió» a Camila Soto.
		camila.Child(clsResAction).WithText(textNoShow).Click()
		camila.Child(clsResStatus).WithText(textNoShow).ExpectVisible()

		// Cancelar a Pedro Lagos (desde Pendiente).
		pedro := admin.Find(clsResRow).WithText("Pedro Lagos")
		pedro.ExpectVisible()
		pedro.Child(clsResStatus).WithText(textPending).ExpectVisible()
		pedro.Child(clsResAction).WithText(textCancel).Click()
		pedro.Child(clsResStatus).WithText(textCancelled).ExpectVisible()
	},
}
