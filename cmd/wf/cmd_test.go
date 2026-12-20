package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/profile"
)

// TestUsage: an unknown command, flag or word is exit status 2 and says
// what the command takes; every command's flags are ones wf knows.
func TestUsage(t *testing.T) {
	f := newFixture(t)
	for _, c := range commands {
		(&opts{}).register(flag.NewFlagSet(c.name, flag.ContinueOnError), c.flags) // panics on a flag opts lacks
	}
	for _, c := range []struct {
		want string
		args []string
	}{
		{"no command", nil},
		{`no command "frobnicate"`, []string{"frobnicate"}},
		{"flag provided but not defined: -force", []string{"claim", "x", "build", "-force"}},
		{"usage: wf claim ITEM STEP -worker W", []string{"claim", "x", "-worker", "jeff"}},
		{"it takes other words", []string{"mark", "x", "build", "pass", "again"}},
		{"-worker is required", []string{"next"}},
		{"is not jeff, cloud/<session>", []string{"next", "-worker", "bob"}},
		{"pass or fail", []string{"mark", "x", "build", "done", "-worker", "jeff"}},
		{"one of them", []string{"close-finding", "x", "f1", "-worker", "jeff"}},
		{"one of them", []string{"native", "-machine", "mac", "-clones", "-check"}},
		{"-title is required", []string{"new", "x", "-kind", "fix"}},
		{"-redmain \"small\" is not CODE/TESTS", []string{"new", "x", "-title", "T", "-redmain",
			"small", "-worker", "cloud/s1"}},
		{"-redmain \"3/4x\" is not CODE/TESTS", []string{"new", "x", "-title", "T", "-redmain",
			"3/4x", "-worker", "cloud/s1"}},
	} {
		f.exits(2, c.want, c.args...)
	}
	out, errs, code := f.wf("-nope")
	if code != 2 || !strings.Contains(out+errs, "usage: wf [-state DIR]") {
		t.Fatalf("an unknown global flag: exit %d\n%s%s", code, out, errs)
	}
	f.exits(1, `no item "x"`, "claim", "x", "build", "-worker", "cloud/s1")
}

// TestNew: the item is refused when the state would not validate with it.
func TestNew(t *testing.T) {
	f := newFixture(t)
	base := []string{"-title", "T", "-problem", "P", "-worker", "jeff"}
	for _, c := range []struct {
		want string
		args []string
	}{
		{"kind is", []string{"new", "a", "-kind", "big", "-repository", "o/r"}},
		{"lists no repository", []string{"new", "a", "-kind", "fix", "-repository", "o/x"}},
		{"lists no trunk", []string{"new", "a", "-kind", "fix", "-repository", "o/r@dev"}},
		{"no machine in config.yaml serves host macos-vz", []string{"new", "a", "-kind",
			"fix", "-repository", "o/r", "-host", "macos-vz"}},
		{"after names b, which is no item", []string{"new", "a", "-kind", "fix",
			"-repository", "o/r", "-after", "b"}},
	} {
		f.exits(1, c.want, append(c.args, base...)...)
	}
	f.ok(append([]string{"new", "a", "-kind", "fix", "-repository", "o/r@program/x",
		"-priority", "7"}, base...)...)
	f.ok(append([]string{"new", "b", "-kind", "fix", "-repository", "o/r", "-after", "a"},
		base...)...)
	f.exits(1, "exists already", append([]string{"new", "a", "-kind", "fix",
		"-repository", "o/r"}, base...)...)
	a, b := f.item("a"), f.item("b")
	if a.Work[0].Trunk != "program/x" || a.Work[0].Branch != "feat/a" || a.Priority != 7 ||
		b.Work[0].Trunk != "main" || b.Priority != 8 {
		t.Fatalf("the items are %+v and %+v", a, b)
	}
	// b waits for a; the idle line says so.
	f.wantNext("cloud/s1", "a build")
	f.exits(1, "b: it is after a, which has not merged", "claim", "b", "build", "-worker",
		"cloud/s1")
}

// built takes a fix item through a passing build and returns its head.
func (f *fixture) built(name, trunk string, paths ...string) string {
	f.t.Helper()
	f.file(name, "-title", "T", "-kind", "fix", "-problem", "P", "-repository",
		"o/r@"+trunk)
	f.take("cloud/b", name, "build")
	head := f.push(name, trunk, paths...)
	f.github.open(name, trunk)
	f.ok("mark", name, "build", "pass", "-worker", "cloud/b")
	return head
}

// TestGateToldTrunk: the build mark runs each gate with the trunk of the
// item's work entry in WF_TRUNK, and a gate that fails is named with it.
func TestGateToldTrunk(t *testing.T) {
	f := newFixture(t)
	seed := filepath.Join(f.root, "seed")
	git(t, seed, "checkout", "-q", "-b", "program/x")
	write(t, strings.Replace(profileText, "[[git, --version]]",
		"[[git, --version], [git, no-such-command]]", 1), seed, "loop-profile.yaml")
	git(t, seed, "commit", "-q", "-am", "a gate that fails")
	git(t, seed, "push", "-q", filepath.Join(f.root, "remote", "o", "r.git"), "program/x")

	f.file("p", "-title", "T", "-kind", "fix", "-problem", "P", "-repository",
		"o/r@program/x")
	f.take("cloud/b", "p", "build")
	f.push("p", "program/x", "README.md")
	f.github.open("p", "program/x")
	out := f.exits(1, "o/r: WF_TRUNK=program/x git no-such-command failed:", "mark", "p",
		"build", "pass", "-worker", "cloud/b")
	if strings.Contains(out, "git --version failed") {
		t.Errorf("the gate that passes is reported too:\n%s", out)
	}
}

// TestFindings: a fix finding fails the review and reopens build; build
// passes only once it is closed, at commits pushed since; accepting one is
// Jeff's.
func TestFindings(t *testing.T) {
	f := newFixture(t)
	f.built("x", "main", "README.md")
	f.take("cloud/r", "x", "review")
	f.exits(1, "no fix finding is open", "mark", "x", "review", "fail", "-worker",
		"cloud/r", "-note", "n")
	find := []string{"find", "x", "-rule", "brief", "-where", "o/r:README.md:1", "-text",
		"the command is still wrong", "-worker", "cloud/r"}
	if id := f.ok(append(find, "-class", "fix")...); id != "f1\n" {
		t.Fatalf("wf find printed %q", id)
	}
	f.ok(append(find, "-class", "note")...)
	f.exits(1, "class", append(find, "-class", "must")...)
	f.exits(1, "f1 is an open fix finding", "mark", "x", "review", "pass", "-worker",
		"cloud/r")
	f.ok("mark", "x", "review", "fail", "-worker", "cloud/r", "-note", "f1")
	f.wantNext("cloud/b", "x build")

	f.take("cloud/b", "x", "build")
	f.exits(1, "f1 is an open fix finding", "mark", "x", "build", "pass", "-worker", "cloud/b")
	f.exits(1, "nothing is pushed since", "close-finding", "x", "f1", "-fixed", "-worker",
		"cloud/b")
	f.exits(1, "accepting a finding is Jeff's", "close-finding", "x", "f1", "-accepted",
		"-worker", "cloud/b")
	head := f.push("x", "main", "README.md")
	f.ok("close-finding", "x", "f1", "-fixed", "-worker", "cloud/b")
	f.ok("mark", "x", "build", "pass", "-worker", "cloud/b")
	f.ok("close-finding", "x", "f2", "-accepted", "-worker", "jeff")
	it := f.item("x")
	if f1 := it.Findings[0]; f1.Closed != item.Fixed || f1.ClosedAt["o/r"] != head ||
		it.Findings[1].ClosedBy != "jeff" {
		t.Fatalf("the findings are %+v", it.Findings)
	}
	if out := f.wantState("x", "working"); !strings.Contains(out, "a delta pass") {
		t.Fatalf("the review after the fix is not a delta pass:\n%s", out)
	}
}

// TestThreeFailsAndAnswers: the third fail of a step in a row asks Jeff a
// question that stops the item. His answer to it has nothing to apply; the
// answer to a question that blocked a step is applied by the commit of the
// branch that carries it before build passes.
func TestThreeFailsAndAnswers(t *testing.T) {
	f := newFixture(t)
	f.file("x", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r")
	head := f.push("x", "main", "README.md")
	for i := range 3 {
		f.take("cloud/b"+string(rune('1'+i)), "x", "build")
		out := f.ok("mark", "x", "build", "fail", "-worker", "cloud/b"+string(rune('1'+i)),
			"-note", "no luck")
		if asked := strings.Contains(out, "asked Jeff q1: build failed 3 times"); asked != (i == 2) {
			t.Fatalf("fail %d: %s", i+1, out)
		}
	}
	f.exits(3, "x: needs-jeff, with no step for cloud", "next", "-worker", "cloud/b")
	out := f.ok("answer", "x", "q1", "-text", "use the other API", "-worker", "jeff")
	if !strings.Contains(out, "owed\tbuild (cloud)\tit failed at the head") {
		t.Fatalf("wf answer to the three-fails question: %s", out)
	}
	f.exits(1, "q1 is answered already", "answer", "x", "q1", "-text", "t", "-worker", "jeff")
	f.exits(1, "needs no apply", "apply", "x", "q1", "-at", head, "-worker", "cloud/b")

	f.take("cloud/b", "x", "build")
	f.github.open("x", "main")
	q := strings.TrimSpace(f.ok("ask", "x", "-blocks", "build", "-text", "Keep the old flag?",
		"-worker", "cloud/b"))
	f.exits(3, "x build: it waits for q2", "next", "-worker", "cloud/c")
	f.ok("answer", "x", q, "-text", "keep it", "-worker", "jeff")
	f.exits(1, "the answer to q2 is not applied", "mark", "x", "build", "pass", "-worker",
		"cloud/b")
	f.exits(1, "the design is not owed", "apply", "x", q, "-worker", "cloud/b")
	f.exits(1, "is no commit of the item's branch", "apply", "x", q, "-at",
		strings.Repeat("0", 40), "-worker", "cloud/b")
	f.ok("apply", "x", q, "-at", head, "-worker", "cloud/b") // the head carries "keep it"
	f.ok("mark", "x", "build", "pass", "-worker", "cloud/b")
	if it := f.item("x"); it.Questions[1].Applied != head || it.Questions[0].By != "wf" ||
		it.Questions[0].Applied != "" {
		t.Fatalf("the questions are %+v", it.Questions)
	}
}

// TestHoldAndPause: a hold stops an item until Jeff answers it, with
// nothing to apply; paused stops every unattended worker.
func TestHoldAndPause(t *testing.T) {
	f := newFixture(t)
	f.file("x", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r")
	f.exits(1, "a hold is Jeff's", "hold", "x", "-why", "w", "-resumes", "r", "-worker",
		"cloud/s1")
	f.ok("hold", "x", "-why", "the release comes first", "-resumes", "after v1.2", "-worker",
		"jeff")
	f.exits(1, "is held already", "hold", "x", "-why", "w", "-resumes", "r", "-worker", "jeff")
	out := f.wantState("x", "held")
	if !strings.Contains(out, "q1 (a hold, resumes after v1.2): the release comes first") {
		t.Fatalf("Jeff's list lacks the hold:\n%s", out)
	}
	f.wantNext("cloud/s1")
	out = f.ok("answer", "x", "q1", "-text", "resume", "-worker", "jeff")
	if !strings.Contains(out, "owed\tbuild (cloud)") {
		t.Fatalf("wf answer on a hold: %s", out)
	}
	f.exits(1, "needs no apply", "apply", "x", "q1", "-worker", "cloud/s1")
	f.wantNext("cloud/s1", "x build")

	cfg := filepath.Join(f.state(), "config.yaml")
	write(t, strings.Replace(configText, "paused: false", "paused: true", 1), cfg)
	f.ok("commit", "-worker", "jeff", "-m", "pause", "config.yaml")
	f.exits(3, "the loop is paused", "next", "-worker", "cloud/s1")
	f.exits(1, "the loop is paused", "claim", "x", "build", "-worker", "cloud/s1")
	if out := f.ok("status"); !strings.Contains(out, "**Paused**") {
		t.Fatalf("wf status does not say the loop is paused:\n%s", out)
	}

	// Jeff drops the item: its files are removed, and wf commit takes that.
	if err := os.Remove(filepath.Join(f.state(), "items", "x.yaml")); err != nil {
		t.Fatal(err)
	}
	f.ok("commit", "-worker", "jeff", "-m", "x: dropped, superseded", "items/x.yaml")
	f.exits(1, `no item "x"`, "status", "x")
	if git(t, f.state(), "status", "--porcelain") != "" {
		t.Fatal("the state checkout is not clean after the drop")
	}
}

// TestLoopMerge: on a trunk config.yaml gives merge: loop, a cloud worker
// that holds the merge's lease merges the ready pull request, pinned to its
// head, and wf merge closes the item; it refuses where no check is required.
func TestLoopMerge(t *testing.T) {
	f := newFixture(t)
	head := f.built("p", "program/x", "README.md")
	f.take("cloud/r", "p", "review")
	f.ok("mark", "p", "review", "pass", "-worker", "cloud/r")
	pr := f.github.prs["1"]
	f.exits(1, "merge of p is not offered to cloud/m: it is owed publish (cloud)", "claim", "p",
		"merge", "-worker", "cloud/m")
	pr.Draft = false
	f.wantNext("cloud/m", "p merge")
	f.exits(3, "waits for the merge, which is cloud's", "merge", "p", "-worker", "jeff")
	f.exits(1, "the merge of p is not leased to cloud/m", "merge", "p", "-worker", "cloud/m")
	f.take("cloud/m", "p", "merge")

	f.github.required = nil
	f.exits(1, "requires no check", "merge", "p", "-worker", "cloud/m")
	f.github.required = []string{"ci-ok"}
	pr.Mergeable = "unknown"
	f.exits(1, "does not report o/r#1 mergeable", "merge", "p", "-worker", "cloud/m")
	pr.Mergeable = "clean"
	out := f.ok("merge", "p", "-worker", "cloud/m")
	if !pr.Merged || !strings.Contains(out, "merged\to/r#1\tinto program/x as merge-of-"+head) {
		t.Fatalf("wf merge: merged %v\n%s", pr.Merged, out)
	}
	done, err := item.Load(filepath.Join(f.state(), "items", "done", "p.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if m := done.Last(item.Merge); m == nil || m.At["o/r"] != head ||
		!strings.Contains(m.Note, "merge-of-"+head) {
		t.Fatalf("the merge mark is %+v", m)
	}
}

// TestMachineMerge: on a trunk config.yaml gives merge: <machine>, the
// merge is that machine's wrapper's, the worker machine:<machine>/<machine>.
// <run>: no cloud worker, host worker or other machine is offered it or
// merges, and the wrapper's wf merge merges and closes the item.
func TestMachineMerge(t *testing.T) {
	f := newFixture(t)
	write(t, strings.Replace(read(t, f.state(), "config.yaml"), "merge: loop", "merge: mac", 1),
		f.state(), "config.yaml")
	f.ok("commit", "-worker", "jeff", "-m", "mac merges program/x", "config.yaml")
	head := f.built("p", "program/x", "README.md")
	f.take("cloud/r", "p", "review")
	f.ok("mark", "p", "review", "pass", "-worker", "cloud/r")
	pr := f.github.prs["1"]
	pr.Draft = false
	const mac = "machine:mac/mac.r1"
	// A merge that waits for CI, or for GitHub to report the pull request
	// mergeable, is not offered: wf next tells the machine it waits.
	f.github.ci[head] = "ci-ok	in_progress	"
	f.exits(3, "p merge: it waits for CI on o/r#1", "next", "-all", "-worker", mac)
	delete(f.github.ci, head)
	pr.Mergeable = "blocked"
	f.exits(3, "p merge: it waits for GitHub to report o/r#1 mergeable", "next", "-worker", mac)
	pr.Mergeable = "clean"
	f.wantNext(mac, "p merge")
	for _, other := range []string{"cloud/m", "machine:win/win.r1", "host:qemu-any/mac.r1"} {
		f.wantNext(other)
		f.exits(3, "waits for the merge, which is machine:mac's", "merge", "p", "-worker", other)
	}
	f.exits(2, "is not jeff, cloud/<session>", "next", "-worker", "machine:mac/win.r1")
	f.take(mac, "p", "merge")
	if out := f.ok("merge", "p", "-worker", mac); !pr.Merged || !strings.Contains(out, "merged\tp\t") {
		t.Fatalf("wf merge: merged %v\n%s", pr.Merged, out)
	}
	write(t, strings.Replace(read(t, f.state(), "config.yaml"), "merge: mac", "merge: laptop", 1),
		f.state(), "config.yaml")
	f.exits(1, "merge is jeff, loop or a machine of machines", "commit", "-worker", "jeff", "-m",
		"x", "config.yaml")
}

// TestBehindTrunkOwesBuild: a ready pull request GitHub reports behind or
// conflicting with its trunk owes a build, on Jeff's trunk and on one the
// loop merges, which a cloud worker is offered and claims. The build merges
// the trunk in, and the marks stand: the item is PR ready again.
func TestBehindTrunkOwesBuild(t *testing.T) {
	for trunk, state := range map[string]string{"main": "behind", "program/x": "dirty"} {
		f := newFixture(t)
		f.built("p", trunk, "README.md")
		f.take("cloud/r", "p", "review")
		f.ok("mark", "p", "review", "pass", "-worker", "cloud/r")
		pr := f.github.prs["1"]
		pr.Draft, pr.Mergeable = false, state
		out := f.wantState("p", "working")
		if !strings.Contains(out, "o/r#1 is behind or conflicts with its trunk: merge the "+
			"trunk in") {
			t.Fatalf("%s, %s: wf status owes no merge of the trunk\n%s", trunk, state, out)
		}
		f.wantNext("cloud/b2", "p build")
		f.take("cloud/b2", "p", "build")

		seed := filepath.Join(f.root, "seed")
		git(t, seed, "checkout", "-q", "-B", trunk, "main")
		write(t, "moved on\n", seed, "TRUNK.md")
		git(t, seed, "add", "-A")
		git(t, seed, "commit", "-q", "-m", "the trunk moves on")
		git(t, seed, "push", "-q", filepath.Join(f.root, "remote", "o", "r.git"), trunk)
		dir := f.worktree("p")
		git(t, dir, "fetch", "-q", "origin")
		git(t, dir, "merge", "-q", "--no-ff", "--no-edit", "origin/"+trunk)
		git(t, dir, "push", "-q", "origin", "feat/p")
		pr.Mergeable = "clean"
		f.ok("mark", "p", "build", "pass", "-worker", "cloud/b2")
		f.wantState("p", "pr-ready")
	}
}

// TestLoopMergeIsOffered: the loop merges only what wf next offers it, so
// not while paused and not before the item's after items; and who merges is
// config.yaml as pushed, which only Jeff's wf commit changes.
func TestLoopMergeIsOffered(t *testing.T) {
	f := newFixture(t)
	for name, trunk := range map[string]string{"a": "main", "p": "program/x"} {
		f.built(name, trunk, "README.md")
		f.take("cloud/r", name, "review")
		f.ok("mark", name, "review", "pass", "-worker", "cloud/r")
	}
	for _, pr := range f.github.prs {
		pr.Draft = false
	}
	f.wantNext("cloud/m", "p merge")
	jeff := func(message, file, old, new string) {
		t.Helper()
		write(t, strings.Replace(read(t, f.state(), file), old, new, 1), f.state(), file)
		f.ok("commit", "-worker", "jeff", "-m", message, file)
	}
	refused := func(why string) {
		t.Helper()
		f.exits(1, why, "claim", "p", "merge", "-worker", "cloud/m")
		f.exits(1, "the merge of p is not leased to cloud/m", "merge", "p", "-worker", "cloud/m")
	}
	jeff("p waits for a", "items/p.yaml", "brief:", "after: [a]\nbrief:")
	refused("p: it is after a, which has not merged")
	jeff("p waits for nothing", "items/p.yaml", "after: [a]\n", "")
	jeff("pause", "config.yaml", "paused: false", "paused: true")
	refused("the loop is paused")
	jeff("resume", "config.yaml", "paused: true", "paused: false")

	// An unattended worker gives itself the merge on main: nothing reads its
	// copy of config.yaml, and wf commit does not take it.
	config := read(t, f.state(), "config.yaml")
	write(t, strings.Replace(config, "{name: main}", "{name: main, merge: loop}", 1),
		f.state(), "config.yaml")
	for _, args := range [][]string{{"next"}, {"claim", "a", "merge"}, {"merge", "a"}} {
		f.exits(1, "config.yaml is not origin/queue's", append(args, "-worker", "cloud/m")...)
	}
	f.exits(1, "config.yaml is Jeff's", "commit", "-worker", "cloud/m", "-m", "config",
		"config.yaml")
	write(t, config, f.state(), "config.yaml")
	f.wantNext("jeff", "a merge")
	for n, pr := range f.github.prs {
		if pr.Merged {
			t.Errorf("pull request %s was merged", n)
		}
	}
}

// TestCI: CI that has not finished, or is red, keeps an
// item from PR ready; red reopens build.
func TestCI(t *testing.T) {
	f := newFixture(t)
	head := f.built("x", "main", "README.md")
	f.take("cloud/r", "x", "review")
	f.ok("mark", "x", "review", "pass", "-worker", "cloud/r")
	f.wantState("x", "pr-ready")
	f.github.ci[head] = "ci-ok\tin_progress\t"
	if out := f.wantState("x", "working"); !strings.Contains(out, "CI is pending on o/r#1") {
		t.Fatalf("pending CI: %s", out)
	}
	f.github.ci[head] = "ci-ok\tcompleted\tfailure"
	f.wantNext("cloud/b", "x build")
}

// TestReleases: a step given back twice at the same commits asks Jeff; a
// session's end and a machine's stale leases are released by name.
func TestReleases(t *testing.T) {
	f := newFixture(t)
	f.file("x", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r",
		"-host", "qemu-any")
	f.push("x", "main", "README.md")
	f.exits(1, "nothing to release", "release", "x", "build", "-worker", "cloud/a", "-why", "w")
	f.take("cloud/a", "x", "build")
	f.ok("release", "x", "build", "-worker", "cloud/a", "-why", "the tool was missing")
	f.take("cloud/b", "x", "build")
	out := f.ok("release", "x", "build", "-worker", "cloud/b", "-why", "still missing")
	if !strings.Contains(out, "asked Jeff q1: build was given back twice in a row") {
		t.Fatalf("the second release did not ask Jeff:\n%s", out)
	}
	// His answer has nothing to apply: build is owed again as it was.
	out = f.ok("answer", "x", "q1", "-text", "retry it as it is", "-worker", "jeff")
	if !strings.Contains(out, "now working") || strings.Contains(out, "not applied") {
		t.Fatalf("wf answer to a stall: %s", out)
	}
	// A session is not offered again what it gave back.
	f.exits(1, "this session gave it back (still missing): another takes it", "claim", "x", "build", "-worker",
		"cloud/b")

	f.take("cloud/c", "x", "build")
	f.exits(3, "", "release", "-session", "nobody", "-why", "run ended")
	out = f.ok("release", "-session", "c", "-why", "run ended")
	if out != "released\tx\tbuild\tcloud/c\n" {
		t.Fatalf("wf release -session printed %q", out)
	}
	f.take("cloud/d", "x", "build")
	f.github.open("x", "main")
	f.ok("mark", "x", "build", "pass", "-worker", "cloud/d")
	f.take("host:qemu-any/mac.r1", "x", "validate/qemu-any")
	f.exits(3, "", "release", "-stale", "-machine", "mac", "-session", "mac.r1")
	out = f.ok("release", "-stale", "-machine", "mac", "-session", "mac.r2")
	if out != "released\tx\tvalidate/qemu-any\thost:qemu-any/mac.r1\n" {
		t.Fatalf("wf release -stale printed %q", out)
	}
	f.exits(1, "does not serve the host", "next", "-worker", "host:windows-hyperv/mac.r2")
	f.exits(1, "names no machine", "next", "-worker", "host:qemu-any/laptop.r1")

	// A step given back twice before its branch is pushed stalls too.
	f.file("y", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r")
	f.take("cloud/e", "y", "build")
	f.ok("release", "y", "build", "-worker", "cloud/e", "-why", "the agent died")
	f.take("cloud/f", "y", "build")
	out = f.ok("release", "y", "build", "-worker", "cloud/f", "-why", "it died again")
	if !strings.Contains(out, "asked Jeff q1: build was given back twice in a row with no "+
		"new commit (at o/r with no branch yet)") {
		t.Fatalf("two releases before the first push did not ask Jeff:\n%s", out)
	}
}

// TestNative: the wrapper's three readings of a machine's repositories.
func TestNative(t *testing.T) {
	f := newFixture(t)
	if out := f.ok("native", "-machine", "mac", "-clones"); out != "o/r\tmain\tprogram/x\n" {
		t.Fatalf("wf native -clones printed %q", out)
	}
	f.exits(1, `no machine "pc"`, "native", "-machine", "pc", "-clones")
	if out := f.ok("native", "-machine", "mac", "-prepare"); out != "" {
		t.Fatalf("wf native -prepare with no prepare command printed %q", out)
	}
	out := f.ok("native", "-machine", "mac", "-check")
	if !strings.Contains(out, "ok    the clone of o/r is clean") {
		t.Fatalf("wf native -check: %s", out)
	}

	// The profile on the trunk gains prepare and check commands.
	seed := filepath.Join(f.root, "seed")
	write(t, "version: 1\ntrunk: main\ntoolchain_check: [git, --version]\nnative:\n"+
		"  prepare:\n    qemu-any: [[git, --version], [git, no-such-command], [git, status]]\n"+
		"  check: {qemu-any: [[git, no-such-command]]}\n", seed, "loop-profile.yaml")
	git(t, seed, "commit", "-q", "-am", "profile")
	git(t, seed, "push", "-q", filepath.Join(f.root, "remote", "o", "r.git"), "main")
	out = f.ok("native", "-machine", "mac", "-prepare")
	if !strings.HasPrefix(out, "prepared\tqemu-any\tgit --version in o/r\nstale\tqemu-any\t"+
		"git no-such-command in o/r failed (native.prepare): exit status") ||
		strings.Count(out, "\n") != 2 {
		t.Fatalf("wf native -prepare printed %q", out)
	}
	out = f.ok("native", "-machine", "mac", "-check")
	if !strings.Contains(out, "ok    o/r toolchain: git --version") ||
		!strings.Contains(out, "warn  o/r qemu-any: git no-such-command: exit status") {
		t.Fatalf("wf native -check: %s", out)
	}
	if err := os.RemoveAll(filepath.Join(f.root, "checkouts", "o", "r")); err != nil {
		t.Fatal(err)
	}
	f.exits(1, "no clone of o/r: run git clone https://github.com/o/r.git", "native",
		"-machine", "mac", "-check")
}

// TestClones: the clone command of each listed repository with no clone,
// and nothing once every clone is there.
func TestClones(t *testing.T) {
	f := newFixture(t)
	if out := f.ok("clones"); out != "" {
		t.Fatalf("wf clones with every clone there printed %q", out)
	}
	write(t, strings.Replace(configText, "repositories:\n", "repositories:\n"+
		"  - {name: o/s, trunks: [{name: main}]}\n", 1), f.state(), "config.yaml")
	if err := os.RemoveAll(filepath.Join(f.root, "checkouts", "o", "r")); err != nil {
		t.Fatal(err)
	}
	checkouts := filepath.ToSlash(filepath.Join(f.root, "checkouts"))
	want := "git clone https://github.com/o/s.git " + checkouts + "/o/s\n" +
		"git clone https://github.com/o/r.git " + checkouts + "/o/r\n"
	if out := f.ok("clones"); out != want {
		t.Fatalf("wf clones printed %q, want %q", out, want)
	}
}

// TestInterpreter: on Windows a script runs through its #! line's
// interpreter; elsewhere, and for anything else, the command is unchanged.
func TestInterpreter(t *testing.T) {
	dir := t.TempDir()
	write(t, "#!/usr/bin/env bash\n", dir, "a.sh")
	write(t, "#!/bin/sh -e -u\r\n", dir, "b.sh")
	look := func(name string) (string, error) { return "C:/bin/" + name, nil }
	for _, c := range []struct {
		goos string
		argv []string
		want string
	}{
		{"linux", []string{"a.sh", "x"}, "a.sh x"},
		{"windows", []string{"a.sh", "x"}, "C:/bin/bash a.sh x"},
		{"windows", []string{"b.sh"}, "C:/bin/sh -e b.sh"},
		{"windows", []string{"git", "status"}, "git status"},
	} {
		got, err := interpreter(c.goos, dir, c.argv, look)
		if err != nil || strings.Join(got, " ") != c.want {
			t.Errorf("interpreter(%s, %v) = %v, %v; want %s", c.goos, c.argv, got, err, c.want)
		}
	}
}

// TestStatusFile: wf status -o writes QUEUE.md, and wf commit pushes it; an
// unchanged queue writes an unchanged file.
func TestStatusFile(t *testing.T) {
	f := newFixture(t)
	f.file("x", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r",
		"-host", "qemu-any")
	queue := filepath.Join(f.state(), "QUEUE.md")
	f.ok("status", "-o", queue)
	if out := f.ok("commit", "-worker", "cloud/s1", "-m", "queue", "QUEUE.md"); !strings.Contains(
		out, "pushed to origin/queue") {
		t.Fatalf("wf commit: %s", out)
	}
	text, _ := os.ReadFile(queue)
	if !strings.Contains(string(text), "| x | 1 | queued | build (cloud) |") {
		t.Fatalf("QUEUE.md:\n%s", text)
	}
	f.ok("status", "-o", queue)
	if out := f.ok("commit", "-worker", "cloud/s1", "-m", "queue", "QUEUE.md"); out !=
		"nothing to commit\n" {
		t.Fatalf("the second wf commit: %s", out)
	}
	f.exits(2, "-m is required", "commit", "-worker", "cloud/s1", "QUEUE.md")
}

// TestOwnProfile: this repository's own profile parses, and lists as its
// security trigger the loop's authority paths: what states the loop, what
// runs it and what checks it.
func TestOwnProfile(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "loop-profile.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := profile.Parse("loop-profile.yaml", data)
	if err != nil {
		t.Fatal(err)
	}
	authority := []string{"LOOP.md", "cmd/wf/main.go", "native/x.sh", "internal/item/item.go",
		".claude/agents/build.md", ".claude/settings.json", ".github/workflows/ci.yml",
		"Makefile", "budget/budget_test.go", ".golangci.yml",
		"tools/x.go", "go.mod", "loop-profile.yaml", "docs/schedules.md"}
	got := p.Triggered(append([]string{"README.md", "LICENSE"}, authority...))
	if len(got) != 1 || len(got["security"]) != len(authority) {
		t.Fatalf("the profile's triggers for the authority paths are %v", got)
	}
}

// TestNativeSettings: wf native -settings prints the shared settings with the
// machine's own rules applied, and refuses a machine file that says what is
// not so.
func TestNativeSettings(t *testing.T) {
	f := newFixture(t)
	t.Chdir(f.root)
	write(t, `{"model": "m", "permissions": {"allow": ["Bash(ls:*)"],`+
		` "deny": ["Bash(sudo:*)", "Bash(git push*)", "WebFetch"]}}`, f.root, "native",
		"settings.native.json")
	type perms struct {
		Model       string
		Permissions struct{ Allow, Deny []string }
	}
	read := func() perms {
		t.Helper()
		var p perms
		if err := json.Unmarshal([]byte(f.ok("native", "-machine", "mac", "-settings")), &p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	// No machine file: the shared settings, unchanged.
	p := read()
	if p.Model != "m" || !slices.Equal(p.Permissions.Allow, []string{"Bash(ls:*)"}) ||
		!slices.Equal(p.Permissions.Deny, []string{"Bash(sudo:*)", "Bash(git push*)", "WebFetch"}) {
		t.Fatalf("no machine file: %+v", p)
	}

	machine := func(text string) { write(t, text, f.root, "native", "machines", "mac.json") }
	machine(`{"why": "a test box", "allow": ["Bash(sudo:*)", "Bash(kill:*)"],` +
		` "lift": ["Bash(sudo:*)"], "deny": ["Bash(sudo -*)"]}`)
	p = read()
	if !slices.Equal(p.Permissions.Allow, []string{"Bash(ls:*)", "Bash(sudo:*)", "Bash(kill:*)"}) {
		t.Fatalf("allow: %v", p.Permissions.Allow)
	}
	// The lifted rule is gone; each other Bash deny holds after sudo too.
	if want := []string{"Bash(git push*)", "WebFetch", "Bash(sudo git push*)", "Bash(sudo -*)"}; !slices.Equal(p.Permissions.Deny, want) {
		t.Fatalf("deny: %v, want %v", p.Permissions.Deny, want)
	}

	// Without sudo allowed, no sudo copies.
	machine(`{"why": "w", "allow": ["Bash(kill:*)"]}`)
	if p = read(); !slices.Equal(p.Permissions.Deny, []string{"Bash(sudo:*)", "Bash(git push*)", "WebFetch"}) {
		t.Fatalf("deny without sudo: %v", p.Permissions.Deny)
	}

	for _, c := range []struct{ text, want string }{
		{`{"allow": ["Bash(kill:*)"]}`, "no why"},
		{`{"why": "w", "lift": ["Bash(curl:*)"]}`, "lift Bash(curl:*): no shared deny names it"},
		{`{"why": "w", "allow": ["Bash(sudo:*)"]}`, "allow Bash(sudo:*): still denied; lift it"},
		{`{"why": "w", "allows": []}`, `unknown field "allows"`},
	} {
		machine(c.text)
		f.exits(1, c.want, "native", "-machine", "mac", "-settings")
	}
	f.exits(2, "one of them", "native", "-machine", "mac", "-settings", "-clones")
}

// TestMachineSettingsFiles: each native/machines/<machine>.json of this
// repository applies to the shared settings, and where it allows sudo, the
// shared denies that guard the key, the pushes and the real HOME hold after
// sudo as well.
func TestMachineSettingsFiles(t *testing.T) {
	t.Chdir(filepath.Join("..", ".."))
	files, _ := filepath.Glob(filepath.Join(nativeMachines, "*.json"))
	if len(files) == 0 {
		t.Fatal("no machine files")
	}
	for _, file := range files {
		var out bytes.Buffer
		machine := strings.TrimSuffix(filepath.Base(file), ".json")
		if err := (&env{stdout: &out}).nativeSettings(machine); err != nil {
			t.Fatal(err)
		}
		var p struct{ Permissions struct{ Allow, Deny []string } }
		if err := json.Unmarshal(out.Bytes(), &p); err != nil {
			t.Fatalf("%s: %v", machine, err)
		}
		if !slices.Contains(p.Permissions.Allow, sudoAll) {
			continue
		}
		for _, d := range []string{"Bash(sudo git push*)", "Bash(sudo printenv:*)",
			"Bash(sudo env)", "Bash(sudo gh api:*)", "Bash(sudo rm *$HOME*)",
			"Bash(sudo -*)", "Bash(sudo env*)", "Bash(sudo sh*)", "Bash(sudo bash*)"} {
			if !slices.Contains(p.Permissions.Deny, d) {
				t.Errorf("%s allows sudo but does not deny %s", machine, d)
			}
		}
	}
}
