package domain

import (
	"context"
	"errors"
	"testing"

	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/core/store"
)

type fakeInbounds struct {
	by  map[string][]Inbound
	err error
}

func (f fakeInbounds) ListInbounds(_ context.Context, serverID string) ([]Inbound, error) {
	return f.by[serverID], f.err
}

func TestCheckPlanInbounds(t *testing.T) {
	plan := &store.Plan{ID: "p1", ServerIDs: []string{"s1"}, Inbounds: []store.PlanInbound{{ServerID: "s1", InboundIDs: []int32{37, 38}}}}
	gone := map[string][]Inbound{"s1": {{ID: 37, Enabled: false}, {ID: 1, Enabled: true}}} // 37 off, 38 deleted
	live := map[string][]Inbound{"s1": {{ID: 37, Enabled: false}, {ID: 38, Enabled: true}}}
	cases := []struct {
		name   string
		lister InboundLister
		plan   *store.Plan
		refuse bool
	}{
		{"every chosen inbound gone", fakeInbounds{by: gone}, plan, true},
		{"one chosen inbound left", fakeInbounds{by: live}, plan, false},
		{"panel does not answer: sold", fakeInbounds{err: errors.New("down")}, plan, false},
		{"no provisioner: sold", nil, plan, false},
		{"plan chose no inbounds", fakeInbounds{by: gone}, &store.Plan{ServerIDs: []string{"s1"}}, false},
		{"another server takes its defaults", fakeInbounds{by: gone},
			&store.Plan{ServerIDs: []string{"s1", "s2"}, Inbounds: plan.Inbounds}, false},
		{"second server still has one", fakeInbounds{by: map[string][]Inbound{"s1": gone["s1"], "s2": {{ID: 5, Enabled: true}}}},
			&store.Plan{ServerIDs: []string{"s1", "s2"}, Inbounds: append([]store.PlanInbound{{ServerID: "S2", InboundIDs: []int32{5}}}, plan.Inbounds...)}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := New(nil, Config{})
			if c.lister != nil {
				s.SetInbounds(c.lister)
			}
			err := s.checkPlanInbounds(context.Background(), c.plan)
			if got := errors.Is(err, ErrPlanUnavailable); got != c.refuse {
				t.Fatalf("refused = %v (err %v), want %v", got, err, c.refuse)
			}
		})
	}
}
