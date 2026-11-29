package domain

import (
	"context"
	"errors"
	"testing"
)

// The owner's switch payments.manual_card.ask_reference: on (the default), a card-to-card receipt must come with the bank
// tracking number; off, the screenshot alone is taken, and the payment's details say so for the Mini App. The Zarinpal link
// and crypto never needed the number.
func TestCardReceiptReferenceSwitch(t *testing.T) {
	svc, s := testService(t)
	ctx := context.Background()
	u := seedUser(t, s, 4301)
	owner(t, svc)
	pay := &fakePayments{history: []PaymentRecord{{IntentID: "card1", Provider: ManualCard}, {IntentID: "link1", Provider: ManualZarinpal}}}
	proof := func(intent, ref string) error {
		_, err := svc.SubmitPaymentProof(ctx, pay, ProofParams{UserID: u.ID, IntentID: intent, ReceiptFile: "f", ReferenceNumber: ref})
		return err
	}

	// On: the card receipt needs the number (blank is none); the link does not.
	if !svc.CardReferenceRequired(ctx) {
		t.Fatal("the switch is not on by default")
	}
	if d := svc.paymentDetails(ctx, ManualCard); d["reference_optional"] != "" {
		t.Errorf("the switch is on, yet the card says the number is optional: %v", d)
	}
	for _, ref := range []string{"", "   "} {
		if err := proof("card1", ref); !errors.Is(err, ErrInvalid) {
			t.Errorf("card receipt with number %q: %v", ref, err)
		}
	}
	if err := proof("card1", "REF1"); err != nil {
		t.Errorf("card receipt with a number: %v", err)
	}
	if err := proof("link1", ""); err != nil {
		t.Errorf("Zarinpal link receipt without a number: %v", err)
	}

	// Off: the screenshot alone is taken, and the card's details say the number is optional (the link's do not).
	if err := svc.AdminSetSetting(ctx, ownerTG, SettingCardReference, "false"); err != nil {
		t.Fatal(err)
	}
	if svc.CardReferenceRequired(ctx) {
		t.Fatal("the switch is still on")
	}
	if d := svc.paymentDetails(ctx, ManualCard); d["reference_optional"] != "true" {
		t.Errorf("the switch is off, the card does not say so: %v", d)
	}
	if d := svc.paymentDetails(ctx, ManualZarinpal); d["reference_optional"] != "" {
		t.Errorf("the Zarinpal link says the number is optional: %v", d)
	}
	before := len(pay.proofs)
	if err := proof("card1", ""); err != nil {
		t.Errorf("card receipt without a number, switch off: %v", err)
	}
	if len(pay.proofs) != before+1 || pay.proofs[before] != "card|"+u.ID+"|card1|f|" {
		t.Errorf("the receipt was not forwarded as it came: %v", pay.proofs)
	}
}
