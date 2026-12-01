// Package convert holds only tests. Its one job is done once, at cut-over:
// turning the old loop's open queue files into the rebuilt loop's items
// (DESIGN.md, "The item file"). It is test code so that it does not count
// against the budget of the loop's lasting Go, and it is deleted after
// cut-over. To convert:
//
//	go test ./tools/convert -run TestCutover -in <old checkout>/queue -out <state>
//
// For each <in>/<item>.yaml that writes <state>/items/<item>.yaml and,
// beside it, <item>.md, the item's note. It reads no product repository and
// no done item, and refuses to replace a file that is there. Without -in
// and -out, TestCutover is skipped.
//
// What becomes what:
//
//   - title, priority and branch are kept; kind is scoped, since every old
//     item was designed, and only Jeff changes it;
//   - the brief's problem is the old source text; its other parts stay
//     empty until the item is scoped;
//   - repos, or -repository when the item names none, become the work
//     entries, each on -trunk;
//   - the host steps become hosts;
//   - a done design step becomes a design pass mark, unless a question of
//     that design is still open; a done design review becomes Jeff's
//     design-review pass mark;
//   - design_review: required becomes a trigger, reviewed when the review
//     was done; its kind is seam when the item named seams or altered a
//     relationship, else surface, which is a guess the note says;
//   - a blocking question becomes a question that blocks all, with its
//     resumes: the hold; an assumed question becomes a question that blocks
//     design, answered and applied when Jeff had confirmed it;
//   - everything else (steps, phase, round, areas, budget, history) is not
//     state any more, and is kept as text in the note.
package convert

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

// The old queue file. Every key the nine open items use is declared, so a
// key this converter has not considered is refused, not dropped.
type oldItem struct {
	Feature   string        `yaml:"feature"`
	Title     string        `yaml:"title"`
	Priority  int           `yaml:"priority"`
	Kind      string        `yaml:"kind"`
	Status    string        `yaml:"status"`
	Round     string        `yaml:"round"`
	Phase     int           `yaml:"phase"`
	Design    string        `yaml:"design"`
	Branch    string        `yaml:"branch"`
	Repos     []string      `yaml:"repos"`
	Areas     []string      `yaml:"areas"`
	Seams     []string      `yaml:"seams"`
	Declared  string        `yaml:"declared"`
	Alters    *bool         `yaml:"alters_relationships"`
	Review    string        `yaml:"design_review"`
	Source    string        `yaml:"source"`
	Steps     []oldStep     `yaml:"steps"`
	Budget    yaml.Node     `yaml:"budget"`
	Questions []oldQuestion `yaml:"questions"`
	History   []oldEvent    `yaml:"history"`
}

type oldStep struct {
	ID       string    `yaml:"id"`
	Phase    int       `yaml:"phase"`
	Affinity string    `yaml:"affinity"`
	Status   string    `yaml:"status"`
	Needs    []string  `yaml:"needs"`
	Lease    yaml.Node `yaml:"lease"`
	Note     string    `yaml:"note"`
}

type oldQuestion struct {
	ID          string   `yaml:"id"`
	Kind        string   `yaml:"kind"`
	Status      string   `yaml:"status"`
	Question    string   `yaml:"question"`
	Options     []string `yaml:"options"`
	Recommended string   `yaml:"recommended"`
	Answer      string   `yaml:"answer"`
	Resumes     string   `yaml:"resumes"`
}

type oldEvent struct {
	At    time.Time `yaml:"at"`
	By    string    `yaml:"by"`
	Event string    `yaml:"event"`
}

// The new item file: the fields of API.md's item.Item this converter
// writes, in its order and with its keys.
type item struct {
	Name      string     `yaml:"item"`
	Title     string     `yaml:"title"`
	Kind      string     `yaml:"kind"`
	Priority  int        `yaml:"priority"`
	Brief     brief      `yaml:"brief"`
	Work      []work     `yaml:"work"`
	Hosts     []string   `yaml:"hosts,omitempty"`
	Triggers  []trigger  `yaml:"triggers,omitempty"`
	Questions []question `yaml:"questions,omitempty"`
	Marks     []mark     `yaml:"marks,omitempty"`
}

type brief struct {
	Problem string `yaml:"problem"`
}

type work struct {
	Repository string `yaml:"repository"`
	Trunk      string `yaml:"trunk"`
	Branch     string `yaml:"branch"`
}

type trigger struct {
	Kind       string     `yaml:"kind"`
	Why        string     `yaml:"why"`
	By         string     `yaml:"by"`
	RaisedAt   time.Time  `yaml:"raised_at"`
	ReviewedAt *time.Time `yaml:"reviewed_at,omitempty"`
}

type question struct {
	ID         string     `yaml:"id"`
	Text       string     `yaml:"text"`
	Options    []string   `yaml:"options,omitempty"`
	Blocks     string     `yaml:"blocks"`
	Resumes    string     `yaml:"resumes,omitempty"`
	By         string     `yaml:"by"`
	AskedAt    time.Time  `yaml:"asked_at"`
	Answer     string     `yaml:"answer,omitempty"`
	AnsweredAt *time.Time `yaml:"answered_at,omitempty"`
	Applied    string     `yaml:"applied,omitempty"`
}

type mark struct {
	Step   string    `yaml:"step"`
	Result string    `yaml:"result"`
	By     string    `yaml:"by"`
	When   time.Time `yaml:"when"`
	Note   string    `yaml:"note,omitempty"`
}

var (
	designStep = regexp.MustCompile(`^[a-z]\d+-design$`)
	reviewStep = regexp.MustCompile(`^[a-z]\d+-design-review$`)
)

// worker is an old worker in the new spelling: jeff has no prefix.
func worker(by string) string {
	if by == "human/jeff" {
		return "jeff"
	}
	return by
}

// event returns the first history event whose text starts with prefix, or,
// when there is none, the item's first event: its intake.
func (o *oldItem) event(prefix string) oldEvent {
	for _, e := range o.History {
		if strings.HasPrefix(e.Event, prefix) {
			return e
		}
	}
	return o.History[0]
}

// mentions returns the first history event that names a question's id, or,
// when there is none, the item's first event.
func (o *oldItem) mentions(id string) oldEvent {
	word := regexp.MustCompile(`\b` + regexp.QuoteMeta(id) + `\b`)
	for _, e := range o.History {
		if word.MatchString(e.Event) {
			return e
		}
	}
	return o.History[0]
}

// done returns the step matching re when its status is done.
func (o *oldItem) done(re *regexp.Regexp) (oldStep, bool) {
	for _, s := range o.Steps {
		if re.MatchString(s.ID) {
			return s, s.Status == "done"
		}
	}
	return oldStep{}, false
}

// convert returns the new item for an old one and its note.
func convert(o *oldItem, repository, trunk string) (*item, string, error) {
	switch {
	case o.Feature == "" || o.Title == "" || o.Branch == "":
		return nil, "", errors.New("no feature, title or branch")
	case len(o.History) == 0:
		return nil, "", errors.New("no history: nothing dates its questions and marks")
	}
	it := &item{Name: o.Feature, Title: o.Title, Kind: "scoped", Priority: o.Priority,
		Brief: brief{Problem: strings.TrimSpace(o.Source)}}
	if it.Brief.Problem == "" {
		it.Brief.Problem = o.Title
	}
	repos := o.Repos
	if len(repos) == 0 {
		repos = []string{repository}
	}
	for _, r := range repos {
		it.Work = append(it.Work, work{Repository: r, Trunk: trunk, Branch: o.Branch})
	}
	it.Hosts = o.hosts()
	design, designed := o.done(designStep)
	review, reviewed := o.done(reviewStep)
	designDone, reviewDone := o.event("done "+design.ID), o.event("done "+review.ID)
	open, err := o.questions(it, designDone)
	if err != nil {
		return nil, "", err
	}
	if designed && open == 0 {
		it.Marks = append(it.Marks, mark{Step: "design", Result: "pass",
			By: worker(designDone.By), When: designDone.At,
			Note: "the old loop's design step"})
	}
	if reviewed {
		it.Marks = append(it.Marks, mark{Step: "design-review", Result: "pass",
			By: worker(reviewDone.By), When: reviewDone.At,
			Note: "the old loop's design review"})
	}
	if o.Review == "required" {
		it.Triggers = []trigger{o.trigger(designDone, reviewDone, reviewed)}
	}
	return it, note(o, it, designed, reviewed), nil
}

// hosts returns the hosts the item's steps name, each once.
func (o *oldItem) hosts() []string {
	var hosts []string
	for _, s := range o.Steps {
		h, ok := strings.CutPrefix(s.Affinity, "host:")
		if ok && !slices.Contains(hosts, h) {
			hosts = append(hosts, h)
		}
	}
	return hosts
}

// trigger is the trigger design_review: required becomes.
func (o *oldItem) trigger(designDone, reviewDone oldEvent, reviewed bool) trigger {
	t := trigger{Kind: "surface", By: worker(designDone.By), RaisedAt: designDone.At,
		Why: "the old loop required a design review (design_review: required)"}
	if len(o.Seams) > 0 || (o.Alters != nil && *o.Alters) {
		t.Kind = "seam"
	}
	if reviewed {
		t.ReviewedAt = &reviewDone.At
	}
	return t
}

// questions adds the old questions to it, renumbered q1, q2, ... in the
// file's order, and returns how many design questions are still open.
func (o *oldItem) questions(it *item, designDone oldEvent) (open int, err error) {
	for i, q := range o.Questions {
		n := question{ID: fmt.Sprintf("q%d", i+1), Text: q.Question, Options: q.Options}
		if n.ID != q.ID {
			n.Text = "(" + q.ID + " in the old loop) " + n.Text
		}
		switch q.Kind {
		case "blocking":
			asked := o.mentions(q.ID)
			n.Blocks, n.Resumes = "all", q.Resumes
			n.By, n.AskedAt = worker(asked.By), asked.At
			if q.Status != "open" {
				return 0, fmt.Errorf("question %s: a blocking question that is %s",
					q.ID, q.Status)
			}
		case "assumed":
			n.Blocks, n.By, n.AskedAt = "design", worker(designDone.By), designDone.At
			if q.Recommended != "" {
				n.Text += " Recommended: " + q.Recommended
			}
			switch q.Status {
			case "open":
				open++
			case "confirmed":
				at := o.event("assumed question " + q.ID + " confirmed").At
				n.Answer, n.AnsweredAt, n.Applied = q.Answer, &at, "design"
			default:
				return 0, fmt.Errorf("question %s: an assumed question that is %s",
					q.ID, q.Status)
			}
		default:
			return 0, fmt.Errorf("question %s: kind %q", q.ID, q.Kind)
		}
		it.Questions = append(it.Questions, n)
	}
	return open, nil
}

// note is the item's note: what the old file held that the new one has no
// field for, as text.
func note(o *oldItem, it *item, designed, reviewed bool) string {
	var b strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	p("# %s\n\nConverted from the old loop's queue file `queue/%s.yaml` by `tools/convert`. ",
		o.Title, o.Feature)
	p("The brief holds the old source text as its problem; its other parts are not written " +
		"yet.\n")
	state := "not written"
	switch {
	case reviewed:
		state = "written, and reviewed by Jeff"
	case designed:
		state = "written, not reviewed"
	}
	p("\n## Design\n\nThe old loop's design is `%s` on `%s` of %s: %s. ", o.Design, o.Branch,
		it.Work[0].Repository, state)
	p("It becomes `items/%s.design.md` when the item resumes.\n", o.Feature)
	for _, t := range it.Triggers {
		p("\nIts trigger's kind, %s, is the converter's guess from the old file.\n",
			t.Kind)
	}
	if decided := answered(it); decided != "" {
		p("\n## Decided by Jeff\n\n%s", decided)
	}
	for _, s := range o.Steps {
		if h, ok := strings.CutPrefix(s.Affinity, "host:"); ok && s.Note != "" {
			p("\n## Validation on %s, as the old plan gave it\n\n%s\n", h, s.Note)
		}
	}
	p("\n## Not carried over\n\n")
	p("- status %s, round %s, phase %d, kind %q\n", o.Status, o.Round, o.Phase, o.Kind)
	p("- areas %v, seams %v, declared at %q\n", o.Areas, o.Seams, o.Declared)
	alters := "unset"
	if o.Alters != nil {
		alters = fmt.Sprint(*o.Alters)
	}
	p("- alters_relationships %s, design_review %q\n", alters, o.Review)
	var steps []string
	for _, s := range o.Steps {
		steps = append(steps, s.ID+" "+s.Status)
	}
	p("- steps: %s\n", strings.Join(steps, ", "))
	p("\n## History in the old loop\n\n")
	for _, e := range o.History {
		p("- %s %s: %s\n", e.At.UTC().Format(time.RFC3339), e.By, e.Event)
	}
	return b.String()
}

// answered lists the answers Jeff gave, one a line.
func answered(it *item) string {
	var b strings.Builder
	for _, q := range it.Questions {
		if q.Answer != "" {
			day := q.AnsweredAt.UTC().Format("2006-01-02")
			fmt.Fprintf(&b, "- %s, %s: %s\n", q.ID, day, q.Answer)
		}
	}
	return b.String()
}

// encode is the item file's text: 2-space indent, LF.
func encode(it *item) ([]byte, error) {
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(it); err != nil {
		return nil, err
	}
	return b.Bytes(), enc.Close()
}

// convertFile converts one old queue file to its item file's text and its
// note.
func convertFile(path, repository, trunk string) (name string, data []byte, note string,
	err error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", nil, "", err
	}
	var o oldItem
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&o); err != nil {
		return "", nil, "", fmt.Errorf("%s: %w", path, err)
	}
	if want := strings.TrimSuffix(filepath.Base(path), ".yaml"); o.Feature != want {
		return "", nil, "", fmt.Errorf("%s: its feature is %q", path, o.Feature)
	}
	it, note, err := convert(&o, repository, trunk)
	if err != nil {
		return "", nil, "", fmt.Errorf("%s: %w", path, err)
	}
	data, err = encode(it)
	return it.Name, data, note, err
}

// create writes a file that must not be there yet.
func create(path, text string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	return errors.Join(err, f.Close())
}

// run converts every queue file of in into out/items.
func run(in, out, repository, trunk string) error {
	paths, err := filepath.Glob(filepath.Join(in, "*.yaml"))
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return fmt.Errorf("no queue file in %s: give the old loop's queue directory", in)
	}
	dir := filepath.Join(out, "items")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, p := range paths {
		name, data, note, err := convertFile(p, repository, trunk)
		if err != nil {
			return err
		}
		err = errors.Join(create(filepath.Join(dir, name+".yaml"), string(data)),
			create(filepath.Join(dir, name+".md"), note))
		if err != nil {
			return fmt.Errorf("%w: remove it to convert %s again", err, name)
		}
		fmt.Printf("%s\n", name)
	}
	return nil
}

var (
	in         = flag.String("in", "", "TestCutover: the old loop's queue directory (its open items)")
	out        = flag.String("out", "", "TestCutover: the new state directory; items go under items/")
	repository = flag.String("repository", "buildwarden/buildwarden",
		"TestCutover: the repository of an item that names none")
	trunk = flag.String("trunk", "main", "TestCutover: the trunk of every work entry")
)

// TestCutover is the conversion itself (see the package comment).
func TestCutover(t *testing.T) {
	if *in == "" || *out == "" {
		t.Skip("give -in OLD_QUEUE_DIR and -out STATE_DIR to convert")
	}
	if err := run(*in, *out, *repository, *trunk); err != nil {
		t.Fatal(err)
	}
}
