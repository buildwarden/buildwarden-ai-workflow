// Package item is the loop's one record: an item file, read, checked for
// shape and changed. It holds no rule about what an item is owed next;
// package derive computes that from an Item and the repositories
// (DESIGN.md, "The item file" and "Derivation").
package item

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// The steps. A host's step is ValidateStep(host). All is not a step: it is
// the blocks value of a question that stops the whole item.
const (
	Design       = "design"
	DesignReview = "design-review"
	Build        = "build"
	Review       = "review"
	Publish      = "publish"
	Merge        = "merge"
	All          = "all"
)

// The values of the closed sets an item file uses.
const (
	Fix      = "fix"    // Item.Kind and Finding.Class
	Scoped   = "scoped" // Item.Kind
	Note     = "note"   // Finding.Class
	Pass     = "pass"   // Mark.Result
	Fail     = "fail"   // Mark.Result
	Fixed    = "fixed"  // Finding.Closed
	Accepted = "accepted"
	Jeff     = "jeff" // the one worker that is a person
)

const validatePrefix = "validate/"

// ValidateStep is the step that validates on host.
func ValidateStep(host string) string { return validatePrefix + host }

// HostOf is the host of a validate step; ok is false for any other step.
func HostOf(step string) (host string, ok bool) {
	host, ok = strings.CutPrefix(step, validatePrefix)
	return host, ok && host != ""
}

// Kind is the part of a worker that says who may take which step: "jeff",
// "cloud", "host:<host>" for "host:<host>/<machine>.<run>", or
// "machine:<machine>" for a machine's wrapper.
func Kind(worker string) string {
	kind, _, _ := strings.Cut(worker, "/")
	return kind
}

// Session is the part of a worker after its kind: a cloud session, or a
// machine's "<machine>.<run>". Jeff has none.
func Session(worker string) string {
	_, session, _ := strings.Cut(worker, "/")
	return session
}

// Heads names one commit per repository.
type Heads map[string]string

// Item is one item file. One with no brief is an idea: a title that awaits
// Jeff's scoping, which writes its kind, its brief and its work. Blocks
// names an item that waits for this one to merge, as if it were after it.
type Item struct {
	Name      string     `yaml:"item"`
	Title     string     `yaml:"title"`
	Kind      string     `yaml:"kind,omitempty"`
	Priority  int        `yaml:"priority"`
	After     []string   `yaml:"after,omitempty"`
	Blocks    string     `yaml:"blocks,omitempty"`
	Brief     Brief      `yaml:"brief,omitempty"`
	RedMain   *RedMain   `yaml:"red_main,omitempty"`
	Work      []Work     `yaml:"work,omitempty"`
	Hosts     []string   `yaml:"hosts,omitempty"`
	Triggers  []Trigger  `yaml:"triggers,omitempty"`
	Questions []Question `yaml:"questions,omitempty"`
	Findings  []Finding  `yaml:"findings,omitempty"`
	Marks     []Mark     `yaml:"marks,omitempty"`
	Leases    []Lease    `yaml:"leases,omitempty"`
}

// RedMain is on a fix for a red trunk (its CI is failing), the one item
// built with no brief: the filing agent's estimate of the lines it changes,
// outside tests and in them. Over is set once, by wf mark, when the fix as
// built came out over config.yaml's limit: what was measured. The item then
// awaits Jeff's scoping, whatever its branch becomes, and wf scope clears it.
type RedMain struct {
	Code  int    `yaml:"code"`
	Tests int    `yaml:"tests"`
	Over  string `yaml:"over,omitempty"`
}

// Unscoped reports whether the item awaits Jeff's scoping: it has no brief,
// and is no fix for a red trunk, or is one that came out over its limit.
func (it *Item) Unscoped() bool {
	return it.Brief.Problem == "" && (it.RedMain == nil || it.RedMain.Over != "")
}

// Brief is the scoping conversation's one durable output. A fix item needs
// its problem only.
type Brief struct {
	Problem      string   `yaml:"problem"`
	UseCases     []string `yaml:"use_cases,omitempty"`
	OutOfScope   []string `yaml:"out_of_scope,omitempty"`
	Approach     string   `yaml:"approach,omitempty"`
	Alternatives []string `yaml:"alternatives,omitempty"`
}

// Lacks is the first part a brief that binds a design does not have, "" when
// it has all five.
func (b *Brief) Lacks() string {
	switch {
	case len(b.UseCases) == 0:
		return "use_cases"
	case len(b.OutOfScope) == 0:
		return "out_of_scope"
	case b.Approach == "":
		return "approach"
	case len(b.Alternatives) == 0:
		return "alternatives"
	}
	return ""
}

// Work is the item's work in one repository. After names the repositories
// whose entries merge first.
type Work struct {
	Repository string   `yaml:"repository"`
	Trunk      string   `yaml:"trunk"`
	Branch     string   `yaml:"branch"`
	PR         int      `yaml:"pr,omitempty"`
	After      []string `yaml:"after,omitempty"`
}

// Trigger is one reason Jeff's final design review is required. It is
// unreviewed while ReviewedAt is nil.
type Trigger struct {
	Kind       string     `yaml:"kind"`
	Why        string     `yaml:"why"`
	By         string     `yaml:"by"`
	RaisedAt   time.Time  `yaml:"raised_at"`
	ReviewedAt *time.Time `yaml:"reviewed_at,omitempty"`
}

// Question is one question to Jeff. Blocks is a step or All; Resumes is set
// only with All, and makes the question a hold. It is open while it has no
// Answer. Applied is the branch commit that folded the answer in, or
// "design" when it was folded into the design text.
type Question struct {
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

// Open reports whether the question still waits for Jeff's answer.
func (q *Question) Open() bool { return q.Answer == "" }

// Unapplied reports whether the question has an answer that nothing has
// folded in yet. The answer to a question that blocks All needs no apply.
func (q *Question) Unapplied() bool {
	return !q.Open() && q.Applied == "" && q.Blocks != All
}

// Finding is one thing a pass over the work found. Class is fix or note. It
// is open while Closed is empty; Closed is then fixed or accepted. Where is
// <repository>:<path>[:<line>].
type Finding struct {
	ID       string `yaml:"id"`
	Class    string `yaml:"class"`
	Rule     string `yaml:"rule"`
	Where    string `yaml:"where"`
	Text     string `yaml:"text"`
	By       string `yaml:"by"`
	FoundAt  Heads  `yaml:"found_at"`
	Closed   string `yaml:"closed,omitempty"`
	ClosedAt Heads  `yaml:"closed_at,omitempty"`
	ClosedBy string `yaml:"closed_by,omitempty"`
}

// Blocking reports whether the finding is an open fix finding.
func (f *Finding) Blocking() bool { return f.Class == Fix && f.Closed == "" }

// Mark records that a step passed or failed at the commits in At.
type Mark struct {
	Step   string    `yaml:"step"`
	Result string    `yaml:"result"`
	At     Heads     `yaml:"at,omitempty"`
	By     string    `yaml:"by"`
	When   time.Time `yaml:"when"`
	Note   string    `yaml:"note,omitempty"`
}

// Lease is a worker's claim on a step. It is live while Released is nil and
// now is before Until; the other fields record a release.
type Lease struct {
	Step     string     `yaml:"step"`
	By       string     `yaml:"by"`
	Until    time.Time  `yaml:"until"`
	Released *time.Time `yaml:"released,omitempty"`
	At       Heads      `yaml:"at,omitempty"`
	Why      string     `yaml:"why,omitempty"`
	Stalled  bool       `yaml:"stalled,omitempty"`
}

// Parse decodes an item file, refusing a key it does not know. name is the
// file's, for the error. It does not check the shape: Validate does.
func Parse(name string, data []byte) (*Item, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	it := &Item{}
	if err := dec.Decode(it); err != nil {
		return nil, fmt.Errorf("%s is not an item file: %w: correct the file "+
			"(DESIGN.md, \"The item file\", lists every key)", name, err)
	}
	it.normalize()
	return it, nil
}

// Load reads the item file at path, which must be named <item>.yaml.
func Load(path string) (*Item, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	it, err := Parse(path, data)
	if err != nil {
		return nil, err
	}
	if want := it.Name + ".yaml"; filepath.Base(path) != want {
		return nil, fmt.Errorf("%s holds the item %q: rename the file to %s or "+
			"correct its item: line", path, it.Name, want)
	}
	return it, nil
}

// Bytes is the item's canonical text: 2-space indent, LF, every time in UTC
// to the second. It brings the item's own times to that form first.
func (it *Item) Bytes() ([]byte, error) {
	it.normalize()
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(it); err != nil {
		return nil, fmt.Errorf("item %s: %w", it.Name, err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("item %s: %w", it.Name, err)
	}
	return buf.Bytes(), nil
}

// Save writes the canonical text to path.
func (it *Item) Save(path string) error {
	data, err := it.Bytes()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func utc(t time.Time) time.Time { return t.UTC().Truncate(time.Second) }

func utcp(t *time.Time) {
	if t != nil {
		*t = utc(*t)
	}
}

// normalize brings every time to UTC and the second, so that an item reads
// back equal to what was written.
func (it *Item) normalize() {
	for i := range it.Triggers {
		it.Triggers[i].RaisedAt = utc(it.Triggers[i].RaisedAt)
		utcp(it.Triggers[i].ReviewedAt)
	}
	for i := range it.Questions {
		it.Questions[i].AskedAt = utc(it.Questions[i].AskedAt)
		utcp(it.Questions[i].AnsweredAt)
	}
	for i := range it.Marks {
		it.Marks[i].When = utc(it.Marks[i].When)
	}
	for i := range it.Leases {
		it.Leases[i].Until = utc(it.Leases[i].Until)
		utcp(it.Leases[i].Released)
	}
}

// Last is the latest mark of any of the steps, or nil.
func (it *Item) Last(steps ...string) *Mark {
	for i := len(it.Marks) - 1; i >= 0; i-- {
		for _, s := range steps {
			if it.Marks[i].Step == s {
				return &it.Marks[i]
			}
		}
	}
	return nil
}

// AddMark appends m and drops the step's leases: a mark ends the step's
// claim and its release record.
func (it *Item) AddMark(m Mark) {
	m.When = utc(m.When)
	it.Marks = append(it.Marks, m)
	it.Drop(m.Step)
}

// Drop removes every lease entry of the step.
func (it *Item) Drop(step string) {
	it.Leases = slices.DeleteFunc(it.Leases, func(l Lease) bool { return l.Step == step })
}

// FailsInARow counts the fail marks that end the step's marks.
func (it *Item) FailsInARow(step string) int {
	n := 0
	for i := len(it.Marks) - 1; i >= 0; i-- {
		if it.Marks[i].Step != step {
			continue
		}
		if it.Marks[i].Result != Fail {
			break
		}
		n++
	}
	return n
}

// number is the n of an id shaped <letter><n>, or 0.
func number(id string, letter byte) int {
	if len(id) < 2 || id[0] != letter || id[1] == '0' {
		return 0
	}
	n, err := strconv.Atoi(id[1:])
	if err != nil || n < 1 || strconv.Itoa(n) != id[1:] {
		return 0
	}
	return n
}

// Ask gives q the next question id (q1, q2, ...), appends it and returns
// the id.
func (it *Item) Ask(q Question) string {
	next := 1
	for _, o := range it.Questions {
		next = max(next, number(o.ID, 'q')+1)
	}
	q.ID = "q" + strconv.Itoa(next)
	q.AskedAt = utc(q.AskedAt)
	it.Questions = append(it.Questions, q)
	return q.ID
}

// AddFinding gives f the next finding id (f1, f2, ...), appends it and
// returns the id.
func (it *Item) AddFinding(f Finding) string {
	next := 1
	for _, o := range it.Findings {
		next = max(next, number(o.ID, 'f')+1)
	}
	f.ID = "f" + strconv.Itoa(next)
	it.Findings = append(it.Findings, f)
	return f.ID
}

// Question is the question with the id.
func (it *Item) Question(id string) (*Question, error) {
	var ids []string
	for i := range it.Questions {
		if it.Questions[i].ID == id {
			return &it.Questions[i], nil
		}
		ids = append(ids, it.Questions[i].ID)
	}
	return nil, absent(it.Name, "question", id, ids)
}

// Finding is the finding with the id.
func (it *Item) Finding(id string) (*Finding, error) {
	var ids []string
	for i := range it.Findings {
		if it.Findings[i].ID == id {
			return &it.Findings[i], nil
		}
		ids = append(ids, it.Findings[i].ID)
	}
	return nil, absent(it.Name, "finding", id, ids)
}

func absent(name, what, id string, ids []string) error {
	if len(ids) == 0 {
		return fmt.Errorf("item %s has no %s %q: it has none", name, what, id)
	}
	return fmt.Errorf("item %s has no %s %q: name one of %s", name, what, id,
		strings.Join(ids, ", "))
}

// Hold is the open question that blocks All and says when the item resumes,
// or nil.
func (it *Item) Hold() *Question {
	for i := range it.Questions {
		q := &it.Questions[i]
		if q.Open() && q.Blocks == All && q.Resumes != "" {
			return q
		}
	}
	return nil
}

// Live is the step's lease that is live at now, or nil.
func (it *Item) Live(step string, now time.Time) *Lease {
	for i := range it.Leases {
		l := &it.Leases[i]
		if l.Step == step && l.Released == nil && now.Before(l.Until) {
			return l
		}
	}
	return nil
}

// Started reports whether any work on the item has begun: it has a mark or
// a lease entry.
func (it *Item) Started() bool { return len(it.Marks) > 0 || len(it.Leases) > 0 }

// Rounds counts an item's marks. Repeats are the marks after a step's
// first; Fails, the fail marks.
type Rounds struct {
	Item    string
	Kind    string
	Marks   int
	Repeats int
	Fails   int
}

// Rounds counts the item's marks.
func (it *Item) Rounds() Rounds {
	r := Rounds{Item: it.Name, Kind: it.Kind, Marks: len(it.Marks)}
	seen := map[string]bool{}
	for _, m := range it.Marks {
		if seen[m.Step] {
			r.Repeats++
		}
		seen[m.Step] = true
		if m.Result == Fail {
			r.Fails++
		}
	}
	return r
}

// errs collects Validate's refusals, each naming the item.
type errs struct {
	name string
	list []error
}

func (e *errs) add(format string, args ...any) {
	e.list = append(e.list, errors.New("item "+e.name+": "+fmt.Sprintf(format, args...)))
}
