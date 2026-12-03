package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

// TestCapture: any worker files an idea, a title and nothing else, with
// -blocks when it blocks an item. Nothing is owed on it and nobody is
// offered it; everything past the title is Jeff's scoping.
func TestCapture(t *testing.T) {
	f := newFixture(t)
	f.file("x", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r")
	capture := []string{"new", "relay-log", "-title", "The relay truncates its log at 64 KiB"}
	out := f.ok(append(capture, "-worker", cloud1)...)
	if out != "filed\trelay-log\tidea\tpriority 2\n" {
		t.Fatalf("wf new with a title only printed %q", out)
	}
	want := "item: relay-log\ntitle: The relay truncates its log at 64 KiB\npriority: 2\n"
	if got := read(t, f.state(), "items", "relay-log.yaml"); got != want {
		t.Fatalf("the idea's file is %q, want %q", got, want)
	}
	// The commit says what was filed and by whom: a run's digest and the
	// morning summary list the ideas agents filed from it.
	if log := git(t, f.state(), "log", "-1", "origin/queue",
		"--format=%s (%(trailers:key=Worker,valueonly,separator=%x2C))"); log !=
		"relay-log: new idea ("+cloud1+")" {
		t.Fatalf("the commit that files an idea is %q", log)
	}
	if out := f.ok("validate"); out != "" {
		t.Fatalf("wf validate with an idea: %s", out)
	}
	out = f.wantState("relay-log", "idea")
	if !strings.Contains(out, "(no kind yet, priority 2)") || strings.Contains(out, "## Owed") ||
		!strings.Contains(out, "## As Jeff chooses, 4: saved for scoping\n\n- an idea to scope: "+
			"The relay truncates its log at 64 KiB\n") {
		t.Fatalf("wf status of an idea:\n%s", out)
	}
	for _, worker := range []string{cloud1, "jeff", "host:qemu-any/mac.r1"} {
		if offers := strings.Join(f.next(worker), ", "); strings.Contains(offers, "relay-log") {
			t.Fatalf("%s is offered %q of an idea", worker, offers)
		}
		f.exits(1, "relay-log: idea, with no step for "+item.Kind(worker)+"; it is idea, and "+
			"owed nothing", "claim", "relay-log", "build", "-worker", worker)
	}
	// Nothing is recorded on an idea, which shows its title only.
	for _, record := range [][]string{
		{"mark", "relay-log", "design-review", "pass", "-worker", "jeff"},
		{"ask", "relay-log", "-blocks", "all", "-text", "T", "-worker", cloud1},
		{"hold", "relay-log", "-why", "T", "-resumes", "later", "-worker", "jeff"},
		{"find", "relay-log", "-class", "note", "-rule", "R", "-where", "o/r:a", "-text", "T",
			"-worker", cloud1},
	} {
		f.exits(1, "the item is an idea, and nothing is recorded on one before Jeff scopes it",
			record...)
	}

	// A host worker and Jeff capture the same way; a name is used once.
	f.ok("new", "from-a-host", "-title", "T", "-worker", "host:qemu-any/mac.r1")
	f.ok("new", "from-jeff", "-title", "T", "-worker", "jeff")
	f.exits(1, "exists already", append(capture, "-worker", cloud2)...)

	// Everything past the title is scoping, and Jeff's.
	jeffs := "scoping an item (-kind, -problem, -host, -priority, -after) is Jeff's"
	for _, more := range [][]string{{"-kind", "fix"}, {"-problem", "P"}, {"-host", "qemu-any"},
		{"-priority", "1"}, {"-after", "x"},
		{"-kind", "fix", "-problem", "P", "-repository", "o/r"}} {
		f.exits(1, jeffs, append(append([]string{"new", "more", "-title", "T"}, more...),
			"-worker", cloud1)...)
	}
	f.exits(1, "an idea is a title, and Jeff's scoping writes the rest", "new", "more", "-title",
		"T", "-repository", "o/r", "-worker", cloud1)
	f.exits(1, `no item "more"`, "status", "more")

	// An idea that blocks an item: the item is offered to nobody until the
	// idea's item merges or stops naming it.
	f.exits(1, "blocks names nowhere, which is no item", "new", "found", "-title", "T",
		"-blocks", "nowhere", "-worker", cloud1)
	f.wantNext(cloud1, "x build")
	f.ok("new", "found", "-title", "The gate reads the wrong file", "-blocks", "x", "-worker",
		cloud1)
	f.wantNext(cloud1)
	f.exits(1, "x: it is after found, which has not merged", "claim", "x", "build", "-worker",
		cloud1)
	if out := f.ok("status"); !strings.Contains(out, "## Needs Jeff, 3: to scope now, to "+
		"unblock work\n\n- found: an idea that blocks x, to scope: The gate reads the wrong file\n") ||
		!strings.Contains(out, "| x | 1 | queued | build (cloud, waits for found) |") {
		t.Fatalf("wf status does not list the blocking idea as urgent, or x as waiting:\n%s", out)
	}
	if out := f.ok("status", "x"); !strings.Contains(out, "- build (cloud, waits for found): ") {
		t.Fatalf("wf status x does not say what x waits for:\n%s", out)
	}

	// Jeff scopes it, in a sitting: wf scope records the kind, the problem
	// and the work. It is then an item like any other, and still blocks x.
	f.ok("scope", "found", "-kind", "fix", "-problem", "The gate reads the profile of the branch",
		"-repository", "o/r", "-worker", "jeff")
	f.wantState("found", "queued")
	f.wantNext(cloud1, "found build")
}

// TestScope: wf scope is Jeff's scoping of an idea already filed: it writes
// what wf new takes for an item scoped at filing, refuses what wf validate
// would, and leaves alone an item that is scoped. A hand edit of an item's
// file stays Jeff's too.
func TestScope(t *testing.T) {
	f := newFixture(t)
	f.file("x", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r")
	f.ok("new", "relay-log", "-title", "The relay truncates its log", "-blocks", "x", "-worker",
		cloud1)
	scope := func(more ...string) []string {
		return append([]string{"scope", "relay-log", "-kind", "fix", "-problem",
			"The log is cut at 64 KiB"}, more...)
	}
	f.exits(2, "-kind is required", "scope", "relay-log", "-problem", "P", "-worker", "jeff")
	f.exits(2, "-problem is required", "scope", "relay-log", "-kind", "fix", "-worker", "jeff")
	f.exits(2, "-priority -1 is below 1", scope("-priority", "-1", "-worker", "jeff")...)
	f.exits(2, "flag provided but not defined: -title", scope("-title", "T", "-worker", "jeff")...)
	f.exits(1, "scoping an item (-kind, -problem, -host, -priority, -after) is Jeff's",
		scope("-repository", "o/r", "-worker", cloud1)...)
	f.exits(1, `no item "nowhere"`, "scope", "nowhere", "-kind", "fix", "-problem", "P",
		"-worker", "jeff")
	for _, c := range []struct {
		want string
		args []string
	}{
		{"it has no work entry", nil},
		{"kind is \"big\"", []string{"-kind", "big", "-repository", "o/r"}},
		{"lists no repository", []string{"-repository", "o/x"}},
		{"lists no trunk", []string{"-repository", "o/r@dev"}},
		{"no machine in config.yaml serves host macos-vz", []string{"-repository", "o/r",
			"-host", "macos-vz"}},
		{"after names b, which is no item", []string{"-repository", "o/r", "-after", "b"}},
	} {
		f.exits(1, c.want, scope(append(c.args, "-worker", "jeff")...)...)
	}
	if it := f.item("relay-log"); it.Kind != "" || len(it.Work) != 0 {
		t.Fatalf("a refused scoping changed the idea: %+v", it)
	}

	out := f.ok(scope("-repository", "o/r@program/x", "-host", "qemu-any", "-priority", "1",
		"-after", "x", "-worker", "jeff")...)
	if out != "scoped\trelay-log\tfix\tpriority 1\n" {
		t.Fatalf("wf scope printed %q", out)
	}
	want := item.Item{Name: "relay-log", Title: "The relay truncates its log", Kind: item.Fix,
		Priority: 1, After: []string{"x"}, Blocks: "x",
		Brief: item.Brief{Problem: "The log is cut at 64 KiB"}, Hosts: []string{"qemu-any"},
		Work: []item.Work{{Repository: "o/r", Trunk: "program/x", Branch: "feat/relay-log"}}}
	if got := f.item("relay-log"); !reflect.DeepEqual(*got, want) {
		t.Fatalf("the scoped item is %+v, want %+v", *got, want)
	}
	if log := git(t, f.state(), "log", "-1", "--format=%s %b", "origin/queue"); !strings.Contains(
		log, "relay-log: scoped") || !strings.Contains(log, "Worker: jeff") {
		t.Fatalf("the scoping's commit is %q", log)
	}
	f.exits(1, "relay-log is scoped already, as a fix item: what changes its kind, brief or "+
		"work now is Jeff's edit of items/relay-log.yaml", scope("-repository", "o/r", "-worker",
		"jeff")...)

	// Without -priority the idea keeps its place; a scoped item has its design
	// owed to the sitting, the brief not being whole.
	f.ok("new", "later", "-title", "A saved idea", "-worker", "jeff")
	f.ok("scope", "later", "-kind", "scoped", "-problem", "P", "-repository", "o/r", "-worker",
		"jeff")
	if it := f.item("later"); it.Priority != 2 || it.Kind != item.Scoped {
		t.Fatalf("the scoped idea is %+v", it)
	}
	f.wantNext("jeff", "later design")

	// The rest of a brief is Jeff's edit of the file, which wf commit takes
	// from him alone.
	later := f.item("later")
	later.Brief.UseCases = []string{"an operator reads the whole log"}
	if err := later.Save(filepath.Join(f.state(), "items", "later.yaml")); err != nil {
		t.Fatal(err)
	}
	f.exits(1, "items/later.yaml is Jeff's: wf commit takes a hand edit of config.yaml or of "+
		"an item's file", "commit", "-worker", cloud1, "-m", "later: brief", "items/later.yaml")
	f.ok("commit", "-worker", "jeff", "-m", "later: brief", "items/later.yaml")
}

// lines adds files of the given numbers of lines to the item's branch, in
// its worktree, which it makes from main when it is not there, and pushes.
func (f *fixture) lines(name string, files map[string]int) {
	f.t.Helper()
	dir := f.worktree(name)
	if _, err := os.Stat(dir); err != nil {
		clone := filepath.Join(f.root, "checkouts", "o", "r")
		git(f.t, clone, "fetch", "-q", "origin")
		git(f.t, clone, "worktree", "add", "-q", "-b", "feat/"+name, dir, "origin/main")
	}
	for path, n := range files {
		write(f.t, strings.Repeat("a line\n", n), dir, path)
	}
	git(f.t, dir, "add", "-A")
	git(f.t, dir, "commit", "-q", "-m", "lines")
	git(f.t, dir, "push", "-q", "origin", "feat/"+name)
}

// TestRedMain: a fix for a red trunk is the one item a worker other than
// Jeff files to be built: only while the trunk's CI is red and its estimate
// is within config.yaml's red_main, 10 lines of code and 50 of tests by
// default. The fix is measured once, when its build is marked a pass: within
// 20 lines outside tests and 100 of tests it is an ordinary fix from then on.
func TestRedMain(t *testing.T) {
	f := newFixture(t)
	trunk := git(t, filepath.Join(f.root, "remote", "o", "r.git"), "rev-parse", "main")
	file := redMainFix
	f.exits(1, "CI of main in o/r is green at "+trunk+", not red: file the idea",
		file("fix-ci", "10/50")...)
	f.github.ci[trunk] = "ci-ok\tin_progress\t"
	f.exits(1, "CI of main in o/r is pending", file("fix-ci", "10/50")...)
	f.github.ci[trunk] = "ci-ok\tcompleted\tfailure"
	for _, over := range []string{"11/50", "10/51"} {
		f.exits(1, "is over 10 and 50 (config.yaml, red_main): file the idea",
			file("fix-ci", over)...)
	}
	f.exits(1, "it has no work entry", "new", "fix-ci", "-title", "T", "-redmain", "1/1",
		"-worker", cloud1)
	f.exits(1, "give two counts", file("fix-ci", "-1/5")...)
	if out := f.ok(file("fix-ci", "10/50")...); out != "filed\tfix-ci\tred-main fix\tpriority 1\n" {
		t.Fatalf("wf new -redmain printed %q", out)
	}
	it := f.item("fix-ci")
	if it.Kind != "" || it.Brief.Problem != "" || *it.RedMain != (item.RedMain{Code: 10, Tests: 50}) {
		t.Fatalf("the filed fix is %+v", it)
	}

	// Nothing is measured before the build is marked: the fix is offered and
	// built whatever its branch holds. wf status says that Jeff did not scope it.
	f.lines("fix-ci", map[string]int{"cmd/draft.go": 400})
	if out := f.wantState("fix-ci", "queued"); !strings.Contains(out, "(a fix for a red trunk, "+
		"not scoped by Jeff: estimated at 10 lines of code and 50 of tests, priority 1)") {
		t.Fatalf("wf status of a fix for a red trunk:\n%s", out)
	}
	f.wantNext(cloud1, "fix-ci build")
	f.take(cloud1, "fix-ci", "build")
	git(t, f.worktree("fix-ci"), "rm", "-q", "cmd/draft.go")

	// Within the limit, at its edge: the pass is recorded, and it goes on like
	// any fix item.
	f.lines("fix-ci", map[string]int{"cmd/fix.go": 19, "docs/fix.md": 1, "cmd/fix_test.go": 60,
		"driver/testdata/golden.txt": 30, "tests/case.txt": 10})
	f.github.open("fix-ci", "main")
	f.ok("mark", "fix-ci", "build", "pass", "-worker", cloud1)
	f.wantState("fix-ci", "working")
	f.wantNext(cloud2, "fix-ci review")

	// It was measured once. What the branch gains afterwards, a finding's fix
	// for one, is built and marked with no second look at its size.
	f.lines("fix-ci", map[string]int{"cmd/more.go": 300, "test/more.txt": 300})
	f.wantState("fix-ci", "working")
	f.take(cloud2, "fix-ci", "build")
	f.ok("mark", "fix-ci", "build", "pass", "-worker", cloud2)
	if it := f.item("fix-ci"); it.RedMain.Over != "" || len(it.Marks) != 2 {
		t.Fatalf("a fix measured once was measured again: %+v", it)
	}

	// The four numbers are config.yaml's.
	config := read(t, f.state(), "config.yaml") + "red_main: {estimate_code: 3, estimate_tests: 4, " +
		"diff_code: 5, diff_tests: 6}\n"
	write(t, config, f.state(), "config.yaml")
	f.ok("commit", "-worker", "jeff", "-m", "red_main", "config.yaml")
	f.exits(1, "is over 3 and 4 (config.yaml, red_main)", file("fix-three", "4/4")...)
	f.ok(file("fix-three", "3/4")...)
	f.take(cloud1, "fix-three", "build")
	f.lines("fix-three", map[string]int{"cmd/fix.go": 5, "cmd/fix_test.go": 7})
	f.github.open("fix-three", "main")
	f.exits(1, "changes 5 lines outside tests and 7 of tests; the limit is 5 and 6", "mark",
		"fix-three", "build", "pass", "-worker", cloud1)
}

// redMainFix is the wf new command of a cloud worker that files a fix for a
// red trunk with the estimate.
func redMainFix(name, estimate string) []string {
	return []string{"new", name, "-title", "The lint job fails on main", "-redmain", estimate,
		"-repository", "o/r", "-worker", cloud1}
}

// TestRedMainOverItsLimit: a fix for a red trunk that is over the limit when
// its build is marked gets no pass. wf records it on the item, once, and gives
// the step back; the item is then Jeff's to scope, in his agenda's third
// group with the branch named, whatever happens to the branch afterwards.
// Nothing offers a second build. His scoping clears the record, and no limit
// binds the fix he has scoped.
func TestRedMainOverItsLimit(t *testing.T) {
	f := newFixture(t)
	file := redMainFix
	trunk := git(t, filepath.Join(f.root, "remote", "o", "r.git"), "rev-parse", "main")
	f.github.ci[trunk] = "ci-ok\tcompleted\tfailure"
	f.ok(file("fix-two", "0/0")...)
	f.take(cloud1, "fix-two", "build")
	f.lines("fix-two", map[string]int{"cmd/fix.go": 21})
	f.github.open("fix-two", "main")
	over := "its attempt, on feat/fix-two, changes 21 lines outside tests and 0 of tests; the " +
		"limit is 20 and 100 (config.yaml, red_main)"
	f.exits(1, "build of fix-two is not marked, and the step is given back: a fix for a red "+
		"trunk is built without Jeff's scoping only within a limit, and "+over+". That is "+
		"recorded on the item, which is Jeff's to scope now", "mark", "fix-two", "build", "pass",
		"-worker", cloud1)
	it := f.item("fix-two")
	if len(it.Marks) != 0 || len(it.Leases) != 0 || it.RedMain.Over != over || it.Work[0].PR != 0 ||
		len(it.Triggers) != 0 {
		t.Fatalf("the fix over its limit is recorded as %+v, red_main %+v", it, it.RedMain)
	}
	if log := git(t, f.state(), "log", "-1", "--format=%s", "origin/queue"); log !=
		"fix-two: over the limit of a fix for a red trunk, to Jeff" {
		t.Fatalf("the commit that records it is %q", log)
	}
	urgent := "## Needs Jeff, 3: to scope now, to unblock work\n\n- fix-two: a fix for a red " +
		"trunk, over its limit, to scope: " + over + "\n"
	if out := f.ok("status"); !strings.Contains(out, urgent) ||
		!strings.Contains(out, "| fix-two | 1 | idea |  |\n") {
		t.Fatalf("wf status does not list the fix over its limit as urgent, and an idea:\n%s", out)
	}

	// No second build is offered, to this worker or another, and none is
	// taken or marked: the record is not a fail to retry.
	offered := func() {
		t.Helper()
		f.wantState("fix-two", "idea")
		for _, worker := range []string{cloud1, cloud2, "jeff"} {
			f.wantNext(worker)
			f.exits(1, "it is idea, and owed nothing", "claim", "fix-two", "build", "-worker",
				worker)
		}
		f.exits(1, "the item is an idea, and nothing is recorded on one before Jeff scopes it "+
			"(a fix for a red trunk, over its limit, to scope: "+over, "mark", "fix-two", "build",
			"pass", "-worker", cloud1)
	}
	offered()

	// It is sticky. The branch trimmed back within the limit, or grown, or
	// the trunk green again: the item waits for Jeff as it did, and what was
	// measured is what was recorded.
	f.lines("fix-two", map[string]int{"cmd/fix.go": 3})
	offered()
	f.lines("fix-two", map[string]int{"cmd/fix.go": 3, "cmd/other.go": 90})
	delete(f.github.ci, trunk)
	offered()
	if it := f.item("fix-two"); it.RedMain.Over != over || len(it.Marks) != 0 {
		t.Fatalf("a look at the item changed what was recorded: %+v", it.RedMain)
	}

	// Until Jeff scopes it, wf status says that he did not; a pull request's
	// description takes that line from there, and from nowhere else.
	unscoped := "(a fix for a red trunk, not scoped by Jeff: estimated at 0 lines of code and " +
		"0 of tests, priority 1)"
	if out := f.ok("status", "fix-two"); !strings.Contains(out, unscoped) {
		t.Fatalf("wf status of a fix Jeff has not scoped:\n%s", out)
	}
	f.exits(1, "scoping an item (-kind, -problem, -host, -priority, -after) is Jeff's", "scope",
		"fix-two", "-kind", "fix", "-problem", "P", "-worker", cloud1)

	// Jeff's scoping clears it: his check-in is the kind and the problem, the
	// attempt is still on its branch, and no limit binds the fix from here.
	f.ok("scope", "fix-two", "-kind", "fix", "-problem",
		"The lint job reads a file main no longer has", "-worker", "jeff")
	it = f.item("fix-two")
	if it.RedMain == nil || it.RedMain.Over != "" || it.Kind != item.Fix || it.Priority != 1 ||
		len(it.Work) != 1 {
		t.Fatalf("the fix Jeff scoped is %+v, red_main %+v", it, it.RedMain)
	}
	out := f.wantState("fix-two", "queued")
	if strings.Contains(out, "not scoped by Jeff") || strings.Contains(out, "Needs Jeff") ||
		!strings.Contains(out, "(fix, priority 1)") {
		t.Fatalf("wf status still says that Jeff did not scope the fix:\n%s", out)
	}
	f.wantNext(cloud2, "fix-two build")
	f.take(cloud2, "fix-two", "build")
	f.ok("mark", "fix-two", "build", "pass", "-worker", cloud2)
	f.wantNext(cloud1, "fix-two review")

	// A binary file has no lines to count: it is over any limit.
	f.github.ci[trunk] = "ci-ok\tcompleted\tfailure"
	f.ok(file("fix-bin", "1/0")...)
	f.take(cloud1, "fix-bin", "build")
	f.lines("fix-bin", map[string]int{"cmd/fix.go": 1})
	write(t, "a\x00b", f.worktree("fix-bin"), "cmd/blob.bin")
	f.lines("fix-bin", nil)
	f.github.open("fix-bin", "main")
	f.exits(1, "its attempt, on feat/fix-bin, changes cmd/blob.bin, a binary file, which has no "+
		"lines to count", "mark", "fix-bin", "build", "pass", "-worker", cloud1)
	f.wantState("fix-bin", "idea")

	// A pass refused for what it lacks records nothing: the fix is not in
	// place yet, and it is measured when it is.
	f.ok(file("fix-gate", "1/0")...)
	f.take(cloud1, "fix-gate", "build")
	f.lines("fix-gate", map[string]int{"cmd/fix.go": 2})
	f.exits(1, "o/r has no open pull request of feat/fix-gate", "mark", "fix-gate", "build",
		"pass", "-worker", cloud1)
	if it := f.item("fix-gate"); it.RedMain.Over != "" || len(it.Marks) != 0 || len(it.Leases) != 1 {
		t.Fatalf("a refused pass of a fix within its limit left %+v", it)
	}
}

// TestAgenda: wf status lists what is Jeff's in the order a sitting takes
// it up: the merges only he can make, the work past scoping that needs a
// round with him, the ideas to scope now, and then what is saved.
func TestAgenda(t *testing.T) {
	f := newFixture(t)
	f.built("ready", "main", "README.md")
	f.take(cloud2, "ready", "review")
	f.ok("mark", "ready", "review", "pass", "-worker", cloud2)
	f.github.prs["1"].Draft = false
	f.file("asks", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r")
	f.ok("ask", "asks", "-blocks", "build", "-text", "Keep the old flag?", "-worker", cloud1)
	f.file("review-me", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r")
	f.take(cloud1, "review-me", "build")
	f.push("review-me", "main", "specs/s.md")
	f.github.open("review-me", "main")
	f.ok("mark", "review-me", "build", "pass", "-worker", cloud1)
	f.ok("new", "saved", "-title", "A saved idea", "-worker", "jeff")
	f.ok("new", "urgent", "-title", "A found problem", "-blocks", "asks", "-worker", cloud1)
	f.file("parked", "-title", "T", "-kind", "fix", "-problem", "P", "-repository", "o/r")
	f.ok("hold", "parked", "-why", "the release comes first", "-resumes", "after v1.2",
		"-worker", "jeff")
	f.ok("new", "chained", "-title", "Found while reading saved", "-blocks", "saved", "-worker",
		cloud1)

	out := f.ok("status")
	at := 0
	for _, want := range []string{
		"| saved | 4 | idea |  |\n",
		"## Needs Jeff, 1: only he can finish these\n\n- ready: merge: o/r#1 into main\n",
		"## Needs Jeff, 2: past scoping, and needing a round with him\n\n" +
			"- asks: q1 (blocks build): Keep the old flag?\n" +
			"- review-me: design-review: the final design review, for seam (the branch " +
			"changes specs/s.md)\n",
		"## Needs Jeff, 3: to scope now, to unblock work\n\n" +
			"- urgent: an idea that blocks asks, to scope: A found problem\n",
		"## As Jeff chooses, 4: saved for scoping\n\n- saved: an idea to scope: A saved idea\n" +
			"- parked: q1 (a hold, resumes after v1.2): the release comes first\n" +
			"- chained: an idea to scope, which blocks saved, itself not in flight: Found " +
			"while reading saved\n",
	} {
		i := strings.Index(out[at:], want)
		if i < 0 {
			t.Fatalf("wf status lacks, or has out of order:\n%s\nin:\n%s", want, out)
		}
		at += i + len(want)
	}
	if strings.Count(out, "## Needs Jeff") != 3 || strings.Count(out, "## As Jeff chooses") != 1 {
		t.Fatalf("wf status has other agenda headings:\n%s", out)
	}
	// An idea that blocks another idea holds no work up, so it is saved with
	// it. Once Jeff scopes the idea it blocks, it is one to scope now.
	f.ok("scope", "saved", "-kind", "fix", "-problem", "P", "-repository", "o/r", "-worker", "jeff")
	if out := f.ok("status"); !strings.Contains(out, "- urgent: an idea that blocks asks, to "+
		"scope: A found problem\n- chained: an idea that blocks saved, to scope: Found while "+
		"reading saved\n") || !strings.Contains(out, "| saved | 4 | queued | build (cloud, "+
		"waits for chained) |") {
		t.Fatalf("wf status after the blocked idea is scoped:\n%s", out)
	}
	// With nothing in a group, its heading is not printed.
	f.ok("answer", "asks", "q1", "-text", "keep it", "-worker", "jeff")
	if out := f.ok("status", "asks"); strings.Contains(out, "Needs Jeff") {
		t.Fatalf("wf status of an item that needs nothing of Jeff:\n%s", out)
	}
}
