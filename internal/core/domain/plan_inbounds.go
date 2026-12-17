package domain

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/core/store"
)

// InboundLister lists a server's panel inbounds: the provisioner (ServerAdmin.ListInbounds).
type InboundLister interface {
	ListInbounds(ctx context.Context, serverID string) ([]Inbound, error)
}

// SetInbounds sets the way to the panels' inbounds (the provisioner, in cmd/core). Without it no plan is checked.
func (s *Service) SetInbounds(l InboundLister) { s.inbounds = l }

// planInboundsWait is how long a sale waits for the panels' inbounds before it goes ahead unchecked.
const planInboundsWait = 5 * time.Second

// checkPlanInbounds refuses a new service of a plan that could only be delivered to inbounds that are gone: every server
// the plan may use has inbounds chosen for it, and none of them is enabled on its panel any more. The provisioner would
// take the money and then fail to make the client ("edit the plan's inbounds"), so the plan is not sold until staff fix
// it. A plan with no servers or no chosen inbounds, or a server that takes its default inbounds, is never refused here.
func (s *Service) checkPlanInbounds(ctx context.Context, plan *store.Plan) error {
	if s.inbounds == nil || len(plan.Inbounds) == 0 || len(plan.ServerIDs) == 0 {
		return nil
	}
	chosen := make(map[string][]int32, len(plan.Inbounds))
	for _, sel := range plan.Inbounds {
		if len(sel.InboundIDs) > 0 {
			chosen[strings.ToLower(sel.ServerID)] = sel.InboundIDs
		}
	}
	ctx, cancel := context.WithTimeout(ctx, planInboundsWait)
	defer cancel()
	for _, id := range plan.ServerIDs {
		ids, ok := chosen[strings.ToLower(id)]
		if !ok {
			return nil // this server gives a new client its default inbounds
		}
		list, err := s.inbounds.ListInbounds(ctx, id)
		if err != nil {
			// shortcut: a panel that does not answer does not stop sales (the provisioner retries the delivery); a
			// cache of the last answer would catch a dead plan while the panel is down too.
			s.cfg.Log.Warn("the plan's inbounds could not be checked", "plan_id", plan.ID, "server_id", id, "err", err)
			return nil
		}
		for _, in := range list {
			if in.Enabled && slices.Contains(ids, in.ID) {
				return nil
			}
		}
	}
	s.cfg.Log.Warn("a plan was not sold: none of its inbounds is enabled on its servers", "plan_id", plan.ID)
	return fmt.Errorf("%w: none of its inbounds is enabled on its servers", ErrPlanUnavailable)
}
