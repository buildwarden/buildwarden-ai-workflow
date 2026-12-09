package derive

import (
	"fmt"
	"slices"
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
// reports whether an item has merged. takes reports
// whether the worker's machine lists every repository of the item; only a
// host worker is asked.
func Next(items []*item.Item, views map[string]*View, lim Limits, worker string,
	now time.Time, merged func(name string) bool, takes func(*item.Item) bool,
) (offers []Offer, idle []string) {
	kind := item.Kind(worker)
	if lim.Paused && kind != Jeff {
		return nil, []string{"the loop is paused (config.yaml, paused): no worker but " +
			"jeff is offered anything"}
	}
	left := -1 // no cap
	if lim.Steps > 0 {
		taken := taken(items, worker, now)
		if left = lim.Steps - taken; left <= 0 {
			return nil, []string{fmt.Sprintf("this session has taken %d steps, its "+
				"cap of %d: end it, and a new session takes the next", taken,
				lim.Steps)}
		}
	}
	started := inProgress(items, views)
	for _, it := range items {
		v := views[it.Name]
		full := lim.InProgress > 0 && started >= lim.InProgress
		waits := Waiting(it, items, merged)
		if why := passedOver(it, v, kind, full, waits, takes); why != "" {
			idle = append(idle, it.Name+": "+why)
			continue
		}
		before := len(offers)
		for _, s := range v.steps() {
			why := ""
			switch {
			case !does(kind, s):
				continue
			case left == 0:
				why = "past this session's cap of steps"
			default:
				why = cannotStart(it, s, worker, now)
			}
			if why != "" {
				idle = append(idle, it.Name+" "+s.Name+": "+why)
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

// steps is the owed steps and, after them, the merge that waits for CI: its
// merger is told of it as of a blocked step, so it knows to look again.
func (v *View) steps() []Step {
	if v.MergeWaits == nil {
		return v.Owed
	}
	return append(slices.Clone(v.Owed), *v.MergeWaits)
}

// does reports whether a worker of the kind does the step: the steps that
// are its kind's, and for Jeff also design, which a sitting with him does
// until he leaves (DESIGN.md, "Pair design").
func does(kind string, s Step) bool {
	return s.Who == kind || kind == Jeff && s.Name == item.Design
}

// Waiting is the items the item is after that have not merged: those its
// after: names, and each open item whose blocks: names it.
func Waiting(it *item.Item, items []*item.Item, merged func(string) bool) []string {
	waits := slices.DeleteFunc(slices.Clone(it.After), merged)
	for _, other := range items {
		if other.Blocks == it.Name {
			waits = append(waits, other.Name)
		}
	}
	return waits
}

// passedOver is why nothing of the item is offered to a worker of the kind,
// "" when its steps are to be looked at. full says that the limit of items
// in progress is reached, which keeps a queued item queued for every worker
// but Jeff: the limit bounds unattended work, and a sitting is his choice.
// It does not hold a fix for a red trunk, which the items in progress wait on.
func passedOver(it *item.Item, v *View, kind string, full bool, waits []string,
	takes func(*item.Item) bool,
) string {
	if v == nil {
		return "it has no view, so nothing of it is offered"
	}
	mine := false
	for _, s := range v.steps() {
		mine = mine || does(kind, s)
	}
	if !mine {
		return fmt.Sprintf("%s, with no step for %s", v.State, kind)
	}
	if len(waits) > 0 {
		return "it is after " + waits[0] + ", which has not merged"
	}
	if strings.HasPrefix(kind, "host:") && !takes(it) {
		return "this machine does not list every repository of the item " +
			"(config.yaml, machines)"
	}
	if full && !it.Started() && kind != Jeff && it.RedMain == nil {
		return "queued, and the limit of items in progress is reached " +
			"(config.yaml, limits.in_progress)"
	}
	return ""
}

// cannotStart is why the worker is not offered the owed step, "" when it
// is. A session is not offered again a step it gave back, so a run cannot
// loop on it; Jeff is.
func cannotStart(it *item.Item, s Step, worker string, now time.Time) string {
	if s.Blocked != "" {
		return "it waits for " + s.Blocked
	}
	if l := it.Live(s.Name, now); l != nil && l.By != worker {
		until := l.Until.UTC().Format(time.RFC3339)
		return fmt.Sprintf("%s holds it until %s", l.By, until)
	}
	for _, l := range it.Leases {
		if l.Step == s.Name && l.Released != nil && worker != Jeff &&
			sameSession(l.By, worker) {
			return "this session gave it back (" + l.Why + "): another takes it"
		}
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
