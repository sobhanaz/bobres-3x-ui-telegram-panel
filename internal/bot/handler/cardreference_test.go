package handler

import (
	"context"
	"strings"
	"testing"
)

// The owner's switch payments.manual_card.ask_reference. On (the default) the customer sends the bank tracking number with
// the receipt; off, the screenshot alone is the proof, the payment screen does not ask for the number, and the review card
// says "Screenshot attached". The Zarinpal link is not touched by the switch.
func TestCardReceiptNeedsNoReferenceWhenSwitchedOff(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	u := w.customer(5301, "cardnoref")

	topup := func() {
		t.Helper()
		u.text("/menu")
		u.press("wallet")
		u.press("wtop")
		u.press("wamt:100000")
		u.press("wpay:c:")
	}

	// On: the screen asks for the number, and a photo alone is answered with the request for it.
	topup()
	u.lastHas("Put the bank tracking number in the photo caption")
	u.photo("receipt-on", "")
	u.lastHas("Now send the bank tracking/reference number")
	u.text("REF-1")
	u.lastHas("Received")

	// Off: no number is asked for, and the photo alone is submitted.
	w.setInCore("payments.manual_card.ask_reference", "false")
	if err := w.h.RefreshSettings(context.Background()); err != nil {
		t.Fatal(err)
	}
	topup()
	if strings.Contains(u.last().text, "bank tracking number") {
		t.Fatalf("the payment screen still asks for the number: %q", u.last().text)
	}
	u.lastHas("send a <b>photo of the receipt</b> here")
	u.photo("receipt-off", "")
	u.lastHas("Received")
	owner.eventuallySees("New payment to review")
	owner.press("adm:pi:")
	owner.sees("Screenshot attached")
	before := w.balance(5301)
	owner.press("adm:ok:")
	u.eventuallySees("was added to your wallet")
	if got := w.balance(5301); got != before+100_000 {
		t.Fatalf("balance: %d, want %d", got, before+100_000)
	}

	// A number written in the caption anyway is kept and shown to the owner.
	topup()
	u.photo("receipt-caption", "BANK-9")
	u.lastHas("Received")
	owner.eventuallySees("New payment to review")
	owner.press("adm:pi:")
	owner.sees("BANK-9")
}

// A receipt sent after its step closed is sent for the picked payment without asking for the number while the switch is off.
func TestLateCardReceiptNeedsNoReferenceWhenSwitchedOff(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	u := w.customer(5302, "latenoref")
	startCardTopup(t, w, u)
	w.setInCore("payments.manual_card.ask_reference", "false")
	if err := w.h.RefreshSettings(context.Background()); err != nil {
		t.Fatal(err)
	}
	u.photo("late-off", "")
	u.press("rcp:")
	u.lastHas("Received")
	owner.eventuallySees("New payment to review")
	owner.press("adm:pi:")
	owner.sees("Screenshot attached")
}
