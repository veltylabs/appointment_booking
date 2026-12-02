package tests

import (
	"testing"

	ab "github.com/veltylabs/appointment_booking"
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
)

func (e *env) online(id string, minutes int) (ab.OnlineReservation, error) {
	var out ab.OnlineReservation
	err := e.create(&ab.OnlineReservation{Id: id, EmployeeServiceConfigId: "cfg1", SlotTimeUtc: e.at(minutes),
		DocumentNumber: "12.345.678-5", Name: "Juan Pérez", Email: "j@example.com", ReturnTo: "back"}, &out)
	return out, err
}

// onlineRow reads the stored row from the module's store: online_reservation is not readable over the network.
func (e *env) onlineRow(id string) ab.OnlineReservation {
	e.t.Helper()
	var row ab.OnlineReservation
	e.must(e.mod.StoreOnlineReservation().ReadOne(&row, id))
	return row
}

// receipt asks for the receipt of paymentID the way the return screen does.
func (e *env) receipt(paymentID string) ab.OnlineReceiptList {
	e.t.Helper()
	var list ab.OnlineReceiptList
	e.must(e.do(op("online_receipt", model.Read), &crud.ReadArgs{Filter: &ab.OnlineReceipt{PaymentId: paymentID}}, &list))
	return list
}

func TestOnline_HoldThenProcess(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	if _, err := e.online("on1", 540); err != nil {
		t.Fatalf("online: %v", err)
	}
	row := e.onlineRow("on1")
	if row.PatientId == "" || row.PaymentUrl == "" || row.Status != ab.OnlineDone {
		t.Fatalf("row = patient %q url %q status %q", row.PatientId, row.PaymentUrl, row.Status)
	}
	if e.patients.created != 1 || e.payments.started != 1 {
		t.Fatalf("patients created %d, payments started %d, want 1 and 1", e.patients.created, e.payments.started)
	}
	if len(e.queue.done) != 1 {
		t.Fatalf("queue.done = %v, want one id", e.queue.done)
	}
	held := e.reservation(row.ReservationId)
	if held.Status != ab.StatusPending || held.Origin != ab.OriginOnline || held.HoldUntil == 0 {
		t.Fatalf("held reservation = %s %s hold %d", held.Status, held.Origin, held.HoldUntil)
	}
	if held.ClientId != row.PatientId {
		t.Fatalf("reservation client %q, want the resolved patient %q", held.ClientId, row.PatientId)
	}
	if _, err := e.book("r2", 540); err == nil {
		t.Fatal("the held slot was booked again")
	}
}

func TestOnline_WithoutPaymentsPort(t *testing.T) {
	e := newEnv(t, withoutPayments())
	e.schedule(0)
	if _, err := e.online("on1", 540); err != nil {
		t.Fatalf("online: %v", err)
	}
	row := e.onlineRow("on1")
	if row.Status != ab.OnlineDone || row.PatientId == "" || row.PaymentUrl != "" {
		t.Fatalf("row = status %q patient %q url %q", row.Status, row.PatientId, row.PaymentUrl)
	}
}

func TestOnline_PaymentFailureKeepsHold(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.payments.fail = fmt.Err("gateway down")
	e.online("on1", 540) // the request reports the failed call; what matters is what stays
	if len(e.queue.failed) != 1 {
		t.Fatalf("queue.failed = %v, want the reason once", e.queue.failed)
	}
	row := e.onlineRow("on1")
	if row.Status != ab.OnlinePending {
		t.Fatalf("status = %q, want pending", row.Status)
	}
	if got := e.reservation(row.ReservationId).Status; got != ab.StatusPending {
		t.Fatalf("held reservation = %s", got)
	}
	if _, err := e.book("r2", 540); err == nil {
		t.Fatal("the slot was freed by a failed payment start")
	}
}

func TestOnline_NotReadableOverTheNetwork(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	if _, err := e.online("on1", 540); err != nil {
		t.Fatalf("online: %v", err)
	}
	var list ab.OnlineReservationList
	err := e.do(op("online_reservation", model.Read), &crud.ReadArgs{}, &list)
	if err == nil || len(list) != 0 {
		t.Fatalf("online_reservation holds the visitor's name, document and contact: a read must not be mounted, got %d rows, err %v", len(list), err)
	}
}

func TestOnline_PaymentIdCannotBeGuessed(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.online("on1", 540)
	e.online("on2", 600)
	a, b := e.onlineRow("on1").PaymentId, e.onlineRow("on2").PaymentId
	if len(a) < 22 || len(a) > 26 || a == b {
		t.Fatalf("payment ids %q and %q: want 128 random bits that fit a Webpay buy order (≤ 26)", a, b)
	}
	for _, done := range e.queue.done {
		if done == a || done == b {
			t.Fatal("the payment id must not be the queue id: that one follows the clock")
		}
	}
}

func TestOnlineReceipt_ShownOnceWithoutThePerson(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.online("on1", 540)
	paymentID := e.onlineRow("on1").PaymentId
	got := e.receipt(paymentID)
	if len(got) != 1 || got[0].SlotTimeUtc != e.at(540) {
		t.Fatalf("the first read must answer the booked hour, got %+v", got)
	}
	if got := e.receipt(paymentID); len(got) != 0 {
		t.Fatalf("a receipt is shown once: a second read answered %+v", got)
	}
}

func TestOnlineReceipt_UnknownIdAnswersNothing(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.online("on1", 540)
	for _, guess := range []string{"", "on1", e.onlineRow("on1").ReservationId} {
		if got := e.receipt(guess); len(got) != 0 {
			t.Fatalf("receipt(%q) = %+v: only the random payment id opens it", guess, got)
		}
	}
}
