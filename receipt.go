package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/crypto/rand"
	"webtyp.com/model"
	"webtyp.com/storage"
	"webtyp.com/time"
)

// PaymentIdBytes es la entropía del id de un pago online: va en la URL de vuelta de la pasarela y es la única llave del
// comprobante público, así que no se puede adivinar (128 bits; 22 caracteres, dentro de los 26 de la orden de Webpay).
const PaymentIdBytes = 16

// newPaymentId es el id aleatorio del pago de una reserva online.
func newPaymentId() (string, error) { return rand.SecretN(PaymentIdBytes) }

// takeOnlineReceipt busca la reserva online del pago paymentId y, si su comprobante no se mostró y no venció, lo marca
// mostrado y lo devuelve con lo que se reservó: profesional, servicio, hora y monto; nunca datos de la persona.
func (m *Module) takeOnlineReceipt(paymentId string) (OnlineReceipt, bool, error) {
	if paymentId == "" {
		return OnlineReceipt{}, false, nil
	}
	var found *OnlineReservation
	err := m.store.ReadAll(func() model.Model { return &OnlineReservation{} }, crud.Query{Conditions: []storage.Condition{storage.Eq(OnlineReservation_.PaymentId, paymentId)}}, func(row model.Model) {
		found = row.(*OnlineReservation)
	})
	if err != nil || found == nil || found.ReceiptShown {
		return OnlineReceipt{}, false, err
	}
	if time.NowNano() > found.CreatedAt+OnlineReceiptSeconds.Nano() {
		return OnlineReceipt{}, false, nil
	}
	found.ReceiptShown = true
	if err := m.store.UpdateFields(found, found.Id, []string{OnlineReservation_.ReceiptShown}); err != nil {
		return OnlineReceipt{}, false, err
	}
	receipt := OnlineReceipt{PaymentId: paymentId, SlotTimeUtc: found.SlotTimeUtc}
	offers, err := m.ListBookableServices(m.tenantID, "")
	if err != nil {
		return OnlineReceipt{}, false, err
	}
	for _, o := range offers {
		if o.OfferId == found.EmployeeServiceConfigId {
			receipt.StaffName, receipt.ServiceName, receipt.Price, receipt.Currency = o.StaffName, o.ServiceName, o.Price, o.Currency
		}
	}
	return receipt, true, nil
}
