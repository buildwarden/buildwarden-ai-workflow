// Package derive computes what an item is owed next, and its state, from
// its file and what the repositories and GitHub say now (DESIGN.md,
// "Derivation", rules 1 to 4). Derive is a pure function of the item and the
// World's answers: it keeps nothing, changes nothing and reads no clock.
package derive

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

// World answers every git, GitHub, profile and config question Derive
// asks. Tests fake it.
type World interface {
	// Head is the branch's head on the remote; "" when absent.
	Head(w item.Work) (string, error)
	// OwnDelta is the paths the branch itself changed from one of its
	// commits to another: trunk's changes arriving by a merge are not in it.
	OwnDelta(w item.Work, from, to string) ([]string, error)
	// Reaches is the paths among paths that can reach host, which is every
	// one not under the repository's native.unaffected.<host>. mapped is
	// false when the profile has no entry for the host.
	Reaches(w item.Work, host string, paths []string) ([]string, bool, error)
	// PR is the entry's pull request; the zero PR when w.PR == 0.
	PR(w item.Work) (PR, error)
	// MergeBy is who merges into the entry's trunk: "jeff", "cloud" or
	// "machine:<machine>".
	MergeBy(w item.Work) (string, error)
	// InFlight reports whether the item of that name is open and past
	// Jeff's scoping: work that an idea which blocks it holds up.
	InFlight(name string) bool
}

// PR is a pull request as GitHub reports it. CI is green, red or pending.
// Behind is GitHub reporting it behind or conflicting with its trunk, which
// a merge of the trunk into the branch ends.
type PR struct {
	Head        string
	MergeCommit string
	CI          string
	Draft       bool
	Merged      bool
	Mergeable   bool
	Behind      bool
}

// The values of PR.CI.
const (
	Green   = "green"
	Red     = "red"
	Pending = "pending"
)

// The values of Step.Who other than "host:<host>".
const (
	Cloud = "cloud"
	Jeff  = item.Jeff
)

// Step is one owed step. Who is "jeff", "cloud", "host:<host>" or, for a
// merge, "machine:<machine>". From is
// set for review only: the commits a delta pass starts from, nil for a
// full pass. Blocked is what the step waits for, a question's id or
// "design-review"; a step with none can start. wf's views also name there
// the item a whole item waits for (Waiting).
type Step struct {
	Name    string
	Who     string
	Why     string
	From    item.Heads
	Blocked string
}

// State is an item's derived state.
type State string

// The states, in the order rule 4 tries them.
const (
	Merged    State = "merged"
	Idea      State = "idea"
	Held      State = "held"
	Queued    State = "queued"
	PRReady   State = "pr-ready"
	Working   State = "working"
	NeedsHost State = "needs-host"
	NeedsJeff State = "needs-jeff"
)

// Need is one thing that is Jeff's, in the group of a sitting's agenda it
// belongs to (LOOP.md, "A sitting's agenda").
type Need struct {
	Group int
	Text  string
}

// The agenda's groups, in its order: the first three are what Jeff must do.
const (
	Finish   = iota + 1 // only he can finish work in flight: a merge
	FollowUp            // work past scoping needs a round with him
	Urgent              // an idea to scope now, to unblock work
	Saved               // as he chooses: an idea or a held item to scope
)

// View is everything derived about one item.
type View struct {
	State State
	// Heads is each repository's branch head; a repository whose branch is
	// not on the remote has none.
	Heads item.Heads
	// Owed is rule 2's steps in lane order, blocked ones included.
	Owed []Step
	// Passes is rule 1 for each step that has a mark.
	Passes map[string]bool
	// Ready is rule 3; Missing is each thing lacking, one line each.
	Ready   bool
	Missing []string
	// MergeWaits is the merge an item that lacks nothing but pending CI
	// waits for, Blocked naming the pull requests; nil otherwise. It is owed
	// to no one, so wf next tells its merger to look again (Next).
	MergeWaits *Step
	// Jeff is each thing that is Jeff's; Notes, each default taken.
	Jeff  []Need
	Notes []string
}

// entry is one work entry with what the World says of it. A settled entry's
// pull request has merged: nothing of it changes again, so no mark is stale
// on its account and its head is the pull request's.
type entry struct {
	work    item.Work
	head    string
	pr      PR
	settled bool
}

// deriving is one call of Derive.
type deriving struct {
	it      *item.Item
	w       World
	entries []entry
	deltas  map[string][]string // repository, from → own delta to the head
	why     map[string]string   // step → why it does not pass
	// fails: step → its latest mark is a fail that stands, with no build pass
	// after it.
	fails map[string]bool
	view  *View
}

// Derive computes the item's view. An error is the World's; the rules
// themselves refuse nothing, and report what they cannot place.
func Derive(it *item.Item, w World) (*View, error) {
	d := &deriving{it: it, w: w, deltas: map[string][]string{},
		why: map[string]string{}, fails: map[string]bool{},
		view: &View{Heads: item.Heads{}, Passes: map[string]bool{}}}
	if m := it.Last(item.Merge); m != nil && m.Result == item.Pass {
		d.view.State = Merged
		return d.view, nil
	}
	if err := d.read(); err != nil {
		return nil, fmt.Errorf("item %s: %w", it.Name, err)
	}
	if d.idea() {
		return d.view, nil
	}
	if err := d.judge(); err != nil {
		return nil, fmt.Errorf("item %s: %w", it.Name, err)
	}
	d.jeffs()
	owed, err := d.owed()
	if err != nil {
		return nil, fmt.Errorf("item %s: %w", it.Name, err)
	}
	d.view.Owed = owed
	d.state()
	return d.view, nil
}

// idea is rule 2.2: it reports whether the item awaits Jeff's scoping, having
// no brief and being no fix for a red trunk, or one that wf mark found over
// its limit. That was recorded once, on the item: nothing here measures a
// branch. Nothing is owed on an idea. It is Jeff's: urgent when it is such a
// fix or blocks an item in flight, otherwise saved for when he chooses, as
// one that blocks another idea is: no work waits on it yet. An item whose
// every pull request has merged is past scoping, whatever it lacks.
func (d *deriving) idea() bool {
	switch it := d.it; {
	case !it.Unscoped() || d.allSettled():
		return false
	case it.RedMain != nil:
		d.need(Urgent, "a fix for a red trunk, over its limit, to scope: "+it.RedMain.Over)
	case d.w.InFlight(it.Blocks):
		d.need(Urgent, "an idea that blocks "+it.Blocks+", to scope: "+oneLine(it.Title))
	case it.Blocks != "":
		d.need(Saved, "an idea to scope, which blocks "+it.Blocks+", itself not in "+
			"flight: "+oneLine(it.Title))
	default:
		d.need(Saved, "an idea to scope: "+oneLine(it.Title))
	}
	d.view.State = Idea
	return true
}

func (d *deriving) need(group int, text string) {
	d.view.Jeff = append(d.view.Jeff, Need{group, text})
}

// read asks the World for each entry's head and pull request, and for each
// host whether the entry's repository maps it.
func (d *deriving) read() error {
	for _, w := range d.it.Work {
		e := entry{work: w}
		var err error
		if e.head, err = d.w.Head(w); err != nil {
			return err
		}
		if e.pr, err = d.w.PR(w); err != nil {
			return err
		}
		if e.settled = w.PR != 0 && e.pr.Merged; e.settled && e.pr.Head != "" {
			e.head = e.pr.Head
		}
		if e.head != "" {
			d.view.Heads[w.Repository] = e.head
		}
		d.entries = append(d.entries, e)
		if e.settled {
			continue
		}
		for _, host := range d.it.Hosts {
			_, mapped, err := d.w.Reaches(w, host, nil)
			if err != nil {
				return err
			}
			if !mapped {
				d.note("%s: %s lists no native.unaffected.%s, so every change of "+
					"its branch re-runs the host", item.ValidateStep(host),
					w.Repository, host)
			}
		}
	}
	return nil
}

func (d *deriving) note(format string, args ...any) {
	d.view.Notes = append(d.view.Notes, fmt.Sprintf(format, args...))
}

// delta is the entry's own delta from a commit to its head.
func (d *deriving) delta(e entry, from string) ([]string, error) {
	if from == e.head {
		return nil, nil
	}
	key := e.work.Repository + "\x00" + from
	if paths, ok := d.deltas[key]; ok {
		return paths, nil
	}
	paths, err := d.w.OwnDelta(e.work, from, e.head)
	if err != nil {
		return nil, err
	}
	d.deltas[key] = paths
	return paths, nil
}

// stale is rule 1 for one mark: why it no longer stands, "" when it does.
func (d *deriving) stale(m *item.Mark) (string, error) {
	if m.Step == item.Design || m.Step == item.DesignReview {
		return "", nil
	}
	host, isHost := item.HostOf(m.Step)
	for _, e := range d.entries {
		repository := e.work.Repository
		from := m.At[repository]
		switch {
		case e.settled:
			continue
		case e.head == "":
			return fmt.Sprintf("%s has no branch %s on the remote", repository,
				e.work.Branch), nil
		case from == "":
			return "its mark names no commit of " + repository, nil
		}
		paths, err := d.delta(e, from)
		if err != nil {
			return "", err
		}
		if isHost && m.Result == item.Pass && len(paths) > 0 {
			reached, mapped, err := d.w.Reaches(e.work, host, paths)
			if err != nil {
				return "", err
			}
			if mapped { // with no mapping every change reaches the host
				paths = reached
			}
		}
		if len(paths) > 0 {
			return fmt.Sprintf("%s changed %s since %s", e.work.Branch, some(paths),
				short(from)), nil
		}
	}
	return "", nil
}

// after is the marks made after m.
func (d *deriving) after(m *item.Mark) []item.Mark {
	for i := range d.it.Marks {
		if &d.it.Marks[i] == m {
			return d.it.Marks[i+1:]
		}
	}
	return nil
}

// passed reports whether one of the marks is a pass of one of the steps.
func passed(marks []item.Mark, steps ...string) bool {
	return slices.ContainsFunc(marks, func(m item.Mark) bool {
		return m.Result == item.Pass && slices.Contains(steps, m.Step)
	})
}

// redesigned is why a build mark does not stand on a branch that is as it
// was: build follows the design, so a design mark or a design review Jeff
// failed, made after it, reopens it.
func (d *deriving) redesigned(build *item.Mark) string {
	for _, m := range d.after(build) {
		switch {
		case m.Step == item.Design:
			return "the design was marked again since"
		case m.Step == item.DesignReview && m.Result == item.Fail:
			return "Jeff failed the design review since: " + oneLine(m.Note)
		}
	}
	return ""
}

// judge is rule 1 for every step that has a mark: Passes, and why not.
func (d *deriving) judge() error {
	steps := []string{item.Design, item.DesignReview, item.Build, item.Review}
	for _, host := range d.it.Hosts {
		steps = append(steps, item.ValidateStep(host))
	}
	for _, step := range steps {
		m := d.it.Last(step)
		if m == nil {
			d.why[step] = "it has no mark"
			continue
		}
		stale, err := d.stale(m)
		if err != nil {
			return err
		}
		if step == item.Build && stale == "" {
			stale = d.redesigned(m)
		}
		switch {
		case m.Result == item.Pass && stale == "":
			d.view.Passes[step] = true
			continue
		case m.Result == item.Pass:
			d.why[step] = "its pass is stale: " + stale
		case stale == "" && passed(d.after(m), item.Build):
			d.why[step] = "it failed at the head, and build passed again since"
		case stale == "":
			d.why[step] = "it failed at the head"
			d.fails[step] = true
		default:
			d.why[step] = "it failed, and " + stale
		}
		d.view.Passes[step] = false
	}
	return nil
}

// name is the entry's pull request, as <repository>#<number>.
func (e entry) name() string { return fmt.Sprintf("%s#%d", e.work.Repository, e.work.PR) }

// ci is the entry's CI at its head: "" with no pull request, pending while
// the pull request has not caught up with the branch.
func (e entry) ci() string {
	switch {
	case e.work.PR == 0:
		return ""
	case e.pr.Head != e.head:
		return Pending
	}
	return e.pr.CI
}

// behind reports whether GitHub reports the entry's pull request, at the
// branch head, behind or conflicting with its trunk. One that has not caught
// up with the branch is not judged: the branch may hold the trunk already.
func (e entry) behind() bool {
	return !e.settled && e.work.PR != 0 && e.pr.Head == e.head && e.pr.Behind
}

// behindLine is the line that names an entry behind its trunk.
func (e entry) behindLine() string {
	return e.name() + " is behind or conflicts with its trunk: merge the trunk in"
}

func (d *deriving) unreviewed() []item.Trigger {
	var out []item.Trigger
	for _, tr := range d.it.Triggers {
		if tr.ReviewedAt == nil {
			out = append(out, tr)
		}
	}
	return out
}

// unapplied are the questions Jeff answered whose answer nothing has folded
// in yet. The answer to a question that blocked all (a hold, three fails, a
// stall) has nothing to fold in: the next worker reads it in the item.
func (d *deriving) unapplied() []string {
	var ids []string
	for i := range d.it.Questions {
		if q := &d.it.Questions[i]; q.Unapplied() {
			ids = append(ids, q.ID)
		}
	}
	return ids
}

// blocker is the open question that blocks the step, "" when none does.
func (d *deriving) blocker(step string) string {
	for i := range d.it.Questions {
		if q := &d.it.Questions[i]; q.Open() && q.Blocks == step {
			return q.ID
		}
	}
	return ""
}

// designOwed is rule 2.3.
func (d *deriving) designOwed() (why string, owed bool) {
	if d.it.Kind != item.Scoped {
		return "", false
	}
	switch m := d.it.Last(item.Design, item.DesignReview); {
	case m == nil:
		return "a scoped item starts with its design", true
	case m.Result == item.Fail:
		return m.Step + " failed: " + oneLine(m.Note), true
	}
	return "", false
}

// sentBack reports whether Jeff's latest design review is a fail that the
// work has not answered yet with a design or a build: he reviews again what
// comes back, not what he failed.
func (d *deriving) sentBack() bool {
	m := d.it.Last(item.DesignReview)
	return m != nil && m.Result == item.Fail &&
		!passed(d.after(m), item.Design, item.Build)
}

// buildWhy is rule 2.4: each reason build is owed.
func (d *deriving) buildWhy() []string {
	var why []string
	if !d.view.Passes[item.Build] {
		why = append(why, d.why[item.Build])
	}
	for i := range d.it.Findings {
		if f := &d.it.Findings[i]; f.Blocking() {
			why = append(why, f.ID+" is an open fix finding")
		}
	}
	for _, host := range d.it.Hosts {
		if step := item.ValidateStep(host); d.fails[step] {
			why = append(why, step+" failed at the head")
		}
	}
	for _, e := range d.entries {
		if !e.settled && e.ci() == Red {
			why = append(why, "CI is red on "+e.name())
		}
		if e.behind() {
			why = append(why, e.behindLine())
		}
	}
	for _, id := range d.unapplied() {
		why = append(why, "the answer to "+id+" is not applied")
	}
	return why
}

// builder is who the owed build is offered to, given how many reasons it is
// owed for (rule 2.4). It is the host whose validate fail at the heads is
// every reason, the one that failed last when two did: the machine's session
// has the hands-on data to fix it in place. It is the cloud for any other
// reason, and once a worker of that host gave the build back after the fail.
func (d *deriving) builder(reasons int) string {
	var last *item.Mark
	fails := 0
	for _, host := range d.it.Hosts {
		step := item.ValidateStep(host)
		if !d.fails[step] {
			continue
		}
		fails++
		if m := d.it.Last(step); last == nil || m.When.After(last.When) {
			last = m
		}
	}
	if fails == 0 || fails != reasons {
		return Cloud
	}
	host, _ := item.HostOf(last.Step)
	for _, l := range d.it.Leases {
		if l.Step == item.Build && l.Released != nil && item.Kind(l.By) == "host:"+host &&
			!l.Released.Before(last.When) {
			return Cloud
		}
	}
	return "host:" + host
}

// allSettled reports whether every entry's pull request has merged.
func (d *deriving) allSettled() bool {
	for _, e := range d.entries {
		if !e.settled {
			return false
		}
	}
	return len(d.entries) > 0
}

// owed is rule 2. It also sets Ready and Missing (rule 3).
func (d *deriving) owed() ([]Step, error) {
	if d.allSettled() {
		return []Step{{Name: item.Merge, Who: Cloud, Why: "every pull request has " +
			"merged: wf merge records the merge and closes the item"}}, nil
	}
	d.view.Missing = d.missing()
	d.view.Ready = len(d.view.Missing) == 0
	if d.blocker(item.All) != "" {
		return nil, nil
	}
	if why, owed := d.designOwed(); owed {
		who := Cloud
		if part := d.it.Brief.Lacks(); part != "" {
			who, why = Jeff, why+"; the brief has no "+part+", and only a sitting "+
				"with Jeff writes the brief"
		}
		return []Step{d.step(item.Design, who, why)}, nil
	}
	var steps []Step
	waits := ""
	if trs := d.unreviewed(); len(trs) > 0 && !d.sentBack() {
		waits = item.DesignReview
		steps = append(steps, d.step(item.DesignReview, Jeff, triggerLine(trs)))
	}
	if why := d.buildWhy(); len(why) > 0 {
		build := d.step(item.Build, d.builder(len(why)), strings.Join(why, "; "))
		if build.Blocked == "" {
			build.Blocked = waits
		}
		return append(steps, build), nil
	}
	for _, host := range d.it.Hosts {
		if step := item.ValidateStep(host); !d.view.Passes[step] {
			steps = append(steps, d.step(step, "host:"+host, d.why[step]))
		}
	}
	if !d.view.Passes[item.Review] {
		steps = append(steps, d.review())
	}
	if !d.view.Ready {
		w, err := d.mergeWaits()
		d.view.MergeWaits = w
		return steps, err
	}
	last, err := d.publishOrMerge()
	if err != nil {
		return nil, err
	}
	return append(steps, last), nil
}

func (d *deriving) step(name, who, why string) Step {
	return Step{Name: name, Who: who, Why: why, Blocked: d.blocker(name)}
}

// review is the owed review: a full pass when the item has no review mark,
// afterwards the delta from the last review's commits.
func (d *deriving) review() Step {
	s := d.step(item.Review, Cloud, "a full pass: "+d.why[item.Review])
	if m := d.it.Last(item.Review); m != nil {
		s.From = maps.Clone(m.At)
		s.Why = "a delta pass, with full judgment: " + d.why[item.Review]
	}
	return s
}

// publishOrMerge is rule 2.6, for an item that is PR ready.
func (d *deriving) publishOrMerge() (Step, error) {
	for _, e := range d.entries {
		if !e.settled && e.pr.Draft {
			return d.step(item.Publish, Cloud, e.name()+" is a draft: set its "+
				"description from the note and make it ready"), nil
		}
	}
	next, err := d.nextToMerge()
	if err != nil {
		return Step{}, err
	}
	who, err := d.w.MergeBy(next.work)
	if err != nil {
		return Step{}, err
	}
	s := d.step(item.Merge, who, next.name()+" into "+next.work.Trunk)
	if s.Blocked == "" && who != Jeff && !next.pr.Mergeable {
		// wf merge would refuse it: no worker claims and releases it in vain.
		s.Blocked = "GitHub to report " + next.name() + " mergeable"
	}
	return s, nil
}

// mergeWaits is the merge of an item that lacks only CI that is pending,
// one line of Missing for each such entry; nil for any other item.
func (d *deriving) mergeWaits() (*Step, error) {
	var pending []string
	for _, e := range d.entries {
		if !e.settled && e.work.PR != 0 && e.ci() == Pending {
			pending = append(pending, e.name())
		}
	}
	if len(pending) == 0 || len(pending) != len(d.view.Missing) {
		return nil, nil
	}
	next, err := d.nextToMerge()
	if err != nil {
		return nil, err
	}
	who, err := d.w.MergeBy(next.work)
	if err != nil {
		return nil, err
	}
	return &Step{Name: item.Merge, Who: who, Why: next.name() + " into " + next.work.Trunk,
		Blocked: "CI on " + strings.Join(pending, ", ")}, nil
}

// nextToMerge is the first entry not merged whose after entries all are.
func (d *deriving) nextToMerge() (entry, error) {
	settled := map[string]bool{}
	for _, e := range d.entries {
		settled[e.work.Repository] = e.settled
	}
	for _, e := range d.entries {
		waits := func(r string) bool { return !settled[r] }
		if !e.settled && !slices.ContainsFunc(e.work.After, waits) {
			return e, nil
		}
	}
	return entry{}, fmt.Errorf("its work entries' after: lines form a circle, so none " +
		"can merge first: remove one")
}

// missing is rule 3: each thing the item lacks to be PR ready.
func (d *deriving) missing() []string {
	var out []string
	if why, owed := d.designOwed(); owed {
		out = append(out, "design is owed: "+why)
	}
	steps := []string{item.Build}
	for _, host := range d.it.Hosts {
		steps = append(steps, item.ValidateStep(host))
	}
	for _, step := range append(steps, item.Review) {
		if !d.view.Passes[step] {
			out = append(out, step+" does not pass: "+d.why[step])
		}
	}
	for i := range d.it.Findings {
		if f := &d.it.Findings[i]; f.Blocking() {
			out = append(out, f.ID+" is an open fix finding")
		}
	}
	for i := range d.it.Questions {
		if q := &d.it.Questions[i]; q.Open() {
			out = append(out, q.ID+" is open")
		}
	}
	for _, id := range d.unapplied() {
		out = append(out, "the answer to "+id+" is not applied")
	}
	for _, tr := range d.unreviewed() {
		out = append(out, "the "+tr.Kind+" trigger is not reviewed")
	}
	for _, e := range d.entries {
		if line := e.lacks(); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// lacks is what the entry's pull request lacks for rule 3, "" when nothing.
func (e entry) lacks() string {
	switch {
	case e.settled:
		return ""
	case e.work.PR == 0:
		return e.work.Repository + " has no pull request"
	case e.pr.Head != e.head:
		return fmt.Sprintf("%s is at %s and its branch at %s", e.name(), short(e.pr.Head),
			short(e.head))
	case e.behind():
		return e.behindLine()
	case e.pr.CI != Green:
		return fmt.Sprintf("CI is %s on %s", e.pr.CI, e.name())
	}
	return ""
}

// jeffs lists each thing that is Jeff's, whatever the item's state: every
// open question (a hold is his to end when he chooses), and beside it (state
// adds them) the review and the merges that are owed to him.
func (d *deriving) jeffs() {
	for i := range d.it.Questions {
		q := &d.it.Questions[i]
		if !q.Open() {
			continue
		}
		group, what := FollowUp, "blocks "+q.Blocks
		if q.Resumes != "" {
			group, what = Saved, "a hold, resumes "+q.Resumes
		}
		d.need(group, fmt.Sprintf("%s (%s): %s", q.ID, what, oneLine(q.Text)))
	}
}

// state is rule 4. It completes Jeff's list from the owed steps.
func (d *deriving) state() {
	v := d.view
	can := func(who func(string) bool) bool {
		return slices.ContainsFunc(v.Owed, func(s Step) bool {
			return s.Blocked == "" && who(s.Who)
		})
	}
	for _, s := range v.Owed {
		switch {
		case s.Who != Jeff || s.Blocked != "":
		case s.Name == item.Merge:
			d.need(Finish, s.Name+": "+s.Why)
		default:
			d.need(FollowUp, s.Name+": "+s.Why)
		}
	}
	pending := slices.ContainsFunc(d.entries, func(e entry) bool {
		return !e.settled && e.ci() == Pending
	})
	switch {
	case d.it.Hold() != nil:
		v.State = Held
	case !d.it.Started():
		v.State = Queued
	case v.Ready:
		v.State = PRReady
	case can(func(who string) bool { return who == Cloud }) || pending:
		v.State = Working
	case can(func(who string) bool { return strings.HasPrefix(who, "host:") }):
		v.State = NeedsHost
	default:
		v.State = NeedsJeff
		if len(v.Jeff) == 0 {
			d.need(FollowUp, "stuck: no step can start and nothing is asked of you, "+
				"yet it is not PR ready: "+strings.Join(v.Missing, "; "))
		}
	}
}

func triggerLine(trs []item.Trigger) string {
	var parts []string
	for _, tr := range trs {
		parts = append(parts, tr.Kind+" ("+oneLine(tr.Why)+")")
	}
	return "the final design review, for " + strings.Join(parts, ", ")
}

// some names up to three of the paths.
func some(paths []string) string {
	if len(paths) <= 3 {
		return strings.Join(paths, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(paths[:3], ", "), len(paths)-3)
}

func short(sha string) string {
	if len(sha) > 9 {
		return sha[:9]
	}
	return sha
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
