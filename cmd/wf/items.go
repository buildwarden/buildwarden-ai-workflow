package main

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/derive"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/gh"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/store"
)

// edit is a command that changes one item that is no idea: it runs fn on the
// item with its view, inside one change of the state.
func (e *env) edit(worker, name, what string,
	fn func(it *item.Item, v *derive.View, w *world) error,
) error {
	return e.change(worker, name+": "+what, func(s *store.State, w *world) error {
		it, err := s.Item(name)
		if err != nil {
			return err
		}
		v, err := derive.Derive(it, w)
		if err != nil {
			return err
		}
		if err := scopedFirst(v); err != nil {
			return err
		}
		return fn(it, v, w)
	})
}

// scopedFirst refuses a record on an idea: a mark, a question, a hold or a
// finding. Nothing of an idea is shown but its title, so nothing is kept on
// one; scoping it, or dropping it, is Jeff's edit of its file.
func scopedFirst(v *derive.View) error {
	if v.State != derive.Idea {
		return nil
	}
	return fmt.Errorf("the item is an idea, and nothing is recorded on one before "+
		"Jeff scopes it (%s)", v.Jeff[0].Text)
}

// jeffOnly refuses a command that records Jeff's word from any other worker.
func jeffOnly(what, worker string) error {
	if worker != item.Jeff {
		return fmt.Errorf("%s is Jeff's: it takes -worker jeff, in a sitting with "+
			"him", what)
	}
	return nil
}

// cmdNew files an item. With a title alone it is an idea, which any worker
// may capture, with -blocks when it blocks an item. With -redmain it is a
// fix for a red trunk, the one item built without Jeff's check-in. Anything
// more scopes the item at filing, in a sitting with Jeff, as wf scope does
// for an idea already filed. Without -priority the item goes last, and a fix
// for a red trunk first.
func cmdNew(e *env, o *opts, words []string) error {
	flags, what, err := o.item(words[0])
	if err != nil {
		return err
	}
	return e.change(o.worker, flags.Name+": new "+what, func(s *store.State, w *world) error {
		it := *flags // a change applied again starts from the flags again
		if err := o.fill(s, &it); err != nil {
			return err
		}
		for _, other := range s.Items {
			if o.priority == 0 && it.RedMain == nil {
				it.Priority = max(it.Priority, other.Priority+1)
			}
		}
		it.Priority = max(it.Priority, 1)
		if err := s.Add(&it); err != nil {
			return err
		}
		if err := sound(s, "filed"); err != nil {
			return err
		}
		e.say("filed\t%s\t%s\tpriority %d", it.Name, what, it.Priority)
		return e.redMain(s, w, &it)
	})
}

// cmdScope records Jeff's scoping of an item that awaits it, an idea or a
// fix for a red trunk: his word for the kind, the problem, and what wf new
// takes for an item scoped at filing. The rest of a scoped item's brief is
// his edit of the file. A fix that came out over its limit is his from here:
// the record of it goes, and its attempt stays on its branch.
func cmdScope(e *env, o *opts, words []string) error {
	if err := need("kind", o.kind, "problem", o.problem, "worker", o.worker); err != nil {
		return err
	}
	if err := o.jeffs(); err != nil {
		return err
	}
	name := words[0]
	return e.change(o.worker, name+": scoped", func(s *store.State, _ *world) error {
		it, err := s.Item(name)
		if err != nil {
			return err
		}
		if it.Kind+it.Brief.Problem != "" {
			return fmt.Errorf("%s is scoped already, as a %s item: what changes its "+
				"kind, brief or work now is Jeff's edit of items/%s.yaml, "+
				"committed with wf commit -worker jeff", name, it.Kind, name)
		}
		if err := o.fill(s, it); err != nil {
			return err
		}
		it.Priority = cmp.Or(o.priority, it.Priority)
		if it.RedMain != nil {
			it.RedMain.Over = ""
		}
		if err := sound(s, "scoped"); err != nil {
			return err
		}
		e.say("scoped\t%s\t%s\tpriority %d", name, it.Kind, it.Priority)
		return nil
	})
}

// item is the item wf new's flags describe, before what fill writes and its
// place in the queue, and what it is: an idea, a red-main fix, or its kind.
func (o *opts) item(name string) (it *item.Item, what string, err error) {
	if err := need("title", o.title, "worker", o.worker); err != nil {
		return nil, "", err
	}
	it = &item.Item{Name: name, Title: o.title, Priority: o.priority, Blocks: o.blocks}
	what = cmp.Or(o.kind, "idea")
	scoping := what != "idea" || o.problem != "" || o.priority != 0 ||
		len(o.host)+len(o.after) > 0
	if err := o.jeffs(); scoping && err != nil {
		return nil, "", err
	}
	if o.redmain == "" {
		return it, what, nil
	}
	it.RedMain = &item.RedMain{}
	_, err = fmt.Sscanf(o.redmain+"\n", "%d/%d\n", &it.RedMain.Code, &it.RedMain.Tests)
	if err != nil {
		err = usagef("wf new: -redmain %q is not CODE/TESTS, the lines the fix is "+
			"estimated to change, as 6/30", o.redmain)
	}
	return it, "red-main fix", err
}

// jeffs refuses the flags that scope an item from any worker but Jeff, and a
// priority that is before the first.
func (o *opts) jeffs() error {
	if o.priority < 0 {
		return usagef("wf: -priority %d is below 1, the first", o.priority)
	}
	return jeffOnly("scoping an item (-kind, -problem, -host, -priority, -after)", o.worker)
}

// fill writes onto the item what the scoping flags give, for wf new and wf
// scope alike: the kind, the problem, the hosts, the items it is after, and a
// work entry for each -repository, on the branch feat/<item> and on the
// repository's first trunk unless one is given.
func (o *opts) fill(s *store.State, it *item.Item) error {
	it.Kind, it.Brief.Problem = o.kind, o.problem
	it.Hosts, it.After = append(it.Hosts, o.host...), append(it.After, o.after...)
	for _, r := range o.repository {
		repository, trunk, _ := strings.Cut(r, "@")
		entry, err := s.Config.Repository(repository)
		if err != nil {
			return err
		}
		if trunk == "" && len(entry.Trunks) > 0 {
			trunk = entry.Trunks[0].Name
		}
		it.Work = append(it.Work, item.Work{Repository: repository, Trunk: trunk,
			Branch: "feat/" + it.Name})
	}
	return nil
}

// sound refuses the change when the state would not validate with it: an
// item is filed, or scoped, only as wf validate accepts it.
func sound(s *store.State, done string) error {
	if bad := s.Validate(); len(bad) > 0 {
		return fmt.Errorf("the item is not %s, wf validate would fail: %w", done,
			errors.Join(bad...))
	}
	return nil
}

// redMain refuses a fix for a red trunk that may not start without Jeff's
// check-in: one estimated over config.yaml's red_main, or whose trunk's CI
// is not red at its head. An item that is no such fix passes.
func (e *env) redMain(s *store.State, w *world, it *item.Item) error {
	lim, red := s.Config.RedMainLimits(), it.RedMain
	const idea = "file the idea (wf new ITEM -title T) and Jeff scopes it"
	if red == nil {
		return nil
	}
	if red.Code > lim.EstimateCode || red.Tests > lim.EstimateTests {
		return fmt.Errorf("the estimate, %d lines of code and %d of tests, is over %d "+
			"and %d (config.yaml, red_main): %s", red.Code, red.Tests,
			lim.EstimateCode, lim.EstimateTests, idea)
	}
	for _, k := range it.Work {
		clone, err := w.clone(k.Repository)
		if err != nil {
			return err
		}
		head, err := clone.Head(k.Trunk)
		if err != nil {
			return err
		}
		ci, _, err := e.gh.CI(k.Repository, k.Trunk, head)
		if err != nil {
			return err
		}
		if ci != gh.Red {
			return fmt.Errorf("CI of %s in %s is %s at %s, not red: %s", k.Trunk,
				k.Repository, ci, head, idea)
		}
	}
	return nil
}

// cmdAsk asks Jeff a question that blocks a step, or all, and prints its id.
func cmdAsk(e *env, o *opts, words []string) error {
	if err := need("blocks", o.blocks, "text", o.text, "worker", o.worker); err != nil {
		return err
	}
	return e.edit(o.worker, words[0], "ask", func(it *item.Item, _ *derive.View,
		_ *world,
	) error {
		e.say("%s", it.Ask(item.Question{Text: o.text, Options: o.option, Blocks: o.blocks,
			By: o.worker, AskedAt: e.now()}))
		return nil
	})
}

// cmdHold is Jeff holding an item: a question that blocks all and says when
// the item resumes. Answering it ends the hold.
func cmdHold(e *env, o *opts, words []string) error {
	if err := need("why", o.why, "resumes", o.resumes, "worker", o.worker); err != nil {
		return err
	}
	if err := jeffOnly("a hold", o.worker); err != nil {
		return err
	}
	return e.edit(o.worker, words[0], "hold", func(it *item.Item, _ *derive.View,
		_ *world,
	) error {
		if q := it.Hold(); q != nil {
			return fmt.Errorf("%s is held already, by %s: wf answer ends that hold",
				it.Name, q.ID)
		}
		e.say("%s", it.Ask(item.Question{Text: o.why, Blocks: item.All, Resumes: o.resumes,
			By: o.worker, AskedAt: e.now()}))
		return nil
	})
}

// cmdAnswer records Jeff's answer and prints what the item is now owed.
func cmdAnswer(e *env, o *opts, words []string) error {
	if err := need("text", o.text, "worker", o.worker); err != nil {
		return err
	}
	if err := jeffOnly("an answer", o.worker); err != nil {
		return err
	}
	return e.edit(o.worker, words[0], "answer "+words[1], func(it *item.Item,
		_ *derive.View, w *world,
	) error {
		q, err := it.Question(words[1])
		if err != nil {
			return err
		}
		if !q.Open() {
			return fmt.Errorf("%s is answered already: %s", q.ID, q.Answer)
		}
		when := e.now()
		q.Answer, q.AnsweredAt = o.text, &when
		v, err := derive.Derive(it, w)
		if err != nil {
			return err
		}
		e.say("answered\t%s\t%s\tnow %s", it.Name, q.ID, v.State)
		for _, st := range v.Owed {
			e.say("owed\t%s\t%s", stepLine(it, st, when), st.Why)
		}
		return nil
	})
}

// cmdApply records where an answer was folded in: the commit of the item's
// branch that carries it, or, without -at and while the design is owed, the
// design text.
func cmdApply(e *env, o *opts, words []string) error {
	if err := need("worker", o.worker); err != nil {
		return err
	}
	return e.edit(o.worker, words[0], "apply "+words[1], func(it *item.Item,
		v *derive.View, w *world,
	) error {
		q, err := it.Question(words[1])
		switch {
		case err != nil:
			return err
		case q.Open():
			return fmt.Errorf("%s has no answer to apply yet", q.ID)
		case !q.Unapplied():
			return fmt.Errorf("%s needs no apply: it is applied (%s), or it blocked "+
				"all", q.ID, q.Applied)
		}
		q.Applied = o.at
		if o.at == "" {
			if len(v.Owed) == 0 || v.Owed[0].Name != item.Design {
				return fmt.Errorf("the design is not owed, so the answer is " +
					"folded into the branch: name that commit with -at")
			}
			q.Applied = item.Design
		} else if err := onBranch(it, w, o.at); err != nil {
			return err
		}
		e.say("applied\t%s\t%s\t%s", it.Name, q.ID, q.Applied)
		return nil
	})
}

// onBranch refuses a commit that is on no branch of the item on the remote.
func onBranch(it *item.Item, w *world, sha string) error {
	for _, k := range it.Work {
		r, err := w.clone(k.Repository)
		if err != nil {
			return err
		}
		head, err := r.Head(k.Branch)
		if err != nil {
			return err
		}
		if on, err := r.IsAncestor(sha, head); head != "" && err == nil && on {
			return nil
		}
	}
	return fmt.Errorf("%s is no commit of the item's branch on the remote: push the "+
		"commit that carries the answer, and name it", sha)
}

// cmdFind files a finding at the heads and prints its id.
func cmdFind(e *env, o *opts, words []string) error {
	err := need("class", o.class, "rule", o.rule, "where", o.where, "text", o.text,
		"worker", o.worker)
	if err != nil {
		return err
	}
	return e.edit(o.worker, words[0], "find", func(it *item.Item, v *derive.View,
		_ *world,
	) error {
		e.say("%s", it.AddFinding(item.Finding{Class: o.class, Rule: o.rule,
			Where: o.where, Text: o.text, By: o.worker, FoundAt: v.Heads}))
		return nil
	})
}

// cmdCloseFinding closes a finding as fixed, at commits pushed since it was
// found, or as accepted, which is Jeff's alone.
func cmdCloseFinding(e *env, o *opts, words []string) error {
	if err := need("worker", o.worker); err != nil {
		return err
	}
	if o.fixed == o.accepted {
		return usagef("wf close-finding: give -fixed or -accepted, one of them")
	}
	how := item.Fixed
	if o.accepted {
		how = item.Accepted
		if err := jeffOnly("accepting a finding", o.worker); err != nil {
			return err
		}
	}
	return e.edit(o.worker, words[0], how+" "+words[1], func(it *item.Item,
		v *derive.View, _ *world,
	) error {
		f, err := it.Finding(words[1])
		if err != nil {
			return err
		}
		if f.Closed != "" {
			return fmt.Errorf("%s is closed already, as %s", f.ID, f.Closed)
		}
		if o.fixed && maps.Equal(f.FoundAt, v.Heads) {
			return fmt.Errorf("%s was found at these commits and nothing is pushed "+
				"since: push the fix first", f.ID)
		}
		f.Closed, f.ClosedBy, f.ClosedAt = how, o.worker, v.Heads
		e.say("closed\t%s\t%s\t%s", it.Name, f.ID, how)
		return nil
	})
}

// cmdCommit commits and pushes files of the state branch that wf does not
// write: a note, a design, evidence, QUEUE.md, a hand edit of an item file.
// The paths are relative to the state directory.
func cmdCommit(e *env, o *opts, words []string) error {
	if err := need("worker", o.worker, "m", o.m); err != nil {
		return err
	}
	if err := checkWorker(o.worker); err != nil {
		return err
	}
	lines, err := store.Commit(e.state, o.worker, o.m, words)
	for _, l := range lines {
		fmt.Fprintln(e.stdout, l)
	}
	return err
}
