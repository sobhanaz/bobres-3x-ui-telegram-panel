package handler

import (
	"strings"
	"testing"
)

// A top-up paid by card is approved for the amount the owner found paid, not the one the customer chose: a customer, a
// reseller, and a reseller in debt (the debt goes down by the amount actually received). The owner types the amount and
// confirms it before anything moves; the wallet then gets exactly that.
func TestApproveTopupForAnotherAmount(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	for _, c := range []struct {
		name   string
		id     int64
		debt   int64
		seller bool
	}{
		{"a customer", 5401, 0, false},
		{"a reseller", 5402, 0, true},
		{"a reseller in debt", 5403, 150_000, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			u := w.customer(c.id, "amt"+c.name[2:4])
			if c.seller {
				w.makeReseller(c.id, 0, 0, 500_000)
			}
			if c.debt > 0 {
				u.text("/menu")
				u.press("rs")
				u.press("rs:buy")
				u.press("rs:p:")
				u.press("rs:sk:")
				u.press("pay:w:")
				u.eventuallySees("Your service is ready")
			}
			before := w.balance(c.id)
			if before != -c.debt {
				t.Fatalf("balance before: %d", before)
			}
			u.text("/menu")
			u.press("wallet")
			u.press("wtop")
			u.press("wamt:100000")
			u.press("wpay:c:")
			u.photo("receipt-amt-"+c.name[2:4], "REF-4411")
			owner.eventuallySees("New payment to review")
			owner.press("adm:pi:")
			card := owner.last()
			if !hasCallback(card, "adm:oa:") {
				t.Fatalf("a top-up has no way to be approved for another amount: %v", callbacks(card))
			}

			// A wrong number is asked again; a right one is confirmed before anything moves.
			owner.press("adm:oa:")
			owner.lastHas("chose <b>100,000 Toman</b>")
			owner.text("two hundred")
			owner.lastHas("not an amount I can use")
			owner.text("250000")
			owner.lastHas("Add 250,000 Toman to the wallet of")
			owner.lastHas("They chose 100,000 Toman")
			if got := w.balance(c.id); got != before {
				t.Fatalf("the wallet moved before the confirmation: %d", got)
			}
			owner.press("adm:oc:")
			owner.toast("Approved")
			u.eventuallySees("was added to your wallet")
			if got := w.balance(c.id); got != before+250_000 {
				t.Fatalf("balance after: %d, want %d", got, before+250_000)
			}
			if !strings.Contains(u.last().text, "250,000") {
				t.Fatalf("the customer is told another amount: %q", u.last().text)
			}
		})
	}
}

// Another amount is for a top-up only: a plan paid by card keeps its price, so its review card has no such button and the
// button of an old card is refused. A confirmation tap with nothing typed (or after the payment was decided) does nothing.
func TestApproveAnotherAmountIsOnlyForATopup(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	buyer := w.customer(5411, "plancard")
	buyer.press("buy")
	buyer.press("plan:")
	buyer.press("pay:c:")
	buyer.photo("receipt-plan", "REF-1")
	owner.eventuallySees("New payment to review")
	owner.press("adm:pi:")
	if hasCallback(owner.last(), "adm:oa:") {
		t.Fatalf("a plan's payment can be approved for another amount: %v", callbacks(owner.last()))
	}
	var intent string
	for _, cb := range callbacks(owner.last()) {
		if id, ok := strings.CutPrefix(cb, "adm:ok:"); ok {
			intent = id
		}
	}
	owner.tap("adm:oa:" + intent) // an old or made-up button
	owner.toast("cannot be approved for another amount")
	owner.tap("adm:oc:" + intent) // nothing was typed
	owner.toast("expired")
	if got := w.balance(5411); got != 0 {
		t.Fatalf("balance: %d", got)
	}
}
