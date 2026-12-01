package domain

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/core/store"
)

// Approving for another amount is only for a wallet top-up paid by card or the Zarinpal link that waits for review, with an
// amount from 1 to the top-up limit. Everything else is refused before payments is asked, and an approval leaves an audit
// entry with both the chosen and the credited amount.
func TestReviewPaymentAmountRules(t *testing.T) {
	svc, s := testService(t)
	ctx := context.Background()
	staff := owner(t, svc)
	pay := &fakePayments{history: []PaymentRecord{
		{IntentID: "topup-card", Provider: ManualCard, Status: "confirming", Amount: 100_000, Currency: "IRT"},
		{IntentID: "topup-link", Provider: ManualZarinpal, Status: "confirming", Amount: 100_000, Currency: "IRT"},
		{IntentID: "order-card", Provider: ManualCard, Status: "confirming", Amount: 100_000, Currency: "IRT", OrderID: "o1"},
		{IntentID: "topup-crypto", Provider: ManualCrypto, Status: "confirming", Amount: 25_000_000, Currency: "USDT"},
		{IntentID: "topup-waiting", Provider: ManualCard, Status: "pending", Amount: 100_000, Currency: "IRT"},
		{IntentID: "topup-done", Provider: ManualCard, Status: "succeeded", Amount: 100_000, Currency: "IRT"},
	}}

	for _, c := range []struct {
		intent string
		amount int64
		want   error
	}{
		{"topup-card", 0, ErrInvalid},
		{"topup-card", -1, ErrInvalid},
		{"topup-card", maxTopupMinor + 1, ErrInvalid},
		{"order-card", 150_000, ErrInvalid},      // an order keeps its price
		{"topup-crypto", 30_000_000, ErrInvalid}, // USDT: no other amount
		{"topup-waiting", 150_000, ErrInvalid},   // no proof yet
		{"topup-done", 150_000, ErrInvalid},      // decided already
		{"nope", 150_000, store.ErrNotFound},
	} {
		if _, err := svc.ReviewPaymentAmount(ctx, staff, pay, c.intent, "", c.amount); !errors.Is(err, c.want) {
			t.Errorf("%s for %d: %v, want %v", c.intent, c.amount, err, c.want)
		}
	}
	if len(pay.reviews) != 0 {
		t.Fatalf("payments was asked to review what must be refused: %v", pay.reviews)
	}

	for _, intent := range []string{"topup-card", "topup-link"} {
		st, err := svc.ReviewPaymentAmount(ctx, staff, pay, intent, "paid 250", 250_000)
		if err != nil || st != "succeeded" {
			t.Fatalf("%s: %q %v", intent, st, err)
		}
	}
	if len(pay.reviews) != 2 || !strings.HasSuffix(pay.reviews[0], "|topup-card|approved|250000") {
		t.Fatalf("what payments was asked: %v", pay.reviews)
	}
	if n := auditCount(t, s, "payment.review"); n != 2 {
		t.Fatalf("audit entries: %d", n)
	}
	var after string
	if err := s.DB().QueryRow(ctx, `SELECT after::text FROM core.audit_log WHERE action = 'payment.review' AND entity_id = 'topup-card'`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(after, `"amount_chosen": "100000"`) || !strings.Contains(after, `"amount_credited": "250000"`) {
		t.Fatalf("the audit entry keeps both amounts: %s", after)
	}

	// Only staff may.
	if _, err := svc.AdminReviewPaymentAmount(ctx, 4399, pay, "topup-card", "", 1); err == nil {
		t.Fatal("a stranger approved a payment")
	}
}
