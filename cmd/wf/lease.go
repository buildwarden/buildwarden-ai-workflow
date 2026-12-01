package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/derive"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/store"
)

// cmdClaim leases a step wf next would offer the worker, or extends the
// worker's own lease on it.
func cmdClaim(e *env, o *opts, words []string) error {
	if err := need("worker", o.worker); err != nil {
		return err
	}
	name, step := words[0], words[1]
	return e.change(o.worker, name+": claim "+step, func(s *store.State, _ *world) error {
		it, err := s.Item(name)
		if err != nil {
			return err
		}
		offers, idle, err := e.offers(s, o.worker)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(offers, func(f derive.Offer) bool {
			return f.Item == it && f.Step.Name == step
		}) {
			return fmt.Errorf("%s of %s is not offered to %s: %s%s", step, name,
				o.worker, said(s, idle, name), e.owes(s, it))
		}
		if err := s.Claim(it, step, o.worker, e.now()); err != nil {
			return err
		}
		e.say("claimed\t%s\t%s\tuntil %s", name, step,
			it.Live(step, e.now()).Until.Format(time.RFC3339))
		return nil
	})
}

// said is why wf next does not offer the item's step: what it said of the
// item and its lines about the whole run (paused, the session's cap), which
// name no item, each ending in "; "; "" when it said neither.
func said(s *store.State, idle []string, name string) string {
	var own, run []string
	for _, l := range idle {
		first, _, _ := strings.Cut(strings.ReplaceAll(l, ":", " "), " ")
		switch _, err := s.Item(first); {
		case first == name:
			own = append(own, l)
		case err != nil:
			run = append(run, l)
		}
	}
	var b strings.Builder
	for _, l := range append(own, run...) {
		b.WriteString(l + "; ")
	}
	return b.String()
}

// owes is what the item is owed, and to whom, on one line.
func (e *env) owes(s *store.State, it *item.Item) string {
	v, err := derive.Derive(it, e.worldOf(s))
	if err != nil {
		return err.Error()
	}
	if len(v.Owed) == 0 {
		return fmt.Sprintf("it is %s, and owed nothing", v.State)
	}
	return "it is owed " + owedLine(it, v, e.now())
}

// cmdRelease gives a step back without a mark, or every step a session
// holds, or what earlier sessions of a machine left.
func cmdRelease(e *env, o *opts, words []string) error {
	switch {
	case o.stale && len(words) == 0:
		if err := need("machine", o.machine, "session", o.session); err != nil {
			return err
		}
		why := cmp.Or(o.why, "an earlier session of the machine left it")
		return e.releaseAll(o.session, "release what earlier sessions of "+o.machine+
			" left", func(s *store.State) []store.Released {
			return s.ReleaseStale(o.machine, o.session, why, e.now())
		})
	case o.session != "" && len(words) == 0:
		if err := need("why", o.why); err != nil {
			return err
		}
		return e.releaseAll(o.session, "release what the session "+o.session+" held",
			func(s *store.State) []store.Released {
				return s.ReleaseSession(o.session, o.why, e.now())
			})
	case len(words) != 2:
		return usagef("wf release: name an item and a step, or -session, or -stale")
	}
	if err := need("worker", o.worker, "why", o.why); err != nil {
		return err
	}
	name, step := words[0], words[1]
	return e.change(o.worker, name+": release "+step, func(s *store.State, w *world) error {
		it, err := s.Item(name)
		if err != nil {
			return err
		}
		v, err := derive.Derive(it, w)
		if err != nil {
			return err
		}
		at := item.Heads{} // one per entry, "" where the remote has no branch
		for _, k := range it.Work {
			at[k.Repository] = v.Heads[k.Repository]
		}
		stalled, err := s.Release(it, step, o.worker, at, o.why, e.now())
		if err != nil {
			return err
		}
		e.say("released\t%s\t%s", name, step)
		if stalled {
			q := it.Questions[len(it.Questions)-1]
			e.say("asked Jeff %s: %s", q.ID, q.Text)
		}
		return nil
	})
}

// releaseAll releases the leases pick returns, printing one line for each;
// with none it changes nothing and the exit status is 3. The session stands
// as the worker of the commit.
func (e *env) releaseAll(session, message string,
	pick func(*store.State) []store.Released,
) error {
	err := store.Change(e.state, session, message, func(s *store.State) error {
		e.lines = nil
		released := pick(s)
		for _, r := range released {
			e.say("released\t%s\t%s\t%s", r.Item, r.Step, r.By)
		}
		if len(released) == 0 {
			return errNothing
		}
		return nil
	})
	if err == nil {
		e.flush()
	}
	return err
}
