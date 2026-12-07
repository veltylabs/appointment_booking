//go:build !wasm

// Package stories trae las historias de usuario de la reserva de horas (appointment_booking) y los ayudantes de
// agenda/servicios del profesional, hechos por sus propias pantallas. Corre con webtyp.com/apptest.
package stories

import (
	"strconv"

	appointmentbooking "github.com/veltylabs/appointment_booking"
	bookingui "github.com/veltylabs/appointment_booking/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/calendarslider"
	"webtyp.com/components/chipgrid"
	"webtyp.com/components/targetlist"
	"webtyp.com/components/weekgrid"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

const crudToggle = "cv-crudtoggle"

var (
	clsChip       = chipgrid.NameChipGrid.Class(chipgrid.PartChip)
	clsDay        = calendarslider.NameCalendarSlider.Class(calendarslider.PartDay)
	clsDayButton  = calendarslider.NameCalendarSlider.Class(calendarslider.PartDayButton)
	clsWeekCanvas = weekgrid.ClsCanvas
	clsWeekBand   = weekgrid.ClsBand
	clsFlowAction = bookingui.NameBookingFlow.Class(bookingui.PartFlowAction)
	clsTargetRow  = targetlist.NameTargetList.Class(targetlist.PartRow)

	textContinue       = lang.Translate("Continue").String()
	textConfirmBooking = lang.Translate("Confirm booking").String()
	textBookingDone    = lang.Translate("Booking confirmed").String()
	textNewBooking     = lang.Translate("New booking").String()
	textTimeJustTaken  = lang.Translate("That time was just taken").String()
)

// Given es lo que las historias de appointment_booking necesitan de otros dominios, armado por la app.
type Given struct {
	SetUpAdmin      func(ses *apptest.Session)
	SignInAdmin     func(ses *apptest.Session)
	OpenDay         func(admin *apptest.Session, day int, opens, closes string)
	AddSpecialty    func(admin *apptest.Session, prefix, name string)
	AddService      func(admin *apptest.Session, sku, name, price string)
	AddProfessional func(admin *apptest.Session, rut, name, specialty string)
	AddPatient      func(admin *apptest.Session, rut, name string)
	// FillNewPatientInStep busca un RUT inexistente en el paso 4 de la reserva, registra al paciente nuevo y avanza.
	FillNewPatientInStep func(ses *apptest.Session, rut, name, phone, email string)
	// PickExistingPatientInStep busca un paciente existente por RUT en el paso 4 de la reserva y avanza.
	PickExistingPatientInStep func(ses *apptest.Session, rut, name string)
	Timezone                  string
}

// All son las historias de usuario de la reserva de horas.
var All = apptest.Stories[Given]{
	DeskBooksFreeSlotWithNewPatient,
	TakenSlotNotOfferedAndRaceOneWins,
	StatusTransitionsUpdateTheList,
}

// EnableFirstServiceForStaff habilita el primer servicio activo del catálogo para el profesional recién creado
// (índice 1 en el selector; 0 es la administradora inicial) en «Servicios».
func EnableFirstServiceForStaff(admin *apptest.Session, durationMin string) {
	admin.OpenScreen(bookingui.PersonalServicesID)
	admin.ChooseOption("service-config-staff", 1)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open)
	admin.Check(appointmentbooking.EmployeeServiceConfig_.IsActive)
	admin.FillField(appointmentbooking.EmployeeServiceConfig_.DurationMin, durationMin)
	admin.ChooseOption(appointmentbooking.EmployeeServiceConfig_.ServiceId, 1)
	admin.Find(clsTargetRow).ExpectAtLeast(1)
	admin.FindButton(crudToggle).Click()
}

// EnableStaffDay activa el día de la semana (0 = domingo, 1 = lunes … 6 = sábado) en el patrón semanal del profesional
// recién creado (índice 1 en «Horario» de Personal) arrastrando una franja en la grilla semanal (weekgrid).
func EnableStaffDay(admin *apptest.Session, weekday int) {
	admin.OpenScreen(bookingui.ScheduleID)
	admin.ChooseOption("schedule-staff", 1)
	idx := (weekday + 6) % 7 // WeekOrder empieza en lunes (1 -> 0, ..., 0 -> 6)
	colX := (float64(idx) + 0.5) / 7.0
	admin.Find(clsWeekCanvas).DragThrough(
		apptest.Point{X: colX, Y: 0.10},
		apptest.Point{X: colX, Y: 0.90},
	)
	admin.Find(clsWeekBand).WithAttr("data-day", strconv.Itoa(weekday)).ExpectVisible()
}

// OpenBookingToSlots abre «Appointment booking» y elige especialidad, servicio y profesional hasta quedar en el paso 3 (calendario).
func OpenBookingToSlots(ses *apptest.Session, specialty, service, professional string) {
	ses.OpenScreen(bookingui.ID)
	ses.Find(clsChip).WithText(specialty).Click()
	ses.Find(clsChip).WithText(service).Click()
	ses.Find(clsChip).WithText(professional).Click()
}

// PickCalendarDate elige el día dateYYYYMMDD en el calendario del paso 3.
func PickCalendarDate(ses *apptest.Session, dateYYYYMMDD string) {
	ses.Find(clsDay).WithAttr("data-date", dateYYYYMMDD).Child(clsDayButton).Click()
}

// ExpectSlotVisible comprueba que la hora hourHHMM aparece como chip elegible en el paso 3.
func ExpectSlotVisible(ses *apptest.Session, hourHHMM string) {
	ses.Find(clsChip).WithText(hourHHMM).ExpectVisible()
}

// ExpectNoDayButton comprueba que el día dateYYYYMMDD no tiene botón seleccionable en el calendario (p. ej. feriado).
func ExpectNoDayButton(ses *apptest.Session, dateYYYYMMDD string) {
	ses.Find(calendarslider.NameCalendarSlider.Class(calendarslider.PartCollapsedCap)).Click()
	ses.Find(clsDay).WithAttr("data-date", dateYYYYMMDD).Child(clsDayButton).ExpectGone()
}

// BookSlot reserva una hora en «Appointment booking» para un paciente ya existente; si confirm es true confirma en el paso 6,
// si es false deja la reserva en estado PENDING tras crearla en el paso 5.
func BookSlot(ses *apptest.Session, specialty, service, professional, dateYYYYMMDD, hourHHMM, patientRut, patientName string, pickPatient func(*apptest.Session, string, string), confirm bool) {
	OpenBookingToSlots(ses, specialty, service, professional)
	PickCalendarDate(ses, dateYYYYMMDD)
	ses.Find(clsChip).WithText(hourHHMM).Click()
	pickPatient(ses, patientRut, patientName)
	ses.Find(clsFlowAction).WithText(textContinue).Click()
	if confirm {
		ses.Find(clsFlowAction).WithText(textConfirmBooking).Click()
		ses.ExpectPageText(textBookingDone)
		ses.Find(clsFlowAction).WithText(textNewBooking).Click()
	} else {
		// Espera a que el paso 6 aparezca (prueba de que la reserva PENDING ya fue creada en el servidor).
		ses.Find(clsFlowAction).WithText(textConfirmBooking).ExpectVisible()
	}
}
