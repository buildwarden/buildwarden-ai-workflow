package derive_test

// Past items replayed as marks, findings, questions and real commits, with
// what is owed asserted after each event. The two recorded items are from
// the old loop's queue/done; what each fix touched is the stage 3 audit's
// reading of the queue history (the branch commits are in no checkout).

import (
	"slices"
	"testing"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/derive"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

const (
	hyperv = "windows-hyperv"
	qemu   = "qemu-any"
	vz     = "macos-vz"

	vHyperv = "validate/" + hyperv
	vQemu   = "validate/" + qemu
	vVz     = "validate/" + vz

	builder  = "cloud/build1"
	reviewer = "cloud/review1"
	tick     = "cloud/tick1"
	windows  = "host:" + hyperv + "/windows-desktop.r1"
	macQemu  = "host:" + qemu + "/macbook.r1"
	macVz    = "host:" + vz + "/macbook.r1"
)

// driverPaths is a profile's native.unaffected for the three hosts: each
// host cannot be reached by another driver's directory or by the docs.
func driverPaths() map[string][]string {
	return map[string][]string{
		hyperv: {"driver/qemu/", "driver/vz/", "docs/"},
		qemu:   {"driver/hyperv/", "driver/vz/", "docs/"},
		vz:     {"driver/hyperv/", "driver/qemu/", "docs/"},
	}
}

// TestReplayHypervRelayPerBuildChannel is hyperv-relay-per-build-channel: 40
// steps in the old loop, with two returns to Design by Jeff, one from
// consolidation and three from windows-hyperv, and qemu-any and macos-vz
// each validated three times.
func TestReplayHypervRelayPerBuildChannel(t *testing.T) {
	w := newWorld(t, product)
	w.unaffected[product] = driverPaths()
	s := newScenario(t, w, item.Scoped, []string{hyperv, qemu, vz}, product)
	s.it.Name = "hyperv-relay-per-build-channel"
	repo := w.repos[product]

	// Design. Jeff has left the sitting; the design agent goes on alone and
	// stops at a question whose answer changes what follows.
	s.expect(derive.Queued, "design")
	s.claim(item.Design, "cloud/design1")
	s.expect(derive.Working, "design")
	q1 := s.ask(item.Design, "Which resolvers does the relay VM get?", "cloud/design1")
	v := s.expect(derive.NeedsJeff, "design!q1")
	has(t, "Jeff's list", jeffs(v), "q1 (blocks design)")
	s.answer(q1, "the host's by default; an optional [vm] dns key")
	s.expect(derive.Working, "design")
	s.apply(q1, "design")
	s.trigger("seam", "the relay's upstream DNS is delivered in the claim", "cloud/design1")
	s.mark(item.Design, item.Pass, "cloud/design1")

	// The claim is a seam, so Jeff's final design review is owed, and build
	// waits for it. He sent the design back twice (11-08 and 11-09).
	for range 2 {
		v = s.expect(derive.NeedsJeff, "design-review build!design-review")
		has(t, "Jeff's list", jeffs(v), "design-review: the final design review, for seam")
		s.mark(item.DesignReview, item.Fail, item.Jeff)
		s.expect(derive.Working, "design")
		s.mark(item.Design, item.Pass, "cloud/design1")
	}
	v = s.expect(derive.NeedsJeff, "design-review build!design-review")
	if want := "design-review: the final design review, for seam (the relay's upstream " +
		"DNS is delivered in the claim)"; len(v.Jeff) != 1 || v.Jeff[0].Text != want {
		t.Errorf("Jeff's list is %q, want only %q", jeffs(v), want)
	}
	s.mark(item.DesignReview, item.Pass, item.Jeff)
	if n := len(s.it.Questions); n != 1 {
		t.Fatalf("two failed design reviews in a row asked Jeff: %d questions", n)
	}

	// Build. The branch exists before its mark; build is owed until wf
	// records the pass.
	s.expect(derive.Working, "build")
	c1 := s.commit("driver/hyperv/relayseed.go", "cmd/relay/dhcp.go", "relay/claim.go",
		"tools/relay-vm/init", "driver/qemu/qemu.go", "driver/vz/vz.go", "specs/claim/v1.md")
	s.expect(derive.Working, "build")
	s.mark(item.Build, item.Pass, builder)
	const three = vHyperv + " " + vQemu + " " + vVz

	// Review and the hosts are owed together. The review finds what the old
	// loop's consolidation found: plan task 36's tests are missing.
	s.expect(derive.Working, three+" review:full")
	f1 := s.reviewFails(product+":driver/hyperv/relayseed.go", "task 36's tests are missing")
	v = s.expect(derive.Working, "build")
	has(t, "build's reason", []string{v.Owed[0].Why}, "f1 is an open fix finding")
	s.commit("driver/hyperv/relayseed_test.go")
	s.closeFinding(f1, item.Fixed, builder)
	s.expect(derive.Working, "build") // the pass is stale: the branch changed
	s.mark(item.Build, item.Pass, builder)
	v = s.expect(derive.Working, three+" review:delta")
	if from := v.Owed[3].From[product]; from != c1 {
		t.Errorf("the delta review starts at %s, want the failed review's commit %s", from, c1)
	}
	s.mark(item.Review, item.Pass, reviewer)
	s.expect(derive.NeedsHost, three)
	s.mark(vQemu, item.Pass, macQemu)
	s.mark(vVz, item.Pass, macVz)
	s.expect(derive.NeedsHost, vHyperv)

	// Trunk moves under a path that reaches qemu-any, and the builder merges
	// it in. Nothing goes stale: the branch itself changed nothing.
	before := repo.head(s.it.Work[0].Branch)
	repo.commit("main", "driver/qemu/image.go", "driver/hostutil.go", "README.md")
	merged := repo.merge(s.it.Work[0].Branch, "main")
	if plain := lines(repo.git("diff", "--name-only", before, merged)); !slices.Contains(plain,
		"driver/qemu/image.go") {
		t.Fatalf("the merge did not bring trunk's change in: %q", plain)
	}
	s.expect(derive.NeedsHost, vHyperv)

	// Native failure 1 (976ae9f). A fail that stands owes build, and only
	// build, to the host that failed first: the Windows session fixes it in
	// place. Its fix is confined to driver/hyperv: build, a delta review and
	// windows-hyperv are owed again, and neither other host.
	s.mark(vHyperv, item.Fail, windows)
	v = s.expect(derive.NeedsHost, "build")
	has(t, "build's reason", []string{v.Owed[0].Why}, vHyperv+" failed at the head")
	if v.Owed[0].Who != "host:"+hyperv {
		t.Errorf("the build after a host's fail is owed to %s", v.Owed[0].Who)
	}
	s.claim(item.Build, windows)
	s.commit("driver/hyperv/winseed_windows.go")
	s.expect(derive.Working, "build")
	s.mark(item.Build, item.Pass, windows)
	v = s.expect(derive.Working, vHyperv+" review:delta")
	if !v.Passes[vQemu] || !v.Passes[vVz] || v.Passes[vHyperv] || v.Passes[item.Review] {
		t.Errorf("after a fix under driver/hyperv: passes %v", v.Passes)
	}
	s.mark(item.Review, item.Pass, reviewer)
	s.expect(derive.NeedsHost, vHyperv)

	// Native failure 2 (59d7440). The Windows session gives the build back,
	// and the cloud builds it. Its fix touches driver/hostutil.go and
	// cmd/warden, which every host is reached by: all three are owed again.
	s.mark(vHyperv, item.Fail, windows)
	s.expect(derive.NeedsHost, "build")
	s.giveBack(item.Build, windows, "the fix is in code every host shares")
	s.expect(derive.Working, "build")
	s.commit("driver/hostutil.go", "cmd/warden/setupslots.go")
	s.mark(item.Build, item.Pass, builder)
	v = s.expect(derive.Working, three+" review:delta")
	has(t, "what is missing", v.Missing, vQemu+" does not pass: its pass is stale: "+
		"feat/an-item changed cmd/warden/setupslots.go, driver/hostutil.go")
	s.mark(vQemu, item.Pass, macQemu)
	s.mark(vVz, item.Pass, macVz)
	s.mark(item.Review, item.Pass, reviewer)
	s.expect(derive.NeedsHost, vHyperv)

	// Native failure 3 (5ac5532) is the step's third fail in a row: wf asks
	// Jeff, and nothing is owed until he answers. His answer has nothing to
	// apply: the build the fail reopened reads it and fixes the failure,
	// again under driver/hyperv only.
	s.mark(vHyperv, item.Fail, windows)
	v = s.expect(derive.NeedsJeff, "")
	has(t, "Jeff's list", jeffs(v), "q2 (blocks all): validate/windows-hyperv failed 3 times")
	s.answer("q2", "go on: the range check belongs before the platform refusal")
	v = s.expect(derive.NeedsHost, "build")
	has(t, "build's reason", []string{v.Owed[0].Why}, vHyperv+" failed at the head")
	// The give-back of failure 2 came before this fail: the host is offered
	// the build again, and gives it back again.
	s.giveBack(item.Build, windows, "Jeff's answer is for the cloud builder")
	s.expect(derive.Working, "build")
	c5 := s.commit("driver/hyperv/setupslots_windows.go", "docs/book/src/guide/windows.md")
	s.mark(item.Build, item.Pass, builder)
	s.expect(derive.Working, vHyperv+" review:delta")
	s.mark(vHyperv, item.Pass, windows)
	s.expect(derive.Working, "review:delta")
	s.mark(item.Review, item.Pass, reviewer)

	// PR ready: the tick publishes, then the merge is Jeff's. Six builds
	// later the design's marks still pass: they never go stale.
	v = s.expect(derive.PRReady, "publish")
	if !v.Ready || len(v.Missing) != 0 {
		t.Errorf("PR ready with something missing: %q", v.Missing)
	}
	if !v.Passes[item.Design] || !v.Passes[item.DesignReview] {
		t.Errorf("the design's marks went stale: %v", v.Passes)
	}
	w.prs[product].Draft = false
	v = s.expect(derive.PRReady, "merge")
	if v.Owed[0].Who != derive.Jeff {
		t.Errorf("the merge into main is owed to %s", v.Owed[0].Who)
	}
	has(t, "Jeff's list", jeffs(v), "merge: buildwarden/buildwarden#131 into main")
	w.prs[product].Merged, w.prs[product].Head = true, c5
	v = s.expect(derive.Working, "merge")
	if v.Owed[0].Who != derive.Cloud {
		t.Errorf("recording a merge Jeff made is owed to %s", v.Owed[0].Who)
	}
	s.mark(item.Merge, item.Pass, tick)
	s.expect(derive.Merged, "")

	// The old loop: 40 steps, 26 of them repeats. Here every repeat but two
	// is a failure's own consequence; the two are qemu-any and macos-vz
	// after the one fix that could reach them (the old loop ran four).
	want := item.Rounds{Item: s.it.Name, Kind: item.Scoped, Marks: 25, Repeats: 17, Fails: 6}
	if got := s.it.Rounds(); got != want {
		t.Errorf("rounds %+v, want %+v", got, want)
	}
}

// TestReplayConfigLookupTestSymlinkedTmp is config-lookup-test-symlinked-tmp,
// a one-test fix that took 12 steps in the old loop: build, review, PR ready.
func TestReplayConfigLookupTestSymlinkedTmp(t *testing.T) {
	w := newWorld(t, product)
	s := newScenario(t, w, item.Fix, nil, product)
	s.it.Name = "config-lookup-test-symlinked-tmp"

	v := s.expect(derive.Queued, "build")
	has(t, "build's reason", []string{v.Owed[0].Why}, "it has no mark")
	if len(v.Notes) != 0 || len(v.Jeff) != 0 {
		t.Errorf("a fix item with no host has notes %q, Jeff's %q", v.Notes, jeffs(v))
	}
	s.claim(item.Build, builder)
	s.expect(derive.Working, "build")
	s.commit("cmd/warden/config_test.go")
	s.mark(item.Build, item.Pass, builder)
	w.prs[product].CI = derive.Pending
	if v = s.expect(derive.Working, "review:full"); v.MergeWaits != nil {
		t.Errorf("an item that lacks its review too waits for its merge: %+v", v.MergeWaits)
	}
	s.mark(item.Review, item.Pass, reviewer)

	// CI has not finished: nothing is owed, and the item is still working.
	// Its merge, Jeff's here, waits for CI alone.
	v = s.expect(derive.Working, "")
	has(t, "what is missing", v.Missing, "CI is pending on buildwarden/buildwarden#131")
	if m := v.MergeWaits; m == nil || m.Who != derive.Jeff ||
		m.Blocked != "CI on buildwarden/buildwarden#131" {
		t.Errorf("the merge that waits for CI: %+v", m)
	}
	w.prs[product].CI = derive.Green

	s.expect(derive.PRReady, "publish")
	w.prs[product].Draft = false
	v = s.expect(derive.PRReady, "merge")
	has(t, "Jeff's list", jeffs(v), "merge: buildwarden/buildwarden#131 into main")
	w.prs[product].Merged = true
	s.mark(item.Merge, item.Pass, tick)
	s.expect(derive.Merged, "")
	want := item.Rounds{Item: s.it.Name, Kind: item.Fix, Marks: 3}
	if got := s.it.Rounds(); got != want {
		t.Errorf("rounds %+v, want %+v", got, want)
	}
}

// TestRedCIReopensBuild: CI red at the head owes build, and a fix that turns
// it green owes the review its delta.
func TestRedCIReopensBuild(t *testing.T) {
	w := newWorld(t, product)
	s := newScenario(t, w, item.Fix, nil, product)
	s.commit("cmd/warden/config_test.go")
	s.mark(item.Build, item.Pass, builder)
	s.mark(item.Review, item.Pass, reviewer)
	w.prs[product].CI = derive.Red
	v := s.expect(derive.Working, "build")
	has(t, "build's reason", []string{v.Owed[0].Why}, "CI is red on buildwarden/buildwarden#131")
	s.commit("cmd/warden/config_test.go")
	w.prs[product].CI = derive.Green
	s.mark(item.Build, item.Pass, builder)
	s.expect(derive.Working, "review:delta")
}

// TestBehindTrunkReopensBuild: a pull request GitHub reports behind or
// conflicting with its trunk is not PR ready and owes build, on Jeff's trunk
// as on the loop's, but only once GitHub has caught up with the branch. The
// build merges the trunk in, which leaves every mark standing.
func TestBehindTrunkReopensBuild(t *testing.T) {
	for _, loop := range []bool{false, true} {
		w := newWorld(t, product)
		w.loop[product+"@main"] = loop
		s := newScenario(t, w, item.Fix, nil, product)
		branch := s.it.Work[0].Branch
		old := s.commit("cmd/warden/config_test.go")
		s.mark(item.Build, item.Pass, builder)
		s.mark(item.Review, item.Pass, reviewer)
		w.prs[product].Draft = false
		s.expect(derive.PRReady, "merge")

		w.repos[product].commit("main", "relay/claim.go")
		w.prs[product].Behind = true
		v := s.expect(derive.Working, "build")
		line := product + "#131 is behind or conflicts with its trunk: merge the trunk in"
		has(t, "build's reason", []string{v.Owed[0].Why}, line)
		has(t, "what it lacks", v.Missing, line)

		w.repos[product].merge(branch, "main")
		w.prs[product].Head = old // GitHub has not caught up with the merge
		s.expect(derive.Working, "")
		w.prs[product].Head, w.prs[product].Behind = "", false
		s.expect(derive.PRReady, "merge")
	}
}

// TestDesignReviewOnlyOnATrigger: a scoped item whose design trips no
// trigger goes from design to build with nothing asked of Jeff; one that
// trips a trigger waits for his review, and a reviewed trigger stays so.
func TestDesignReviewOnlyOnATrigger(t *testing.T) {
	t.Run("no trigger", func(t *testing.T) {
		s := newScenario(t, newWorld(t, product), item.Scoped, nil, product)
		s.expect(derive.Queued, "design")
		s.mark(item.Design, item.Pass, "cloud/design1")
		v := s.expect(derive.Working, "build")
		if len(v.Jeff) != 0 {
			t.Errorf("a design that trips no trigger asks Jeff: %q", jeffs(v))
		}
	})
	t.Run("a trigger", func(t *testing.T) {
		s := newScenario(t, newWorld(t, product), item.Scoped, nil, product)
		s.trigger("security", "the relay accepts a new claim field", "cloud/design1")
		s.trigger("departure", "the brief said no new config key", "cloud/design1")
		s.mark(item.Design, item.Pass, "cloud/design1")
		v := s.expect(derive.NeedsJeff, "design-review build!design-review")
		has(t, "Jeff's list", jeffs(v), "security (the relay accepts a new claim field), departure")
		has(t, "what is missing", v.Missing, "the security trigger is not reviewed")
		s.mark(item.DesignReview, item.Pass, item.Jeff)
		s.expect(derive.Working, "build")
		s.commit("relay/claim.go")
		s.mark(item.Build, item.Pass, builder)
		s.expect(derive.Working, "review:full")
	})
	// wf mark build raises a trigger when the branch changes a path the
	// profile lists, which also catches a fix item. Review goes on; publish
	// waits for Jeff.
	t.Run("raised at build, on a fix item", func(t *testing.T) {
		w := newWorld(t, product)
		s := newScenario(t, w, item.Fix, nil, product)
		s.commit("cmd/warden/main.go")
		s.mark(item.Build, item.Pass, builder)
		s.trigger("surface", "the branch changes cmd/warden/", "wf")
		s.expect(derive.Working, "design-review review:full")
		s.mark(item.Review, item.Pass, reviewer)
		v := s.expect(derive.NeedsJeff, "design-review")
		if v.Ready {
			t.Error("PR ready with an unreviewed trigger")
		}
		// A change asked for meanwhile waits for the review too.
		f := s.find(item.Fix, product+":cmd/warden/main.go", "the flag is not documented", "jeff")
		s.expect(derive.NeedsJeff, "design-review build!design-review")
		s.closeFinding(f, item.Accepted, item.Jeff)
		s.mark(item.DesignReview, item.Pass, item.Jeff)
		s.expect(derive.PRReady, "publish")
	})
	// A design review Jeff fails reopens build with his reason, and he
	// reviews again what comes back. A fix item has no design to redo.
	t.Run("failed on a fix item", func(t *testing.T) {
		s := newScenario(t, newWorld(t, product), item.Fix, nil, product)
		s.commit("cmd/warden/main.go")
		s.mark(item.Build, item.Pass, builder)
		s.mark(item.Review, item.Pass, reviewer)
		s.trigger("surface", "the branch changes cmd/warden/", "wf")
		s.fail(item.DesignReview, item.Jeff, "no new flag")
		v := s.expect(derive.Working, "build")
		has(t, "build's reason", []string{v.Owed[0].Why},
			"Jeff failed the design review since: no new flag")
		s.commit("cmd/warden/main.go")
		s.mark(item.Build, item.Pass, builder)
		s.expect(derive.Working, "design-review review:delta")
		s.mark(item.Review, item.Pass, reviewer)
		s.mark(item.DesignReview, item.Pass, item.Jeff)
		s.expect(derive.PRReady, "publish")
	})
	// On a scoped item the design is redone first, he reviews it, and then
	// the branch is made to follow it: the code he rejected is never ready.
	t.Run("failed on a scoped item after its build", func(t *testing.T) {
		s := newScenario(t, newWorld(t, product), item.Scoped, nil, product)
		s.mark(item.Design, item.Pass, "cloud/design1")
		s.commit("specs/claim.md")
		s.mark(item.Build, item.Pass, builder)
		s.mark(item.Review, item.Pass, reviewer)
		s.trigger("seam", "the branch changes specs/", "wf")
		s.fail(item.DesignReview, item.Jeff, "the brief has no specification change")
		s.expect(derive.Working, "design")
		s.mark(item.Design, item.Pass, "cloud/design2")
		v := s.expect(derive.NeedsJeff, "design-review build!design-review")
		has(t, "build's reason", []string{v.Owed[1].Why},
			"Jeff failed the design review since: the brief has no specification change")
		s.mark(item.DesignReview, item.Pass, item.Jeff)
		s.expect(derive.Working, "build")
		s.commit("specs/claim.md")
		s.mark(item.Build, item.Pass, builder)
		s.expect(derive.Working, "review:delta")
		s.mark(item.Review, item.Pass, reviewer)
		s.expect(derive.PRReady, "publish")
	})
}

// TestAQuestionBlocksItsStepOnly: a question that blocks one step leaves
// the others owed and startable; the item is not PR ready while it is open
// or its answer is not applied.
func TestAQuestionBlocksItsStepOnly(t *testing.T) {
	w := newWorld(t, product)
	w.unaffected[product] = driverPaths()
	s := newScenario(t, w, item.Fix, []string{qemu, vz}, product)
	s.commit("driver/hostutil.go")
	s.mark(item.Build, item.Pass, builder)
	q := s.ask(vQemu, "The macbook has no KVM image for arm64: validate on x86 only?", macQemu)
	v := s.expect(derive.Working, vQemu+"!q1 "+vVz+" review:full")
	has(t, "Jeff's list", jeffs(v), "q1 (blocks validate/qemu-any)")
	s.mark(item.Review, item.Pass, reviewer)
	s.expect(derive.NeedsHost, vQemu+"!q1 "+vVz)
	s.mark(vVz, item.Pass, macVz)
	// Only the blocked step is left: the item is Jeff's.
	v = s.expect(derive.NeedsJeff, vQemu+"!q1")
	has(t, "what is missing", v.Missing, "q1 is open")

	// His answer is folded in by build; applied at the head, it changes no
	// path, so no mark goes stale and the host can start.
	s.answer(q, "x86 only")
	v = s.expect(derive.Working, "build")
	has(t, "what is missing", v.Missing, "the answer to q1 is not applied")
	s.apply(q, s.view().Heads[product])
	s.expect(derive.NeedsHost, vQemu)
	s.mark(vQemu, item.Pass, macQemu)
	s.expect(derive.PRReady, "publish")
}

// TestAHoldAndAQuestionThatBlocksAll: both stop everything; only the one
// with resumes is a hold.
func TestAHoldAndAQuestionThatBlocksAll(t *testing.T) {
	s := newScenario(t, newWorld(t, product), item.Fix, nil, product)
	s.claim(item.Build, builder)
	q := s.ask(item.All, "Is this still wanted after the driver contract?", builder)
	s.expect(derive.NeedsJeff, "")
	s.answer(q, "yes")
	s.expect(derive.Working, "build")
	s.apply(q, "design")
	s.it.Ask(item.Question{Blocks: item.All, Resumes: "when the windows desktop is back",
		Text: "No machine serves windows-hyperv this week", By: item.Jeff, AskedAt: s.tick()})
	v := s.expect(derive.Held, "")
	has(t, "Jeff's list", jeffs(v), "q2 (a hold, resumes when the windows desktop is back)")
	s.answer("q2", "it is back")
	s.apply("q2", "design")
	s.expect(derive.Working, "build")
}

// TestThreeFailsAskJeff: the third fail in a row of one step asks Jeff a
// question that blocks all; a pass between starts the count again.
func TestThreeFailsAskJeff(t *testing.T) {
	s := newScenario(t, newWorld(t, product), item.Fix, nil, product)
	s.commit("cmd/warden/config.go")
	s.mark(item.Build, item.Fail, builder)
	s.mark(item.Build, item.Fail, builder)
	s.commit("cmd/warden/config.go")
	s.mark(item.Build, item.Pass, builder)
	s.commit("cmd/warden/config.go")
	s.mark(item.Build, item.Fail, builder)
	s.mark(item.Build, item.Fail, builder)
	s.expect(derive.Working, "build")
	if len(s.it.Questions) != 0 {
		t.Fatalf("two fails in a row asked Jeff: %+v", s.it.Questions)
	}
	s.mark(item.Build, item.Fail, builder)
	v := s.expect(derive.NeedsJeff, "")
	has(t, "Jeff's list", jeffs(v), "q1 (blocks all): build failed 3 times in a row")
	if got := s.it.FailsInARow(item.Build); got != 3 {
		t.Errorf("FailsInARow = %d", got)
	}
	s.answer("q1", "the gate is wrong, not the code: fix the profile first")
	s.expect(derive.Working, "build")
}

// TestAnOpenFixFindingBlocksPRReady: a fix finding blocks until it is fixed
// or Jeff accepts it; a note never blocks.
func TestAnOpenFixFindingBlocksPRReady(t *testing.T) {
	ready := func(t *testing.T) *scenario {
		s := newScenario(t, newWorld(t, product), item.Fix, nil, product)
		s.commit("relay/claim.go")
		s.mark(item.Build, item.Pass, builder)
		return s
	}
	t.Run("a note", func(t *testing.T) {
		s := ready(t)
		s.find(item.Note, product+":relay/claim.go:3", "the name could be shorter", reviewer)
		s.mark(item.Review, item.Pass, reviewer)
		s.expect(derive.PRReady, "publish")
	})
	t.Run("fixed", func(t *testing.T) {
		s := ready(t)
		f := s.reviewFails(product+":relay/claim.go:9", "the error is dropped")
		v := s.expect(derive.Working, "build")
		has(t, "what is missing", v.Missing, "f1 is an open fix finding")
		s.commit("relay/claim.go")
		// Closing it without the build's mark is not enough: build is stale.
		s.closeFinding(f, item.Fixed, builder)
		s.expect(derive.Working, "build")
		s.mark(item.Build, item.Pass, builder)
		s.expect(derive.Working, "review:delta")
		s.mark(item.Review, item.Pass, reviewer)
		s.expect(derive.PRReady, "publish")
	})
	t.Run("accepted by Jeff", func(t *testing.T) {
		s := ready(t)
		f := s.reviewFails(product+":relay/claim.go:9", "the error is dropped")
		s.expect(derive.Working, "build")
		s.closeFinding(f, item.Accepted, item.Jeff)
		// Nothing changed, so build stands; the failed review owes its pass,
		// a delta with nothing in it.
		v := s.expect(derive.Working, "review:delta")
		if from, head := v.Owed[0].From[product], v.Heads[product]; from != head {
			t.Errorf("the delta is from %s to %s, want nothing", from, head)
		}
		s.mark(item.Review, item.Pass, reviewer)
		s.expect(derive.PRReady, "publish")
	})
	t.Run("found after every step passed", func(t *testing.T) {
		s := ready(t)
		s.mark(item.Review, item.Pass, reviewer)
		s.expect(derive.PRReady, "publish")
		f := s.find(item.Fix, product+":relay/claim.go:9", "the error is dropped", item.Jeff)
		v := s.expect(derive.Working, "build")
		if v.Ready {
			t.Error("PR ready with an open fix finding")
		}
		s.closeFinding(f, item.Accepted, item.Jeff)
		s.expect(derive.PRReady, "publish")
	})
}

// TestAnswersAreAppliedAtACommit: an answer owes its folding to build, and
// is settled by the commit that folded it in. It is not a revision: the
// marks that stood go stale only by what that commit changed.
func TestAnswersAreAppliedAtACommit(t *testing.T) {
	w := newWorld(t, product)
	w.unaffected[product] = driverPaths()
	s := newScenario(t, w, item.Fix, []string{qemu}, product)
	s.commit("driver/hyperv/hyperv.go")
	s.mark(item.Build, item.Pass, builder)
	s.mark(vQemu, item.Pass, macQemu)
	q := s.ask(item.Review, "The seed is world-readable: intended?", reviewer)
	s.expect(derive.NeedsJeff, "review:full!q1")
	s.answer(q, "no: make it 0600")
	v := s.expect(derive.Working, "build")
	has(t, "build's reason", []string{v.Owed[0].Why}, "the answer to q1 is not applied")
	if v.Ready {
		t.Error("PR ready with an answer not applied")
	}
	sha := s.commit("driver/hyperv/hyperv.go")
	s.apply(q, sha)
	if got, _ := s.it.Question(q); got.Applied != sha {
		t.Fatalf("applied is %q", got.Applied)
	}
	// The fold is a change of the branch: build's pass is stale, and so is
	// nothing that driver/hyperv cannot reach.
	s.expect(derive.Working, "build")
	s.mark(item.Build, item.Pass, builder)
	v = s.expect(derive.Working, "review:full")
	if !v.Passes[vQemu] {
		t.Error("an answer folded in under driver/hyperv re-ran qemu-any")
	}
	s.mark(item.Review, item.Pass, reviewer)
	s.expect(derive.PRReady, "publish")
}

// TestAFailGoesStaleOnAnyChange: a host's fail stands until the branch
// changes anything, a path that cannot reach the host included. Were it
// filtered as a pass is, a fix under such a path would owe build for ever.
func TestAFailGoesStaleOnAnyChange(t *testing.T) {
	w := newWorld(t, product)
	w.unaffected[product] = driverPaths()
	s := newScenario(t, w, item.Fix, []string{hyperv, qemu}, product)
	s.commit("driver/hostutil.go")
	s.mark(item.Build, item.Pass, builder)
	s.mark(item.Review, item.Pass, reviewer)
	s.mark(vQemu, item.Pass, macQemu)
	s.mark(vHyperv, item.Fail, windows) // the guide's command was wrong, not the code
	s.expect(derive.NeedsHost, "build")
	s.claim(item.Build, windows)
	s.commit("docs/book/src/guide/windows.md")
	s.mark(item.Build, item.Pass, windows)
	s.expect(derive.Working, vHyperv+" review:delta")
}

// TestAHostWithNoMapping: with no native.unaffected entry for a host, every
// change of the branch re-runs it, and the view says so.
func TestAHostWithNoMapping(t *testing.T) {
	w := newWorld(t, product)
	w.unaffected[product] = map[string][]string{qemu: {"driver/hyperv/", "docs/"}}
	s := newScenario(t, w, item.Fix, []string{qemu, vz}, product)
	s.commit("driver/qemu/qemu.go")
	s.mark(item.Build, item.Pass, builder)
	s.mark(vQemu, item.Pass, macQemu)
	s.mark(vVz, item.Pass, macVz)
	s.mark(item.Review, item.Pass, reviewer)
	v := s.expect(derive.PRReady, "publish")
	if len(v.Notes) != 1 {
		t.Fatalf("want one note, for the unmapped host: %q", v.Notes)
	}
	has(t, "the notes", v.Notes, "validate/macos-vz: buildwarden/buildwarden lists no "+
		"native.unaffected.macos-vz")
	s.commit("docs/book/src/guide/windows.md")
	s.mark(item.Build, item.Pass, builder)
	s.expect(derive.Working, vVz+" review:delta")
}

// TestOwnDelta: what the staleness rule is given. Trunk's changes arriving
// by a merge are not the branch's own; what the branch changes before,
// after or in resolving the merge is.
func TestOwnDelta(t *testing.T) {
	g := newRepo(t)
	eq := func(what string, got []string, want ...string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	a := g.commit("feat/x", "driver/hyperv/hyperv.go")
	b := g.commit("feat/x", "relay/claim.go")
	eq("two commits of the branch", g.ownDelta("main", a, b), "relay/claim.go")
	eq("a commit to itself", g.ownDelta("main", b, b))

	g.commit("main", "driver/qemu/qemu.go", "README.md")
	m := g.merge("feat/x", "main")
	eq("a merge of trunk", g.ownDelta("main", b, m))
	eq("from before the merge's parent", g.ownDelta("main", a, m), "relay/claim.go")

	c := g.commit("feat/x", "driver/vz/vz.go")
	eq("a change after the merge", g.ownDelta("main", m, c), "driver/vz/vz.go")
	eq("a change across the merge", g.ownDelta("main", b, c), "driver/vz/vz.go")

	// The branch changes a file trunk also changed: it is the branch's own.
	g.commit("main", "cmd/relay/dhcp.go")
	m2 := g.merge("feat/x", "main")
	d := g.commit("feat/x", "cmd/relay/dhcp.go")
	eq("a second merge", g.ownDelta("main", c, m2))
	eq("the branch's change to a file trunk changed", g.ownDelta("main", c, d),
		"cmd/relay/dhcp.go")

	// Both sides change one file and the merge resolves the conflict: the
	// resolution is the branch's own work, and is reported.
	g.commit("main", "relay/claim.go")
	g.git("checkout", "-q", "feat/x")
	if _, code := g.run("merge", "-q", "--no-ff", "--no-edit", "main"); code == 0 {
		t.Fatal("the merge did not conflict")
	}
	g.write("relay/claim.go")
	g.git("add", "-A")
	g.git("commit", "-q", "--no-edit")
	eq("a conflict's resolution", g.ownDelta("main", d, g.head("feat/x")), "relay/claim.go")
}

// TestTwoRepositories: an item with an entry in two repositories, the
// second after the first. A merged entry is settled: its branch may be
// deleted and no mark goes stale on its account.
func TestTwoRepositories(t *testing.T) {
	w := newWorld(t, specs, product)
	w.loop[product+"@main"] = true
	s := newScenario(t, w, item.Fix, nil, specs, product)
	s.it.Work[1].After = []string{specs}
	branch := s.it.Work[0].Branch
	v := s.expect(derive.Queued, "build")
	if len(v.Heads) != 0 {
		t.Errorf("heads before any branch exists: %v", v.Heads)
	}
	w.repos[specs].commit(branch, "specs/claim/v1.md")
	v = s.expect(derive.Queued, "build")
	has(t, "build's reason", []string{v.Owed[0].Why}, "it has no mark")
	w.repos[product].commit(branch, "relay/claim.go")
	s.mark(item.Build, item.Pass, builder)
	s.mark(item.Review, item.Pass, reviewer)
	w.prs[specs].Draft, w.prs[product].Draft = false, false

	// The specs entry merges first, and main there is Jeff's: GitHub's word
	// on whether it is mergeable is his to read.
	w.prs[specs].Mergeable = false
	v = s.expect(derive.PRReady, "merge")
	if v.Owed[0].Who != derive.Jeff || v.Owed[0].Why != specs+"#131 into main" ||
		v.Owed[0].Blocked != "" {
		t.Errorf("the first merge: %+v", v.Owed[0])
	}
	w.prs[specs].Mergeable = true
	// A change in one repository makes the item's marks stale: one head each.
	w.repos[specs].commit(branch, "specs/claim/v1.md")
	s.expect(derive.Working, "build")
	s.mark(item.Build, item.Pass, builder)
	s.mark(item.Review, item.Pass, reviewer)

	// Jeff merges it, with a commit no step saw (his call), and GitHub
	// deletes the branch. The entry is settled: nothing is owed for it.
	w.repos[specs].commit(branch, "specs/claim/v1.md")
	w.prs[specs].Merged, w.prs[specs].Head = true, w.repos[specs].head(branch)
	w.repos[specs].git("checkout", "-q", "main")
	w.repos[specs].git("branch", "-q", "-D", branch)
	v = s.expect(derive.PRReady, "merge")
	if v.Owed[0].Who != derive.Cloud || v.Owed[0].Why != product+"#132 into main" {
		t.Errorf("the second merge, on a trunk the loop merges: %+v", v.Owed[0])
	}
	if v.Heads[specs] != w.prs[specs].Head {
		t.Errorf("a merged entry's head is %q, want its pull request's", v.Heads[specs])
	}
	// The loop's merge waits while GitHub does not report it mergeable.
	w.prs[product].Mergeable = false
	s.expect(derive.PRReady, "merge!GitHub to report "+product+"#132 mergeable")
	w.prs[product].Merged, w.prs[product].Head = true, w.repos[product].head(branch)
	s.expect(derive.Working, "merge")
	s.mark(item.Merge, item.Pass, tick)
	s.expect(derive.Merged, "")
}
