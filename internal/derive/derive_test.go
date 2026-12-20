package derive_test

// The corners of the derivation, against a World that is a few maps.

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/derive"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

// fake is a World of maps, keyed by repository. failing names the one
// method that returns an error; asked counts every question.
type fake struct {
	heads   map[string]string
	changed map[string][]string // by commit: the own delta from it to the head
	prs     map[string]derive.PR
	failing string
	asked   int
	// inFlight is the other item that is open and scoped, if any.
	inFlight string
}

var errWorld = errors.New("the remote is unreachable")

func (f *fake) err(method string) error {
	f.asked++
	if f.failing == method {
		return errWorld
	}
	return nil
}

func (f *fake) Head(k item.Work) (string, error) { return f.heads[k.Repository], f.err("Head") }

func (f *fake) OwnDelta(_ item.Work, from, _ string) ([]string, error) {
	return f.changed[from], f.err("OwnDelta")
}

func (f *fake) Reaches(_ item.Work, _ string, paths []string) ([]string, bool, error) {
	return paths, true, f.err("Reaches")
}

func (f *fake) PR(k item.Work) (derive.PR, error) { return f.prs[k.Repository], f.err("PR") }

func (f *fake) MergeBy(item.Work) (string, error) { return derive.Jeff, f.err("MergeBy") }

// InFlight: the one other item of the fake's queue that is, when it has any.
func (f *fake) InFlight(name string) bool { return name != "" && name == f.inFlight }

var when = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// passed is a fix item with one host whose every step passed at commit
// "h1", and the World in which it is PR ready and published.
func passed() (*item.Item, *fake) {
	it := &item.Item{Name: "an-item", Title: "A title", Kind: item.Fix, Hosts: []string{qemu},
		Brief: item.Brief{Problem: "a problem"},
		Work:  []item.Work{{Repository: product, Trunk: "main", Branch: "feat/an-item", PR: 7}}}
	for _, step := range []string{item.Build, vQemu, item.Review} {
		it.AddMark(item.Mark{Step: step, Result: item.Pass, By: "cloud/s", When: when,
			At: item.Heads{product: "h1"}})
	}
	return it, &fake{heads: map[string]string{product: "h1"},
		changed: map[string][]string{},
		prs:     map[string]derive.PR{product: {Head: "h1", CI: derive.Green}}}
}

func TestCorners(t *testing.T) {
	cases := []struct {
		name    string
		change  func(*item.Item, *fake)
		state   derive.State
		owed    string
		missing string // a line Missing has; "" : nothing is missing
		jeff    string // a line Jeff's list has; "" : it is empty
	}{
		{"every step passed", func(*item.Item, *fake) {}, derive.PRReady, "merge", "",
			"merge: buildwarden/buildwarden#7 into main"},
		{"the pull request is behind the branch", func(_ *item.Item, f *fake) {
			f.prs[product] = derive.PR{Head: "h0", CI: derive.Green}
		}, derive.Working, "", "buildwarden/buildwarden#7 is at h0 and its branch at h1", ""},
		{"the branch is gone and nothing merged", func(_ *item.Item, f *fake) {
			f.heads[product] = ""
		}, derive.Working, "build",
			"build does not pass: its pass is stale: buildwarden/buildwarden has no branch", ""},
		{"the branch moved under every mark", func(_ *item.Item, f *fake) {
			f.heads[product], f.changed["h1"] = "h2", []string{"a.go", "b.go", "c.go", "d.go"}
			f.prs[product] = derive.PR{Head: "h2", CI: derive.Pending}
		}, derive.Working, "build", "feat/an-item changed a.go, b.go, c.go and 1 more since h1", ""},
		{"the branch moved and changed nothing of its own", func(_ *item.Item, f *fake) {
			f.heads[product] = "h2"
			f.prs[product] = derive.PR{Head: "h2", CI: derive.Green}
		}, derive.PRReady, "merge", "", "merge:"},
		{"a host failed and the branch then changed", func(it *item.Item, f *fake) {
			it.AddMark(item.Mark{Step: vQemu, Result: item.Fail, By: macQemu, When: when,
				At: item.Heads{product: "h1"}})
			f.heads[product], f.changed["h1"] = "h2", []string{"a.go"}
		}, derive.Working, "build", "validate/qemu-any does not pass: it failed, and", ""},
		{"a mark that names no commit", func(it *item.Item, _ *fake) {
			it.Marks[2].At = nil
		}, derive.Working, "review:full", // with no commit to start from, a full pass
			"review does not pass: its pass is stale: its mark names no commit of", ""},
		// A hand edit: build's pass stands and its pull request is gone. No
		// rule owes a step, so the view says so to Jeff instead of nothing.
		{"stuck", func(it *item.Item, _ *fake) { it.Work[0].PR = 0 }, derive.NeedsJeff, "",
			"buildwarden/buildwarden has no pull request", "stuck: no step can start"},
		{"a merged pull request and no merge mark", func(_ *item.Item, f *fake) {
			f.prs[product] = derive.PR{Head: "h1", Merged: true}
			f.heads[product] = ""
		}, derive.Working, "merge", "", ""},
		{"a draft", func(_ *item.Item, f *fake) {
			f.prs[product] = derive.PR{Head: "h1", CI: derive.Green, Draft: true}
		}, derive.PRReady, "publish", "", ""},
		{"a question that blocks merge", func(it *item.Item, _ *fake) {
			it.Ask(item.Question{Blocks: item.Merge, Text: "Wait for the release?", By: "cloud/s",
				AskedAt: when})
		}, derive.NeedsJeff, "", "q1 is open", "q1 (blocks merge): Wait for the release?"},
		{"a hold on a ready item", func(it *item.Item, _ *fake) {
			it.Ask(item.Question{Blocks: item.All, Resumes: "after the release",
				Text: "Hold", By: item.Jeff, AskedAt: when})
		}, derive.Held, "", "q1 is open", "q1 (a hold, resumes after the release)"},
		{"a hold Jeff has answered has nothing to apply", func(it *item.Item, _ *fake) {
			it.Ask(item.Question{Blocks: item.All, Resumes: "after the release",
				Text: "Hold", By: item.Jeff, AskedAt: when, Answer: "resume",
				AnsweredAt: &when})
		}, derive.PRReady, "merge", "", "merge:"},
		{"so has the answer to wf's own question", func(it *item.Item, _ *fake) {
			it.Ask(item.Question{Blocks: item.All, Text: "What now?", By: "wf",
				AskedAt: when, Answer: "retry it as it is", AnsweredAt: &when})
		}, derive.PRReady, "merge", "", "merge:"},
		{"the answer to a question that blocked a step owes build until it is applied",
			func(it *item.Item, _ *fake) {
				it.Ask(item.Question{Blocks: item.Review, Text: "Keep the flag?", By: "cloud/s",
					AskedAt: when, Answer: "keep it", AnsweredAt: &when})
			}, derive.Working, "build", "the answer to q1 is not applied", ""},
		// The build a host's fail reopens is that host's first.
		{"a host failed at the head", func(it *item.Item, _ *fake) {
			it.AddMark(item.Mark{Step: vQemu, Result: item.Fail, By: macQemu, When: when,
				At: item.Heads{product: "h1"}})
		}, derive.NeedsHost, "build", "validate/qemu-any does not pass: it failed at the head", ""},
		// The fail is not the code's: build passes again at the same head, and
		// that sends the host again. Nothing else repeats.
		{"a host failed at the head and build passed again there", func(it *item.Item, _ *fake) {
			for _, m := range []item.Mark{{Step: vQemu, Result: item.Fail, By: macQemu},
				{Step: item.Build, Result: item.Pass, By: "cloud/s"}} {
				m.When, m.At = when, item.Heads{product: "h1"}
				it.AddMark(m)
			}
		}, derive.NeedsHost, vQemu, "it failed at the head, and build passed again since", ""},
		{"not started", func(it *item.Item, f *fake) {
			it.Marks, it.Work[0].PR = nil, 0
			f.heads[product] = ""
		}, derive.Queued, "build", "build does not pass: it has no mark", ""},
		{"a scoped item whose design was never marked", func(it *item.Item, _ *fake) {
			it.Kind, it.Brief = item.Scoped, fullBrief()
		}, derive.Working, "design", "design is owed: a scoped item starts with its design", ""},
		// The brief is the sitting's: until it has its five parts the design
		// is Jeff's, and no unattended worker is offered it.
		{"a scoped item whose brief is not written", func(it *item.Item, _ *fake) {
			it.Kind = item.Scoped
		}, derive.NeedsJeff, "design", "design is owed",
			"design: a scoped item starts with its design; the brief has no use_cases"},
	}
	for _, c := range cases {
		it, f := passed()
		c.change(it, f)
		v := derivePure(t, it, f)
		if v.State != c.state || owedLine(v) != c.owed {
			t.Errorf("%s: want %s, owed [%s]; got %s, owed [%s]", c.name, c.state, c.owed,
				v.State, owedLine(v))
		}
		if c.missing == "" && len(v.Missing) != 0 {
			t.Errorf("%s: missing %q", c.name, v.Missing)
		}
		if v.Ready && len(v.Missing) != 0 || v.Ready != (v.State == derive.PRReady) {
			t.Errorf("%s: ready is %v with missing %q in state %s", c.name, v.Ready, v.Missing,
				v.State)
		}
		if c.missing != "" {
			has(t, c.name+": what is missing", v.Missing, c.missing)
		}
		if c.jeff == "" && len(v.Jeff) != 0 {
			t.Errorf("%s: Jeff's list is %q", c.name, jeffs(v))
		}
		if c.jeff != "" {
			has(t, c.name+": Jeff's list", jeffs(v), c.jeff)
		}
	}
}

// TestIdeas: an item with no brief is an idea. Nothing is owed on it, it is
// not PR ready, and it is Jeff's to scope: when he chooses, or urgently when
// it blocks an item. The one item built with no brief is a fix for a red
// trunk, until wf mark records on it that it came out over its limit: from
// then on it is an idea whatever its branch is, since nothing is measured
// here, and until Jeff scopes it.
func TestIdeas(t *testing.T) {
	idea := func(it *item.Item, _ *fake) {
		*it = item.Item{Name: it.Name, Title: "The relay\ntruncates its log", Priority: 3}
	}
	redMain := func(it *item.Item, _ *fake) {
		it.Kind, it.Brief, it.RedMain = "", item.Brief{}, &item.RedMain{Code: 4, Tests: 20}
	}
	cases := []struct {
		name   string
		change func(*item.Item, *fake)
		state  derive.State
		owed   string
		jeff   derive.Need
		asked  bool // whether the World is consulted
	}{
		{"an idea", idea, derive.Idea, "",
			derive.Need{Group: derive.Saved, Text: "an idea to scope: The relay truncates its log"},
			false},
		{"an idea that blocks an item", func(it *item.Item, f *fake) {
			idea(it, f)
			it.Blocks, f.inFlight = "other", "other"
		}, derive.Idea, "", derive.Need{Group: derive.Urgent,
			Text: "an idea that blocks other, to scope: The relay truncates its log"}, false},
		// No work waits on an idea that blocks another idea, or a merged item.
		{"an idea that blocks an idea", func(it *item.Item, f *fake) {
			idea(it, f)
			it.Blocks = "other"
		}, derive.Idea, "", derive.Need{Group: derive.Saved, Text: "an idea to scope, which " +
			"blocks other, itself not in flight: The relay truncates its log"}, false},
		// A hold on an idea changes nothing: it waits for scoping as it did.
		{"an idea on hold", func(it *item.Item, f *fake) {
			idea(it, f)
			it.Ask(item.Question{Blocks: item.All, Resumes: "later", Text: "Hold", By: item.Jeff,
				AskedAt: when})
		}, derive.Idea, "", derive.Need{Group: derive.Saved,
			Text: "an idea to scope: The relay truncates its log"}, false},
		{"a fix for a red trunk, within its limit", redMain, derive.PRReady, "merge",
			derive.Need{Group: derive.Finish, Text: "merge: buildwarden/buildwarden#7 into main"},
			true},
		{"a fix for a red trunk, recorded as over its limit", func(it *item.Item, f *fake) {
			redMain(it, f)
			it.RedMain.Over = "its attempt, on feat/an-item, changes 21 lines outside tests"
		}, derive.Idea, "", derive.Need{Group: derive.Urgent, Text: "a fix for a red trunk, over " +
			"its limit, to scope: its attempt, on feat/an-item, changes 21 lines outside tests"},
			true},
		// It stays his whatever the branch becomes: trimmed, or grown.
		{"a fix recorded as over its limit, its branch changed since", func(it *item.Item, f *fake) {
			redMain(it, f)
			it.RedMain.Over = "its attempt, on feat/an-item, changes 21 lines outside tests"
			f.heads[product], f.changed["h1"] = "h2", []string{"relay/exit.go"}
		}, derive.Idea, "", derive.Need{Group: derive.Urgent, Text: "a fix for a red trunk, over " +
			"its limit, to scope: its attempt, on feat/an-item, changes 21 lines outside tests"},
			true},
		// Jeff scoped it: the limit binds a fix built without his check-in only.
		{"a fix for a red trunk that Jeff has scoped", func(it *item.Item, _ *fake) {
			it.RedMain = &item.RedMain{Code: 4, Tests: 20, Over: "left by a hand edit"}
		}, derive.PRReady, "merge",
			derive.Need{Group: derive.Finish, Text: "merge: buildwarden/buildwarden#7 into main"},
			true},
	}
	for _, c := range cases {
		it, f := passed()
		c.change(it, f)
		v := derivePure(t, it, f)
		if v.State != c.state || owedLine(v) != c.owed || v.Ready != (c.state == derive.PRReady) {
			t.Errorf("%s: want %s, owed [%s]; got %s, owed [%s], ready %v", c.name, c.state,
				c.owed, v.State, owedLine(v), v.Ready)
		}
		if len(v.Jeff) != 1 || v.Jeff[0] != c.jeff {
			t.Errorf("%s: Jeff's list is %+v, want only %+v", c.name, v.Jeff, c.jeff)
		}
		if c.asked != (f.asked > 0) {
			t.Errorf("%s: the World was asked %d questions", c.name, f.asked)
		}
	}
	// Jeff merged a fix that is over its limit: it is merged work, not an
	// idea, and the merge is recorded like any other.
	it, f := passed()
	redMain(it, f)
	it.RedMain.Over, f.prs[product] = "its attempt changes 21 lines", derive.PR{Head: "h1",
		Merged: true}
	if v := derivePure(t, it, f); v.State != derive.Working || owedLine(v) != "merge" {
		t.Errorf("a merged fix over its limit: %s, owed [%s]", v.State, owedLine(v))
	}
}

// TestJeffsListIsGrouped: what is Jeff's falls in the group of a sitting's
// agenda it belongs to: a merge finishes work in flight; a question, a design
// review and a design that is his are a round with him; a hold is saved for
// when he chooses.
func TestJeffsListIsGrouped(t *testing.T) {
	it, f := passed()
	it.Kind = item.Scoped
	it.Ask(item.Question{Blocks: item.Merge, Text: "Wait?", By: "cloud/s", AskedAt: when})
	want := []derive.Need{{Group: derive.FollowUp, Text: "q1 (blocks merge): Wait?"},
		{Group: derive.FollowUp, Text: "design: a scoped item starts with its design; the " +
			"brief has no use_cases, and only a sitting with Jeff writes the brief"}}
	if v := derivePure(t, it, f); !slices.Equal(v.Jeff, want) {
		t.Errorf("a question and a design that is Jeff's: %+v", v.Jeff)
	}
	it, f = passed()
	it.Triggers = []item.Trigger{{Kind: "seam", Why: "w", By: "wf", RaisedAt: when}}
	it.Ask(item.Question{Blocks: item.All, Resumes: "later", Text: "Hold", By: item.Jeff,
		AskedAt: when})
	want = []derive.Need{{Group: derive.Saved, Text: "q1 (a hold, resumes later): Hold"}}
	if v := derivePure(t, it, f); !slices.Equal(v.Jeff, want) {
		t.Errorf("a hold: %+v", v.Jeff)
	}
	it.Questions = nil
	want = []derive.Need{{Group: derive.FollowUp,
		Text: "design-review: the final design review, for seam (w)"}}
	if v := derivePure(t, it, f); !slices.Equal(v.Jeff, want) {
		t.Errorf("a design review: %+v", v.Jeff)
	}
}

// TestAMergedItemAsksNothing: once the merge is marked the item is merged,
// whatever the repositories say, and the World is not consulted.
func TestAMergedItemAsksNothing(t *testing.T) {
	it, f := passed()
	it.AddMark(item.Mark{Step: item.Merge, Result: item.Pass, By: "cloud/s", When: when,
		At: item.Heads{product: "m1"}})
	f.failing = "Head"
	v, err := derive.Derive(it, f)
	if err != nil || v.State != derive.Merged || len(v.Owed) != 0 || f.asked != 0 {
		t.Errorf("a merged item: %+v, %v, %d questions asked", v, err, f.asked)
	}
}

// TestTheWorldsErrorIsReturned: derive guesses nothing when a question to
// the World fails; the error names the item.
func TestTheWorldsErrorIsReturned(t *testing.T) {
	for _, method := range []string{"Head", "PR", "Reaches", "OwnDelta", "MergeBy"} {
		it, f := passed()
		if method == "OwnDelta" {
			f.heads[product] = "h2"
		}
		f.failing = method
		v, err := derive.Derive(it, f)
		if v != nil || !errors.Is(err, errWorld) || !strings.Contains(err.Error(), "item an-item") {
			t.Errorf("%s fails: view %+v, error %v", method, v, err)
		}
	}
}

// TestACircleOfEntriesIsRefused: two entries each after the other can
// never merge; the error says what to remove.
func TestACircleOfEntriesIsRefused(t *testing.T) {
	it, f := passed()
	it.Work = append(it.Work, item.Work{Repository: specs, Trunk: "main", Branch: "feat/an-item",
		PR: 8, After: []string{product}})
	it.Work[0].After = []string{specs}
	for i := range it.Marks {
		it.Marks[i].At[specs] = "s1"
	}
	f.heads[specs] = "s1"
	f.prs[specs] = derive.PR{Head: "s1", CI: derive.Green}
	if _, err := derive.Derive(it, f); err == nil || !strings.Contains(err.Error(), "circle") {
		t.Errorf("a circle of after: lines: %v", err)
	}
}

// TestTheOwnDeltaIsAskedOncePerCommit: three marks at one commit cost one
// question, so a status over the whole queue stays cheap; marks at two
// commits are each judged by their own delta.
func TestTheOwnDeltaIsAskedOncePerCommit(t *testing.T) {
	it, f := passed()
	f.heads[product] = "h3"
	f.prs[product] = derive.PR{Head: "h3", CI: derive.Green}
	n := &counting{World: f}
	if _, err := derive.Derive(it, n); err != nil {
		t.Fatal(err)
	}
	if n.deltas != 1 {
		t.Errorf("OwnDelta was asked %d times for one commit", n.deltas)
	}
	f.changed["h1"] = []string{"a.go"}
	it.AddMark(item.Mark{Step: item.Build, Result: item.Pass, By: "cloud/s", When: when,
		At: item.Heads{product: "h2"}})
	v := derivePure(t, it, f)
	if owedLine(v) != vQemu+" review:delta" || !v.Passes[item.Build] {
		t.Errorf("marks at h1 and h2 with a.go changed between: owed [%s], passes %v",
			owedLine(v), v.Passes)
	}
}

type counting struct {
	derive.World
	deltas int
}

func (c *counting) OwnDelta(k item.Work, from, to string) ([]string, error) {
	c.deltas++
	return c.World.OwnDelta(k, from, to)
}

// TestTheHostThatFailedBuildsFirst: a host's fail at the heads owes the build
// to that host, the one that failed last when two did, so that the session
// with the machine's data fixes it in place. Any other reason for the build,
// or the host giving the build back after its fail, leaves it the cloud's.
func TestTheHostThatFailedBuildsFirst(t *testing.T) {
	later := when.Add(time.Hour)
	fail := func(it *item.Item, step, by string, at time.Time) {
		it.AddMark(item.Mark{Step: step, Result: item.Fail, By: by, When: at,
			At: item.Heads{product: "h1"}, Note: "a case failed"})
	}
	gaveBack := func(it *item.Item, by string, at time.Time) {
		it.Leases = append(it.Leases, item.Lease{Step: item.Build, By: by,
			Until: at.Add(time.Hour), Released: &at, Why: "not a host fix"})
	}
	for _, c := range []struct {
		name, who string
		change    func(*item.Item)
	}{
		{"a host failed", "host:" + qemu, func(it *item.Item) {
			fail(it, vQemu, macQemu, when)
		}},
		{"two hosts failed", "host:" + vz, func(it *item.Item) {
			it.Hosts = append(it.Hosts, vz)
			it.AddMark(item.Mark{Step: vVz, Result: item.Pass, By: macVz, When: when,
				At: item.Heads{product: "h1"}})
			fail(it, vQemu, macQemu, when)
			fail(it, vVz, macVz, later)
		}},
		{"a fix finding is open too", derive.Cloud, func(it *item.Item) {
			fail(it, vQemu, macQemu, when)
			it.AddFinding(item.Finding{Class: item.Fix, Rule: "r", Where: product + ":a.go",
				Text: "t", By: reviewer, FoundAt: item.Heads{product: "h1"}})
		}},
		{"the host gave the build back", derive.Cloud, func(it *item.Item) {
			fail(it, vQemu, macQemu, when)
			gaveBack(it, macQemu, later)
		}},
		{"another host gave a build back", "host:" + qemu, func(it *item.Item) {
			fail(it, vQemu, macQemu, when)
			gaveBack(it, macVz, later)
		}},
		{"the host gave back an earlier build", "host:" + qemu, func(it *item.Item) {
			gaveBack(it, macQemu, when)
			fail(it, vQemu, macQemu, later)
		}},
		{"a cloud worker gave the build back", "host:" + qemu, func(it *item.Item) {
			fail(it, vQemu, macQemu, when)
			gaveBack(it, builder, later)
		}},
	} {
		it, f := passed()
		c.change(it)
		v := derivePure(t, it, f)
		if len(v.Owed) == 0 || v.Owed[0].Name != item.Build || v.Owed[0].Who != c.who {
			t.Errorf("%s: owed %+v, want build to %s", c.name, v.Owed, c.who)
		}
	}
}
