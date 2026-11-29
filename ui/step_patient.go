package ui

import (
	ab "github.com/veltylabs/appointment_booking"
	"webtyp.com/form"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/view"

	. "webtyp.com/dom"
	. "webtyp.com/html"
)

// guest son los datos que escribe quien reserva online: la ficha del paciente la resuelve el servidor al crear la
// reserva online.
type guest struct{ document, name, phone, email string }

// stepPatientForm es el paso 4. Mesón: el PatientStep que pasó la app (buscar o registrar al paciente). Online: el
// paciente escribe sus datos con form.New sobre OnlineReservation (UI_CONSISTENCY D5/D8). La reserva se crea en el
// resumen (paso 5).
type stepPatientForm struct {
	Element
	f          *BookingFlow
	errMsg     *SignalString
	onlineForm *form.Form
}

func newStepPatientForm(f *BookingFlow) *stepPatientForm {
	return &stepPatientForm{f: f, errMsg: NewString("")}
}

func (s *stepPatientForm) Render() *Element {
	if s.f.online {
		if s.onlineForm == nil {
			f, err := form.New(
				"online-patient",
				&ab.OnlineReservation{},
				s.f.ids,
				form.ShowField(
					ab.OnlineReservation_.DocumentNumber,
					ab.OnlineReservation_.Name,
					ab.OnlineReservation_.Email,
					ab.OnlineReservation_.Phone,
				),
			)
			if err != nil {
				s.errMsg.Set(err.Error())
				return stepBox().Child(errorLine(s.errMsg))
			}
			f.SubmitLabel(lang.Translate(textContinue).String()).
				NoResetOnSuccess().
				OnSubmit(func(rec model.Fielder, done func(error)) {
					r, ok := rec.(*ab.OnlineReservation)
					if !ok || r.DocumentNumber == "" || r.Name == "" {
						err := lang.Translate(textDocumentAndNameRequired)
						s.errMsg.Set(err.String())
						done(nil)
						return
					}
					s.errMsg.Set("")
					s.f.choice.guest = guest{
						document: r.DocumentNumber,
						name:     r.Name,
						phone:    r.Phone,
						email:    r.Email,
					}
					s.f.choice.patientName = r.Name
					done(nil)
					s.f.next(r.Name)
				})
			s.onlineForm = f
		}
		return stepBox().Child(errorLine(s.errMsg), s.onlineForm)
	}
	if s.f.steps.Patient != nil {
		box := stepBox().Child(s.f.steps.Patient.Render(s.choose))
		if s.f.steps.OpenForm != nil {
			formHost := Div()
			box.Child(
				Div().Set(clsFlowActions.AsAttr()).Child(
					actionButton("+ Nuevo cliente", nil, func() {
						comp := s.f.steps.OpenForm("client_directory", func(res view.RecordResult) {
							s.choose(res.ID, res.Label)
						}, func() {
							formHost.Text("")
						})
						if comp != nil {
							formHost.Child(comp)
						}
					}),
				),
				formHost,
			)
		}
		return box
	}
	return stepBox().Child(s.f.steps.OpenForm("client_directory", func(res view.RecordResult) {
		s.choose(res.ID, res.Label)
	}, nil))
}

func (s *stepPatientForm) show() {
	s.errMsg.Set("")
	if !s.f.online && s.f.steps.Patient != nil {
		s.f.steps.Patient.Reset()
	}
}

// choose fija el paciente y avanza al resumen.
func (s *stepPatientForm) choose(id, name string) {
	s.f.choice.patientID, s.f.choice.patientName = id, name
	s.f.next(name)
}
