package derive

import (
	"fmt"
	"strings"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

// Limits are the configured limits Next applies. InProgress and Steps are
// not applied when 0. Steps is the session's cap for this worker's kind.
type Limits struct {
	Paused     bool
	InProgress int
	Steps      int
}

// Offer is one step a worker may claim.
type Offer struct {
	Item *item.Item
	Step Step
}

// Next is rule 7: the steps a worker is offered, in priority order, and for
// everything passed over the reason, one line each.
//
// items are the open items in priority order, each with its view. merged
// reports whether an item named in an after: has merged. takes reports
// whether the worker's machine lists every repository of the item; only a
// host worker is asked.
func Next(items []*item.Item, views map[string]*View, lim Limits, worker string,
	now time.Time, merged func(name string) bool, takes func(*item.Item) bool,
) (offers []Offer, idle []string) {
	kind := item.Kind(worker)
	if lim.Paused && kind != Jeff {
		return nil, []string{"the loop is paused (config.yaml, paused): an unattended " +
			"worker is offered nothing"}
	}
	left := -1 // no cap
	if lim.Steps > 0 {
		taken := taken(items, worker, now)
		if left = lim.Steps - taken; left <= 0 {
			return nil, []string{fmt.Sprintf("this session has taken %d steps, its cap "+
				"of %d: end it, and a new session takes the next", taken, lim.Steps)}
		}
	}
	started := inProgress(items, views)
	for _, it := range items {
		v := views[it.Name]
		if v == nil {
			idle = append(idle, it.Name+": it has no view, so nothing is offered of it")
			continue
		}
		if why := passedOver(it, v, kind, merged, takes); why != "" {
			idle = append(idle, it.Name+": "+why)
			continue
		}
		if !it.Started() && lim.InProgress > 0 && started >= lim.InProgress {
			idle = append(idle, fmt.Sprintf("%s: queued, and %d items are in progress, "+
				"the limit (limits.in_progress)", it.Name, started))
			continue
		}
		before := len(offers)
		for _, s := range v.Owed {
			if s.Who != kind {
				continue
			}
			if why := cannotStart(it, s, worker, now); why != "" {
				idle = append(idle, it.Name+" "+s.Name+": "+why)
				continue
			}
			if left == 0 {
				idle = append(idle, it.Name+" "+s.Name+": past this session's cap of steps")
				continue
			}
			left--
			offers = append(offers, Offer{Item: it, Step: s})
		}
		if len(offers) > before && !it.Started() {
			started++
		}
	}
	return offers, idle
}

// passedOver is why nothing of the item is offered to a worker of the kind,
// "" when its steps are to be looked at.
func passedOver(it *item.Item, v *View, kind string, merged func(string) bool,
	takes func(*item.Item) bool,
) string {
	mine := false
	for _, s := range v.Owed {
		mine = mine || s.Who == kind
	}
	if !mine {
		return fmt.Sprintf("%s, with no step for %s", v.State, kind)
	}
	for _, a := range it.After {
		if !merged(a) {
			return "it is after " + a + ", which has not merged"
		}
	}
	if strings.HasPrefix(kind, "host:") && !takes(it) {
		return "this machine does not list every repository of the item " +
			"(config.yaml, machines)"
	}
	return ""
}

// cannotStart is why the worker is not offered the owed step, "" when it is.
func cannotStart(it *item.Item, s Step, worker string, now time.Time) string {
	if s.Blocked != "" {
		return "it waits for " + s.Blocked
	}
	if l := it.Live(s.Name, now); l != nil && l.By != worker {
		return fmt.Sprintf("%s holds it until %s", l.By, l.Until.UTC().Format(time.RFC3339))
	}
	return ""
}

// inProgress counts the items started and neither merged nor held.
func inProgress(items []*item.Item, views map[string]*View) int {
	n := 0
	for _, it := range items {
		v := views[it.Name]
		if it.Started() && v != nil && v.State != Merged && v.State != Held {
			n++
		}
	}
	return n
}

// sameSession reports whether two workers are one session: the same worker,
// or one machine's run serving two hosts.
func sameSession(a, b string) bool {
	if a == b {
		return true
	}
	host := func(w string) bool { return strings.HasPrefix(w, "host:") }
	return host(a) && host(b) && item.Session(a) == item.Session(b)
}

// taken counts the steps the worker's session has taken: its marks and its
// live leases, over the items given.
func taken(items []*item.Item, worker string, now time.Time) int {
	n := 0
	for _, it := range items {
		for _, m := range it.Marks {
			if sameSession(m.By, worker) {
				n++
			}
		}
		for i := range it.Leases {
			l := &it.Leases[i]
			if sameSession(l.By, worker) && it.Live(l.Step, now) == l {
				n++
			}
		}
	}
	return n
}
