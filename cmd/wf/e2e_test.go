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
	f.ok("new", "fix-a", "-title", "Fix the readme", "-kind", "fix", "-problem",
		"The readme names the wrong command", "-repository", "o/r")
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
	args := []string{"new", name, "-title", "A scoped item", "-kind", "scoped", "-problem",
		"Something is missing", "-repository", "o/r"}
	for _, h := range hosts {
		args = append(args, "-host", h)
	}
	f.ok(args...)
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

	// The failed host reopens build, and only build.
	f.wantNext(cloud1, "scoped-b build")
	f.wantNext(win)
	reviewed := f.item("scoped-b").Last("review").At["o/r"]

	// The fix touches only the hyperv driver, which cannot reach qemu-any.
	f.take(cloud1, "scoped-b", "build")
	f.push("scoped-b", "main", "driver/hyperv/h.go")
	f.ok("mark", "scoped-b", "build", "pass", "-worker", cloud1)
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

	// A fail sends the item back to design; the pass after it is final.
	f.ok("mark", "scoped-c", "design-review", "fail", "-worker", "jeff", "-note",
		"the specification change is not in the brief")
	f.wantNext(cloud1, "scoped-c design")
	f.take(cloud1, "scoped-c", "design")
	f.ok("mark", "scoped-c", "design", "pass", "-worker", cloud1, "-trigger", "seam=again")
	f.ok("mark", "scoped-c", "design-review", "pass", "-worker", "jeff")
	f.wantState("scoped-c", "pr-ready")
	if it := f.item("scoped-c"); len(it.Triggers) != 2 || it.Triggers[1].By != "wf" ||
		it.Triggers[0].ReviewedAt == nil || it.Triggers[1].ReviewedAt == nil {
		t.Fatalf("the triggers are %+v; want surface and seam, both reviewed", it.Triggers)
	}
}
