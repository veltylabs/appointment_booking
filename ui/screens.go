package ui

import (
	ab "github.com/veltylabs/appointment_booking"
	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/view"
)

const entityBusinessHours = "business_hours"

const (
	tabSchedule = "schedule"
	tabServices = "services"

	labelSchedule lang.Text = "Schedule"
	labelServices lang.Text = "Services"

	descBooking        lang.Text = "Medical and service appointments booked at the front desk and reception."
	descReservations   lang.Text = "The day's reservations, to confirm, cancel or mark as no-show."
	descOnline         lang.Text = "Online appointment booking for patients."
	descPersonal       lang.Text = "Staff management: working hours and the services each one offers."
	descSchedule       lang.Text = "Weekly working hours and their exceptions."
	descServicesConfig lang.Text = "Services, durations and prices for each professional."
)

// Screens declara las pantallas que este módulo ofrece al menú de la app. El tenant lo pone el servidor en cada
// operación: las pantallas no lo envían. Los pasos «paciente» y «cobro» de la reserva de mesón son de otros módulos:
// la app los arma y los pasa en steps. El paciente es obligatorio; sin Payment (una app sin cobros), una reserva cuyo servicio
// exige pago avisa que los pagos no están configurados.
func Screens(d view.BrowserDeps, steps Steps) []view.Screen {
	if steps.OpenForm == nil && d.OpenForm != nil {
		steps.OpenForm = d.OpenForm
	}
	if steps.Patient == nil && steps.OpenForm == nil {
		panic("appointment_booking/ui: Screens: Steps.Patient or view.BrowserDeps.OpenForm is required")
	}
	caller, zone, ids := d.Caller, d.Zone, d.IDs
	schedView := NewScheduleView(caller, zone, ids)
	if d.Notices != nil {
		if sv, ok := schedView.(*ScheduleView); ok {
			if topic := crud.EntityChangedTopic(entityBusinessHours); topic != "" {
				d.Notices.Subscribe(topic, func(events.Event) {
					if sv.active {
						sv.reload()
					}
				})
			}
		}
	}
	scheduleScreen := view.Screen{
		ID:          ScheduleID,
		Label:       labelSchedule,
		Icon:        PersonalID,
		Permission:  model.ResourceOf(&ab.WorkCalendarConfigModel),
		PrimaryCard: schedView,
		Help:        descSchedule,
	}

	svcView := NewServiceConfigView(caller)
	servicesScreen := view.Screen{
		ID:            PersonalServicesID,
		Label:         labelServices,
		Icon:          PersonalID,
		Permission:    model.ResourceOf(&ab.EmployeeServiceConfigModel),
		PrimaryCard:   svcView,
		SecondaryCard: svcView.(*ServiceConfigView).SecondaryCard(),
		Help:          descServicesConfig,
	}

	personalGroup := view.Screen{
		ID:       PersonalID,
		Label:    PersonalLabel,
		Icon:     PersonalID,
		Help:     descPersonal,
		Children: []view.Screen{scheduleScreen, servicesScreen},
	}

	bookingScreen := view.Screen{
		ID:          ID,
		Label:       lang.Text(NavLabel),
		Icon:        ID,
		Permission:  model.ResourceOf(&ab.ReservationModel),
		PrimaryCard: NewBookingView(caller, zone, ids, steps),
		Help:        descBooking,
	}

	reservationsScreen := view.Screen{
		ID:          ReservationsID,
		Label:       lang.Text(ReservationsLabel),
		Icon:        ID,
		Permission:  model.ResourceOf(&ab.ReservationModel),
		PrimaryCard: NewReservationsView(caller, zone, d.Notices),
		Help:        descReservations,
	}

	onlineScreen := view.Screen{
		ID:          OnlineID,
		Label:       lang.Text(OnlineLabel),
		Icon:        ID,
		Permission:  model.ResourceOf(&ab.OnlineReservationModel),
		PrimaryCard: newBookingFlow(caller, zone, ids, Steps{}, true),
		Help:        descOnline,
	}

	return []view.Screen{bookingScreen, reservationsScreen, personalGroup, onlineScreen}
}
