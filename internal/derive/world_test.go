package derive_test

// The harness the replays run on: a real git repository built in the test, a
// World that answers from it, and a scenario that does to an item what the
// wf commands do, checking after every event that the derivation is a pure
// function of the item and the World's answers.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/derive"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

const (
	product = "buildwarden/buildwarden"
	specs   = "buildwarden/buildwarden-specs"
)

// seed is the tree every test repository starts from on main.
var seed = []string{
	"README.md", "cmd/warden/main.go", "cmd/warden/config.go", "cmd/warden/setupslots.go",
	"cmd/relay/dhcp.go", "driver/hostutil.go", "driver/hyperv/hyperv.go",
	"driver/hyperv/winseed_windows.go", "driver/qemu/qemu.go", "driver/vz/vz.go",
	"relay/claim.go", "tools/relay-vm/init", "docs/book/src/guide/windows.md",
	"specs/claim/v1.md",
}

type gitRepo struct {
	t   *testing.T
	dir string
	n   int
}

func newRepo(t *testing.T) *gitRepo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	g := &gitRepo{t: t, dir: t.TempDir()}
	g.git("init", "-q", "-b", "main")
	g.write(seed...)
	g.git("add", "-A")
	g.git("commit", "-q", "-m", "seed")
	return g
}

// run runs git and returns its output and exit status.
func (g *gitRepo) run(args ...string) (string, int) {
	g.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = g.dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.Output()
	var exit *exec.ExitError
	switch {
	case errors.As(err, &exit):
		return strings.TrimSpace(string(out)), exit.ExitCode()
	case err != nil:
		g.t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(out)), 0
}

func (g *gitRepo) git(args ...string) string {
	g.t.Helper()
	out, code := g.run(args...)
	if code != 0 {
		g.t.Fatalf("git %v: exit %d: %s", args, code, out)
	}
	return out
}

// write gives each path new content.
func (g *gitRepo) write(paths ...string) {
	g.t.Helper()
	for _, p := range paths {
		g.n++
		full := filepath.Join(g.dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			g.t.Fatal(err)
		}
		if err := os.WriteFile(full, fmt.Appendf(nil, "%s %d\n", p, g.n), 0o644); err != nil {
			g.t.Fatal(err)
		}
	}
}

// commit changes the paths on the branch, creating it from main when it is
// new, and returns the commit.
func (g *gitRepo) commit(branch string, paths ...string) string {
	g.t.Helper()
	if g.head(branch) == "" {
		g.git("branch", branch, "main")
	}
	g.git("checkout", "-q", branch)
	g.write(paths...)
	g.git("add", "-A")
	g.git("commit", "-q", "-m", "change "+strings.Join(paths, " "))
	return g.head(branch)
}

// merge merges from into branch with a merge commit, as the build agent
// brings trunk in, and returns the commit.
func (g *gitRepo) merge(branch, from string) string {
	g.t.Helper()
	g.git("checkout", "-q", branch)
	g.git("merge", "-q", "--no-ff", "--no-edit", from)
	return g.head(branch)
}

func (g *gitRepo) head(branch string) string {
	out, code := g.run("rev-parse", "--verify", "--quiet", "refs/heads/"+branch)
	if code != 0 {
		return ""
	}
	return out
}

func lines(out string) []string {
	if out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}

// ownDelta is API.md's repo.OwnDelta: the paths the branch itself changed
// from one of its commits to another. base is the merge base of to and the
// trunk; from's tree stands when from already contains base, and otherwise
// trunk's changes are brought into it first with git merge-tree, so that
// what a merge of trunk brought is not counted.
func (g *gitRepo) ownDelta(trunk, from, to string) []string {
	g.t.Helper()
	base := g.git("merge-base", to, "refs/heads/"+trunk)
	tree := from
	if _, code := g.run("merge-base", "--is-ancestor", base, from); code != 0 {
		out, code := g.run("merge-tree", "--write-tree", from, base)
		if code > 1 {
			g.t.Fatalf("git merge-tree %s %s: exit %d: %s", from, base, code, out)
		}
		tree = lines(out)[0] // exit 1 is a conflict: the tree is still the first line
	}
	return lines(g.git("diff", "--name-only", "--no-renames", tree, to))
}

// world answers derive's questions from test repositories and from what the
// test says GitHub, the profile and config.yaml hold.
type world struct {
	t     *testing.T
	repos map[string]*gitRepo
	// unaffected is each repository's native.unaffected: host → entries. A
	// host with no entry is unmapped.
	unaffected map[string]map[string][]string
	// prs is each repository's pull request. One with no Head follows the
	// branch, as GitHub does once it has caught up.
	prs map[string]*derive.PR
	// loop names the "<repository>@<trunk>" the loop merges; Jeff, the rest.
	loop map[string]bool
}

func newWorld(t *testing.T, repositories ...string) *world {
	w := &world{t: t, repos: map[string]*gitRepo{}, prs: map[string]*derive.PR{},
		unaffected: map[string]map[string][]string{}, loop: map[string]bool{}}
	for _, r := range repositories {
		w.repos[r] = newRepo(t)
	}
	return w
}

func (w *world) Head(k item.Work) (string, error) {
	return w.repos[k.Repository].head(k.Branch), nil
}

func (w *world) OwnDelta(k item.Work, from, to string) ([]string, error) {
	return w.repos[k.Repository].ownDelta(k.Trunk, from, to), nil
}

// under is profile.Match for one path: "dir/" matches everything under it,
// any other entry that file.
func under(path string, entries []string) bool {
	for _, e := range entries {
		if path == e || (strings.HasSuffix(e, "/") && strings.HasPrefix(path, e)) {
			return true
		}
	}
	return false
}

func (w *world) Reaches(k item.Work, host string, paths []string) ([]string, bool, error) {
	entries, mapped := w.unaffected[k.Repository][host]
	if !mapped {
		return paths, false, nil
	}
	var reached []string
	for _, p := range paths {
		if !under(p, entries) {
			reached = append(reached, p)
		}
	}
	return reached, true, nil
}

func (w *world) PR(k item.Work) (derive.PR, error) {
	if k.PR == 0 {
		return derive.PR{}, nil
	}
	pr := *w.prs[k.Repository]
	if pr.Head == "" {
		pr.Head = w.repos[k.Repository].head(k.Branch)
	}
	return pr, nil
}

func (w *world) MergeBy(k item.Work) (string, error) {
	if w.loop[k.Repository+"@"+k.Trunk] {
		return derive.Cloud, nil
	}
	return derive.Jeff, nil
}

// InFlight: the replayed items are alone in their queue.
func (w *world) InFlight(string) bool { return false }

// answer is one recorded answer of a World.
type answer struct {
	paths  []string
	text   string
	mapped bool
	pr     derive.PR
}

// recording is a World that records the answers of another, or, with no
// other, answers only from its record: a question it was never asked fails
// the test. A derivation that gives the same view from the record alone has
// used nothing but the item and the answers.
type recording struct {
	t       *testing.T
	live    derive.World
	answers map[string]answer
}

func (r *recording) ask(key string, live func() answer) answer {
	if r.live != nil {
		r.answers[key] = live()
	}
	a, ok := r.answers[key]
	if !ok {
		r.t.Errorf("the second derivation asked what the first did not: %s", key)
	}
	return a
}

func (r *recording) Head(k item.Work) (string, error) {
	return r.ask(fmt.Sprint("Head ", k), func() answer {
		s, _ := r.live.Head(k)
		return answer{text: s}
	}).text, nil
}

func (r *recording) OwnDelta(k item.Work, from, to string) ([]string, error) {
	return r.ask(fmt.Sprint("OwnDelta ", k, from, " ", to), func() answer {
		p, _ := r.live.OwnDelta(k, from, to)
		return answer{paths: p}
	}).paths, nil
}

func (r *recording) Reaches(k item.Work, host string, paths []string) ([]string, bool, error) {
	a := r.ask(fmt.Sprint("Reaches ", k, host, paths), func() answer {
		p, mapped, _ := r.live.Reaches(k, host, paths)
		return answer{paths: p, mapped: mapped}
	})
	return a.paths, a.mapped, nil
}

func (r *recording) PR(k item.Work) (derive.PR, error) {
	return r.ask(fmt.Sprint("PR ", k), func() answer {
		pr, _ := r.live.PR(k)
		return answer{pr: pr}
	}).pr, nil
}

func (r *recording) MergeBy(k item.Work) (string, error) {
	return r.ask(fmt.Sprint("MergeBy ", k), func() answer {
		s, _ := r.live.MergeBy(k)
		return answer{text: s}
	}).text, nil
}

func (r *recording) InFlight(name string) bool {
	return r.ask("InFlight "+name, func() answer {
		return answer{mapped: r.live.InFlight(name)}
	}).mapped
}

// derivePure derives the item's view and checks the property the design
// rests on: the item is not changed, and the view is the same when derived
// again from the item's own text and the recorded answers alone.
func derivePure(t *testing.T, it *item.Item, w derive.World) *derive.View {
	t.Helper()
	before, err := it.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	rec := &recording{t: t, live: w, answers: map[string]answer{}}
	v, err := derive.Derive(it, rec)
	if err != nil {
		t.Fatal(err)
	}
	if after, _ := it.Bytes(); string(after) != string(before) {
		t.Fatalf("Derive changed the item:\n%s\n%s", before, after)
	}
	reread, err := item.Parse(it.Name, before)
	if err != nil {
		t.Fatal(err)
	}
	again, err := derive.Derive(reread, &recording{t: t, answers: rec.answers})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(v, again) {
		t.Fatalf("the same item and answers gave two views:\n%+v\n%+v", v, again)
	}
	return v
}

// owedLine writes the owed steps as one line: each step's name, ":full" or
// ":delta" for a review, and "!<what>" when it is blocked.
func owedLine(v *derive.View) string {
	var parts []string
	for _, s := range v.Owed {
		p := s.Name
		if s.Name == item.Review {
			p += map[bool]string{true: ":full", false: ":delta"}[s.From == nil]
		}
		if s.Blocked != "" {
			p += "!" + s.Blocked
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, " ")
}

// failedInARow is limits.failed_in_a_row's default.
const failedInARow = 3

// scenario is one item's replay. Its methods do what the wf command of the
// same name does to the item file; each fails the test when wf would refuse.
type scenario struct {
	t   *testing.T
	it  *item.Item
	w   *world
	now time.Time
	pr  int
}

func newScenario(t *testing.T, w *world, kind string, hosts []string, repositories ...string,
) *scenario {
	it := &item.Item{Name: "an-item", Title: "A title", Kind: kind, Priority: 10,
		Brief: fullBrief(), Hosts: hosts}
	for _, r := range repositories {
		it.Work = append(it.Work, item.Work{Repository: r, Trunk: "main",
			Branch: "feat/" + it.Name})
	}
	return &scenario{t: t, it: it, w: w, pr: 130,
		now: time.Date(2026, 11, 8, 9, 0, 0, 0, time.UTC)}
}

// fullBrief is a brief with all five parts, as a scope sitting leaves it.
func fullBrief() item.Brief {
	return item.Brief{Problem: "a problem", UseCases: []string{"a use"},
		OutOfScope: []string{"the rest"}, Approach: "the simple one",
		Alternatives: []string{"the clever one: too much"}}
}

func (s *scenario) tick() time.Time {
	s.now = s.now.Add(time.Hour)
	return s.now
}

func (s *scenario) view() *derive.View {
	s.t.Helper()
	if errs := s.it.Validate(); len(errs) != 0 {
		s.t.Fatalf("the replay made an item wf would refuse: %v", errs)
	}
	return derivePure(s.t, s.it, s.w)
}

// expect checks the state and the owed steps.
func (s *scenario) expect(state derive.State, owed string) *derive.View {
	s.t.Helper()
	v := s.view()
	if v.State != state || owedLine(v) != owed {
		s.t.Fatalf("want %s, owed [%s]\n got %s, owed [%s]\n missing %q\n jeff %q", state, owed,
			v.State, owedLine(v), v.Missing, jeffs(v))
	}
	return v
}

// commit changes paths on the item's branch in the product repository.
func (s *scenario) commit(paths ...string) string {
	s.t.Helper()
	return s.w.repos[product].commit(s.it.Work[len(s.it.Work)-1].Branch, paths...)
}

// claim is wf claim: a lease, which starts the item.
func (s *scenario) claim(step, by string) {
	s.it.Leases = append(s.it.Leases, item.Lease{Step: step, By: by,
		Until: s.tick().Add(2 * time.Hour)})
}

// holds reports whether the worker claimed the step and has not released it.
func (s *scenario) holds(step, by string) bool {
	return slices.ContainsFunc(s.it.Leases, func(l item.Lease) bool {
		return l.Step == step && l.By == by && l.Released == nil
	})
}

// giveBack is wf claim and wf release: the worker took the step and gave it
// back without a mark.
func (s *scenario) giveBack(step, by, why string) {
	s.t.Helper()
	s.owes(step, by)
	released := s.tick()
	s.it.Leases = append(s.it.Leases, item.Lease{Step: step, By: by,
		Until: released.Add(time.Hour), Released: &released, Why: why})
}

// mark is wf mark, and wf merge for the merge step. The step must be one the
// derivation owes and lets start: a replay that marked anything else would
// not be a replay of this loop. It records the heads, and does wf mark's
// other writing: a passed design review sets every trigger reviewed, a
// passed build records a pull request for each entry that has none, and the
// third fail in a row asks Jeff (rule 5).
func (s *scenario) mark(step, result, by string) {
	s.t.Helper()
	s.record(step, result, by, s.owes(step, by))
}

// fail is a fail mark with its note.
func (s *scenario) fail(step, by, note string) {
	s.t.Helper()
	s.mark(step, item.Fail, by)
	s.it.Marks[len(s.it.Marks)-1].Note = note
}

// reviewFails is a review that finds something to fix: wf find, then wf mark
// review fail. The finding is filed while the reviewer holds the step, and
// from then on build is owed and review is not, so the mark is checked
// against what was owed when the review began. It returns the finding's id.
func (s *scenario) reviewFails(where, text string) string {
	s.t.Helper()
	v := s.owes(item.Review, reviewer)
	id := s.find(item.Fix, where, text, reviewer)
	s.record(item.Review, item.Fail, reviewer, v)
	return id
}

// owes fails the test unless the step is owed to the worker's kind, or
// leased to the worker as wf mark requires, and can start, and returns the
// view it was owed in. A host that claimed the build its fail reopened and
// pushed its fix still holds it, though the build is the cloud's by then.
func (s *scenario) owes(step, by string) *derive.View {
	s.t.Helper()
	v := s.view()
	i := slices.IndexFunc(v.Owed, func(o derive.Step) bool { return o.Name == step })
	switch {
	case i < 0:
		s.t.Fatalf("%s is marked, and is not owed: owed [%s], %s", step, owedLine(v), v.State)
	case v.Owed[i].Blocked != "":
		s.t.Fatalf("%s is marked while it waits for %s", step, v.Owed[i].Blocked)
	case v.Owed[i].Who != item.Kind(by) && !s.holds(step, by):
		s.t.Fatalf("%s is marked by %s, and is owed to %s", step, by, v.Owed[i].Who)
	}
	return v
}

func (s *scenario) record(step, result, by string, v *derive.View) {
	when := s.tick()
	m := item.Mark{Step: step, Result: result, By: by, When: when}
	if step != item.Design && step != item.DesignReview {
		m.At = v.Heads
	}
	s.it.AddMark(m)
	switch {
	case step == item.DesignReview && result == item.Pass:
		for i := range s.it.Triggers {
			if s.it.Triggers[i].ReviewedAt == nil {
				s.it.Triggers[i].ReviewedAt = &when
			}
		}
	case step == item.Build && result == item.Pass:
		for i := range s.it.Work {
			if s.it.Work[i].PR == 0 {
				s.pr++
				s.it.Work[i].PR = s.pr
				s.w.prs[s.it.Work[i].Repository] = &derive.PR{Draft: true, CI: derive.Green,
					Mergeable: true}
			}
		}
	case result == item.Fail && s.it.FailsInARow(step) >= failedInARow:
		s.it.Ask(item.Question{Blocks: item.All, By: "wf", AskedAt: when,
			Text: fmt.Sprintf("%s failed %d times in a row: what now?", step, failedInARow)})
	}
}

// ask is wf ask.
func (s *scenario) ask(blocks, text, by string) string {
	return s.it.Ask(item.Question{Blocks: blocks, Text: text, By: by, AskedAt: s.tick()})
}

// answer is wf answer, which is Jeff's.
func (s *scenario) answer(id, text string) {
	s.t.Helper()
	q, err := s.it.Question(id)
	if err != nil {
		s.t.Fatal(err)
	}
	when := s.tick()
	q.Answer, q.AnsweredAt = text, &when
}

// apply is wf apply: at is a commit of the branch, or "design".
func (s *scenario) apply(id, at string) {
	s.t.Helper()
	q, err := s.it.Question(id)
	if err != nil {
		s.t.Fatal(err)
	}
	q.Applied = at
}

// find is wf find, at the current heads.
func (s *scenario) find(class, where, text, by string) string {
	s.t.Helper()
	return s.it.AddFinding(item.Finding{Class: class, Rule: "FLOW-07", Where: where, Text: text,
		By: by, FoundAt: s.view().Heads})
}

// closeFinding is wf close-finding.
func (s *scenario) closeFinding(id, how, by string) {
	s.t.Helper()
	f, err := s.it.Finding(id)
	if err != nil {
		s.t.Fatal(err)
	}
	f.Closed, f.ClosedBy, f.ClosedAt = how, by, s.view().Heads
}

// trigger is what wf mark's -trigger records.
func (s *scenario) trigger(kind, why, by string) {
	s.it.Triggers = append(s.it.Triggers, item.Trigger{Kind: kind, Why: why, By: by,
		RaisedAt: s.tick()})
}

// jeffs is the lines of Jeff's list, whatever their group.
func jeffs(v *derive.View) []string {
	var lines []string
	for _, n := range v.Jeff {
		lines = append(lines, n.Text)
	}
	return lines
}

// has fails unless some line contains want.
func has(t *testing.T, what string, list []string, want string) {
	t.Helper()
	if !slices.ContainsFunc(list, func(l string) bool { return strings.Contains(l, want) }) {
		t.Errorf("%s has no line with %q: %q", what, want, list)
	}
}
