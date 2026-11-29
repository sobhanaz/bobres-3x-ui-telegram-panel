package domain

import (
	"context"
	"errors"
	"testing"

	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/events"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/payments/provider"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/payments/store"
)

// A wallet top-up paid by card is approved for the amount the reviewer found paid, not the one the customer chose: the
// payment, its ledger credit and the event all carry that amount. Nothing else may be approved for another amount.
func TestReviewAmountApprovesAnotherAmountForATopup(t *testing.T) {
	svc, st := testService(t)
	ctx := context.Background()
	in, err := svc.CreateIntent(ctx, &store.Intent{UserID: uid, Provider: provider.ManualCard, Amount: 100_000, Currency: "IRT", IdempotencyKey: "amt-1"})
	if err != nil {
		t.Fatal(err)
	}

	// Waiting for its receipt (pending): not reviewable yet, as with a plain approval.
	if _, err := svc.ReviewAmount(ctx, admin, in.ID, "", 250_000); !errors.Is(err, store.ErrInvalidTransition) {
		t.Fatalf("a payment with no receipt: %v", err)
	}
	if _, err := svc.SubmitReceipt(ctx, uid, in.ID, "photo-amt", ""); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []int64{0, -5, maxApprovedAmount + 1} {
		if _, err := svc.ReviewAmount(ctx, admin, in.ID, "", bad); !errors.Is(err, ErrInvalid) {
			t.Fatalf("amount %d: %v", bad, err)
		}
	}
	got, err := svc.ReviewAmount(ctx, admin, in.ID, "paid 250", 250_000)
	if err != nil || got.Status != "succeeded" || got.Amount != 250_000 {
		t.Fatalf("approve for another amount: %+v %v", got, err)
	}
	if again, err := st.GetIntent(ctx, nil, in.ID); err != nil || again.Amount != 250_000 || again.Status != "succeeded" {
		t.Fatalf("the stored payment: %+v %v", again, err)
	}
	ev := outbox(t, st)
	if len(ev) != 1 || len(ev[events.PaymentsPaymentSucceeded]) != 1 || ev[events.PaymentsPaymentSucceeded][0].Amount != 250_000 {
		t.Fatalf("the event: %+v", ev)
	}
	var credit int64
	if err := st.DB().QueryRow(ctx, `SELECT balance_after FROM payments.ledger_entries WHERE user_id = $1`, uid).Scan(&credit); err != nil || credit != 250_000 {
		t.Fatalf("the ledger credit: %d %v", credit, err)
	}
	// A second approval, with or without an amount, changes nothing.
	if _, err := svc.ReviewAmount(ctx, admin, in.ID, "", 999_999); !errors.Is(err, store.ErrInvalidTransition) {
		t.Fatalf("approved twice: %v", err)
	}

	// An order's payment keeps its price: no other amount.
	ord, _ := svc.CreateIntent(ctx, &store.Intent{OrderID: strptr(orderUUID), UserID: uid, Provider: provider.ManualCard, Amount: 50_000, Currency: "IRT", IdempotencyKey: "amt-ord"})
	if _, err := svc.SubmitReceipt(ctx, uid, ord.ID, "photo-ord", "R1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReviewAmount(ctx, admin, ord.ID, "", 60_000); !errors.Is(err, ErrInvalid) {
		t.Fatalf("an order's payment: %v", err)
	}
	// A crypto payment is in USDT: no other amount either.
	cr, _ := svc.CreateIntent(ctx, &store.Intent{UserID: uid, Provider: provider.ManualCrypto, Amount: 25_000_000, Currency: "USDT", IdempotencyKey: "amt-cr"})
	if _, err := svc.SubmitTXID(ctx, uid, cr.ID, "trc20", "0xbeef"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReviewAmount(ctx, admin, cr.ID, "", 30_000_000); !errors.Is(err, ErrInvalid) {
		t.Fatalf("a crypto payment: %v", err)
	}
	// Those two still wait, untouched, and approve as chosen.
	for _, id := range []string{ord.ID, cr.ID} {
		if got, err := svc.Review(ctx, admin, id, "approved", ""); err != nil || got.Status != "succeeded" {
			t.Fatalf("approve %s as chosen: %+v %v", id, got, err)
		}
	}
	if o, err := st.GetIntent(ctx, nil, ord.ID); err != nil || o.Amount != 50_000 {
		t.Fatalf("the order's amount changed: %d", o.Amount)
	}
}
