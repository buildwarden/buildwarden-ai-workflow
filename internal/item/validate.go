package item

import (
	"regexp"
	"slices"
	"strings"
)

var (
	nameShape = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	hostShape = regexp.MustCompile(`^[a-z0-9]+-[a-z0-9]+$`)

	kinds        = []string{Fix, Scoped}
	results      = []string{Pass, Fail}
	classes      = []string{Fix, Note}
	closings     = []string{"", Fixed, Accepted}
	triggerKinds = []string{"seam", "security", "surface", "departure"}
	// fixedSteps are the steps every item has; atSteps, those whose mark
	// names a commit in every work repository (a validate step is one too).
	fixedSteps = []string{Design, DesignReview, Build, Review, Publish, Merge}
	atSteps    = []string{Build, Review, Merge}
)

// oneOf is the refusal for a value outside its set.
func oneOf(set []string) string {
	named := slices.DeleteFunc(slices.Clone(set), func(s string) bool { return s == "" })
	return "write one of " + strings.Join(named, ", ")
}

// isStep reports whether s is a step of this item: a fixed one, or the
// validate step of a host the item lists.
func (it *Item) isStep(s string) bool {
	if host, ok := HostOf(s); ok {
		return slices.Contains(it.Hosts, host)
	}
	return slices.Contains(fixedSteps, s)
}

// Validate checks the item's shape and returns every refusal, each saying
// what to write instead. It reads nothing but the item: whether a trunk is
// configured or an after: item exists is the state's check, and a scoped
// item's five brief parts are checked when its design is marked. An idea has
// a name and a title, and neither kind, problem nor work.
func (it *Item) Validate() []error {
	e := &errs{name: it.Name}
	if !nameShape.MatchString(it.Name) {
		e.add("the name must be lower-case letters, digits and hyphens, " +
			"starting with a letter or digit")
	}
	if strings.TrimSpace(it.Title) == "" {
		e.add("title is empty: say in one line what the item is")
	}
	if it.Blocks != "" && (!nameShape.MatchString(it.Blocks) || it.Blocks == it.Name) {
		e.add("blocks is %q: name one other item", it.Blocks)
	}
	if r := it.RedMain; r != nil && (r.Code < 0 || r.Tests < 0) {
		e.add("red_main estimates %d and %d lines: give two counts", r.Code, r.Tests)
	}
	it.validateScope(e)
	it.validateWork(e)
	it.validateHosts(e)
	for _, tr := range it.Triggers {
		if !slices.Contains(triggerKinds, tr.Kind) {
			e.add("a trigger's kind is %q: %s", tr.Kind, oneOf(triggerKinds))
		}
	}
	it.validateQuestions(e)
	it.validateFindings(e)
	it.validateMarks(e)
	return e.list
}

// validateScope checks what Jeff's scoping writes: the kind and the problem
// together, and the work. An idea has none of them; a fix for a red trunk
// has its work and its estimate.
func (it *Item) validateScope(e *errs) {
	problem := strings.TrimSpace(it.Brief.Problem)
	scoped := it.Kind+problem != ""
	switch {
	case scoped && !slices.Contains(kinds, it.Kind):
		e.add("kind is %q: %s", it.Kind, oneOf(kinds))
	case scoped && problem == "":
		e.add("brief.problem is empty: state the problem")
	}
	switch idea := !scoped && it.RedMain == nil; {
	case !idea && len(it.Work) == 0:
		e.add("it has no work entry: add one per repository it changes")
	case idea && len(it.Work) > 0:
		e.add("it has work, and neither a kind nor a problem: an idea is a title, " +
			"and Jeff's scoping writes the rest")
	}
}

func (it *Item) validateWork(e *errs) {
	var repositories []string
	for _, w := range it.Work {
		if slices.Contains(repositories, w.Repository) {
			e.add("work names %s twice: keep one entry per repository", w.Repository)
		}
		repositories = append(repositories, w.Repository)
	}
	for _, w := range it.Work {
		if w.Repository == "" || w.Trunk == "" || w.Branch == "" {
			e.add("the work entry %q needs a repository, a trunk and a branch",
				w.Repository)
		}
		for _, a := range w.After {
			switch {
			case a == w.Repository:
				e.add("the work entry %s is after itself: remove it from its "+
					"after", w.Repository)
			case !slices.Contains(repositories, a):
				e.add("the work entry %s is after %s, which the item has no "+
					"entry for", w.Repository, a)
			}
		}
	}
}

func (it *Item) validateHosts(e *errs) {
	var seen []string
	for _, h := range it.Hosts {
		if !hostShape.MatchString(h) {
			e.add("the host %q is not shaped <word>-<word>, as qemu-any is", h)
		}
		if slices.Contains(seen, h) {
			e.add("hosts names %s twice: list it once", h)
		}
		seen = append(seen, h)
	}
}

func (it *Item) validateQuestions(e *errs) {
	var seen []string
	for i := range it.Questions {
		q := &it.Questions[i]
		if number(q.ID, 'q') == 0 || slices.Contains(seen, q.ID) {
			e.add("the question id %q is repeated or not q<n>: wf ask sets ids", q.ID)
		}
		seen = append(seen, q.ID)
		if q.Blocks != All && !it.isStep(q.Blocks) {
			e.add("%s blocks %q: write a step of this item, or all", q.ID, q.Blocks)
		}
		if q.Resumes != "" && q.Blocks != All {
			e.add("%s has resumes but blocks %s: only a question that blocks all "+
				"is a hold", q.ID, q.Blocks)
		}
		if q.Open() && (q.Applied != "" || q.AnsweredAt != nil) {
			e.add("%s has applied or answered_at and no answer: wf answer records "+
				"the answer first", q.ID)
		}
	}
}

func (it *Item) validateFindings(e *errs) {
	var seen []string
	for i := range it.Findings {
		f := &it.Findings[i]
		if number(f.ID, 'f') == 0 || slices.Contains(seen, f.ID) {
			e.add("the finding id %q is repeated or not f<n>: wf find sets ids", f.ID)
		}
		seen = append(seen, f.ID)
		if !slices.Contains(classes, f.Class) {
			e.add("%s has class %q: %s", f.ID, f.Class, oneOf(classes))
		}
		if !slices.Contains(closings, f.Closed) {
			e.add("%s has closed %q: %s", f.ID, f.Closed, oneOf(closings))
		}
		if f.Closed == Accepted && f.ClosedBy != Jeff {
			e.add("%s is accepted by %q: accepting a finding is Jeff's alone "+
				"(closed_by: jeff); otherwise fix it", f.ID, f.ClosedBy)
		}
	}
}

func (it *Item) validateMarks(e *errs) {
	for i := range it.Marks {
		m := &it.Marks[i]
		if m.Step == Publish || !it.isStep(m.Step) {
			e.add("mark %d is of %q: a mark's step is design, design-review, build, "+
				"review, merge or validate/<a host the item lists>", i+1, m.Step)
		}
		if !slices.Contains(results, m.Result) {
			e.add("mark %d (%s) has result %q: %s", i+1, m.Step, m.Result,
				oneOf(results))
		}
		if m.By == "" || m.When.IsZero() {
			e.add("mark %d (%s) needs by and when", i+1, m.Step)
		}
		_, host := HostOf(m.Step)
		if !host && !slices.Contains(atSteps, m.Step) {
			continue
		}
		var lacks []string
		for _, w := range it.Work {
			if m.At[w.Repository] == "" {
				lacks = append(lacks, w.Repository)
			}
		}
		if len(lacks) > 0 {
			e.add("mark %d (%s) names no commit of %s: its at needs one for "+
				"every work repository", i+1, m.Step, strings.Join(lacks, ", "))
		}
	}
}
