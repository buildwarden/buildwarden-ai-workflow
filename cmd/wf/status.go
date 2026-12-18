package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/derive"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/hosts"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/repo"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/rounds"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/store"
)

// cmdValidate prints everything wrong with the state, one line each, and
// nothing when it is sound.
func cmdValidate(e *env, _ *opts, _ []string) error {
	s, err := store.Load(e.state)
	if err != nil {
		return err
	}
	bad := s.Validate()
	for _, b := range bad {
		fmt.Fprintln(e.stdout, b)
	}
	if len(bad) > 0 {
		return fmt.Errorf("the state has %d problems: correct each file named above",
			len(bad))
	}
	return nil
}

// stepLine is an owed step on one line.
func stepLine(it *item.Item, s derive.Step, now time.Time) string {
	line := s.Name + " (" + s.Who
	if s.Blocked != "" {
		line += ", waits for " + s.Blocked
	}
	if l := it.Live(s.Name, now); l != nil {
		line += ", leased to " + l.By
	}
	return line + ")"
}

// owedLine is every step the item is owed, on one line.
func owedLine(it *item.Item, v *derive.View, now time.Time) string {
	var owed []string
	for _, st := range v.Owed {
		owed = append(owed, stepLine(it, st, now))
	}
	return strings.Join(owed, "; ")
}

// queueText is every open item's state and Jeff's list: what wf status
// prints and QUEUE.md holds. It carries no time, so an unchanged queue
// writes an unchanged file.
func (e *env) queueText(s *store.State) string {
	views, failed := e.survey(s)
	var b strings.Builder
	b.WriteString("# Queue\n\nWritten by `wf status -o`. Do not edit: the item files " +
		"are the state.\n")
	if s.Config.Paused {
		b.WriteString("\n**Paused** (`config.yaml`): no worker but `jeff` is offered " +
			"anything.\n")
	}
	var jeff []derive.Need
	var notes []string
	b.WriteString("\n## Items\n\n| Item | Priority | State | Owed |\n|---|---|---|---|\n")
	for _, it := range s.Items {
		v := views[it.Name]
		if v == nil {
			fmt.Fprintf(&b, "| %s | %d | unknown | see Notes |\n", it.Name,
				it.Priority)
			continue
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %s |\n", it.Name, it.Priority, v.State,
			owedLine(it, v, e.now()))
		for _, j := range v.Jeff {
			j.Text = it.Name + ": " + j.Text
			jeff = append(jeff, j)
		}
		for _, n := range v.Notes {
			notes = append(notes, it.Name+": "+n)
		}
		for _, n := range e.world.defaults(it) {
			if !slices.Contains(notes, n) {
				notes = append(notes, n)
			}
		}
	}
	if len(s.Items) == 0 {
		b.WriteString("| (no open item) | | | |\n")
	}
	fmt.Fprintf(&b, "\n%d items have merged (`items/done/`).\n", len(s.Done))
	agenda(&b, jeff)
	section(&b, "Notes", append(notes, failed...))
	return b.String()
}

// groups heads each group of a sitting's agenda, in its order (LOOP.md, "A
// sitting's agenda").
var groups = [...]string{
	derive.Finish:   "Needs Jeff, 1: only he can finish these",
	derive.FollowUp: "Needs Jeff, 2: past scoping, and needing a round with him",
	derive.Urgent:   "Needs Jeff, 3: to scope now, to unblock work",
	derive.Saved:    "As Jeff chooses, 4: saved for scoping",
}

// agenda writes what is Jeff's, a section for each group that has any.
func agenda(b *strings.Builder, needs []derive.Need) {
	for group, heading := range groups {
		var lines []string
		for _, n := range needs {
			if n.Group == group {
				lines = append(lines, n.Text)
			}
		}
		section(b, heading, lines)
	}
}

// section writes a heading and its lines as a list, or nothing with none.
func section(b *strings.Builder, heading string, lines []string) {
	if len(lines) == 0 {
		return
	}
	fmt.Fprintf(b, "\n## %s\n\n", heading)
	for _, l := range lines {
		fmt.Fprintf(b, "- %s\n", l)
	}
}

// kindLine is the item's kind as wf status heads it: Jeff's word for it, or
// what the item is while it has none. That a fix for a red trunk is built
// without his scoping is said here, while it is so, and nowhere else: publish
// copies it into the pull request's description.
func kindLine(it *item.Item) string {
	switch {
	case it.Kind != "":
		return it.Kind
	case it.RedMain != nil:
		return fmt.Sprintf("a fix for a red trunk, not scoped by Jeff: estimated at %d "+
			"lines of code and %d of tests", it.RedMain.Code, it.RedMain.Tests)
	}
	return "no kind yet"
}

// itemText is one item's view, whole.
func (e *env) itemText(s *store.State, it *item.Item) (string, error) {
	v, err := derive.Derive(it, e.worldOf(s))
	if err != nil {
		return "", err
	}
	waits(s, it, v)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s: %s\n\n%s (%s, priority %d)\n", it.Name, v.State, it.Title,
		kindLine(it), it.Priority)
	var heads, owed, passes []string
	for _, k := range it.Work {
		heads = append(heads, fmt.Sprintf("%s %s is at %s", k.Repository, k.Branch,
			cmp.Or(v.Heads[k.Repository], "no commit: the remote has no such branch")))
	}
	for _, st := range v.Owed {
		line := stepLine(it, st, e.now()) + ": " + st.Why
		if st.From != nil {
			line += "; the delta starts from " + headsLine(st.From)
		}
		owed = append(owed, line)
	}
	for _, step := range slices.Sorted(maps.Keys(v.Passes)) {
		passes = append(passes, fmt.Sprintf("%s: %s", step,
			map[bool]string{true: "passes", false: "does not pass"}[v.Passes[step]]))
	}
	section(&b, "Heads", heads)
	section(&b, "Owed", owed)
	section(&b, "Marks", passes)
	if !v.Ready {
		section(&b, "Missing to be PR ready", v.Missing)
	}
	agenda(&b, v.Jeff)
	section(&b, "Notes", append(v.Notes, e.world.defaults(it)...))
	return b.String(), nil
}

// cmdStatus prints every item's state and Jeff's list, or one item's view;
// -o writes it to a file instead, which is how QUEUE.md is written.
func cmdStatus(e *env, o *opts, words []string) error {
	if len(words) > 1 {
		return usagef("wf status: it takes one item at most")
	}
	s, err := store.Load(e.state)
	if err != nil {
		return err
	}
	var text string
	if len(words) == 1 {
		it, err := s.Item(words[0])
		if err != nil {
			return err
		}
		if text, err = e.itemText(s, it); err != nil {
			return err
		}
	} else {
		text = e.queueText(s)
	}
	if o.o != "" {
		return os.WriteFile(o.o, []byte(text), 0o644)
	}
	fmt.Fprint(e.stdout, text)
	return nil
}

func offerLine(o derive.Offer) string {
	return o.Item.Name + "\t" + o.Step.Name + "\t" + o.Step.Why
}

// cmdNext prints the first step the worker is offered, or all of them;
// with none, why each thing was passed over, and exit status 3.
func cmdNext(e *env, o *opts, _ []string) error {
	if err := need("worker", o.worker); err != nil {
		return err
	}
	s, err := store.Load(e.state)
	if err != nil {
		return err
	}
	offers, idle, err := e.offers(s, o.worker)
	if err != nil {
		return err
	}
	if len(offers) == 0 {
		for _, l := range idle {
			fmt.Fprintln(e.stdout, l)
		}
		return errNothing
	}
	if !o.all {
		offers = offers[:1]
	}
	for _, offer := range offers {
		fmt.Fprintln(e.stdout, offerLine(offer))
	}
	return nil
}

// cmdGate tells a machine's wrapper whether to start a session: exit
// status 0 when wf next would offer one of the machine's hosts a step, else
// 3 with the reason on the first line and what was passed over after it.
func cmdGate(e *env, o *opts, _ []string) error {
	if err := need("machine", o.machine); err != nil {
		return err
	}
	s, err := store.Load(e.state)
	if err != nil {
		return err
	}
	m, err := hosts.Find(s.Config.Machines, o.machine)
	if err != nil {
		return err
	}
	var offered, idle []string
	for _, h := range m.Hosts {
		offers, lines, err := e.offers(s, "host:"+h+"/"+m.Name+".gate")
		if err != nil {
			return err
		}
		for _, offer := range offers {
			offered = append(offered, offerLine(offer))
		}
		idle = append(idle, lines...)
	}
	if len(offered) == 0 {
		fmt.Fprintf(e.stdout, "nothing is owed to %s's hosts (%s)\n", m.Name,
			strings.Join(m.Hosts, ", "))
		for _, l := range idle {
			fmt.Fprintln(e.stdout, l)
		}
		return errNothing
	}
	for _, l := range offered {
		fmt.Fprintln(e.stdout, l)
	}
	return nil
}

// cmdRounds prints each item's marks, repeats and fails.
func cmdRounds(e *env, o *opts, _ []string) error {
	s, err := store.Load(e.state)
	if err != nil {
		return err
	}
	fmt.Fprint(e.stdout, rounds.Report(s.Items, s.Done, o.top))
	return nil
}

// cmdClones prints the command that clones each repository config.yaml lists
// that has no clone under the checkouts, one line each, and nothing when
// every clone is there: a session runs its output as a shell script.
func cmdClones(e *env, _ *opts, _ []string) error {
	s, err := store.Load(e.state)
	if err != nil {
		return err
	}
	for _, r := range s.Config.Repositories {
		if _, err := repo.At(e.checkouts, r.Name); err != nil {
			fmt.Fprintln(e.stdout, repo.CloneCommand(e.checkouts, r.Name))
		}
	}
	return nil
}
