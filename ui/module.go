package ui

import "webtyp.com/lang"

// ID es la identidad de este módulo: prefijo de recurso RBAC en el servidor,
// ruta de navegación en el cliente. Compartido por svg.go y browser.go.
const ID = "appointment_booking"

// NavLabel es el texto visible en el menú de navegación para la pantalla
// diaria de reservas para recepción, distinta de "Personal" (administración):
// Horario y Servicios viven dentro de Personal.
//
// Se llama NavLabel (no Label) porque los archivos de este paquete
// dot-importan webtyp.com/html para sus elementos, y html.Label() ya usa
// ese nombre en el alcance de este paquete.
const NavLabel = "Appointment booking"

// ReservationsID y ReservationsLabel identifican la pantalla «Reservas» del mesón (listado del día y cambios de estado).
const (
	ReservationsID    = ID + ".list"
	ReservationsLabel = "Reservations"
)

// PersonalID es la identidad de la pantalla compuesta Personal.
const PersonalID = "personal"

// Identidad de las pantallas de Personal, para que la app las ponga en su menú.
//
// Ejemplo: Screens: []string{ui.ScheduleID, ui.PersonalServicesID}
const (
	ScheduleID         = PersonalID + "." + tabSchedule
	PersonalServicesID = PersonalID + "." + tabServices
)

// PersonalLabel es el texto visible de la pantalla Personal.
const PersonalLabel lang.Text = "Staff schedule"
