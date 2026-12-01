package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/derive"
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
			return fmt.Errorf("%s of %s is not offered to %s: %s", step, name,
				o.worker, said(idle, name))
		}
		if err := s.Claim(it, step, o.worker, e.now()); err != nil {
			return err
		}
		e.say("claimed\t%s\t%s\tuntil %s", name, step,
			it.Live(step, e.now()).Until.Format(time.RFC3339))
		return nil
	})
}

// said is what wf next said of the item, or its one line when it offers the
// worker nothing at all, or where to look when it said nothing.
func said(idle []string, name string) string {
	var lines []string
	for _, l := range idle {
		if strings.HasPrefix(l, name+":") || strings.HasPrefix(l, name+" ") {
			lines = append(lines, l)
		}
	}
	switch {
	case len(lines) > 0:
		return strings.Join(lines, "; ")
	case len(idle) == 1:
		return idle[0]
	}
	return "wf status " + name + " says what it is owed, and to whom"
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
		stalled, err := s.Release(it, step, o.worker, v.Heads, o.why, e.now())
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
