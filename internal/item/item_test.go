package item

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// example is DESIGN.md's item file, with full-length-looking commit ids left
// short: every key the format has appears in it once.
const example = `# items/relay-exit-code.yaml
item: relay-exit-code
title: The relay's exit code is unreadable after a failed build
kind: scoped
priority: 12
after: [build-link-subnet]
brief:
  problem: A failed build's exit code is lost.
  use_cases: [CI reads the code]
  out_of_scope: [signal names]
  approach: record it in the collector
  alternatives: ["a side file: not signed"]
work:
  - repository: buildwarden/buildwarden-specs
    trunk: main
    branch: feat/relay-exit-code
    pr: 12
  - repository: buildwarden/buildwarden
    trunk: main
    branch: feat/relay-exit-code
    pr: 171
    after: [buildwarden/buildwarden-specs]
hosts: [windows-hyperv, qemu-any]
triggers:
  - kind: seam
    why: adds exit_code to the collector record
    by: cloud/s1
    raised_at: 2026-12-02T10:40:00Z
    reviewed_at: 2026-12-02T18:05:00Z
questions:
  - id: q1
    text: Should a missing exit code fail the build or be recorded as unknown?
    options: [fail the build, record unknown]
    blocks: design
    by: cloud/s1
    asked_at: 2026-12-02T10:12:00Z
    answer: fail the build
    answered_at: 2026-12-02T10:30:00Z
    applied: design
findings:
  - id: f1
    class: fix
    rule: GLOBAL-03
    where: buildwarden/buildwarden:relay/exit.go:41
    text: the code is read before the wait returns
    by: cloud/s3
    found_at: {buildwarden/buildwarden: 4be1c0d, buildwarden/buildwarden-specs: 77a01c2}
    closed: fixed
    closed_at: {buildwarden/buildwarden: 9a0e1f2, buildwarden/buildwarden-specs: 77a01c2}
marks:
  - {step: design, result: pass, by: cloud/s1, when: 2026-12-02T10:41:00Z}
  - step: build
    result: pass
    at: {buildwarden/buildwarden-specs: 77a01c2, buildwarden/buildwarden: 4be1c0d}
    by: cloud/s2
    when: 2026-12-03T02:10:00Z
    note: gates green
leases:
  - {step: review, by: cloud/s3, until: 2026-12-03T05:00:00Z}
`

func parseExample(t *testing.T) *Item {
	t.Helper()
	it, err := Parse("relay-exit-code.yaml", []byte(example))
	if err != nil {
		t.Fatal(err)
	}
	return it
}

func TestWorkerAndStepNames(t *testing.T) {
	for _, c := range []struct{ worker, kind, session string }{
		{"jeff", "jeff", ""},
		{"cloud/s1", "cloud", "s1"},
		{"host:qemu-any/macbook.r7", "host:qemu-any", "macbook.r7"},
	} {
		if got := Kind(c.worker); got != c.kind {
			t.Errorf("Kind(%q) = %q, want %q", c.worker, got, c.kind)
		}
		if got := Session(c.worker); got != c.session {
			t.Errorf("Session(%q) = %q, want %q", c.worker, got, c.session)
		}
	}
	if got := ValidateStep("qemu-any"); got != "validate/qemu-any" {
		t.Errorf("ValidateStep = %q", got)
	}
	for step, want := range map[string]string{
		"validate/qemu-any": "qemu-any", "build": "", "validate/": "", "validate": "",
	} {
		host, ok := HostOf(step)
		if ok != (want != "") || (ok && host != want) {
			t.Errorf("HostOf(%q) = %q, %v", step, host, ok)
		}
	}
}

// TestExampleRoundTrips: DESIGN.md's file parses, is valid, and its
// canonical text reads back to the same item and writes the same bytes.
func TestExampleRoundTrips(t *testing.T) {
	it := parseExample(t)
	if errs := it.Validate(); len(errs) != 0 {
		t.Fatalf("the design's example is refused: %v", errs)
	}
	if it.Work[1].After[0] != "buildwarden/buildwarden-specs" || it.Work[1].PR != 171 ||
		it.Triggers[0].ReviewedAt == nil || it.Questions[0].Applied != "design" ||
		it.Findings[0].ClosedAt["buildwarden/buildwarden"] != "9a0e1f2" ||
		it.Marks[1].At["buildwarden/buildwarden-specs"] != "77a01c2" ||
		!it.Leases[0].Until.Equal(time.Date(2026, 12, 3, 5, 0, 0, 0, time.UTC)) {
		t.Fatalf("fields were not read as written: %+v", it)
	}
	first, err := it.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(first), "\r") || strings.Contains(string(first), "\t") {
		t.Error("the canonical text has a CR or a tab")
	}
	for _, want := range []string{
		"\nwork:\n  - repository: buildwarden/buildwarden-specs\n    trunk: main\n",
		"when: 2026-12-02T10:41:00Z\n", "until: 2026-12-03T05:00:00Z\n",
	} {
		if !strings.Contains(string(first), want) {
			t.Errorf("the canonical text lacks %q:\n%s", want, first)
		}
	}
	back, err := Parse("again", first)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(it, back) {
		t.Errorf("the canonical text reads back differently:\n%+v\n%+v", it, back)
	}
	second, err := back.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Errorf("the canonical text is not stable:\n%s\n%s", first, second)
	}
}

// TestTimesAreUTCToTheSecond: a time written with a zone and a fraction is
// kept as the same instant, in UTC, to the second.
func TestTimesAreUTCToTheSecond(t *testing.T) {
	it := parseExample(t)
	est := time.FixedZone("EST", -5*3600)
	it.AddMark(Mark{Step: Review, Result: Pass, By: "cloud/s3",
		At:   Heads{"buildwarden/buildwarden": "a", "buildwarden/buildwarden-specs": "b"},
		When: time.Date(2026, 12, 3, 1, 2, 3, 456, est)})
	data, err := it.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "when: 2026-12-03T06:02:03Z\n") {
		t.Errorf("the mark's time is not UTC to the second:\n%s", data)
	}
}

func TestParseRefusesUnknownKeysAndGarbage(t *testing.T) {
	for name, text := range map[string]string{
		"an unknown key":       "item: a\nphase: 3\n",
		"an old loop's item":   "feature: a\nsteps: []\n",
		"an unknown mark key":  "item: a\nmarks:\n  - {step: build, round: 2}\n",
		"not YAML":             "item: [a\n",
		"an empty file":        "",
		"a time that is not":   "item: a\nmarks:\n  - {step: build, when: tomorrow}\n",
		"an unknown brief key": "item: a\nbrief: {problem: p, plan: q}\n",
	} {
		if _, err := Parse("a.yaml", []byte(text)); err == nil {
			t.Errorf("%s: parsed", name)
		} else if !strings.Contains(err.Error(), "a.yaml") {
			t.Errorf("%s: the error does not name the file: %v", name, err)
		}
	}
}

func TestLoadAndSave(t *testing.T) {
	dir := t.TempDir()
	it := parseExample(t)
	good := filepath.Join(dir, "relay-exit-code.yaml")
	if err := it.Save(good); err != nil {
		t.Fatal(err)
	}
	back, err := Load(good)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(it, back) {
		t.Error("a saved item loads differently")
	}
	bad := filepath.Join(dir, "other.yaml")
	if err := it.Save(bad); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bad); err == nil ||
		!strings.Contains(err.Error(), "relay-exit-code.yaml") {
		t.Errorf("a file not named for its item loaded, or the error names no fix: %v", err)
	}
	if _, err := Load(filepath.Join(dir, "absent.yaml")); !os.IsNotExist(err) {
		t.Errorf("an absent file: %v", err)
	}
}

// idea leaves of the item what an idea has: its name, title and priority.
func idea(it *Item) { *it = Item{Name: it.Name, Title: it.Title, Priority: it.Priority} }

// TestAnIdeaIsItsTitle: an idea's file holds its name, title and priority and
// nothing else, and reads back as written; so do blocks and red_main. An item
// awaits scoping while it has no brief, unless it is a fix for a red trunk
// that nothing has recorded as over its limit.
func TestAnIdeaIsItsTitle(t *testing.T) {
	it := &Item{Name: "relay-log", Title: "The relay truncates its log", Priority: 14}
	data, err := it.Bytes()
	want := "item: relay-log\ntitle: The relay truncates its log\npriority: 14\n"
	if err != nil || string(data) != want {
		t.Fatalf("an idea is written as %q, %v; want %q", data, err, want)
	}
	text := want + "blocks: relay-exit-code\nred_main:\n  code: 4\n  tests: 20\n"
	back, err := Parse("relay-log.yaml", []byte(text))
	if err != nil || back.Blocks != "relay-exit-code" || *back.RedMain != (RedMain{4, 20, ""}) {
		t.Fatalf("blocks and red_main were read as %+v, %v", back, err)
	}
	if data, _ = back.Bytes(); string(data) != text {
		t.Errorf("blocks and red_main are written as %q; want %q", data, text)
	}
	if !it.Unscoped() || back.Unscoped() {
		t.Errorf("an idea awaits scoping, and a fix for a red trunk does not: %v, %v",
			it.Unscoped(), back.Unscoped())
	}
	back.RedMain.Over = "its attempt changes 21 lines outside tests"
	if data, _ = back.Bytes(); !back.Unscoped() || string(data) != text+"  over: "+
		back.RedMain.Over+"\n" {
		t.Errorf("a fix recorded as over its limit: unscoped %v, written as %q",
			back.Unscoped(), data)
	}
	if back.Brief.Problem = "P"; back.Unscoped() {
		t.Error("an item with a brief awaits scoping")
	}
}

// TestValidate: one refusal for each shape API.md lists, and nothing else
// refused: every case changes the valid example in one place.
func TestValidate(t *testing.T) {
	both := Heads{"buildwarden/buildwarden": "a", "buildwarden/buildwarden-specs": "b"}
	when := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	mark := func(step string, at Heads) Mark {
		return Mark{Step: step, Result: Pass, By: "cloud/s", When: when, At: at}
	}
	cases := []struct {
		name   string
		change func(*Item)
		want   string // "" : still valid
	}{
		{"unchanged", func(*Item) {}, ""},
		{"a fix item with a problem line only", func(it *Item) {
			it.Kind = Fix
			it.Brief = Brief{Problem: "p"}
		}, ""},
		{"an upper-case name", func(it *Item) { it.Name = "Relay" }, "the name must be"},
		{"a name starting with a hyphen", func(it *Item) { it.Name = "-a" }, "the name must be"},
		{"an empty name", func(it *Item) { it.Name = "" }, "the name must be"},
		{"an old kind", func(it *Item) { it.Kind = "process" }, "write one of fix, scoped"},
		{"no title", func(it *Item) { it.Title = " " }, "title is empty"},
		{"no problem", func(it *Item) { it.Brief.Problem = "" }, "brief.problem is empty"},
		{"no work", func(it *Item) { it.Work = nil; it.Marks = it.Marks[:1] }, "no work entry"},
		{"a repository twice", func(it *Item) {
			it.Work[1].Repository, it.Work[1].After = it.Work[0].Repository, nil
			for i := range it.Marks {
				delete(it.Marks[i].At, "buildwarden/buildwarden")
			}
		}, "twice"},
		{"no trunk", func(it *Item) { it.Work[0].Trunk = "" }, "needs a repository, a trunk"},
		{"no branch", func(it *Item) { it.Work[0].Branch = "" }, "needs a repository, a trunk"},
		{"after itself", func(it *Item) { it.Work[1].After = []string{it.Work[1].Repository} },
			"is after itself"},
		{"after a repository it lacks", func(it *Item) { it.Work[0].After = []string{"x/y"} },
			"which the item has no entry for"},
		{"a host with no hyphen", func(it *Item) { it.Hosts[0] = "windows" }, "<word>-<word>"},
		{"a host with three words", func(it *Item) { it.Hosts[0] = "a-b-c" }, "<word>-<word>"},
		{"a host twice", func(it *Item) { it.Hosts[1] = it.Hosts[0] }, "hosts names"},
		{"a trigger kind", func(it *Item) { it.Triggers[0].Kind = "process" },
			"seam, security, surface, departure"},
		{"a mark of publish", func(it *Item) { it.Marks = append(it.Marks, mark(Publish, both)) },
			"a mark's step is"},
		{"a mark of all", func(it *Item) { it.Marks = append(it.Marks, mark(All, both)) },
			"a mark's step is"},
		{"a mark of an old step", func(it *Item) { it.Marks = append(it.Marks, mark("plan", both)) },
			"a mark's step is"},
		{"a mark of a host not listed", func(it *Item) {
			it.Marks = append(it.Marks, mark("validate/macos-vz", both))
		}, "a mark's step is"},
		{"a mark of a listed host", func(it *Item) {
			it.Marks = append(it.Marks, mark("validate/qemu-any", both))
		}, ""},
		{"a result", func(it *Item) { it.Marks[1].Result = "done" }, "write one of pass, fail"},
		{"a mark with no by", func(it *Item) { it.Marks[1].By = "" }, "needs by and when"},
		{"a mark with no when", func(it *Item) { it.Marks[1].When = time.Time{} },
			"needs by and when"},
		{"a build mark lacking a repository", func(it *Item) {
			delete(it.Marks[1].At, "buildwarden/buildwarden-specs")
		}, "names no commit of buildwarden/buildwarden-specs"},
		{"a validate mark with no at", func(it *Item) {
			it.Marks = append(it.Marks, mark("validate/qemu-any", nil))
		}, "names no commit of"},
		{"a review mark with no at", func(it *Item) { it.Marks = append(it.Marks, mark(Review, nil)) },
			"names no commit of"},
		{"a merge mark with no at", func(it *Item) { it.Marks = append(it.Marks, mark(Merge, nil)) },
			"names no commit of"},
		{"a design-review mark with no at", func(it *Item) {
			it.Marks = append(it.Marks, mark(DesignReview, nil))
		}, ""},
		{"a question id", func(it *Item) { it.Questions[0].ID = "a1" }, "not q<n>"},
		{"a question id q0", func(it *Item) { it.Questions[0].ID = "q0" }, "not q<n>"},
		{"a question id q01", func(it *Item) { it.Questions[0].ID = "q01" }, "not q<n>"},
		{"a question id twice", func(it *Item) {
			it.Questions = append(it.Questions, it.Questions[0])
		}, "repeated or not q<n>"},
		{"a finding id", func(it *Item) { it.Findings[0].ID = "q1" }, "not f<n>"},
		{"a finding id twice", func(it *Item) { it.Findings = append(it.Findings, it.Findings[0]) },
			"repeated or not f<n>"},
		{"blocks nothing known", func(it *Item) { it.Questions[0].Blocks = "plan" },
			"write a step of this item, or all"},
		{"blocks a host not listed", func(it *Item) { it.Questions[0].Blocks = "validate/macos-vz" },
			"write a step of this item, or all"},
		{"blocks a listed host", func(it *Item) { it.Questions[0].Blocks = "validate/qemu-any" }, ""},
		{"blocks all", func(it *Item) { it.Questions[0].Blocks = All }, ""},
		{"a hold", func(it *Item) {
			it.Questions[0].Blocks = All
			it.Questions[0].Resumes = "when the spec lands"
		}, ""},
		{"resumes without all", func(it *Item) { it.Questions[0].Resumes = "later" },
			"only a question that blocks all"},
		{"applied without an answer", func(it *Item) {
			it.Questions[0].Answer = ""
			it.Questions[0].AnsweredAt = nil
		}, "no answer"},
		{"answered_at without an answer", func(it *Item) {
			it.Questions[0].Answer = ""
			it.Questions[0].Applied = ""
		}, "no answer"},
		{"an open question", func(it *Item) {
			it.Questions[0].Answer = ""
			it.Questions[0].Applied = ""
			it.Questions[0].AnsweredAt = nil
		}, ""},
		{"an old class", func(it *Item) { it.Findings[0].Class = "MUST" }, "write one of fix, note"},
		{"a closing", func(it *Item) { it.Findings[0].Closed = "wontfix" },
			"write one of fixed, accepted"},
		{"an open finding", func(it *Item) { it.Findings[0].Closed = "" }, ""},
		{"accepted by an agent", func(it *Item) {
			it.Findings[0].Closed = Accepted
			it.Findings[0].ClosedBy = "cloud/s4"
		}, "Jeff's alone"},
		{"accepted by nobody", func(it *Item) { it.Findings[0].Closed = Accepted }, "Jeff's alone"},
		{"accepted by Jeff", func(it *Item) {
			it.Findings[0].Closed = Accepted
			it.Findings[0].ClosedBy = Jeff
		}, ""},
		// An idea is a name and a title; a fix for a red trunk has work and
		// its estimate, and neither a kind nor a brief.
		{"an idea", idea, ""},
		{"an idea that blocks an item", func(it *Item) { idea(it); it.Blocks = "other" }, ""},
		{"an idea that blocks itself", func(it *Item) { idea(it); it.Blocks = it.Name },
			"name one other item"},
		{"blocks that is no name", func(it *Item) { it.Blocks = "Not A Name" },
			"name one other item"},
		{"an idea with work", func(it *Item) { w := it.Work[:1]; idea(it); it.Work = w },
			"an idea is a title"},
		{"a problem and no kind", func(it *Item) { it.Kind = "" }, "write one of fix, scoped"},
		{"a fix for a red trunk", func(it *Item) {
			w := it.Work[:1]
			idea(it)
			it.Work, it.RedMain = w, &RedMain{Code: 4, Tests: 20}
		}, ""},
		{"a fix for a red trunk with no work", func(it *Item) {
			idea(it)
			it.RedMain = &RedMain{}
		}, "no work entry"},
		{"a negative estimate", func(it *Item) { it.RedMain = &RedMain{Code: -1} },
			"give two counts"},
	}
	for _, c := range cases {
		it := parseExample(t)
		c.change(it)
		errs := it.Validate()
		switch {
		case c.want == "" && len(errs) != 0:
			t.Errorf("%s: refused: %v", c.name, errs)
		case c.want != "" && len(errs) != 1:
			t.Errorf("%s: want the one refusal %q, got %d: %v", c.name, c.want, len(errs), errs)
		case c.want != "" && !strings.Contains(errs[0].Error(), c.want):
			t.Errorf("%s: want %q in %q", c.name, c.want, errs[0])
		case c.want != "" && !strings.HasPrefix(errs[0].Error(), "item "+it.Name+": "):
			t.Errorf("%s: the refusal does not name the item: %q", c.name, errs[0])
		}
	}
}

// TestValidateReportsEverything: an item wrong in three places gets three
// refusals, not the first.
func TestValidateReportsEverything(t *testing.T) {
	it := parseExample(t)
	it.Kind, it.Title, it.Hosts[0] = "tracked", "", "windows"
	// The host is also what a question could block; none does here.
	if errs := it.Validate(); len(errs) != 3 {
		t.Errorf("want 3 refusals, got %d: %v", len(errs), errs)
	}
}

func TestMarksAndLeases(t *testing.T) {
	now := time.Date(2026, 12, 3, 4, 0, 0, 0, time.UTC)
	it := parseExample(t)
	if !it.Started() {
		t.Error("an item with marks is not started")
	}
	if l := it.Live(Review, now); l == nil || l.By != "cloud/s3" {
		t.Errorf("the review lease is not live an hour before it ends: %+v", l)
	}
	if l := it.Live(Review, now.Add(time.Hour)); l != nil {
		t.Error("a lease is live at its until")
	}
	if l := it.Live(Build, now); l != nil {
		t.Error("a step with no lease has a live one")
	}
	released := now
	it.Leases = append(it.Leases, Lease{Step: Build, By: "cloud/s2", Until: now.Add(time.Hour),
		Released: &released, Why: "context"})
	if l := it.Live(Build, now); l != nil {
		t.Error("a released lease is live")
	}
	if m := it.Last(Review); m != nil {
		t.Errorf("Last(review) with no review mark: %+v", m)
	}
	if m := it.Last(Design, DesignReview); m == nil || m.Step != Design {
		t.Errorf("Last(design, design-review): %+v", m)
	}
	it.AddMark(Mark{Step: Review, Result: Fail, By: "cloud/s3", When: now})
	if len(it.Leases) != 1 || it.Leases[0].Step != Build {
		t.Errorf("AddMark did not drop the review's lease entries and only those: %+v", it.Leases)
	}
	if m := it.Last(Build, Review); m == nil || m.Step != Review {
		t.Errorf("Last(build, review) is not the latest: %+v", m)
	}
	fresh := &Item{}
	if fresh.Started() {
		t.Error("an item with no mark and no lease is started")
	}
	fresh.Leases = []Lease{{Step: Build, By: "cloud/s", Until: now, Released: &released}}
	if !fresh.Started() {
		t.Error("an item with a released lease entry is not started")
	}
}

func TestFailsInARow(t *testing.T) {
	for marks, want := range map[string]int{
		"":               0,
		"b+":             0,
		"b-":             1,
		"b- b-":          2,
		"b- b- b-":       3,
		"b- b+ b- b-":    2,
		"b- b- b+":       0,
		"b- r- b- r+ b-": 3, // another step's marks do not break the row
		"r- r- r-":       0,
	} {
		it := &Item{}
		for _, m := range strings.Fields(marks) {
			step := map[byte]string{'b': Build, 'r': Review}[m[0]]
			result := map[byte]string{'+': Pass, '-': Fail}[m[1]]
			it.AddMark(Mark{Step: step, Result: result})
		}
		if got := it.FailsInARow(Build); got != want {
			t.Errorf("%q: FailsInARow(build) = %d, want %d", marks, got, want)
		}
	}
}

func TestIDsAndLookups(t *testing.T) {
	it := &Item{Name: "a"}
	if _, err := it.Question("q1"); err == nil || !strings.Contains(err.Error(), "it has none") {
		t.Errorf("a question of an item with none: %v", err)
	}
	if id := it.Ask(Question{Text: "one", Blocks: Build}); id != "q1" {
		t.Errorf("the first question is %s", id)
	}
	if id := it.Ask(Question{ID: "q9", Text: "two", Blocks: All, Resumes: "next week"}); id != "q2" {
		t.Errorf("Ask kept a given id or skipped: %s", id)
	}
	it.Questions[1].ID = "q7" // a hand edit: the next id is past the largest
	if id := it.Ask(Question{Text: "three", Blocks: All}); id != "q8" {
		t.Errorf("after q7 the next question is %s", id)
	}
	if id := it.AddFinding(Finding{Class: Fix}); id != "f1" {
		t.Errorf("the first finding is %s", id)
	}
	if id := it.AddFinding(Finding{Class: Note}); id != "f2" {
		t.Errorf("the second finding is %s", id)
	}
	q, err := it.Question("q7")
	if err != nil || q.Text != "two" {
		t.Fatalf("Question(q7): %+v, %v", q, err)
	}
	if h := it.Hold(); h != q {
		t.Errorf("the hold is not the open question that blocks all with resumes: %+v", h)
	}
	q.Answer = "go on" // through the pointer: the item is changed in place
	if h := it.Hold(); h != nil {
		t.Errorf("an answered hold still holds: %+v", h)
	}
	if _, err := it.Question("q3"); err == nil || !strings.Contains(err.Error(), "q1, q7, q8") {
		t.Errorf("an absent question's error does not list the ids: %v", err)
	}
	f, err := it.Finding("f2")
	if err != nil || f.Class != Note || f.Blocking() {
		t.Errorf("Finding(f2): %+v, %v", f, err)
	}
	if f1, _ := it.Finding("f1"); !f1.Blocking() {
		t.Error("an open fix finding does not block")
	}
	if _, err := it.Finding("f3"); err == nil || !strings.Contains(err.Error(), "f1, f2") {
		t.Errorf("an absent finding's error does not list the ids: %v", err)
	}
}

func TestRounds(t *testing.T) {
	it := &Item{Name: "a", Kind: Fix}
	for _, m := range []Mark{
		{Step: Build, Result: Pass}, {Step: Review, Result: Fail}, {Step: Build, Result: Pass},
		{Step: Review, Result: Pass}, {Step: Merge, Result: Pass},
	} {
		it.AddMark(m)
	}
	want := Rounds{Item: "a", Kind: Fix, Marks: 5, Repeats: 2, Fails: 1}
	if got := it.Rounds(); got != want {
		t.Errorf("Rounds = %+v, want %+v", got, want)
	}
}
