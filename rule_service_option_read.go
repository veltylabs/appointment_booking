package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Read responde la lectura de service_option: los servicios activos del catálogo para elegir en «Personal → Servicios».
func (p *ServiceOption) Read(a crud.CurrentUser, filter *ServiceOption, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	list := ServiceOptionList{}
	if m.serviceOptions == nil {
		return &list, nil
	}
	options, err := m.serviceOptions.ServiceOptions(m.tenantID)
	if err != nil {
		return nil, err
	}
	for _, o := range options {
		list = append(list, &ServiceOption{Id: o.Key, Name: o.Value})
	}
	return &list, nil
}
