package domain

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/core/store"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/events"
)

// Reminder schedule: before expiry (largest first), and when this share of
// the traffic is used.
var (
	expiryWarnings     = []time.Duration{3 * 24 * time.Hour, 24 * time.Hour}
	trafficWarnPercent = int64(80)
	// The traffic warning is sent once more when the use passes this share.
	trafficLastPercent = int64(95)
	// An end older than this is recorded without a message (e.g. services
	// that ended before reminders existed).
	staleEnd = 3 * 24 * time.Hour
)

// UsageWorker keeps each subscription's usage and limits in step with the
// panel and sends the reminders: expiring soon, most traffic used, expired,
// all traffic used. Each reminder goes out once per period (the traffic warning
// twice: at 80% and at 95%); a renewal or top-up starts a new period.
type UsageWorker struct {
	svc  *Service
	prov Provisioner
	log  *slog.Logger
	// Every is how often each subscription is synced.
	Every time.Duration
	// WaitingEvery is how often a service that must be read soon is synced, at most Every: one waiting for its first
	// connection (first_use.go), whose days start then, and one that has used nearly all its traffic.
	WaitingEvery time.Duration
	// MissingEvery is how often a service the panel has no client for is asked about again: there is
	// nothing to read until an operator makes the client again, and asking every Every would only repeat
	// the answer.
	MissingEvery time.Duration
	// Tick is how often the worker looks for due subscriptions; Batch caps
	// how many it syncs per tick.
	Tick  time.Duration
	Batch int
	now   func() time.Time
}

// NewUsageWorker builds a worker with production defaults.
func (s *Service) NewUsageWorker(prov Provisioner, log *slog.Logger) *UsageWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &UsageWorker{svc: s, prov: prov, log: log.With("worker", "usage"),
		Every: 10 * time.Minute, WaitingEvery: 2 * time.Minute, MissingEvery: 6 * time.Hour, Tick: 30 * time.Second, Batch: 50, now: time.Now}
}

// Run syncs until ctx is done. Errors are logged; they never stop the loop.
func (w *UsageWorker) Run(ctx context.Context) error {
	t := time.NewTicker(w.Tick)
	defer t.Stop()
	for {
		if _, err := w.SyncDue(ctx); err != nil && ctx.Err() == nil {
			w.log.Warn("usage sync failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// SyncDue syncs the subscriptions not synced within Every; it returns how
// many it looked at.
func (w *UsageWorker) SyncDue(ctx context.Context) (int, error) {
	st := w.svc.st
	waiting := min(w.Every, w.WaitingEvery)
	due, err := st.DueUsageSync(ctx, st.Conn(), w.now().Add(-w.Every), w.now().Add(-w.MissingEvery), w.now().Add(-waiting), w.Batch)
	if err != nil {
		return 0, err
	}
	topups := w.topupsOnSale(ctx)
	for i := range due {
		if ctx.Err() != nil {
			break
		}
		if err := w.sync(ctx, &due[i], topups); err != nil {
			w.log.Warn("subscription sync failed", "subscription_id", due[i].ID, "err", err)
		}
	}
	return len(due), nil
}

func (w *UsageWorker) topupsOnSale(ctx context.Context) bool {
	plans, err := w.svc.st.ListPlans(ctx, w.svc.st.Conn(), false)
	if err != nil {
		return false
	}
	for _, p := range plans {
		if p.IsTopup {
			return true
		}
	}
	return false
}

// sync reads one subscription from the panel and records it with whatever
// reminders are due. When the panel does not answer, the time-based
// reminders still go out from what core knows. When the panel answers that it
// has no such client, the service is marked (see record).
func (w *UsageWorker) sync(ctx context.Context, cached *store.Subscription, topups bool) error {
	u, uerr := w.prov.Usage(ctx, cached.ID)
	if uerr != nil {
		w.log.Warn("usage unavailable", "subscription_id", cached.ID, "err", uerr)
	}
	return w.record(ctx, cached.ID, u, uerr, topups)
}

// SyncOne syncs one subscription now (staff asked). A panel that does not
// answer is returned and nothing is recorded.
func (w *UsageWorker) SyncOne(ctx context.Context, id string) error {
	if _, err := w.svc.st.GetSubscription(ctx, w.svc.st.Conn(), id); err != nil {
		return err
	}
	u, err := w.prov.Usage(ctx, id)
	if err != nil {
		return err
	}
	return w.record(ctx, id, u, nil, w.topupsOnSale(ctx))
}

// record stores a sync result (uerr: the panel did not answer) and sends the
// reminder that is due.
func (w *UsageWorker) record(ctx context.Context, id string, u Usage, uerr error, topups bool) error {
	st := w.svc.st
	return st.WithTx(ctx, func(tx pgx.Tx) error {
		sub, err := st.LockSubscription(ctx, tx, id) // a renewal may have changed it meanwhile
		if err != nil {
			return err
		}
		switch sub.Status {
		case "active", "expiring_soon", "expired", "depleted":
		default:
			return nil
		}
		missing := uerr == nil && u.Missing
		wasNearlyFull := nearlyFull(sub)
		if uerr == nil && !missing {
			sub.TrafficUsed = u.UsedBytes
			// The panel's limits are what the customer has (an operator may
			// have changed them there). A service waiting for its first
			// connection (first_use.go) starts when the panel sets its end, and
			// keeps the days the panel holds while it waits. On any other
			// service a start-on-first-use expiry an operator set is the
			// panel's business; core keeps its own date for it.
			switch {
			case u.ExpiresAt == 0:
				sub.ExpiresAt, sub.FirstUseDays = nil, nil
			case u.ExpiresAt > 0:
				if isWaiting(sub) {
					w.log.Info("the service started: its first connection", "subscription_id", sub.ID)
				}
				sub.ExpiresAt, sub.FirstUseDays = panelExpiry(u.ExpiresAt)
			case isWaiting(sub):
				_, sub.FirstUseDays = panelExpiry(u.ExpiresAt)
			}
			sub.TrafficTotal = nil
			if u.TotalBytes > 0 {
				total := u.TotalBytes
				sub.TrafficTotal = &total
			}
		}
		r, kind, days := reminderDue(sub, w.now())
		// The last warning, when this sync took the use past the share. r.Status
		// keeps it off a service that has ended.
		// shortcut: lost if an expiry warning is due in the very same sync; a
		// column of its own would keep it.
		if kind == "" && r.Status == "expiring_soon" && !wasNearlyFull && nearlyFull(sub) {
			kind = events.ReminderLowTraffic
		}
		switch {
		case missing:
			// The panel has no client for the service, so it cannot work: no reminder is sent for it
			// (the owner hears about such services once a day, in the alert about them), and a
			// reminder that was due is not marked as sent, so it goes out when the client is back.
			// The dates it runs by stay core's. From now on it is asked about every MissingEvery.
			r.PanelMissingSince = sub.PanelMissingSince
			if sub.PanelMissingSince == nil {
				now := w.now()
				r.PanelMissingSince = &now
				w.log.Info("the client is not on the panel", "subscription_id", sub.ID)
			}
			if kind != "" {
				r.NotifiedExpiringAt, r.NotifiedLowTrafficAt, r.NotifiedEndedAt = sub.NotifiedExpiringAt, sub.NotifiedLowTrafficAt, sub.NotifiedEndedAt
				kind = ""
			}
		case uerr == nil:
			if sub.PanelMissingSince != nil {
				w.log.Info("the client is on the panel again", "subscription_id", sub.ID)
			}
			// r.PanelMissingSince stays nil: the mark is cleared.
		default:
			r.PanelMissingSince = sub.PanelMissingSince // the panel did not answer: what core knew stays
		}
		if err := st.RecordSync(ctx, tx, sub.ID, r); err != nil {
			return err
		}
		if kind == "" {
			return nil
		}
		user, err := st.GetUser(ctx, tx, sub.UserID)
		if err != nil {
			return err
		}
		e := events.SubscriptionReminderEvent{
			SubscriptionID: sub.ID, UserID: sub.UserID, TelegramID: user.TelegramID, Kind: kind, Days: days,
			TrafficUsedBytes: sub.TrafficUsed, TopupAvailable: topups && sub.TrafficTotal != nil, Label: derefStr(sub.Label),
		}
		if sub.ExpiresAt != nil {
			e.ExpiresAt = sub.ExpiresAt.Unix()
		}
		if sub.TrafficTotal != nil {
			e.TrafficTotalBytes = *sub.TrafficTotal
		}
		return w.svc.publish(ctx, tx, events.SubscriptionReminder, e)
	})
}

func nearlyFull(sub *store.Subscription) bool {
	return sub.TrafficTotal != nil && *sub.TrafficTotal > 0 && sub.TrafficUsed*100 >= *sub.TrafficTotal*trafficLastPercent
}

// reminderDue decides a subscription's status, its reminder state and the one
// reminder (if any) to send now. At most one reminder goes out per sync; an
// ended subscription gets its end message once, a running one gets each
// expiry warning once (3 days, then 1 day before) and the traffic warning
// once. A flag whose condition no longer holds (the operator extended the
// subscription in the panel) is cleared, so the next period is reminded too.
func reminderDue(sub *store.Subscription, now time.Time) (store.SubscriptionSync, string, int) {
	r := store.SubscriptionSync{Status: "active", TrafficUsed: sub.TrafficUsed, ExpiresAt: sub.ExpiresAt, TrafficTotal: sub.TrafficTotal,
		NotifiedExpiringAt: sub.NotifiedExpiringAt, NotifiedLowTrafficAt: sub.NotifiedLowTrafficAt, NotifiedEndedAt: sub.NotifiedEndedAt,
		FirstUseDays: sub.FirstUseDays}
	expired := sub.ExpiresAt != nil && !now.Before(*sub.ExpiresAt)
	depleted := sub.TrafficTotal != nil && sub.TrafficUsed >= *sub.TrafficTotal
	if !expired && !depleted {
		r.NotifiedEndedAt = nil
	}
	if sub.ExpiresAt == nil || sub.ExpiresAt.Sub(now) > expiryWarnings[0] {
		r.NotifiedExpiringAt = nil
	}
	lowTraffic := sub.TrafficTotal != nil && *sub.TrafficTotal > 0 && sub.TrafficUsed*100 >= *sub.TrafficTotal*trafficWarnPercent
	if !lowTraffic {
		r.NotifiedLowTrafficAt = nil
	}
	if expired || depleted {
		kind := events.ReminderDepleted
		r.Status = "depleted"
		if expired {
			kind, r.Status = events.ReminderExpired, "expired"
		}
		if sub.NotifiedEndedAt != nil {
			return r, "", 0
		}
		r.NotifiedEndedAt = &now
		if expired && now.Sub(*sub.ExpiresAt) > staleEnd {
			return r, "", 0 // long over: record it, do not message out of the blue
		}
		return r, kind, 0
	}
	if sub.ExpiresAt != nil {
		left := sub.ExpiresAt.Sub(now)
		if left <= expiryWarnings[0] {
			r.Status = "expiring_soon"
		}
		for i := len(expiryWarnings) - 1; i >= 0; i-- { // the closest threshold reached
			mark := sub.ExpiresAt.Add(-expiryWarnings[i])
			if left > expiryWarnings[i] {
				continue
			}
			if sub.NotifiedExpiringAt == nil || sub.NotifiedExpiringAt.Before(mark) {
				r.NotifiedExpiringAt = &now
				days := int((left + 24*time.Hour - 1) / (24 * time.Hour))
				return r, events.ReminderExpiring, max(days, 1)
			}
			break
		}
	}
	if lowTraffic {
		r.Status = "expiring_soon"
		if sub.NotifiedLowTrafficAt == nil {
			r.NotifiedLowTrafficAt = &now
			return r, events.ReminderLowTraffic, 0
		}
	}
	return r, "", 0
}
