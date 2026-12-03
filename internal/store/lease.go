package store

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

// An item's leases hold, for each step, at most one unreleased lease and
// the releases since the step's last mark (item.AddMark drops them all). A
// lease is live while it is unreleased and now is before its Until.

// jeff is the one attended worker: his release stalls nothing.
const jeff = "jeff"

// retry is the stall question's one option.
const retry = "retry it as it is"

// held returns the step's unreleased lease, live or expired, or nil.
func held(it *item.Item, step string) *item.Lease {
	for i := range it.Leases {
		if l := &it.Leases[i]; l.Step == step && l.Released == nil {
			return l
		}
	}
	return nil
}

// Claim leases the step to the worker for config.yaml's lease length, or
// extends the worker's own live lease, which is how a lease is renewed. It
// refuses a step another worker's live lease holds; an expired lease is
// replaced. Whether the step is owed to the worker is wf next's question,
// not Claim's.
func (s *State) Claim(it *item.Item, step, worker string, now time.Time) error {
	until := now.Add(s.Config.Lease(worker)).UTC().Truncate(time.Second)
	if l := it.Live(step, now); l != nil {
		if l.By != worker {
			return fmt.Errorf("%s of %s is leased to %s until %s: ask wf next again",
				step, it.Name, l.By, l.Until.Format(time.RFC3339))
		}
		l.Until = until
		return nil
	}
	it.Leases = slices.DeleteFunc(it.Leases, func(l item.Lease) bool {
		return l.Step == step && l.Released == nil
	})
	it.Leases = append(it.Leases, item.Lease{Step: step, By: worker, Until: until})
	return nil
}

// Release gives the step back without a mark: the worker's lease becomes a
// release entry that records the heads and why. It reports whether the
// release stalled the step (D6): the step's release before this one, with no
// stall between, was at the same heads, and both were by unattended
// workers. A stall asks Jeff a question that blocks all. at names every
// repository of the item, with "" where the remote has no branch yet, so a
// step given back twice before its first push stalls too. Nil heads and jeff
// stall nothing, and while the item has an open question a release records
// no heads, so it is never counted: the item already waits on Jeff.
func (s *State) Release(it *item.Item, step, worker string, at item.Heads, why string,
	now time.Time) (stalled bool, err error) {
	l := held(it, step)
	if l == nil || l.By != worker {
		by := "nobody"
		if l != nil {
			by = l.By
		}
		return false, fmt.Errorf("%s of %s is not leased to %s but to %s: there is "+
			"nothing to release", step, it.Name, worker, by)
	}
	if open(it) {
		at = nil
	}
	before := lastRelease(it, step)
	when := now.UTC().Truncate(time.Second)
	l.Released, l.At, l.Why = &when, at, why
	if len(at) == 0 || worker == jeff || before == nil || before.Stalled ||
		before.By == jeff || !maps.Equal(before.At, at) {
		return false, nil
	}
	l.Stalled = true
	it.Ask(item.Question{
		Text: fmt.Sprintf("%s was given back twice in a row with no new commit (at %s); "+
			"the last time: %s. What changes before it is tried again?", step,
			headsText(at), why),
		Options: []string{retry}, Blocks: item.All, By: worker, AskedAt: when})
	return true, nil
}

// open reports whether the item has a question without an answer.
func open(it *item.Item) bool {
	return slices.ContainsFunc(it.Questions, func(q item.Question) bool {
		return q.Answer == ""
	})
}

// lastRelease returns the step's latest release entry, or nil.
func lastRelease(it *item.Item, step string) *item.Lease {
	for i := len(it.Leases) - 1; i >= 0; i-- {
		if l := &it.Leases[i]; l.Step == step && l.Released != nil {
			return l
		}
	}
	return nil
}

// headsText is the heads on one line, by repository.
func headsText(at item.Heads) string {
	var parts []string
	for _, r := range slices.Sorted(maps.Keys(at)) {
		parts = append(parts, r+" "+cmp.Or(at[r], "with no branch yet"))
	}
	return strings.Join(parts, ", ")
}

// Released is one lease a session's end released.
type Released struct{ Item, Step, By string }

// releaseLive releases every live lease whose holder match accepts, with
// no heads, so nothing stalls, and returns what it released.
func (s *State) releaseLive(match func(by string) bool, why string, now time.Time,
) []Released {
	var out []Released
	when := now.UTC().Truncate(time.Second)
	for _, it := range s.Items {
		for i := range it.Leases {
			l := &it.Leases[i]
			if l.Released != nil || !now.Before(l.Until) || !match(l.By) {
				continue
			}
			l.Released, l.Why = &when, why
			out = append(out, Released{it.Name, l.Step, l.By})
		}
	}
	return out
}

// ReleaseSession releases every live lease of the session, as a machine's
// wrapper does when its session ends, and a tick or a sitting at its close.
func (s *State) ReleaseSession(session, why string, now time.Time) []Released {
	return s.releaseLive(func(by string) bool {
		return session != "" && item.Session(by) == session
	}, why, now)
}

// ReleaseStale releases every live lease of a host or machine worker whose session
// names the machine, <machine>.<run>, other than current, the wrapper's own
// run: what an earlier scheduled session of the machine left. A session
// whose run starts attended- is skipped, so a scheduled run never frees the
// step of a live attended session.
func (s *State) ReleaseStale(machine, current, why string, now time.Time) []Released {
	return s.releaseLive(func(by string) bool {
		run, ok := strings.CutPrefix(item.Session(by), machine+".")
		native := isHost(by) || strings.HasPrefix(by, MachinePrefix)
		return ok && run != "" && item.Session(by) != current && native &&
			!strings.HasPrefix(run, "attended-")
	}, why, now)
}
