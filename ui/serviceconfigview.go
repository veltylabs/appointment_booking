package ui

import (
	"webtyp.com/fmt"
	"webtyp.com/layout"
	"webtyp.com/layout/crudview"
	"webtyp.com/router"
	"webtyp.com/unixid"
	"webtyp.com/view"
	"webtyp.com/widget"

	. "webtyp.com/dom"
	. "webtyp.com/html"

	ab "github.com/veltylabs/appointment_booking"
)

// NameServiceConfigView es la identidad de widget de esta pestaña.
const NameServiceConfigView = widget.Name("serviceconfigview")

const PartServiceHeader = widget.Part("header")

var (
	clsServiceRoot   = NameServiceConfigView.Root()
	clsServiceHeader = NameServiceConfigView.Class(PartServiceHeader)
)

func (s *ServiceConfigView) WidgetName() widget.Name { return NameServiceConfigView }
func (s *ServiceConfigView) WidgetKind() widget.Kind { return widget.Region }

// NewServiceConfigView construye la pestaña "Servicios" de la pantalla Personal.
func NewServiceConfigView(caller router.Caller) Component {
	v := &ServiceConfigView{caller: caller}
	v.panel = NewNodes()
	v.asideList = NewNodes()
	v.asideFooter = NewNodes()
	v.picker = newStaffPicker(caller, func(string) { v.rebuildPanel() })
	return v
}

type ServiceConfigView struct {
	Element
	caller      router.Caller
	picker      *staffPicker
	panel       *SignalNodes
	asideList   *SignalNodes
	asideFooter *SignalNodes
	serviceOpts []fmt.KeyValue
}

// Aside entrega la tarjeta lateral de la pantalla (selector de profesional + lista de servicios + pie «+»).
// Cada ranura se construye al dibujar (layout.BuildWhenDrawn) para que Deck pueda desmontar y volver a montar la
// pantalla sin reutilizar nodos del montaje anterior.
func (s *ServiceConfigView) SecondaryCard() view.SecondaryCard {
	return view.SecondaryCard{
		Controls: layout.BuildWhenDrawn(func() Component {
			return Div().Set(clsServiceHeader.AsAttr()).Child(s.picker.render("service-config-staff"))
		}),
		List: layout.BuildWhenDrawn(func() Component {
			s.asideList = NewNodes()
			return Div().BindChildren(s.asideList)
		}),
		Footer: layout.BuildWhenDrawn(func() Component {
			s.asideFooter = NewNodes()
			return Div().BindChildren(s.asideFooter)
		}),
	}
}

func (s *ServiceConfigView) Init(_ Ctx) {
	if s.panel == nil {
		s.panel = NewNodes()
	}
}

// Activate recarga la lista de profesionales, los servicios del catálogo y el panel al abrir la pantalla.
func (s *ServiceConfigView) Activate() {
	if s.panel == nil {
		s.panel = NewNodes()
	}
	list := &ab.ServiceOptionList{}
	readFiltered(s.caller, &ab.ServiceOption{}, &ab.ServiceOption{}, list, func(err error) {
		if err == nil {
			opts := make([]fmt.KeyValue, 0, len(*list))
			for _, o := range *list {
				opts = append(opts, fmt.KeyValue{Key: o.Id, Value: o.Name})
			}
			s.serviceOpts = opts
		}
		s.picker.load(s.rebuildPanel)
	})
}

func (s *ServiceConfigView) rebuildPanel() {
	staffID := s.picker.sel.Get()
	if staffID == "" {
		s.panel.Set([]*Element{Div().Text("No hay profesionales registrados todavía.")})
		s.asideList.Set(nil)
		s.asideFooter.Set(nil)
		return
	}

	ids, err := unixid.NewUnixID()
	if err != nil {
		s.panel.Set([]*Element{Div().Text("Error interno: " + err.Error())})
		return
	}

	cv, err := crudview.New(crudview.Config{
		ParentID:  ID + ".services." + staffID,
		Presenter: ab.NewEmployeeServiceConfigView(s.caller, staffID, view.WithOptions(ab.EmployeeServiceConfig_.ServiceId, s.serviceOpts...)),
		IDs:       ids,
	})
	if err != nil {
		s.panel.Set([]*Element{Div().Text("Error interno: " + err.Error())})
		return
	}
	s.panel.Set([]*Element{Div().Child(cv)})
	cards := cv.Cards()
	if cards.SecondaryCard.List != nil {
		s.asideList.Set([]*Element{Div().Child(cards.SecondaryCard.List)})
	}
	if cards.SecondaryCard.Footer != nil {
		s.asideFooter.Set([]*Element{Div().Child(cards.SecondaryCard.Footer)})
	}
	cv.Activate()
}

func (s *ServiceConfigView) Render() *Element {
	// Deck desmonta y vuelve a montar la pantalla: reiniciar panel evita reinsertar el crudview del montaje anterior.
	s.panel = NewNodes()
	return Div().Set(clsServiceRoot.AsAttr()).BindChildren(s.panel)
}
