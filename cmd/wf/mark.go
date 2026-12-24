package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/derive"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/gate"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/hosts"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/repo"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/store"
)

// marking is one wf mark: the item, its view and the mark being made. over
// is set when the mark is the first build pass of a fix for a red trunk that
// came out over its limit: what was measured. carries is the cases a host's
// mark takes from the session's earlier round instead of running them again.
type marking struct {
	e       *env
	s       *store.State
	w       *world
	it      *item.Item
	v       *derive.View
	mark    item.Mark
	over    string
	carries []string
}

// errOver ends a mark that is not made because the fix is over its limit.
var errOver = errors.New("over the limit")

// cmdMark checks the step's row of DESIGN.md's table, appends the mark and
// applies the three-fails rule. A fix for a red trunk that is over its limit
// gets no mark: tooBig records that instead.
func cmdMark(e *env, o *opts, words []string) error {
	name, step, result := words[0], words[1], words[2]
	if err := markable(name, step, result, o); err != nil {
		return err
	}
	var over string
	message := fmt.Sprintf("%s: %s %s", name, step, result)
	err := e.change(o.worker, message, func(s *store.State, w *world) error {
		it, err := s.Item(name)
		if err != nil {
			return err
		}
		v, err := derive.Derive(it, w)
		if err != nil {
			return err
		}
		m := &marking{e: e, s: s, w: w, it: it, v: v, carries: o.carries,
			mark: item.Mark{Step: step, Result: result, By: o.worker, When: e.now(),
				Note: o.note}}
		if err := m.check(o.trigger); err != nil {
			return fmt.Errorf("%s of %s is not marked: %w", step, name, err)
		}
		if over = m.over; over != "" {
			return errOver
		}
		it.AddMark(m.mark)
		e.say("marked\t%s\t%s\t%s", name, step, result)
		n := it.FailsInARow(step)
		if result == item.Fail && n >= s.Config.FailedInARow() {
			text := fmt.Sprintf("%s failed %d times in a row; the last time: %s. "+
				"What changes before it is tried again?", step, n, o.note)
			id := it.Ask(item.Question{Text: text, Blocks: item.All, By: "wf",
				AskedAt: e.now()})
			e.say("asked Jeff %s: %s failed %d times in a row", id, step, n)
		}
		return nil
	})
	if errors.Is(err, errOver) {
		return e.tooBig(name, o.worker, over)
	}
	return err
}

// tooBig records, once, that a fix for a red trunk came out over its limit:
// what was measured goes on the item, in a commit that says so, and the
// build is given back. The item is Jeff's to scope from then on, whatever
// its branch becomes: nothing derives this again, and wf scope clears it.
func (e *env) tooBig(name, worker, over string) error {
	message := name + ": over the limit of a fix for a red trunk, to Jeff"
	err := e.change(worker, message, func(s *store.State, _ *world) error {
		it, err := s.Item(name)
		if err != nil {
			return err
		}
		if it.RedMain == nil || it.Brief.Problem != "" {
			return fmt.Errorf("%s was scoped meanwhile: run wf mark again", name)
		}
		it.RedMain.Over = over
		it.Drop(item.Build)
		return nil
	})
	if err != nil {
		return err
	}
	return fmt.Errorf("build of %s is not marked, and the step is given back: a fix for "+
		"a red trunk is built without Jeff's scoping only within a limit, and %s. That "+
		"is recorded on the item, which is Jeff's to scope now: nothing builds or "+
		"measures it again before he does", name, over)
}

// markable refuses a mark that no item's state could make right.
func markable(name, step, result string, o *opts) error {
	if err := need("worker", o.worker); err != nil {
		return err
	}
	_, isHost := item.HostOf(step)
	switch {
	case result != item.Pass && result != item.Fail:
		return usagef("wf mark: the result is pass or fail, not %q", result)
	case step == item.Publish:
		return fmt.Errorf("publish has no mark: it is done when no pull request is a " +
			"draft")
	case step == item.Merge:
		return fmt.Errorf("merge is recorded by wf merge %s, which reads GitHub", name)
	case (result == item.Fail || isHost) && o.note == "":
		return fmt.Errorf("a fail says what failed, and a host's mark names its " +
			"evidence: add -note")
	case len(o.carries) > 0 && !isHost:
		return fmt.Errorf("-carries goes with a validate step: it names the cases a " +
			"host's round takes from the session's round at an earlier head")
	case len(o.trigger) > 0 && (step != item.Design || result != item.Pass):
		return fmt.Errorf("-trigger goes with design pass: later, wf mark build " +
			"raises a trigger from the changed paths, and a departure is a question " +
			"or a finding")
	}
	return nil
}

// check is the step's row of the table. It completes the mark.
func (m *marking) check(triggers []string) error {
	step, pass := m.mark.Step, m.mark.Result == item.Pass
	if err := scopedFirst(m.v); err != nil {
		return fmt.Errorf("%w: wf release the step", err)
	}
	if step == item.DesignReview {
		return m.designReview(pass)
	}
	if l := m.it.Live(step, m.e.now()); l == nil || l.By != m.mark.By {
		return fmt.Errorf("it is not leased to %s: wf claim it first", m.mark.By)
	}
	if step == item.Design {
		return m.design(pass, triggers)
	}
	if err := m.atHeads(); err != nil {
		return err
	}
	switch host, isHost := item.HostOf(step); {
	case isHost:
		return m.validate(host)
	case step == item.Build && pass:
		return m.build()
	case step == item.Review && pass != (blocking(m.it) == ""):
		if pass {
			return fmt.Errorf("%s is an open fix finding: a review passes when none "+
				"is", blocking(m.it))
		}
		return fmt.Errorf("no fix finding is open: a review fails by filing one (wf find)")
	}
	return nil
}

// validate is a host's row: build passes at the heads, and the cases the
// mark carries may be carried.
func (m *marking) validate(host string) error {
	if !m.v.Passes[item.Build] {
		return fmt.Errorf("build does not pass at the heads, so there is nothing to " +
			"validate: wf release the step")
	}
	if len(m.carries) == 0 {
		return nil
	}
	return m.carried(host)
}

// carried checks the cases a host's mark carries from an earlier round
// instead of running them again (LOOP.md, "Native validation"). The round is
// the step's latest mark, and was this worker's, in this session; and in
// every entry the branch itself changed since only paths under the profile's
// native.checks.<host>, the host's validation program and its tests. Any
// other change, application code included, re-runs the whole suite. The
// mark's note then names the carried cases and the round they come from.
func (m *marking) carried(host string) error {
	cases, step := strings.Join(m.carries, ", "), m.mark.Step
	prev := m.it.Last(step)
	if prev == nil || prev.By != m.mark.By {
		return fmt.Errorf("it carries %s, but %s has no earlier round by %s: run the "+
			"whole suite", cases, step, m.mark.By)
	}
	for _, k := range m.it.Work {
		from, to := prev.At[k.Repository], m.mark.At[k.Repository]
		if from == to {
			continue
		}
		if from == "" {
			return fmt.Errorf("it carries %s, but the round it carries them from "+
				"names no commit of %s: run the whole suite", cases, k.Repository)
		}
		changed, err := m.w.OwnDelta(k, from, to)
		if err != nil {
			return err
		}
		p, err := m.w.profile(k)
		if err != nil {
			return err
		}
		outside, mapped := changed, false
		if p != nil {
			outside, mapped = p.Outside(host, changed)
		}
		switch {
		case len(outside) == 0:
		case !mapped:
			return fmt.Errorf("it carries %s, but the profile of %s lists no "+
				"native.checks.%s, so every change re-runs the whole suite", cases,
				k.Repository, host)
		default:
			return fmt.Errorf("it carries %s, but the branch changed %s, outside "+
				"native.checks.%s: run the whole suite", cases, outside[0], host)
		}
	}
	m.mark.Note += fmt.Sprintf("; carries %s from its round at %s", cases,
		headsLine(prev.At))
	return nil
}

// blocking is the first open fix finding's id, "" with none.
func blocking(it *item.Item) string {
	for i := range it.Findings {
		if it.Findings[i].Blocking() {
			return it.Findings[i].ID
		}
	}
	return ""
}

// unapplied is the first question Jeff answered whose answer nothing has
// folded in yet, "" with none.
func unapplied(it *item.Item) string {
	for i := range it.Questions {
		if it.Questions[i].Unapplied() {
			return it.Questions[i].ID
		}
	}
	return ""
}

// designReview is Jeff's verdict on the triggers. It needs no claim: the
// step is his alone.
func (m *marking) designReview(pass bool) error {
	if m.mark.By != item.Jeff {
		return fmt.Errorf("the final design review is Jeff's: only -worker jeff marks it")
	}
	if !slices.ContainsFunc(m.v.Owed, func(s derive.Step) bool {
		return s.Name == item.DesignReview
	}) {
		return fmt.Errorf("no design review is owed: it is owed when a trigger is " +
			"unreviewed and the design is marked")
	}
	when := m.mark.When
	for i := range m.it.Triggers {
		if pass && m.it.Triggers[i].ReviewedAt == nil {
			m.it.Triggers[i].ReviewedAt = &when
		}
	}
	return nil
}

// design is the design step's row: the brief's five parts, the design text
// committed beside the item, no question waiting, and the triggers raised.
func (m *marking) design(pass bool, triggers []string) error {
	it := m.it
	if it.Kind != item.Scoped {
		return fmt.Errorf("a fix item has no design: only Jeff makes an item scoped")
	}
	if !pass {
		return nil
	}
	if err := m.designed(); err != nil {
		return err
	}
	for _, q := range it.Questions {
		if q.Open() && q.Blocks == item.Design {
			return fmt.Errorf("%s blocks design and is open", q.ID)
		}
	}
	if id := unapplied(it); id != "" {
		return fmt.Errorf("the answer to %s is not folded in: wf apply %s %s", id,
			it.Name, id)
	}
	for _, t := range triggers {
		kind, why, ok := strings.Cut(t, "=")
		if !ok || why == "" {
			return fmt.Errorf("-trigger %q is not KIND=WHY", t)
		}
		m.raise(kind, why, m.mark.By)
	}
	return nil
}

// designed checks what a design is marked on: a brief with all five parts,
// and the design text committed beside the item.
func (m *marking) designed() error {
	if part := m.it.Brief.Lacks(); part != "" {
		return fmt.Errorf("the brief has no %s: a design is held to a brief with "+
			"all five parts", part)
	}
	text := m.s.File(m.it, ".design.md")
	if info, err := os.Stat(text); err != nil || info.Size() == 0 {
		return fmt.Errorf("there is no design text at %s", text)
	}
	cmd := exec.Command("git", "status", "--porcelain", "--", text)
	cmd.Dir = m.s.Dir
	if out, err := cmd.Output(); err != nil || len(out) > 0 {
		return fmt.Errorf("the design text %s is not committed: wf commit it", text)
	}
	return nil
}

// raise adds a trigger of the kind unless the item has one: a reviewed kind
// stays reviewed.
func (m *marking) raise(kind, why, by string) {
	if slices.ContainsFunc(m.it.Triggers, func(t item.Trigger) bool {
		return t.Kind == kind
	}) {
		return
	}
	m.it.Triggers = append(m.it.Triggers, item.Trigger{Kind: kind, Why: why, By: by,
		RaisedAt: m.mark.When})
	m.e.say("raised the %s trigger (%s): Jeff's final design review is owed", kind, why)
}

// require adds the host to the item's unless the item names it already. It
// stays on the item, as a trigger does: a later change that no longer
// reaches the host leaves its mark standing, or its run owed. A host no
// machine can take for this item refuses the mark: the run would be owed for
// ever, and wf validate would fail for the whole state.
func (m *marking) require(host, repository string) error {
	if slices.Contains(m.it.Hosts, host) {
		return nil
	}
	all := repositories(m.it)
	if ok, _ := hosts.Takers(m.s.Config.Machines, host, all); len(ok) == 0 {
		return fmt.Errorf("the profile of %s requires the host %s, and no machine in "+
			"config.yaml serves it and lists every repository of the item (%s): Jeff "+
			"adds what is missing to one machine", repository, host,
			strings.Join(all, ", "))
	}
	m.it.Hosts = append(m.it.Hosts, host)
	m.e.say("added the host %s, which the profile of %s requires: %s is owed", host,
		repository, item.ValidateStep(host))
	return nil
}

// atHeads sets the mark's commits: each entry's branch head on the remote.
// The entry's worktree must be at that commit with nothing uncommitted, so
// that the mark is of what was built, run or read. An entry whose pull
// request has merged is settled and has no worktree to check.
func (m *marking) atHeads() error {
	m.mark.At = item.Heads{}
	for _, k := range m.it.Work {
		head := m.v.Heads[k.Repository]
		if head == "" {
			return fmt.Errorf("%s has no branch %s on the remote, so there is no "+
				"commit to mark: push it, or wf release the step", k.Repository,
				k.Branch)
		}
		m.mark.At[k.Repository] = head
		pr, err := m.w.PR(k)
		if err != nil {
			return err
		}
		if pr.Merged {
			continue
		}
		dir := repo.Worktree(m.e.scratch, k.Repository, m.it.Name)
		if err := repo.CleanAt(dir, head); err != nil {
			return err
		}
	}
	return nil
}

// measure is the one time a fix for a red trunk is measured: when its build
// is marked a pass and no pass is recorded yet, unless Jeff has scoped it.
// It sets over when the fix is over its limit.
func (m *marking) measure() (err error) {
	pass := func(k item.Mark) bool { return k.Step == item.Build && k.Result == item.Pass }
	if m.it.RedMain != nil && m.it.Brief.Problem == "" &&
		!slices.ContainsFunc(m.it.Marks, pass) {
		m.over, err = m.w.over(m.it)
	}
	return err
}

// build is the build step's row: findings fixed, answers applied, a pull
// request for every entry, and the profile's gates passing in the worktree.
// It raises a trigger for each kind whose paths the branch changes, and adds
// the hosts the profile requires for them to the item's. A fix
// for a red trunk is measured before any of it: over its limit, the row is
// not checked, since there is no pass to record.
func (m *marking) build() error {
	if err := m.measure(); err != nil || m.over != "" {
		return err
	}
	if id := blocking(m.it); id != "" {
		return fmt.Errorf("%s is an open fix finding: fix it and wf close-finding it, "+
			"or Jeff accepts it", id)
	}
	if id := unapplied(m.it); id != "" {
		return fmt.Errorf("the answer to %s is not applied: fold it in and wf apply "+
			"%s %s -at <commit>", id, m.it.Name, id)
	}
	var failed []string
	for i := range m.it.Work {
		k := &m.it.Work[i]
		if pr, err := m.w.PR(*k); err != nil {
			return err
		} else if pr.Merged {
			continue
		}
		n, err := m.e.gh.Open(k.Repository, k.Branch)
		if err != nil {
			return err
		}
		if n != 0 {
			k.PR = n
		}
		if k.PR == 0 {
			return fmt.Errorf("%s has no open pull request of %s: open a draft into "+
				"%s", k.Repository, k.Branch, k.Trunk)
		}
		lines, err := m.gates(*k)
		if err != nil {
			return err
		}
		failed = append(failed, lines...)
	}
	if len(failed) > 0 {
		return fmt.Errorf("the gates fail at the head:\n%s", strings.Join(failed, "\n"))
	}
	return nil
}

// gates runs the entry's profile gates in its worktree and returns a line
// for each that failed. A repository with no profile has none, and the mark
// says so.
func (m *marking) gates(k item.Work) (failed []string, err error) {
	p, err := m.w.profile(k)
	if err != nil {
		return nil, err
	}
	if note := unlisted(k, p); note != "" {
		m.mark.Note = strings.TrimPrefix(m.mark.Note+"; "+note, "; ")
	}
	if p == nil {
		return nil, nil
	}
	clone, err := m.w.clone(k.Repository)
	if err != nil {
		return nil, err
	}
	changed, err := clone.Changed(k.Trunk, k.Branch)
	if err != nil {
		return nil, err
	}
	dir := repo.Worktree(m.e.scratch, k.Repository, m.it.Name)
	results := gate.Fast(dir, k.Trunk, p)
	platform, err := gate.Platform(dir, k.Trunk, p.PlatformGate, changed)
	if err != nil {
		return nil, err
	}
	for _, r := range append(results, platform...) {
		if !r.OK {
			failed = append(failed, fmt.Sprintf("%s: %s failed:\n%s", k.Repository,
				r.Name, r.Output))
		}
	}
	triggered := p.Triggered(changed)
	for _, kind := range slices.Sorted(maps.Keys(triggered)) {
		if paths := triggered[kind]; len(paths) > 0 {
			m.raise(kind, "the branch changes "+strings.Join(paths, ", "), "wf")
		}
	}
	for _, host := range p.Requires(changed) {
		if err := m.require(host, k.Repository); err != nil {
			return nil, err
		}
	}
	return failed, nil
}

// cmdMerge records the merges GitHub reports and closes the item once
// every pull request has merged. Before that, the wf merge of a cloud
// worker or of a machine's wrapper merges each pull request that is ready
// on a trunk config.yaml gives it (merge: loop, merge: <machine>), in the
// entries' after order.
func cmdMerge(e *env, o *opts, words []string) error {
	if err := need("worker", o.worker); err != nil {
		return err
	}
	name := words[0]
	return e.change(o.worker, name+": merged", func(s *store.State, w *world) error {
		it, err := s.Item(name)
		if err != nil {
			return err
		}
		for range len(it.Work) + 1 {
			v, err := derive.Derive(it, w)
			if err != nil {
				return err
			}
			next, commits, err := unmerged(it, w)
			if err != nil {
				return err
			}
			if next == nil && len(commits) < len(it.Work) {
				return fmt.Errorf("the work entries' after: lines form a " +
					"circle, so none can merge first: remove one")
			}
			if next == nil {
				it.AddMark(item.Mark{Step: item.Merge, Result: item.Pass,
					At: v.Heads, By: o.worker, When: e.now(),
					Note: "merged as " + headsLine(commits)})
				s.Close(it)
				e.say("merged\t%s\t%s", name, headsLine(commits))
				return nil
			}
			if err := e.mergeNext(it, v, *next, o.worker, w); err != nil {
				return err
			}
		}
		return fmt.Errorf("%s: GitHub still reports a pull request unmerged after its "+
			"merge: run wf merge again", name)
	})
}

// unmerged is the first entry whose pull request has not merged and whose
// after entries all have, nil when every entry has merged; and the merge
// commit of each that has.
func unmerged(it *item.Item, w *world) (next *item.Work, commits item.Heads, err error) {
	commits = item.Heads{}
	for _, k := range it.Work {
		pr, err := w.PR(k)
		if err != nil {
			return nil, nil, err
		}
		if pr.Merged {
			commits[k.Repository] = pr.MergeCommit
		}
	}
	for i, k := range it.Work {
		waits := func(r string) bool { return commits[r] == "" }
		first := next == nil && commits[k.Repository] == ""
		if first && !slices.ContainsFunc(k.After, waits) {
			next = &it.Work[i]
		}
	}
	return next, commits, nil
}

// mergeNext merges the entry's pull request, pinned to its head, when the
// item is PR ready, config.yaml gives the trunk's merge to the worker's kind
// (merge: loop to a cloud worker, merge: <machine> to that machine's
// wrapper), the worker holds the merge's lease (so wf next offered it: not
// paused, its after items merged), GitHub reports it mergeable and the trunk's
// ruleset requires a check. Otherwise it says what the merge waits for.
func (e *env) mergeNext(it *item.Item, v *derive.View, k item.Work, worker string,
	w *world,
) error {
	who, err := w.MergeBy(k)
	if err != nil {
		return err
	}
	switch {
	case !v.Ready:
		e.say("%s is not PR ready, so nothing merges: %s", it.Name,
			strings.Join(v.Missing, "; "))
		return errNothing
	case who == derive.Jeff || item.Kind(worker) != who:
		e.say("%s into %s waits for the merge, which is %s's", prKey(k), k.Trunk, who)
		return errNothing
	}
	if l := it.Live(item.Merge, e.now()); l == nil || l.By != worker {
		return fmt.Errorf("the merge of %s is not leased to %s: wf claim it first, "+
			"which wf next offers when the loop may merge", it.Name, worker)
	}
	pr, err := w.PR(k)
	if err != nil {
		return err
	}
	required, err := e.gh.Required(k.Repository, k.Trunk)
	if err != nil {
		return err
	}
	switch {
	case !pr.Mergeable:
		return fmt.Errorf("GitHub does not report %s mergeable, or has not worked it "+
			"out yet: run wf merge again, or look at the pull request", prKey(k))
	case len(required) == 0:
		return fmt.Errorf("the ruleset of %s in %s requires no check: the loop merges "+
			"only where one is required", k.Trunk, k.Repository)
	}
	commit, err := e.gh.Merge(k.Repository, k.PR, pr.Head)
	if err != nil {
		return err
	}
	delete(w.prs, prKey(k))
	e.say("merged\t%s\tinto %s as %s", prKey(k), k.Trunk, commit)
	return nil
}
