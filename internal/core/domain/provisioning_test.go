package domain

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/core/store"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/events"
)

type fakeProvisioner struct {
	mu       sync.Mutex
	failures int // fail this many CreateClient calls first
	calls    []string
	days     int64
	traffic  int64
	// candidates of the last CreateClient call (a plan's servers).
	candidates []string
	// inbounds of the last CreateClient call (a plan's inbound choice).
	inbounds []store.PlanInbound
	// SetLimits calls by subscription id, and failures to inject first.
	limits      map[string][]limitsCall
	limitsFails int
	// usage answers Usage by subscription id; a missing entry is an error.
	usage map[string]Usage
	// Staff operations by subscription id ("enable", "disable", "reset",
	// "delete"), and an error to return from them.
	ops    []string
	opsErr error
	// groups of the CreateClient calls, in order; assigned is what SetClientGroups was
	// told by subscription id (assignCalls calls), groupErr an error to return from it.
	groups      []string
	assigned    map[string]string
	assignCalls int
	groupErr    error
	// recreated are the limits of the RecreateClient calls, in order.
	recreated []limitsCall
	// firstUse is what each CreateClient call asked: whether its days start at the first connection.
	firstUse []bool
	// Config names: panelNames are the names some panel has (CheckClientName says "taken", CreateClient refuses them);
	// checkReason, when set, is CheckClientName's answer for any other name ("unchecked"), checkErr its error; renamed
	// records RenameClient calls ("<sub>|<name>"), renameErr is returned from them.
	panelNames  map[string]bool
	checkReason string
	checkErr    error
	renamed     []string
	renameErr   error
	// released records ReleaseClient calls by subscription id; release is their answer, releaseErr their error.
	released   []string
	release    Release
	releaseErr error
}

func (f *fakeProvisioner) ReleaseClient(_ context.Context, subscriptionID string) (Release, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.releaseErr != nil {
		return Release{}, f.releaseErr
	}
	f.released = append(f.released, subscriptionID)
	return f.release, nil
}

func (f *fakeProvisioner) op(subscriptionID, what string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.opsErr != nil {
		return f.opsErr
	}
	f.ops = append(f.ops, subscriptionID+"|"+what)
	return nil
}

func (f *fakeProvisioner) SetEnabled(_ context.Context, subscriptionID string, enabled bool) error {
	if enabled {
		return f.op(subscriptionID, "enable")
	}
	return f.op(subscriptionID, "disable")
}

func (f *fakeProvisioner) ResetTraffic(_ context.Context, subscriptionID string) error {
	return f.op(subscriptionID, "reset")
}

func (f *fakeProvisioner) Delete(_ context.Context, subscriptionID string) error {
	return f.op(subscriptionID, "delete")
}

// RecreateClient records the call and the limits it was given and, like a panel that has the client
// again, makes the service's usage answer as a client on the panel from then on.
func (f *fakeProvisioner) RecreateClient(_ context.Context, subscriptionID string, expiresAt, trafficBytes int64) error {
	if err := f.op(subscriptionID, "recreate"); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.recreated = append(f.recreated, limitsCall{expiresAt, trafficBytes})
	if u, ok := f.usage[subscriptionID]; ok && u.Missing {
		u.Missing = false
		f.usage[subscriptionID] = u
	}
	return nil
}

func (f *fakeProvisioner) opsDone() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.ops...)
}

type limitsCall struct{ expires, traffic int64 }

func (f *fakeProvisioner) SetLimits(_ context.Context, subscriptionID string, expiresAt, trafficBytes int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.limitsFails > 0 {
		f.limitsFails--
		return errors.New("panel unreachable")
	}
	if f.limits == nil {
		f.limits = map[string][]limitsCall{}
	}
	f.limits[subscriptionID] = append(f.limits[subscriptionID], limitsCall{expiresAt, trafficBytes})
	return nil
}

func (f *fakeProvisioner) Usage(_ context.Context, subscriptionID string) (Usage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.usage[subscriptionID]
	if !ok {
		return Usage{}, errors.New("panel unreachable")
	}
	return u, nil
}

func (f *fakeProvisioner) setUsage(subscriptionID string, u Usage) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.usage == nil {
		f.usage = map[string]Usage{}
	}
	f.usage[subscriptionID] = u
}

// SetClientGroups records what core asks for: the groups by subscription.
func (f *fakeProvisioner) SetClientGroups(_ context.Context, items []ClientGroup) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.groupErr != nil {
		return 0, f.groupErr
	}
	if f.assigned == nil {
		f.assigned = map[string]string{}
	}
	for _, it := range items {
		f.assigned[it.SubscriptionID] = it.Group
	}
	f.assignCalls++
	return len(items), nil
}

func (f *fakeProvisioner) limitsFor(subscriptionID string) []limitsCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]limitsCall(nil), f.limits[subscriptionID]...)
}

func (f *fakeProvisioner) CreateClient(_ context.Context, subscriptionID, email string, days, traffic int64, candidates []string, inbounds []store.PlanInbound, group string, firstUse bool) (ProvisionedClient, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, subscriptionID+"|"+email)
	f.groups = append(f.groups, group)
	f.days, f.traffic = days, traffic
	f.candidates = append([]string(nil), candidates...)
	f.inbounds = append([]store.PlanInbound(nil), inbounds...)
	if f.panelNames[email] {
		return ProvisionedClient{}, ErrClientNameTaken
	}
	if f.failures > 0 {
		f.failures--
		return ProvisionedClient{}, errors.New("panel unreachable")
	}
	exp := int64(0)
	f.firstUse = append(f.firstUse, firstUse)
	switch {
	case days > 0 && firstUse:
		exp = -days * 86400 // the panel waits for the first connection
	case days > 0:
		exp = time.Now().Add(time.Duration(days) * 24 * time.Hour).Unix()
	}
	return ProvisionedClient{ServerID: "00000000-0000-7000-8000-00000000c0de", XUISubID: "sub-" + subscriptionID[:8], ExpiresAt: exp}, nil
}

func (f *fakeProvisioner) GetLinks(_ context.Context, subscriptionID string) (Links, error) {
	return Links{SubscriptionLink: "https://sub.example.com/sub/" + subscriptionID, QRPNG: []byte{0x89, 'P', 'N', 'G'}}, nil
}

func (f *fakeProvisioner) Health(context.Context) (bool, string, error) { return true, "", nil }

func paidWalletOrder(t *testing.T, svc *Service, s *store.Store, tg int64, plan *store.Plan) (*store.User, *store.Order) {
	t.Helper()
	ctx := context.Background()
	u := seedUser(t, s, tg)
	fund(t, s, u.ID, plan.Price)
	o, err := svc.CreateOrder(ctx, CreateOrderParams{UserID: u.ID, PlanID: plan.ID, IdempotencyKey: "prov-" + u.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PayOrderWithWallet(ctx, o.ID, u.ID); err != nil {
		t.Fatal(err)
	}
	return u, o
}

func planWithLimits(t *testing.T, s *store.Store, days int32, traffic int64) *store.Plan {
	t.Helper()
	p := &store.Plan{NameI18n: map[string]string{"en": "Monthly"}, Kind: "both", Price: 1000, Currency: "IRT",
		Enabled: true, DurationDays: &days, TrafficBytes: &traffic}
	if err := s.UpsertPlan(context.Background(), s.Conn(), p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPaidOrderIsProvisionedAndAnnounced(t *testing.T) {
	svc, s := testService(t)
	ctx := context.Background()
	plan := planWithLimits(t, s, 30, 50<<30)
	u, o := paidWalletOrder(t, svc, s, 3001, plan)

	fp := &fakeProvisioner{}
	w := svc.NewProvisionWorker(fp, nil)
	worked, err := w.ProvisionNext(ctx)
	if err != nil || !worked {
		t.Fatalf("worked=%v err=%v", worked, err)
	}
	if fp.days != 30 || fp.traffic != 50<<30 {
		t.Errorf("plan limits not passed: days=%d traffic=%d", fp.days, fp.traffic)
	}
	got, _ := s.GetOrder(ctx, s.Conn(), o.ID)
	sub, err := s.SubscriptionByOrder(ctx, s.Conn(), o.ID)
	if err != nil || got.Status != "active" || sub.Status != "active" || sub.SubLink == "" || sub.ExpiresAt == nil || sub.ServerID == "" {
		t.Fatalf("order=%q sub=%+v err=%v", got.Status, sub, err)
	}
	evs := outboxEvents(t, s, events.SubscriptionProvisioned)
	var e events.SubscriptionProvisionedEvent
	if len(evs) != 1 || json.Unmarshal(evs[0], &e) != nil || e.TelegramID != u.TelegramID || e.SubscriptionLink != sub.SubLink {
		t.Fatalf("event: %s", evs)
	}
	if e.PlanNames["en"] != "Monthly" {
		t.Errorf("the event carries the plan's names for the ready message: %+v", e.PlanNames)
	}
	if worked, _ := w.ProvisionNext(ctx); worked {
		t.Fatal("an active order was provisioned again")
	}
}

func TestProvisioningRetriesWithBackoffAndAlertsOnce(t *testing.T) {
	svc, s := testService(t)
	ctx := context.Background()
	plan := planWithLimits(t, s, 30, 0)
	_, o := paidWalletOrder(t, svc, s, 3002, plan)

	fp := &fakeProvisioner{failures: 4}
	w := svc.NewProvisionWorker(fp, nil)
	makeDue := func() {
		if _, err := s.DB().Exec(ctx, `UPDATE core.orders SET next_attempt_at = now() - interval '1 second' WHERE id = $1`, o.ID); err != nil {
			t.Fatal(err)
		}
	}
	for attempt := 1; attempt <= 4; attempt++ {
		if worked, err := w.ProvisionNext(ctx); !worked || err != nil {
			t.Fatalf("attempt %d: worked=%v err=%v", attempt, worked, err)
		}
		got, _ := s.GetOrder(ctx, s.Conn(), o.ID)
		if got.Status != "provision_failed" {
			t.Fatalf("attempt %d: status %q", attempt, got.Status)
		}
		if worked, _ := w.ProvisionNext(ctx); worked {
			t.Fatalf("attempt %d: retried before the backoff elapsed", attempt)
		}
		makeDue()
	}
	if n := len(outboxEvents(t, s, events.ProvisionFailed)); n != 1 {
		t.Fatalf("provision_failed announced %d times, want once", n)
	}
	if worked, err := w.ProvisionNext(ctx); !worked || err != nil {
		t.Fatalf("final attempt: %v", err)
	}
	got, _ := s.GetOrder(ctx, s.Conn(), o.ID)
	if got.Status != "active" {
		t.Fatalf("status after recovery = %q", got.Status)
	}
	// Every attempt used the same subscription id and panel email, which is
	// what makes the provisioner's create idempotent.
	for _, c := range fp.calls {
		if c != fp.calls[0] {
			t.Fatalf("attempts used different identities: %v", fp.calls)
		}
	}
}

func TestStaleProvisioningLeaseIsReclaimed(t *testing.T) {
	svc, s := testService(t)
	ctx := context.Background()
	plan := planWithLimits(t, s, 7, 0)
	_, o := paidWalletOrder(t, svc, s, 3003, plan)
	// A worker claimed the order and died mid-call.
	if _, err := s.DB().Exec(ctx, `UPDATE core.orders SET status = 'provisioning', updated_at = now() - interval '10 minutes' WHERE id = $1`, o.ID); err != nil {
		t.Fatal(err)
	}
	w := svc.NewProvisionWorker(&fakeProvisioner{}, nil)
	if worked, err := w.ProvisionNext(ctx); !worked || err != nil {
		t.Fatalf("stale lease not reclaimed: worked=%v err=%v", worked, err)
	}
	if got, _ := s.GetOrder(ctx, s.Conn(), o.ID); got.Status != "active" {
		t.Fatalf("status %q", got.Status)
	}
}

func TestPaymentWakesTheWorker(t *testing.T) {
	svc, s := testService(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := svc.NewProvisionWorker(&fakeProvisioner{}, nil)
	w.Interval = time.Hour // only a kick can make it work quickly
	done := make(chan struct{})
	go func() { _ = w.Run(ctx); close(done) }()

	plan := planWithLimits(t, s, 30, 0)
	_, o := paidWalletOrder(t, svc, s, 3004, plan)
	deadline := time.Now().Add(5 * time.Second)
	for {
		got, _ := s.GetOrder(context.Background(), s.Conn(), o.ID)
		if got.Status == "active" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("order not provisioned after a wallet payment (status %q)", got.Status)
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	<-done
}

func TestProvisionBackoffGrowsAndCaps(t *testing.T) {
	prev := time.Duration(0)
	for a := 1; a <= 8; a++ {
		d := provisionBackoff(a)
		if d < prev || d > 30*time.Minute {
			t.Fatalf("attempt %d: %v after %v", a, d, prev)
		}
		prev = d
	}
	if e := clientEmail(42); len(e) != len("u42-")+8 || e == clientEmail(42) {
		t.Fatalf("client email %q is not unique per call", e)
	}
}
