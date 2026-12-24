package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	cloud1 = "cloud/s1"
	cloud2 = "cloud/s2"
	mac    = "host:qemu-any/mac.r1"
	win    = "host:windows-hyperv/win.r1"
)

// TestFixItem: Jeff says "fix it", and the item goes build, review, PR
// ready, publish, his merge, closed. Nothing else is owed on the way.
func TestFixItem(t *testing.T) {
	f := newFixture(t)
	new := []string{"new", "fix-a", "-title", "Fix the readme", "-kind", "fix", "-problem",
		"The readme names the wrong command", "-repository", "o/r"}
	f.exits(2, "-worker is required", new...)
	f.exits(1, "scoping an item (-kind, -problem, -host, -priority, -after) is Jeff's",
		append(new, "-worker", cloud1)...)
	f.exits(2, "-priority -5 is below 1", append(new, "-worker", "jeff", "-priority", "-5")...)
	f.ok(append(new, "-worker", "jeff")...)
	f.wantState("fix-a", "queued")
	f.wantNext(cloud1, "fix-a build")
	f.wantNext("jeff")

	// Build is marked only when leased, pushed, with a pull request.
	f.exits(1, "not leased to cloud/s1", "mark", "fix-a", "build", "pass", "-worker", cloud1)
	f.take(cloud1, "fix-a", "build")
	f.exits(1, "cloud/s1 holds it until", "claim", "fix-a", "build", "-worker", cloud2)
	f.exits(1, "no branch feat/fix-a on the remote", "mark", "fix-a", "build", "pass",
		"-worker", cloud1)
	head := f.push("fix-a", "main", "README.md")
	f.exits(1, "no open pull request", "mark", "fix-a", "build", "pass", "-worker", cloud1)
	pr := f.github.open("fix-a", "main")
	write(t, "left over\n", f.worktree("fix-a"), "stray.txt")
	f.exits(1, "uncommitted changes", "mark", "fix-a", "build", "pass", "-worker", cloud1)
	if err := os.Remove(filepath.Join(f.worktree("fix-a"), "stray.txt")); err != nil {
		t.Fatal(err)
	}
	f.ok("mark", "fix-a", "build", "pass", "-worker", cloud1, "-note", "gates green")
	it := f.item("fix-a")
	if it.Work[0].PR != pr.Number || it.Marks[0].At["o/r"] != head || len(it.Leases) != 0 {
		t.Fatalf("after build: pr %d, mark %+v, leases %v", it.Work[0].PR, it.Marks, it.Leases)
	}
	// What the profile does not list is said, in the mark and in wf status.
	unlisted := "the profile of o/r at main lists no triggers.security, triggers.surface"
	if out := f.ok("status"); !strings.Contains(it.Marks[0].Note, "gates green; "+unlisted) ||
		strings.Count(out, unlisted) != 1 {
		t.Fatalf("the unlisted trigger kinds: mark note %q, status:\n%s", it.Marks[0].Note, out)
	}

	// The review is a full pass, by another session, and passes with no
	// fix finding open.
	out := f.wantState("fix-a", "working")
	if !strings.Contains(out, "review (cloud): a full pass") {
		t.Fatalf("the review owed is not a full pass:\n%s", out)
	}
	f.take(cloud2, "fix-a", "review")
	f.ok("mark", "fix-a", "review", "pass", "-worker", cloud2)

	// PR ready: publish is the cloud's, then the merge is Jeff's.
	f.wantState("fix-a", "pr-ready")
	f.wantNext(cloud2, "fix-a publish")
	f.exits(1, "publish has no mark", "mark", "fix-a", "publish", "pass", "-worker", cloud2)
	pr.Draft = false
	f.wantNext(cloud2)
	f.wantNext("jeff", "fix-a merge")
	queue := f.ok("status")
	if !strings.Contains(queue, "| fix-a | 1 | pr-ready | merge (jeff) |") ||
		!strings.Contains(queue, "- fix-a: merge: o/r#1 into main") {
		t.Fatalf("wf status does not give Jeff the merge:\n%s", queue)
	}
	f.exits(3, "waits for the merge, which is jeff's", "merge", "fix-a", "-worker", cloud2)
	f.exits(1, "merge is recorded by wf merge", "mark", "fix-a", "merge", "pass", "-worker",
		"jeff")

	// Jeff merges on GitHub; wf merge records it and closes the item.
	pr.Merged, pr.MergeCommit = true, "abc123"
	f.ok("merge", "fix-a", "-worker", cloud2)
	if _, err := os.Stat(filepath.Join(f.state(), "items", "done", "fix-a.yaml")); err != nil {
		t.Fatalf("the merged item's file did not move to items/done/: %v", err)
	}
	f.exits(1, "has merged and is closed", "status", "fix-a")
	if out := f.ok("status"); !strings.Contains(out, "1 items have merged") {
		t.Fatalf("wf status after the merge:\n%s", out)
	}
	if out := f.ok("validate"); out != "" {
		t.Fatalf("wf validate: %s", out)
	}
	rounds := f.ok("rounds")
	if !strings.Contains(rounds, "fix-a\tfix\tdone\t3\t0\t0\t0") {
		t.Fatalf("wf rounds: three marks and no repeat were expected:\n%s", rounds)
	}
	if git(t, f.state(), "status", "--porcelain") != "" ||
		git(t, f.state(), "rev-parse", "HEAD") != git(t, f.state(), "rev-parse", "origin/queue") {
		t.Fatal("the state checkout is not clean and pushed after the commands")
	}
}

// scoped files a scoped item with a full brief, as the scope sitting does:
// wf new, then the rest of the brief by hand and wf commit.
func (f *fixture) scoped(name string, hosts ...string) {
	f.t.Helper()
	args := []string{name, "-title", "A scoped item", "-kind", "scoped", "-problem",
		"Something is missing", "-repository", "o/r"}
	for _, h := range hosts {
		args = append(args, "-host", h)
	}
	f.file(args...)
	it := f.item(name)
	it.Brief.UseCases = []string{"an operator does a thing"}
	it.Brief.OutOfScope = []string{"the other driver"}
	it.Brief.Approach = "the simple one"
	it.Brief.Alternatives = []string{"the clever one: too much mechanism"}
	if err := it.Save(filepath.Join(f.state(), "items", name+".yaml")); err != nil {
		f.t.Fatal(err)
	}
	f.ok("commit", "-worker", "jeff", "-m", name+": brief", "items/"+name+".yaml")
}

// design writes the item's design text and commits it.
func (f *fixture) design(name, worker string) {
	f.t.Helper()
	write(f.t, "# Design\n\n1. Do the simple thing.\n", f.state(), "items", name+".design.md")
	f.ok("commit", "-worker", worker, "-m", name+": design", "items/"+name+".design.md")
}

// TestScopedItem: a design stopped by a question, the answer folded in
// without a new step, a failed host, and a fix that touches only that
// host's paths: the review owes a delta and the other host is not owed.
func TestScopedItem(t *testing.T) {
	f := newFixture(t)
	f.scoped("scoped-b", "qemu-any", "windows-hyperv")
	f.wantNext(cloud1, "scoped-b design")

	// The design stops at a question; nothing is offered until Jeff answers.
	f.take(cloud1, "scoped-b", "design")
	f.exits(1, "there is no design text", "mark", "scoped-b", "design", "pass", "-worker",
		cloud1)
	f.design("scoped-b", cloud1)
	q := strings.TrimSpace(f.ok("ask", "scoped-b", "-blocks", "design", "-text",
		"Fail the build, or record unknown?", "-option", "fail the build", "-option",
		"record unknown", "-worker", cloud1))
	if q != "q1" {
		t.Fatalf("wf ask printed %q; want q1", q)
	}
	f.exits(1, "q1 blocks design and is open", "mark", "scoped-b", "design", "pass",
		"-worker", cloud1)
	f.ok("release", "scoped-b", "design", "-worker", cloud1, "-why", "waiting on q1")
	f.exits(3, "scoped-b design: it waits for q1", "next", "-worker", cloud2)
	out := f.wantState("scoped-b", "needs-jeff")
	if !strings.Contains(out, "q1 (blocks design): Fail the build, or record unknown?") {
		t.Fatalf("Jeff's list lacks the question:\n%s", out)
	}

	// His answer resumes the design where it stands: the same step, once.
	f.exits(1, "an answer is Jeff's", "answer", "scoped-b", "q1", "-text", "fail",
		"-worker", cloud1)
	out = f.ok("answer", "scoped-b", "q1", "-text", "fail the build", "-worker", "jeff")
	if !strings.Contains(out, "owed\tdesign (cloud)") {
		t.Fatalf("wf answer does not say design is owed again:\n%s", out)
	}
	f.take(cloud2, "scoped-b", "design")
	f.exits(1, "the answer to q1 is not folded in", "mark", "scoped-b", "design", "pass",
		"-worker", cloud2)
	f.ok("apply", "scoped-b", "q1", "-worker", cloud2)
	f.ok("mark", "scoped-b", "design", "pass", "-worker", cloud2)
	if it := f.item("scoped-b"); it.Questions[0].Applied != "design" || len(it.Marks) != 1 ||
		len(it.Triggers) != 0 {
		t.Fatalf("after the design: %+v, marks %v, triggers %v", it.Questions[0], it.Marks,
			it.Triggers)
	}

	// Build, then both hosts and the review are owed at once.
	f.wantNext(cloud1, "scoped-b build")
	f.wantNext(mac)
	f.take(cloud1, "scoped-b", "build")
	f.push("scoped-b", "main", "cmd/main.go", "driver/hyperv/h.go")
	f.github.open("scoped-b", "main")
	f.ok("mark", "scoped-b", "build", "pass", "-worker", cloud1)
	f.wantNext(cloud2, "scoped-b review")
	f.wantNext(mac, "scoped-b validate/qemu-any")
	f.wantNext(win, "scoped-b validate/windows-hyperv")
	if out := f.ok("gate", "-machine", "mac"); !strings.Contains(out, "validate/qemu-any") {
		t.Fatalf("wf gate -machine mac: %s", out)
	}

	f.take(mac, "scoped-b", "validate/qemu-any")
	f.exits(1, "add -note", "mark", "scoped-b", "validate/qemu-any", "pass", "-worker", mac)
	f.ok("mark", "scoped-b", "validate/qemu-any", "pass", "-worker", mac, "-note",
		"all cases; evidence/scoped-b/qemu-any.md")
	f.take(cloud2, "scoped-b", "review")
	f.ok("mark", "scoped-b", "review", "pass", "-worker", cloud2)
	f.take(win, "scoped-b", "validate/windows-hyperv")
	f.ok("mark", "scoped-b", "validate/windows-hyperv", "fail", "-worker", win, "-note",
		"the service is reported as not installed; evidence/scoped-b/windows-hyperv.md")
	f.exits(3, "nothing is owed to mac's hosts", "gate", "-machine", "mac")

	// The failed host reopens build, and only build, which that host is
	// offered first: the Windows session builds the fix in place.
	f.wantNext(win, "scoped-b build")
	f.exits(3, "", "next", "-worker", cloud1)
	if out := f.wantState("scoped-b", "needs-host"); !strings.Contains(out,
		"build (host:windows-hyperv)") {
		t.Fatalf("wf status does not owe build to the host that failed:\n%s", out)
	}
	reviewed := f.item("scoped-b").Last("review").At["o/r"]

	// The fix touches only the hyperv driver, which cannot reach qemu-any.
	// The host holds the build while its push makes it the cloud's, and its
	// mark runs the gates as a cloud builder's does.
	f.take(win, "scoped-b", "build")
	f.push("scoped-b", "main", "driver/hyperv/h.go")
	f.ok("mark", "scoped-b", "build", "pass", "-worker", win)
	f.wantNext(win, "scoped-b validate/windows-hyperv")
	f.wantNext(mac)
	f.wantNext(cloud2, "scoped-b review")
	out = f.wantState("scoped-b", "working")
	for _, want := range []string{"review (cloud): a delta pass, with full judgment",
		"the delta starts from o/r " + reviewed, "validate/qemu-any: passes"} {
		if !strings.Contains(out, want) {
			t.Fatalf("wf status after the fix lacks %q:\n%s", want, out)
		}
	}

	f.take(win, "scoped-b", "validate/windows-hyperv")
	f.ok("mark", "scoped-b", "validate/windows-hyperv", "pass", "-worker", win, "-note",
		"all cases; evidence/scoped-b/windows-hyperv-2.md")
	f.take(cloud2, "scoped-b", "review")
	f.ok("mark", "scoped-b", "review", "pass", "-worker", cloud2)
	f.wantState("scoped-b", "pr-ready")
	if it := f.item("scoped-b"); len(it.Marks) != 8 {
		t.Fatalf("the item has %d marks; want 8: design, build, qemu, review, hyperv "+
			"fail, build, hyperv, review", len(it.Marks))
	}
}

// TestDesignReview: a design that raises a trigger waits for Jeff's mark,
// and so does a branch that changes a path the profile lists for a kind.
func TestDesignReview(t *testing.T) {
	f := newFixture(t)
	f.scoped("scoped-c")

	// A sitting with Jeff does the design: he claims it and marks it.
	f.wantNext("jeff", "scoped-c design")
	f.take("jeff", "scoped-c", "design")
	f.wantNext(cloud1)
	f.design("scoped-c", "jeff")
	f.exits(1, "-trigger goes with design pass", "mark", "scoped-c", "design", "fail",
		"-worker", "jeff", "-note", "n", "-trigger", "surface=x")
	out := f.ok("mark", "scoped-c", "design", "pass", "-worker", "jeff", "-trigger",
		"surface=adds the -exit-code flag")
	if !strings.Contains(out, "raised the surface trigger") {
		t.Fatalf("wf mark did not say it raised the trigger:\n%s", out)
	}

	// Build waits for the review, which only Jeff marks.
	f.exits(3, "scoped-c build: it waits for design-review", "next", "-worker", cloud1)
	f.wantNext("jeff", "scoped-c design-review")
	out = f.wantState("scoped-c", "needs-jeff")
	if !strings.Contains(out, "design-review: the final design review, for surface") {
		t.Fatalf("Jeff's list lacks the review:\n%s", out)
	}
	f.exits(1, "only -worker jeff marks it", "mark", "scoped-c", "design-review", "pass",
		"-worker", cloud1)
	f.ok("mark", "scoped-c", "design-review", "pass", "-worker", "jeff")
	f.exits(1, "no design review is owed", "mark", "scoped-c", "design-review", "pass",
		"-worker", "jeff")
	f.wantNext(cloud1, "scoped-c build")

	// The branch changes a specification: wf raises the seam trigger at the
	// build mark, and the item is not PR ready until Jeff has reviewed it.
	f.take(cloud1, "scoped-c", "build")
	f.push("scoped-c", "main", "specs/s.md")
	f.github.open("scoped-c", "main")
	out = f.ok("mark", "scoped-c", "build", "pass", "-worker", cloud1)
	if !strings.Contains(out, "raised the seam trigger (the branch changes specs/s.md)") {
		t.Fatalf("wf mark build did not raise the seam trigger:\n%s", out)
	}
	f.take(cloud2, "scoped-c", "review")
	f.ok("mark", "scoped-c", "review", "pass", "-worker", cloud2)
	out = f.wantState("scoped-c", "needs-jeff")
	if !strings.Contains(out, "the seam trigger is not reviewed") {
		t.Fatalf("the unreviewed trigger does not keep the item from PR ready:\n%s", out)
	}

	// A fail sends the item back: the design is redone and he reviews it,
	// then the branch is made to follow it. What he failed is never ready.
	f.ok("mark", "scoped-c", "design-review", "fail", "-worker", "jeff", "-note",
		"the specification change is not in the brief")
	f.wantNext(cloud1, "scoped-c design")
	f.take(cloud1, "scoped-c", "design")
	f.ok("mark", "scoped-c", "design", "pass", "-worker", cloud1, "-trigger", "seam=again")
	f.exits(3, "scoped-c build: it waits for design-review", "next", "-worker", cloud2)
	f.ok("mark", "scoped-c", "design-review", "pass", "-worker", "jeff")
	out = f.wantState("scoped-c", "working")
	if !strings.Contains(out, "build (cloud): its pass is stale: Jeff failed the design "+
		"review since: the specification change is not in the brief") {
		t.Fatalf("the failed review does not reopen build:\n%s", out)
	}
	f.take(cloud1, "scoped-c", "build")
	f.push("scoped-c", "main", "specs/s.md")
	f.ok("mark", "scoped-c", "build", "pass", "-worker", cloud1)
	f.take(cloud2, "scoped-c", "review")
	f.ok("mark", "scoped-c", "review", "pass", "-worker", cloud2)
	f.wantState("scoped-c", "pr-ready")
	if it := f.item("scoped-c"); len(it.Triggers) != 2 || it.Triggers[1].By != "wf" ||
		it.Triggers[0].ReviewedAt == nil || it.Triggers[1].ReviewedAt == nil {
		t.Fatalf("the triggers are %+v; want surface and seam, both reviewed", it.Triggers)
	}
}

// TestDesignReviewFailOnAFixItem: a fix item has no design to redo, so
// Jeff's fail reopens build with his reason, and he reviews what comes back.
func TestDesignReviewFailOnAFixItem(t *testing.T) {
	f := newFixture(t)
	f.built("fx", "main", "specs/s.md")
	f.take(cloud2, "fx", "review")
	f.ok("mark", "fx", "review", "pass", "-worker", cloud2)
	f.wantNext("jeff", "fx design-review")
	f.exits(1, "add -note", "mark", "fx", "design-review", "fail", "-worker", "jeff")
	f.ok("mark", "fx", "design-review", "fail", "-worker", "jeff", "-note",
		"drop the specification change")
	f.wantNext("jeff")
	out := f.wantState("fx", "working")
	if !strings.Contains(out, "Jeff failed the design review since: drop the specification") {
		t.Fatalf("the failed review does not reopen build:\n%s", out)
	}
	f.take(cloud1, "fx", "build")
	f.push("fx", "main", "specs/s.md")
	f.ok("mark", "fx", "build", "pass", "-worker", cloud1)
	f.wantNext("jeff", "fx design-review")
	f.ok("mark", "fx", "design-review", "pass", "-worker", "jeff")
	f.take(cloud2, "fx", "review")
	f.ok("mark", "fx", "review", "pass", "-worker", cloud2)
	f.wantState("fx", "pr-ready")
}

// TestBriefIsJeffs: until a scoped item's brief has its five parts the
// design is Jeff's, so a tick that runs during the sitting takes nothing;
// and his sitting starts a design whatever the limit of items in progress.
func TestBriefIsJeffs(t *testing.T) {
	f := newFixture(t)
	f.built("busy", "main", "README.md")
	write(t, strings.Replace(configText, "failed_in_a_row: 3", "in_progress: 1", 1),
		f.state(), "config.yaml")
	f.ok("commit", "-worker", "jeff", "-m", "one at a time", "config.yaml")
	f.file("sc", "-title", "T", "-kind", "scoped", "-problem", "P", "-repository", "o/r")
	f.exits(1, "sc: queued, with no step for cloud; it is owed design (jeff)", "claim", "sc",
		"design", "-worker", cloud1)
	out := f.wantState("sc", "queued")
	if !strings.Contains(out, "design (jeff): a scoped item starts with its design; the "+
		"brief has no use_cases, and only a sitting with Jeff writes the brief") {
		t.Fatalf("the design of an item with no brief is not Jeff's:\n%s", out)
	}
	f.take("jeff", "sc", "design")
	it := f.item("sc")
	it.Brief.UseCases, it.Brief.OutOfScope = []string{"a use"}, []string{"the rest"}
	it.Brief.Approach, it.Brief.Alternatives = "the simple one", []string{"another: why not"}
	if err := it.Save(filepath.Join(f.state(), "items", "sc.yaml")); err != nil {
		t.Fatal(err)
	}
	// A wf command does not carry the brief under its own message.
	f.exits(1, "items/sc.yaml has changes that are not committed", "claim", "sc", "design",
		"-worker", "jeff")
	f.ok("commit", "-worker", "jeff", "-m", "sc: brief", "items/sc.yaml")
	f.exits(1, "jeff holds it until", "claim", "sc", "design", "-worker", cloud1)
	f.ok("release", "sc", "design", "-worker", "jeff", "-why", "handed off")
	f.wantNext(cloud1, "busy review", "sc design")
}

// TestAFailThatIsNotTheCodes: a host fail reopens build; a build that
// passes again at the same head sends the host again, and build is not
// owed a second time, so nothing loops.
func TestAFailThatIsNotTheCodes(t *testing.T) {
	f := newFixture(t)
	f.file("fl", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r",
		"-host", "qemu-any")
	f.take(cloud1, "fl", "build")
	head := f.push("fl", "main", "driver/qemu/q.go")
	f.github.open("fl", "main")
	f.ok("mark", "fl", "build", "pass", "-worker", cloud1)
	f.take(mac, "fl", "validate/qemu-any")
	f.ok("mark", "fl", "validate/qemu-any", "fail", "-worker", mac, "-note",
		"the machine's disk was full; evidence/fl/qemu-any.md")
	// The build is the host's first; it gives it back, and the cloud builds.
	f.wantNext(mac, "fl build")
	f.take(mac, "fl", "build")
	f.ok("release", "fl", "build", "-worker", mac, "-why", "not the code's: the disk")
	f.wantNext(mac)
	f.wantNext(cloud1, "fl build")
	f.take(cloud1, "fl", "build")
	f.ok("mark", "fl", "build", "pass", "-worker", cloud1, "-note", "no change: not the code's")
	f.exits(1, "build of fl is not offered", "claim", "fl", "build", "-worker", cloud1)
	out := f.wantState("fl", "working")
	if !strings.Contains(out, "it failed at the head, and build passed again since") {
		t.Fatalf("the host is not owed again at the same head:\n%s", out)
	}
	f.take(mac, "fl", "validate/qemu-any")
	f.ok("mark", "fl", "validate/qemu-any", "pass", "-worker", mac, "-note",
		"all cases; evidence/fl/qemu-any-2.md")
	if it := f.item("fl"); it.Last("validate/qemu-any").At["o/r"] != head {
		t.Fatalf("the host passed at %v, want the unchanged head %s", it.Marks, head)
	}
}

// TestAFindingWhoseFixIsAQuestion: the builder asks, Jeff says "keep it" and
// accepts the finding, the head that already carries his answer is named,
// and the review passes on an empty delta. No commit is invented.
func TestAFindingWhoseFixIsAQuestion(t *testing.T) {
	f := newFixture(t)
	head := f.built("pc", "main", "cmd/main.go")
	f.take(cloud2, "pc", "review")
	f.ok("find", "pc", "-class", "fix", "-rule", "design", "-where", "o/r:cmd/main.go:1",
		"-text", "the design has no errNotRegular: remove it or ask", "-worker", cloud2)
	f.ok("mark", "pc", "review", "fail", "-worker", cloud2, "-note", "f1")
	f.take(cloud1, "pc", "build")
	f.ok("ask", "pc", "-blocks", "build", "-text", "f1: keep errNotRegular?", "-option",
		"keep it", "-option", "remove it", "-worker", cloud1)
	f.ok("release", "pc", "build", "-worker", cloud1, "-why", "waiting on q1")
	f.ok("answer", "pc", "q1", "-text", "keep it", "-worker", "jeff")
	f.ok("close-finding", "pc", "f1", "-accepted", "-worker", "jeff")
	f.take("cloud/s3", "pc", "build")
	f.ok("apply", "pc", "q1", "-at", head, "-worker", "cloud/s3")
	f.ok("mark", "pc", "build", "pass", "-worker", "cloud/s3")
	f.take("cloud/s4", "pc", "review")
	f.ok("mark", "pc", "review", "pass", "-worker", "cloud/s4")
	f.wantState("pc", "pr-ready")
}

// TestACarriedCase: a host that fixed its own validation program re-runs only
// the cases the fix reaches and carries the rest from its round at the
// previous head. wf takes the carry only from the session that ran the
// round, and only when the branch changed nothing outside the host's
// native.checks: application code re-runs the whole suite.
func TestACarriedCase(t *testing.T) {
	f := newFixture(t)
	f.file("cc", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r",
		"-host", "windows-hyperv")
	f.take(cloud1, "cc", "build")
	f.push("cc", "main", "driver/hyperv/h.go")
	f.github.open("cc", "main")
	f.ok("mark", "cc", "build", "pass", "-worker", cloud1)
	f.exits(1, "-carries goes with a validate step", "mark", "cc", "build", "pass",
		"-worker", cloud1, "-carries", "case 1")
	f.take(win, "cc", "validate/windows-hyperv")
	f.ok("mark", "cc", "validate/windows-hyperv", "fail", "-worker", win, "-note",
		"case 3 expected 169.254/16 to be refused; evidence/cc/windows-hyperv.md")

	// The session changes only case 3, under native.checks.windows-hyperv.
	f.take(win, "cc", "build")
	f.push("cc", "main", "tools/native/hyperv/case3.ps1")
	f.ok("mark", "cc", "build", "pass", "-worker", win)

	// Another session did not run the round, so it carries nothing from it.
	other := "host:windows-hyperv/win.r2"
	f.take(other, "cc", "validate/windows-hyperv")
	f.exits(1, "validate/windows-hyperv has no earlier round by "+other, "mark", "cc",
		"validate/windows-hyperv", "pass", "-worker", other, "-note", "case 3; evidence",
		"-carries", "case 1")
	f.ok("release", "cc", "validate/windows-hyperv", "-worker", other, "-why", "not mine")
	f.take(win, "cc", "validate/windows-hyperv")
	f.ok("mark", "cc", "validate/windows-hyperv", "pass", "-worker", win, "-note",
		"ran case 3; evidence/cc/windows-hyperv-2.md", "-carries", "case 1", "-carries",
		"case 2")
	if note := f.item("cc").Last("validate/windows-hyperv").Note; !strings.Contains(note,
		"; carries case 1, case 2 from its round at o/r ") {
		t.Fatalf("the mark's note does not name what it carries: %s", note)
	}

	// A fix in application code re-runs the whole suite.
	f.take(cloud2, "cc", "review")
	f.ok("find", "cc", "-class", "fix", "-rule", "design", "-where", "o/r:driver/hyperv/h.go",
		"-text", "the driver drops the error", "-worker", cloud2)
	f.ok("mark", "cc", "review", "fail", "-worker", cloud2, "-note", "f1")
	f.take(cloud1, "cc", "build")
	f.push("cc", "main", "driver/hyperv/h.go", "tools/native/hyperv/case3.ps1")
	f.ok("close-finding", "cc", "f1", "-fixed", "-worker", cloud1)
	f.ok("mark", "cc", "build", "pass", "-worker", cloud1)
	f.take(win, "cc", "validate/windows-hyperv")
	f.exits(1, "the branch changed driver/hyperv/h.go, outside "+
		"native.checks.windows-hyperv: run the whole suite", "mark", "cc",
		"validate/windows-hyperv", "pass", "-worker", win, "-note", "case 3; evidence",
		"-carries", "case 1")
	f.ok("mark", "cc", "validate/windows-hyperv", "pass", "-worker", win, "-note",
		"all cases; evidence/cc/windows-hyperv-3.md")
}

// TestNoChecksListed: with no native.checks entry for a host, every change
// re-runs its whole suite, wf status says so, and a carry is refused.
func TestNoChecksListed(t *testing.T) {
	f := newFixture(t)
	f.file("nc", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r",
		"-host", "qemu-any")
	f.take(cloud1, "nc", "build")
	f.push("nc", "main", "driver/qemu/q.go")
	f.github.open("nc", "main")
	f.ok("mark", "nc", "build", "pass", "-worker", cloud1)
	if out := f.wantState("nc", "working"); !strings.Contains(out, "lists no "+
		"native.checks.qemu-any, so a round after any change of the branch re-runs the "+
		"whole suite") {
		t.Fatalf("wf status does not report the default:\n%s", out)
	}
	f.take(mac, "nc", "validate/qemu-any")
	f.ok("mark", "nc", "validate/qemu-any", "fail", "-worker", mac, "-note", "case 2; evidence")
	f.take(mac, "nc", "build")
	f.push("nc", "main", "tools/native/qemu/case2.sh")
	f.ok("mark", "nc", "build", "pass", "-worker", mac)
	f.take(mac, "nc", "validate/qemu-any")
	f.exits(1, "lists no native.checks.qemu-any, so every change re-runs the whole suite",
		"mark", "nc", "validate/qemu-any", "pass", "-worker", mac, "-note", "case 2; evidence",
		"-carries", "case 1")
}

// requireHost adds native.required to the profile at the fixture's main.
func (f *fixture) requireHost(host string) {
	f.t.Helper()
	clone := filepath.Join(f.root, "checkouts", "o", "r")
	git(f.t, clone, "switch", "-q", "-c", "require", "origin/main")
	text := read(f.t, clone, "loop-profile.yaml")
	required := strings.Replace(text, "\nnative:\n", "\nnative:\n  required: ["+host+"]\n", 1)
	if required == text {
		f.t.Fatalf("the fixture's profile has no native key to extend:\n%s", text)
	}
	write(f.t, required, clone, "loop-profile.yaml")
	git(f.t, clone, "commit", "-q", "-a", "-m", "require "+host)
	git(f.t, clone, "push", "-q", "origin", "require:main")
}

// TestARequiredHostNoMachineTakes: the build mark is refused, naming what to
// add, and the state stays one that wf validate accepts.
func TestARequiredHostNoMachineTakes(t *testing.T) {
	f := newFixture(t)
	f.requireHost("macos-any")
	f.file("code", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r")
	f.take(cloud1, "code", "build")
	f.push("code", "main", "cmd/main.go")
	f.github.open("code", "main")
	f.exits(1, "requires the host macos-any, and no machine in config.yaml serves it and "+
		"lists every repository of the item (o/r)", "mark", "code", "build", "pass",
		"-worker", cloud1)
	if it := f.item("code"); len(it.Hosts) != 0 || len(it.Marks) != 0 {
		t.Fatalf("the refused mark left hosts %v and marks %+v", it.Hosts, it.Marks)
	}
	f.ok("validate")
}

// TestARequiredHost: an item that names no host owes the one its profile
// requires once the branch changes a path that reaches it, and is not PR
// ready without that host's pass. A documentation-only branch owes nothing.
func TestARequiredHost(t *testing.T) {
	f := newFixture(t)
	f.requireHost("qemu-any")

	build := func(name, path string) string {
		f.file(name, "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r")
		f.take(cloud1, name, "build")
		f.push(name, "main", path)
		f.github.open(name, "main")
		return f.ok("mark", name, "build", "pass", "-worker", cloud1)
	}
	review := func(name string) {
		f.take(cloud2, name, "review")
		f.ok("mark", name, "review", "pass", "-worker", cloud2)
	}

	if out := build("prose", "docs/guide.md"); strings.Contains(out, "qemu-any") {
		t.Fatalf("a documentation-only change owes the host:\n%s", out)
	}
	review("prose")
	f.wantState("prose", "pr-ready")

	if out := build("code", "cmd/main.go"); !strings.Contains(out, "added the host "+
		"qemu-any, which the profile of o/r requires") {
		t.Fatalf("wf mark build did not add the host:\n%s", out)
	}
	review("code")
	if out := f.wantState("code", "needs-host"); !strings.Contains(out,
		"validate/qemu-any does not pass: it has no mark") {
		t.Fatalf("the item is not held for the host:\n%s", out)
	}
	f.take(mac, "code", "validate/qemu-any")
	f.ok("mark", "code", "validate/qemu-any", "pass", "-worker", mac, "-note", "evidence")
	f.wantState("code", "pr-ready")

	// A second build mark does not list the host twice.
	f.push("code", "main", "docs/guide.md")
	f.take(cloud1, "code", "build")
	f.ok("mark", "code", "build", "pass", "-worker", cloud1)
	if it := f.item("code"); len(it.Hosts) != 1 {
		t.Fatalf("the item's hosts are %v, want qemu-any once", it.Hosts)
	}
}
