package derive_test

import (
	"strings"
	"testing"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/derive"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

// queue is a set of items with hand-made views, in priority order.
type queue struct {
	items  []*item.Item
	views  map[string]*derive.View
	merged map[string]bool
	takes  map[string]bool // by item; asked only of a host worker
	asked  []string        // the items takes was asked about
}

func newQueue() *queue {
	return &queue{views: map[string]*derive.View{}, merged: map[string]bool{},
		takes: map[string]bool{}}
}

func cloud(name string) derive.Step { return derive.Step{Name: name, Who: derive.Cloud} }
func host(h string) derive.Step {
	return derive.Step{Name: item.ValidateStep(h), Who: "host:" + h}
}

// add appends an item in the state, owed the steps. Every state but queued
// gives it a mark by a worker of its own, so that it is started.
func (q *queue) add(name string, state derive.State, owed ...derive.Step) *item.Item {
	it := &item.Item{Name: name}
	if state != derive.Queued {
		it.AddMark(item.Mark{Step: item.Design, Result: item.Pass, By: "cloud/" + name})
	}
	q.items = append(q.items, it)
	q.views[name] = &derive.View{State: state, Owed: owed}
	q.takes[name] = true
	return it
}

func (q *queue) next(lim derive.Limits, worker string) (offered string, idle []string) {
	offers, idle := derive.Next(q.items, q.views, lim, worker, when,
		func(name string) bool { return q.merged[name] },
		func(it *item.Item) bool {
			q.asked = append(q.asked, it.Name)
			return q.takes[it.Name]
		})
	var parts []string
	for _, o := range offers {
		parts = append(parts, o.Item.Name+" "+o.Step.Name)
	}
	return strings.Join(parts, ", "), idle
}

func TestNextOffersAWorkerItsKindInPriorityOrder(t *testing.T) {
	q := newQueue()
	q.add("a", derive.Working, host(qemu), host(vz), cloud(item.Review))
	q.add("b", derive.NeedsJeff, derive.Step{Name: item.DesignReview, Who: derive.Jeff},
		derive.Step{Name: item.Build, Who: derive.Cloud, Blocked: item.DesignReview})
	q.add("c", derive.Queued, cloud(item.Build))
	q.add("d", derive.Held)
	for worker, want := range map[string]string{
		"cloud/s1": "a review, c build",
		"jeff":     "b design-review",
		macQemu:    "a validate/qemu-any",
		macVz:      "a validate/macos-vz",
		windows:    "",
	} {
		got, idle := q.next(derive.Limits{}, worker)
		if got != want {
			t.Errorf("%s is offered [%s], want [%s]", worker, got, want)
		}
		if len(idle) == 0 {
			t.Errorf("%s: nothing says why the other items were passed over", worker)
		}
	}
	_, idle := q.next(derive.Limits{}, "cloud/s1")
	has(t, "the idle lines", idle, "b build: it waits for design-review")
	has(t, "the idle lines", idle, "d: held, with no step for cloud")
	_, idle = q.next(derive.Limits{}, windows)
	has(t, "the idle lines", idle, "a: working, with no step for host:windows-hyperv")
}

// TestNextOffersJeffTheDesign: a sitting with Jeff does the design, so he
// is offered it beside the steps that are his alone, also while paused; no
// other cloud step is his.
func TestNextOffersJeffTheDesign(t *testing.T) {
	q := newQueue()
	q.add("a", derive.Working, cloud(item.Design))
	q.add("b", derive.Working, cloud(item.Build), cloud(item.Review))
	for _, paused := range []bool{false, true} {
		got, _ := q.next(derive.Limits{Paused: paused}, "jeff")
		if got != "a design" {
			t.Errorf("paused %v: jeff is offered [%s], want [a design]", paused, got)
		}
	}
	if got, _ := q.next(derive.Limits{}, "cloud/s1"); got != "a design, b build, b review" {
		t.Errorf("a cloud worker is offered [%s]", got)
	}
}

func TestNextWhilePaused(t *testing.T) {
	q := newQueue()
	q.add("a", derive.Working, cloud(item.Build), host(qemu),
		derive.Step{Name: item.DesignReview, Who: derive.Jeff})
	lim := derive.Limits{Paused: true}
	for _, worker := range []string{"cloud/s1", macQemu} {
		got, idle := q.next(lim, worker)
		if got != "" || len(idle) != 1 || !strings.Contains(idle[0], "paused") {
			t.Errorf("paused, %s is offered [%s] with %q", worker, got, idle)
		}
	}
	if got, _ := q.next(lim, "jeff"); got != "a design-review" {
		t.Errorf("paused, Jeff is offered [%s]", got)
	}
}

func TestNextWaitsForAfter(t *testing.T) {
	q := newQueue()
	q.add("a", derive.Working, cloud(item.Build)).After = []string{"first", "second"}
	q.merged["first"] = true
	got, idle := q.next(derive.Limits{}, "cloud/s1")
	if got != "" {
		t.Errorf("offered [%s] before second merged", got)
	}
	has(t, "the idle lines", idle, "a: it is after second, which has not merged")
	q.merged["second"] = true
	if got, _ := q.next(derive.Limits{}, "cloud/s1"); got != "a build" {
		t.Errorf("offered [%s] after both merged", got)
	}
}

// TestNextTellsAMergerItsMergeWaits: the worker that will merge an item
// that lacks only pending CI is told so, by an idle line its merge poller
// reads; any other worker sees the item as one with no step for it.
func TestNextTellsAMergerItsMergeWaits(t *testing.T) {
	q := newQueue()
	q.add("a", derive.Working)
	q.views["a"].MergeWaits = &derive.Step{Name: item.Merge, Who: "machine:win",
		Why: "o/r#1 into program/x", Blocked: "CI on o/r#1"}
	got, idle := q.next(derive.Limits{}, "machine:win/win.r1")
	if got != "" {
		t.Errorf("offered [%s] of a merge that waits for CI", got)
	}
	has(t, "the machine's idle lines", idle, "a merge: it waits for CI on o/r#1")
	_, idle = q.next(derive.Limits{}, "cloud/s1")
	has(t, "a cloud worker's idle lines", idle, "a: working, with no step for cloud")
}

// TestNextOffersNobodyAnIdea: an idea is owed nothing, so no worker is
// offered it, Jeff included: scoping is a sitting, not a step.
func TestNextOffersNobodyAnIdea(t *testing.T) {
	q := newQueue()
	q.add("idea", derive.Queued).Title = "A title"
	v, err := derive.Derive(q.items[0], &fake{})
	if err != nil || v.State != derive.Idea {
		t.Fatalf("an item with a title only: %+v, %v", v, err)
	}
	q.views["idea"] = v
	for _, worker := range []string{"cloud/s1", "jeff", macQemu} {
		got, idle := q.next(derive.Limits{}, worker)
		if got != "" {
			t.Errorf("%s is offered [%s] of an idea", worker, got)
		}
		has(t, "the idle lines", idle, "idea: idea, with no step for "+item.Kind(worker))
	}
}

// TestNextWaitsForWhatBlocksAnItem: an item is not offered while an open
// item names it in blocks, as if it were after that item; it is once the
// blocking item has merged, or no longer names it.
func TestNextWaitsForWhatBlocksAnItem(t *testing.T) {
	q := newQueue()
	q.add("a", derive.Working, cloud(item.Build), derive.Step{Name: item.Merge, Who: derive.Jeff})
	blocker := q.add("found", derive.Idea)
	blocker.Blocks = "a"
	q.add("b", derive.Working, cloud(item.Review))
	for _, worker := range []string{"cloud/s1", "jeff"} {
		got, idle := q.next(derive.Limits{}, worker)
		if strings.Contains(got, "a ") {
			t.Errorf("%s is offered [%s] while found blocks a", worker, got)
		}
		has(t, "the idle lines", idle, "a: it is after found, which has not merged")
	}
	if blocker.After != nil || len(q.items[0].After) != 0 {
		t.Error("Next wrote the blocking item into an after:")
	}
	q.items = []*item.Item{q.items[0], q.items[2]} // found merged: it is no open item
	q.merged["found"] = true
	if got, _ := q.next(derive.Limits{}, "cloud/s1"); got != "a build, b review" {
		t.Errorf("offered [%s] once the blocking item merged", got)
	}
}

// TestNextLimitsItemsInProgress: a queued item is not started while the
// limit's worth of items are started and neither merged nor held; started
// items go on, and each queued item offered counts toward the limit.
func TestNextLimitsItemsInProgress(t *testing.T) {
	q := newQueue()
	q.add("held", derive.Held)
	q.add("a", derive.Working, cloud(item.Build))
	q.add("q1", derive.Queued, cloud(item.Build))
	q.add("b", derive.NeedsHost, host(qemu))
	q.add("q2", derive.Queued, cloud(item.Design))
	for limit, want := range map[int]string{
		0: "a build, q1 build, q2 design", // no limit
		1: "a build",
		2: "a build",
		3: "a build, q1 build",
		4: "a build, q1 build, q2 design",
	} {
		got, idle := q.next(derive.Limits{InProgress: limit}, "cloud/s1")
		if got != want {
			t.Errorf("in_progress %d: offered [%s], want [%s]", limit, got, want)
		}
		if limit == 2 {
			has(t, "the idle lines", idle, "q1: queued, and the limit of items in progress is reached")
		}
	}
	// The limit bounds unattended work: a sitting with Jeff starts a design
	// whatever is in progress.
	if got, _ := q.next(derive.Limits{InProgress: 1}, "jeff"); got != "q2 design" {
		t.Errorf("in_progress 1: jeff is offered [%s], want [q2 design]", got)
	}
	// Nor does it hold a fix for a red trunk, which the items in progress
	// wait on.
	q.items[2].RedMain = &item.RedMain{}
	if got, _ := q.next(derive.Limits{InProgress: 1}, "cloud/s1"); got != "a build, q1 build" {
		t.Errorf("in_progress 1: offered [%s], want the red-trunk fix q1 too", got)
	}
}

func TestNextAsksWhetherTheMachineTakesTheItem(t *testing.T) {
	q := newQueue()
	q.add("a", derive.NeedsHost, host(qemu))
	q.add("b", derive.NeedsHost, host(qemu), cloud(item.Review))
	q.takes["a"] = false
	got, idle := q.next(derive.Limits{}, macQemu)
	if got != "b validate/qemu-any" {
		t.Errorf("offered [%s]", got)
	}
	has(t, "the idle lines", idle, "a: this machine does not list every repository")
	q.asked = nil
	if got, _ := q.next(derive.Limits{}, "cloud/s1"); got != "b review" || len(q.asked) != 0 {
		t.Errorf("a cloud worker: offered [%s], machine asked about %q", got, q.asked)
	}
}

func TestNextRespectsLeases(t *testing.T) {
	q := newQueue()
	it := q.add("a", derive.Working, cloud(item.Build))
	lease := func(by string, until time.Time, released bool) {
		it.Leases = []item.Lease{{Step: item.Build, By: by, Until: until}}
		if released {
			it.Leases[0].Released = &when
		}
	}
	later, earlier := when.Add(time.Hour), when.Add(-time.Hour)
	for _, c := range []struct {
		name     string
		by       string
		until    time.Time
		released bool
		want     string
	}{
		{"another worker's live lease", "cloud/s2", later, false, ""},
		{"the worker's own lease, which it may renew", "cloud/s1", later, false, "a build"},
		{"another worker's lease that ran out", "cloud/s2", earlier, false, "a build"},
		{"another worker's released lease", "cloud/s2", later, true, "a build"},
	} {
		lease(c.by, c.until, c.released)
		got, idle := q.next(derive.Limits{}, "cloud/s1")
		if got != c.want {
			t.Errorf("%s: offered [%s], want [%s]", c.name, got, c.want)
		}
		if c.want == "" {
			has(t, "the idle lines", idle, "a build: cloud/s2 holds it until 2026-12-01T13:00:00Z")
		}
	}
}

// TestNextDoesNotOfferASessionWhatItGaveBack: a run that releases a step is
// not offered it again, so it cannot loop on it; another session is, and so
// is Jeff, who hands a design off and may sit down to it again.
func TestNextDoesNotOfferASessionWhatItGaveBack(t *testing.T) {
	q := newQueue()
	a := q.add("a", derive.Working, cloud(item.Design), host(qemu))
	a.Leases = []item.Lease{
		{Step: item.Design, By: "cloud/s1", Released: &when, Why: "the agent died"},
		{Step: item.Design, By: "jeff", Released: &when, Why: "handed off"},
		{Step: vQemu, By: macVz, Released: &when, Why: "no cache"},
	}
	got, idle := q.next(derive.Limits{}, "cloud/s1")
	if got != "" {
		t.Errorf("the session that gave design back is offered [%s]", got)
	}
	has(t, "the idle lines", idle,
		"a design: this session gave it back (the agent died): another takes it")
	for worker, want := range map[string]string{"cloud/s2": "a design", "jeff": "a design",
		macQemu: "", "host:qemu-any/macbook.r2": "a validate/qemu-any"} {
		if got, _ := q.next(derive.Limits{}, worker); got != want {
			t.Errorf("%s is offered [%s], want [%s]", worker, got, want)
		}
	}
}

// TestNextCapsASessionsSteps: a session's steps are its marks and its live
// leases; a machine's run is one session whichever host it serves.
func TestNextCapsASessionsSteps(t *testing.T) {
	q := newQueue()
	a := q.add("a", derive.Working, cloud(item.Build), host(qemu))
	b := q.add("b", derive.Working, cloud(item.Review), host(vz))
	q.add("c", derive.Working, cloud(item.Build))
	a.AddMark(item.Mark{Step: item.Review, Result: item.Pass, By: "cloud/s1"})
	b.Leases = []item.Lease{
		{Step: item.Review, By: "cloud/s1", Until: when.Add(time.Hour)},
		{Step: item.Build, By: "cloud/s1", Until: when.Add(-time.Hour)}, // ran out: not counted
	}
	for steps, want := range map[int]string{
		0: "a build, b review, c build", // no cap
		2: "",
		3: "a build",
		4: "a build, b review",
		9: "a build, b review, c build",
	} {
		got, idle := q.next(derive.Limits{Steps: steps}, "cloud/s1")
		if got != want {
			t.Errorf("a cap of %d with 2 taken: offered [%s], want [%s]", steps, got, want)
		}
		if steps == 2 {
			has(t, "the idle lines", idle, "this session has taken 2 steps, its cap of 2")
		}
		if steps == 3 {
			has(t, "the idle lines", idle, "b review: past this session's cap of steps")
		}
	}
	if got, _ := q.next(derive.Limits{Steps: 2}, "cloud/s2"); got != "a build, c build" {
		t.Errorf("another session under the cap: offered [%s]", got)
	}
	// macbook.r1 validated on qemu-any; the same run serving macos-vz has
	// taken that step. Another run of the machine has taken none.
	a.AddMark(item.Mark{Step: vQemu, Result: item.Pass, By: macQemu})
	if got, _ := q.next(derive.Limits{Steps: 1}, macVz); got != "" {
		t.Errorf("a machine's run past its cap is offered [%s]", got)
	}
	if got, _ := q.next(derive.Limits{Steps: 1}, "host:macos-vz/macbook.r2"); got != "b validate/macos-vz" {
		t.Errorf("the machine's next run is offered [%s]", got)
	}
}

func TestNextReportsAnItemWithNoView(t *testing.T) {
	q := newQueue()
	q.add("a", derive.Working, cloud(item.Build))
	delete(q.views, "a")
	got, idle := q.next(derive.Limits{}, "cloud/s1")
	if got != "" {
		t.Errorf("offered [%s]", got)
	}
	has(t, "the idle lines", idle, "a: it has no view")
}
