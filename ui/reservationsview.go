package ui

import (
	ab "github.com/veltylabs/appointment_booking"
	"webtyp.com/crud"
	. "webtyp.com/dom"
	"webtyp.com/events"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/time"
	"webtyp.com/widget"
)

// NameReservationsView es la identidad de widget de la pantalla «Reservas» del mesón.
const NameReservationsView = widget.Name("reservationsview")

const (
	PartResToolbar = widget.Part("toolbar")
	PartResList    = widget.Part("list")
	PartResRow     = widget.Part("row")
	PartResInfo    = widget.Part("info")
	PartResTime    = widget.Part("time")
	PartResPatient = widget.Part("patient")
	PartResMeta    = widget.Part("meta")
	PartResStatus  = widget.Part("status")
	PartResActions = widget.Part("actions")
	PartResAction  = widget.Part("action")
	PartResEmpty   = widget.Part("empty")
	PartResError   = widget.Part("error")
)

var (
	clsResRoot    = NameReservationsView.Root()
	clsResToolbar = NameReservationsView.Class(PartResToolbar)
	clsResList    = NameReservationsView.Class(PartResList)
	clsResRow     = NameReservationsView.Class(PartResRow)
	clsResInfo    = NameReservationsView.Class(PartResInfo)
	clsResTime    = NameReservationsView.Class(PartResTime)
	clsResPatient = NameReservationsView.Class(PartResPatient)
	clsResMeta    = NameReservationsView.Class(PartResMeta)
	clsResStatus  = NameReservationsView.Class(PartResStatus)
	clsResActions = NameReservationsView.Class(PartResActions)
	clsResAction  = NameReservationsView.Class(PartResAction)
	clsResEmpty   = NameReservationsView.Class(PartResEmpty)
	clsResError   = NameReservationsView.Class(PartResError)
)

const (
	textResDate            lang.Text = "Date"
	textResEmpty           lang.Text = "No reservations for this date"
	textResConfirm         lang.Text = "Confirm"
	textResCancel          lang.Text = "Cancel"
	textResNoShow          lang.Text = "No show"
	textResStatusPending   lang.Text = "Pending"
	textResStatusConfirmed lang.Text = "Confirmed"
	textResStatusCancelled lang.Text = "Cancelled"
	textResStatusNoShow    lang.Text = "No show"
	textResStatusCompleted lang.Text = "Completed"
	textResStatusConflict  lang.Text = "Conflict"
)

// ReservationsView es la pantalla «Reservas» de recepción: lista las reservas del día elegido y permite
// confirmar, cancelar o marcar «no asistió» según las transiciones válidas de la FSM.
type ReservationsView struct {
	Element

	caller  router.Caller
	zone    time.Zone
	date    *SignalString
	errMsg  *SignalString
	rows    *SignalNodes
	active  bool
	loadSeq int
}

func (v *ReservationsView) WidgetName() widget.Name { return NameReservationsView }
func (v *ReservationsView) WidgetKind() widget.Kind { return widget.Region }

// NewReservationsView construye la pantalla de listado y gestión de estados de reservas.
func NewReservationsView(caller router.Caller, zone time.Zone, notices events.Subscriber) *ReservationsView {
	v := &ReservationsView{
		caller: caller,
		zone:   zone,
		date:   NewString(""),
		errMsg: NewString(""),
		rows:   NewNodes(),
	}
	if notices != nil {
		if topic := crud.EntityChangedTopic((&ab.Reservation{}).ModelName()); topic != "" {
			notices.Subscribe(topic, func(events.Event) {
				if v.active {
					v.reload()
				}
			})
		}
	}
	return v
}

// Activate recarga las reservas del día elegido cada vez que se abre la pantalla.
func (v *ReservationsView) Activate() {
	v.active = true
	if v.date.Get() == "" {
		v.date.Set(v.zone.Date(time.NowUnix()))
	}
	v.reload()
}

func (v *ReservationsView) Render() *Element {
	// Deck desmonta y vuelve a montar la pantalla: reiniciar rows evita reinsertar nodos del montaje anterior.
	v.rows = NewNodes()
	dateInput := Input("date").
		Set(clsFlowInput.AsAttr()).
		Attr("name", "reservations-date").
		Bind(v.date).
		OnChange(func(e Event) {
			v.date.Set(e.TargetValue())
			v.reload()
		})
	toolbar := Div().Set(clsResToolbar.AsAttr()).
		Child(Label().Text(lang.Translate(textResDate).String()).Child(dateInput))
	return Div().Set(clsResRoot.AsAttr()).Child(
		toolbar,
		P().Set(clsResError.AsAttr()).Attr("role", "alert").BindText(v.errMsg),
		Div().Set(clsResList.AsAttr()).BindChildren(v.rows),
	)
}

func (v *ReservationsView) reload() {
	v.loadSeq++
	seq := v.loadSeq
	v.errMsg.Set("")
	list := ab.DeskReservationList{}
	readFiltered(v.caller, &ab.DeskReservation{}, &ab.DeskReservation{Date: v.date.Get()}, &list, func(err error) {
		if seq != v.loadSeq {
			return
		}
		if err != nil {
			v.errMsg.Set(err.Error())
			return
		}
		if len(list) == 0 {
			v.rows.Set([]*Element{P().Set(clsResEmpty.AsAttr()).Text(lang.Translate(textResEmpty).String())})
			return
		}
		nodes := make([]*Element, 0, len(list))
		for _, it := range list {
			nodes = append(nodes, v.buildRow(*it))
		}
		v.rows.Set(nodes)
	})
}

func (v *ReservationsView) buildRow(r ab.DeskReservation) *Element {
	patient := r.PatientName
	if r.PatientDocument != "" {
		patient += " · " + r.PatientDocument
	}
	meta := r.StaffName
	if r.ServiceName != "" {
		if meta != "" {
			meta += " · "
		}
		meta += r.ServiceName
	}
	info := Div().Set(clsResInfo.AsAttr()).Child(
		Strong().Set(clsResTime.AsAttr()).Text(r.TimeLabel),
		Span().Set(clsResPatient.AsAttr()).Text(patient),
		Span().Set(clsResMeta.AsAttr()).Text(meta),
	)
	badge := Span().Set(clsResStatus.AsAttr()).Text(reservationStatusLabel(r.Status))
	actions := Div().Set(clsResActions.AsAttr())
	switch r.Status {
	case ab.StatusPending:
		actions.Child(
			v.statusButton(r.Id, ab.StatusConfirmed, textResConfirm),
			v.statusButton(r.Id, ab.StatusCancelled, textResCancel),
		)
	case ab.StatusConfirmed:
		actions.Child(
			v.statusButton(r.Id, ab.StatusNoShow, textResNoShow),
			v.statusButton(r.Id, ab.StatusCancelled, textResCancel),
		)
	}
	// La clave incluye el estado para que dom reemplace la fila (insignia y acciones FSM) cuando cambia su estado.
	return Div().Set(clsResRow.AsAttr()).Key(r.Id + ":" + r.Status).Child(info, badge, actions)
}

func (v *ReservationsView) statusButton(id, nextStatus string, label lang.Text) *Element {
	return Button().
		Attr("type", "button").
		Set(clsResAction.AsAttr()).
		Text(lang.Translate(label).String()).
		OnClick(func(Event) { v.changeStatus(id, nextStatus) })
}

func (v *ReservationsView) changeStatus(id, nextStatus string) {
	v.errMsg.Set("")
	rec := &ab.Reservation{Id: id, Status: nextStatus}
	v.caller.Call(operation(rec, model.Update),
		&crud.UpdateArgs{IDs: []string{id}, Fields: []string{ab.Reservation_.Status}, Record: rec},
		nil, func(err error) {
			if err != nil {
				v.errMsg.Set(err.Error())
				return
			}
			v.reload()
		})
}

func reservationStatusLabel(status string) string {
	switch status {
	case ab.StatusPending:
		return lang.Translate(textResStatusPending).String()
	case ab.StatusConfirmed:
		return lang.Translate(textResStatusConfirmed).String()
	case ab.StatusCancelled:
		return lang.Translate(textResStatusCancelled).String()
	case ab.StatusNoShow:
		return lang.Translate(textResStatusNoShow).String()
	case ab.StatusCompleted:
		return lang.Translate(textResStatusCompleted).String()
	case ab.StatusConflicted:
		return lang.Translate(textResStatusConflict).String()
	default:
		return status
	}
}
