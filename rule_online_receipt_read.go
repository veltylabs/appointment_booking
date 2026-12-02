package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Read responde el comprobante de la vuelta del pago: una fila para el id de pago que trae la URL, la primera vez y
// dentro de OnlineReceiptSeconds; ninguna en cualquier otro caso (un id adivinado, ya mostrado o vencido), sin decir
// por qué, para no confirmar que un id existe.
func (p *OnlineReceipt) Read(a crud.CurrentUser, filter *OnlineReceipt, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	receipt, ok, err := m.takeOnlineReceipt(filter.PaymentId)
	if err != nil || !ok {
		return &OnlineReceiptList{}, err
	}
	return &OnlineReceiptList{&receipt}, nil
}
