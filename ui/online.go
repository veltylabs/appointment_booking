package ui

import (
	"webtyp.com/dom"

	ab "github.com/veltylabs/appointment_booking"
)

// OnlineID es la pantalla de reserva online (paciente invitado); también es el
// hash al que vuelve la pasarela de pago.
const OnlineID = "appointment_booking_online"

// OnlineLabel es su texto en el menú.
const OnlineLabel = "Online booking"

// Constantes de estado de pasarela
const (
	StatusPaid      = "paid"
	StatusCancelled = "cancelled"
	StatusExpired   = "expired"
	StatusFailed    = "failed"
)

// showReturn muestra el resultado de un pago online al volver de la pasarela
// (diagrama §8, R2). Lo reservado (profesional, servicio, hora, monto) lo da
// el servidor con el id aleatorio del pago (online_receipt, una sola vez): nada
// del visitante queda guardado en el equipo, como en la página de éxito de
// Stripe o el comprobante de Webpay.
func (f *BookingFlow) showReturn(paymentID, status string) {
	switch status {
	case StatusPaid:
		var receipts ab.OnlineReceiptList
		readFiltered(f.caller, &ab.OnlineReceipt{}, &ab.OnlineReceipt{PaymentId: paymentID}, &receipts, func(err error) {
			var lines []string
			if err == nil && len(receipts) == 1 && receipts[0] != nil {
				r := receipts[0]
				lines = []string{r.StaffName, r.ServiceName, f.slotLabel(r.SlotTimeUtc), priceLabel(r.Price, r.Currency)}
			}
			f.show(f.finalPanel(textBookingConfirmed, lines, textNewBooking)) // ya mostrado o vencido: solo el título
		})
	case StatusCancelled, StatusExpired, StatusFailed:
		f.show(f.finalPanel(textPaymentIncomplete, nil, textStartAgain))
	default:
		f.show(f.finalPanel(textConfirmPaymentFail, []string{paymentID}, textStartAgain))
	}
}

// TakeReturn lee y borra de la URL el resultado que dejó la ruta de retorno de
// la pasarela (?payment=<id>&status=<estado>). ok es false si la página no
// viene de un pago.
func TakeReturn() (paymentID, status string, ok bool) {
	status, hasStatus := dom.GetQuery("status")
	if !hasStatus {
		return "", "", false
	}
	paymentID, _ = dom.GetQuery("payment")
	dom.ClearQuery()
	return paymentID, status, true
}

// takeReturn es la lectura de la vuelta de la pasarela (R1).
var takeReturn = TakeReturn
