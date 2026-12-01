package convert

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

var update = flag.Bool("update", false, "rewrite testdata/new from testdata/old")

// want is what one of the nine open items of the old queue becomes.
// testdata/old holds copies of them as they stood on 2026-12-01.
type want struct {
	priority  int
	repos     []string
	hosts     []string
	marks     []string // step, in order
	trigger   string   // "<kind> reviewed" | "<kind> unreviewed" | ""
	questions int
	open      int    // design questions without an answer
	resumes   string // the hold's
}

const product = "buildwarden/buildwarden"

var wants = map[string]want{
	"wf-state-migration-step": {priority: 1, repos: []string{product}, questions: 1,
		resumes: "program-end"},
	"program-land": {priority: 2, repos: []string{product}, questions: 1,
		resumes: "every program trunk has the program's last phase merged"},
	"prebuilt-artifacts": {priority: 3, repos: []string{product},
		hosts: []string{"macos-finch", "macos-vz", "windows-hyperv", "qemu-any"},
		marks: []string{"design", "design-review"}, trigger: "seam reviewed",
		questions: 10, resumes: "program-end"},
	"workdir-in-context": {priority: 4, repos: []string{product},
		marks: []string{"design", "design-review"}, trigger: "surface reviewed",
		questions: 4, resumes: "program-end"},
	"relay-collector-failure-fails-open": {priority: 5,
		repos:   []string{product, "buildwarden/buildwarden-specs"},
		trigger: "seam unreviewed", questions: 8, open: 7,
		resumes: "the relay's separation (M1 onward) has merged"},
	"vm-from-host-path":      {priority: 6, repos: []string{product}, questions: 1, resumes: "program-end"},
	"configuration-bugfixes": {priority: 7, repos: []string{product}, questions: 1, resumes: "program-end"},
	"runtime-former-values-removal": {priority: 8, repos: []string{product}, questions: 1,
		resumes: "the change that prepares 1.0"},
	"relay-exit-code-unreadable": {priority: 9, repos: []string{product}, questions: 1,
		resumes: "program-end"},
}

// TestConvertNine converts the copies of the nine open items and holds each
// to what DESIGN.md says an item file is and to the table above; the item
// files and notes it writes are testdata/new, there to be read.
func TestConvertNine(t *testing.T) {
	olds, err := filepath.Glob(filepath.Join("testdata", "old", "*.yaml"))
	if err != nil || len(olds) != len(wants) {
		t.Fatalf("testdata/old holds %d files, want %d (%v)", len(olds), len(wants), err)
	}
	out := t.TempDir()
	if *update {
		out = filepath.Join("testdata", "new")
		if err := os.RemoveAll(out); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(filepath.Join("testdata", "old"), out, product, "main"); err != nil {
		t.Fatal(err)
	}
	for name, w := range wants {
		t.Run(name, func(t *testing.T) {
			data := same(t, out, name+".yaml")
			note := string(same(t, out, name+".md"))
			var it item
			dec := yaml.NewDecoder(bytes.NewReader(data))
			dec.KnownFields(true)
			if err := dec.Decode(&it); err != nil {
				t.Fatal(err)
			}
			check(t, &it, name, w)
			for _, part := range []string{"## Design", "## Not carried over",
				"## History in the old loop", "docs/design/" + name + ".md"} {
				if !strings.Contains(note, part) {
					t.Errorf("the note lacks %q", part)
				}
			}
			if decided := strings.Contains(note, "## Decided by Jeff"); decided !=
				(w.questions-w.open > 1) {
				t.Errorf("the note has Decided by Jeff: %v", decided)
			}
			for _, h := range w.hosts {
				if !strings.Contains(note, "## Validation on "+h) {
					t.Errorf("the note lacks the validation plan for %s", h)
				}
			}
		})
	}
	// A second run replaces nothing.
	if err := run(filepath.Join("testdata", "old"), out, product, "main"); err == nil ||
		!strings.Contains(err.Error(), "remove it to convert") {
		t.Errorf("a second run into the same directory: %v", err)
	}
}

// same returns a converted file's text, and fails when testdata/new holds
// another.
func same(t *testing.T, out, file string) []byte {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(out, "items", file))
	if err != nil {
		t.Fatal(err)
	}
	golden, err := os.ReadFile(filepath.Join("testdata", "new", "items", file))
	if err != nil {
		t.Fatalf("%v: run go test ./tools/convert -update", err)
	}
	if !bytes.Equal(got, golden) {
		t.Errorf("%s differs from testdata/new: run go test ./tools/convert -update and "+
			"read the difference", file)
	}
	return got
}

var (
	itemName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	hostName = regexp.MustCompile(`^[a-z0-9]+-[a-z0-9]+$`)
)

// check holds an item to the shape API.md's Validate asks for, as far as
// the converter's fields go, and to w.
func check(t *testing.T, it *item, name string, w want) {
	t.Helper()
	if it.Name != name || !itemName.MatchString(it.Name) || it.Title == "" ||
		it.Kind != "scoped" || it.Priority != w.priority || it.Brief.Problem == "" {
		t.Errorf("item %q: kind %q, priority %d, title %q", it.Name, it.Kind, it.Priority,
			it.Title)
	}
	var repos []string
	for _, e := range it.Work {
		repos = append(repos, e.Repository)
		if e.Trunk != "main" || e.Branch != "feat/"+name {
			t.Errorf("work entry %+v", e)
		}
	}
	if !slices.Equal(repos, w.repos) || !slices.Equal(it.Hosts, w.hosts) {
		t.Errorf("repositories %v, hosts %v; want %v, %v", repos, it.Hosts, w.repos, w.hosts)
	}
	for _, h := range it.Hosts {
		if !hostName.MatchString(h) {
			t.Errorf("host %q", h)
		}
	}
	var marks []string
	for _, m := range it.Marks {
		marks = append(marks, m.Step)
		if m.Result != "pass" || m.By == "" || m.When.IsZero() ||
			(m.Step == "design-review" && m.By != "jeff") {
			t.Errorf("mark %+v", m)
		}
	}
	if !slices.Equal(marks, w.marks) {
		t.Errorf("marks %v, want %v", marks, w.marks)
	}
	trigger := ""
	for _, tr := range it.Triggers {
		trigger = tr.Kind + " unreviewed"
		if tr.ReviewedAt != nil {
			trigger = tr.Kind + " reviewed"
		}
		if tr.Why == "" || tr.By == "" || tr.RaisedAt.IsZero() {
			t.Errorf("trigger %+v", tr)
		}
	}
	if trigger != w.trigger || len(it.Triggers) > 1 {
		t.Errorf("triggers %+v, want %q", it.Triggers, w.trigger)
	}
	checkQuestions(t, it, w)
}

// checkQuestions: the ids run q1, q2, ...; exactly one question is the hold,
// open, blocking all, with the old resumes; every other blocks design and
// is either open or answered, dated and applied.
func checkQuestions(t *testing.T, it *item, w want) {
	t.Helper()
	holds, open := 0, 0
	for i, q := range it.Questions {
		if q.ID != fmt.Sprintf("q%d", i+1) || q.Text == "" || q.By == "" ||
			q.AskedAt.IsZero() {
			t.Errorf("question %d: %+v", i+1, q)
		}
		switch {
		case q.Blocks == "all":
			holds++
			if q.Resumes != w.resumes || q.Answer != "" {
				t.Errorf("hold %s: resumes %q, answer %q", q.ID, q.Resumes, q.Answer)
			}
		case q.Blocks != "design" || q.Resumes != "":
			t.Errorf("question %s blocks %q, resumes %q", q.ID, q.Blocks, q.Resumes)
		case q.Answer == "":
			open++
			if q.AnsweredAt != nil || q.Applied != "" {
				t.Errorf("open question %s: %+v", q.ID, q)
			}
		case q.AnsweredAt == nil || q.Applied != "design" || q.AnsweredAt.Before(q.AskedAt):
			t.Errorf("answered question %s: %+v", q.ID, q)
		}
	}
	if len(it.Questions) != w.questions || holds != 1 || open != w.open {
		t.Errorf("%d questions, %d holds, %d open; want %d, 1, %d", len(it.Questions), holds,
			open, w.questions, w.open)
	}
	// A design mark never stands beside an open design question.
	if open > 0 && len(it.Marks) > 0 {
		t.Errorf("marks %+v with %d design questions open", it.Marks, open)
	}
}

// TestConvertRefuses: what the converter has not considered is refused with
// the file's name, not dropped.
func TestConvertRefuses(t *testing.T) {
	base := "feature: x\ntitle: T\npriority: 1\nbranch: feat/x\nsource: s\n" +
		"history:\n  - {at: 2026-11-16T17:02:25Z, by: human/jeff, event: queued}\n"
	for name, c := range map[string]struct{ body, want string }{
		"an unknown key":       {base + "lead: macos-vz\n", "field lead not found"},
		"another file's name":  {strings.Replace(base, "feature: x", "feature: y", 1), `its feature is "y"`},
		"no history":           {"feature: x\ntitle: T\nbranch: feat/x\n", "no history"},
		"no branch":            {strings.Replace(base, "branch: feat/x\n", "", 1), "no feature, title or branch"},
		"an unknown question":  {base + "questions:\n  - {id: q1, kind: note, status: open}\n", `kind "note"`},
		"an answered blocking": {base + "questions:\n  - {id: q1, kind: blocking, status: answered}\n", "that is answered"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "x.yaml")
			if err := os.WriteFile(path, []byte(c.body), 0o644); err != nil {
				t.Fatal(err)
			}
			err := run(dir, filepath.Join(dir, "out"), product, "main")
			if err == nil || !strings.Contains(err.Error(), c.want) ||
				!strings.Contains(err.Error(), "x.yaml") {
				t.Errorf("error %v, want one naming x.yaml with %q", err, c.want)
			}
		})
	}
	if err := run(t.TempDir(), t.TempDir(), product, "main"); err == nil {
		t.Error("an empty queue directory converted")
	}
}
