// Command wf is the loop's tool: it reads and writes the queue's item files
// and derives what each item is owed next. The commands are API.md's table;
// the rules they apply are DESIGN.md's.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/gh"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/store"
)

// env is one run of wf: where its state and clones are, how it reaches
// GitHub, and what it has printed so far.
type env struct {
	state, checkouts, scratch string
	gh                        gh.Client
	stdout, stderr            io.Writer
	now                       func() time.Time
	world                     *world
	// lines is what a command that changes the state has to say; it is
	// printed once the change is pushed, so a change that is applied again
	// to the state that won a push says only what it did there.
	lines []string
}

func (e *env) say(format string, args ...any) {
	e.lines = append(e.lines, fmt.Sprintf(format, args...))
}

func (e *env) flush() {
	for _, l := range e.lines {
		fmt.Fprintln(e.stdout, l)
	}
	e.lines = nil
}

// opts are the flags of every command; a command takes the ones it lists.
type opts struct {
	worker, why, note, text, class, rule, where, title, kind, problem string
	resumes, blocks, at, machine, session, m, o, redmain              string
	option, trigger, repository, host, after, carries                 list
	priority, top                                                     int
	all, fixed, accepted, stale, clones, prepare, check, settings     bool
}

// list is a flag that may be given more than once.
type list []string

func (l *list) String() string     { return strings.Join(*l, ", ") }
func (l *list) Set(v string) error { *l = append(*l, v); return nil }

// register declares the named flags on fs.
func (o *opts) register(fs *flag.FlagSet, names string) {
	strs := map[string]*string{"worker": &o.worker, "why": &o.why, "note": &o.note,
		"text": &o.text, "class": &o.class, "rule": &o.rule, "where": &o.where,
		"title": &o.title, "kind": &o.kind, "problem": &o.problem, "resumes": &o.resumes,
		"blocks": &o.blocks, "at": &o.at, "machine": &o.machine, "session": &o.session,
		"m": &o.m, "o": &o.o, "redmain": &o.redmain}
	lists := map[string]*list{"option": &o.option, "trigger": &o.trigger,
		"repository": &o.repository, "host": &o.host, "after": &o.after,
		"carries": &o.carries}
	ints := map[string]*int{"priority": &o.priority, "top": &o.top}
	bools := map[string]*bool{"all": &o.all, "fixed": &o.fixed, "accepted": &o.accepted,
		"stale": &o.stale, "clones": &o.clones, "prepare": &o.prepare, "check": &o.check,
		"settings": &o.settings}
	for name := range strings.FieldsSeq(names) {
		switch {
		case strs[name] != nil:
			fs.StringVar(strs[name], name, "", "")
		case lists[name] != nil:
			fs.Var(lists[name], name, "")
		case ints[name] != nil:
			fs.IntVar(ints[name], name, 0, "")
		default:
			fs.BoolVar(bools[name], name, false, "")
		}
	}
}

// command is one wf command: its words after the name (the usage), the
// flags it takes, how many words without a flag it takes (-1: any number,
// at least one), and what runs it.
type command struct {
	name, usage, flags string
	words              int
	run                func(e *env, o *opts, words []string) error
}

var commands = []command{
	{"validate", "", "", 0, cmdValidate},
	{"status", "[ITEM] [-o FILE]", "o", -2, cmdStatus},
	{"next", "-worker W [-all]", "worker all", 0, cmdNext},
	{"claim", "ITEM STEP -worker W", "worker", 2, cmdClaim},
	{"release", "ITEM STEP -worker W -why T | -session S -why T | " +
		"-stale -machine M -session S", "worker why session stale machine", -2,
		cmdRelease},
	{"mark", "ITEM STEP pass|fail -worker W [-note T] [-trigger KIND=WHY]... " +
		"[-carries CASE]...", "worker note trigger carries", 3, cmdMark},
	{"merge", "ITEM -worker W", "worker", 1, cmdMerge},
	{"ask", "ITEM -blocks STEP|all -text T [-option T]... -worker W",
		"blocks text option worker", 1, cmdAsk},
	{"answer", "ITEM Q -text T -worker jeff", "text worker", 2, cmdAnswer},
	{"apply", "ITEM Q [-at SHA] -worker W", "at worker", 2, cmdApply},
	{"find", "ITEM -class fix|note -rule R -where W -text T -worker W",
		"class rule where text worker", 1, cmdFind},
	{"close-finding", "ITEM F -fixed|-accepted -worker W", "fixed accepted worker", 2,
		cmdCloseFinding},
	{"new", "ITEM -title T [-blocks ITEM] [-redmain CODE/TESTS -repository R[@TRUNK]...] " +
		"-worker W | ITEM -title T -kind fix|scoped -problem T -repository R[@TRUNK]... " +
		"[-host H]... [-priority N] [-after ITEM]... [-blocks ITEM] -worker jeff",
		"title blocks redmain kind problem repository host priority after worker", 1,
		cmdNew},
	{"scope", "ITEM -kind fix|scoped -problem T [-repository R[@TRUNK]]... [-host H]... " +
		"[-priority N] [-after ITEM]... -worker jeff",
		"kind problem repository host priority after worker", 1, cmdScope},
	{"hold", "ITEM -why T -resumes WHEN -worker jeff", "why resumes worker", 1, cmdHold},
	{"commit", "-worker W -m MSG PATH...", "worker m", -1, cmdCommit},
	{"rounds", "[-top N]", "top", 0, cmdRounds},
	{"clones", "", "", 0, cmdClones},
	{"gate", "-machine M", "machine", 0, cmdGate},
	{"native", "-machine M -clones|-prepare|-check|-settings",
		"machine clones prepare check settings", 0,
		cmdNative},
}

// usageError is a command line wf does not read: exit status 2.
type usageError struct{ msg string }

func (u *usageError) Error() string { return u.msg }

func usagef(format string, args ...any) error {
	return &usageError{fmt.Sprintf(format, args...)}
}

// errNothing is a command that found nothing to do, and has said why on its
// standard output: exit status 3.
var errNothing = errors.New("nothing to do")

func usage() string {
	var b strings.Builder
	b.WriteString("usage: wf [-state DIR] [-checkouts DIR] [-scratch DIR] COMMAND ...\n")
	for _, c := range commands {
		fmt.Fprintf(&b, "  wf %s %s\n", c.name, c.usage)
	}
	b.WriteString("API.md says what each command does; DESIGN.md, the rules it applies.\n")
	return b.String()
}

// parse reads a command's flags and words in any order. A flag the command
// does not take, or a word too many or too few, is a usage error.
func (c *command) parse(args []string) (*opts, []string, error) {
	o := &opts{}
	fs := flag.NewFlagSet(c.name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	o.register(fs, c.flags)
	var words []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, nil, usagef("wf %s: %v\nusage: wf %s %s", c.name, err, c.name,
				c.usage)
		}
		if fs.NArg() == 0 {
			break
		}
		words = append(words, fs.Arg(0))
		args = fs.Args()[1:]
	}
	ok := len(words) == c.words
	switch c.words {
	case -1:
		ok = len(words) >= 1
	case -2: // an item, a step, or neither: the command checks
		ok = len(words) <= 2
	}
	if !ok {
		return nil, nil, usagef("wf %s: it takes other words than %q\nusage: wf %s %s",
			c.name, strings.Join(words, " "), c.name, c.usage)
	}
	return o, words, nil
}

// need is a usage error when a flag the command requires was not given.
func need(flags ...string) error {
	for i := 0; i+1 < len(flags); i += 2 {
		if flags[i+1] == "" {
			return usagef("wf: -%s is required", flags[i])
		}
	}
	return nil
}

// checkWorker refuses a worker that is not jeff, cloud/<session>,
// host:<host>/<machine>.<run> or machine:<machine>/<machine>.<run>.
func checkWorker(worker string) error {
	kind, session := item.Kind(worker), item.Session(worker)
	_, host := strings.CutPrefix(kind, "host:")
	machine, merger := strings.CutPrefix(kind, store.MachinePrefix)
	merger = merger && strings.HasPrefix(session, machine+".")
	if worker == item.Jeff || (kind == "cloud" || host || merger) && session != "" {
		return nil
	}
	return usagef("wf: -worker %q is not jeff, cloud/<session>, "+
		"host:<host>/<machine>.<run> or machine:<machine>/<machine>.<run>", worker)
}

// run is wf: it returns the exit status. 0 done; 1 refused or failed; 2
// usage; 3 nothing to do; 4 and 5 a store.CommitError's.
func run(e *env, args []string) int {
	global := flag.NewFlagSet("wf", flag.ContinueOnError)
	global.SetOutput(io.Discard)
	global.StringVar(&e.state, "state", ".dev/queue", "")
	global.StringVar(&e.checkouts, "checkouts", ".dev/checkouts", "")
	global.StringVar(&e.scratch, "scratch", ".scratch", "")
	err := global.Parse(args)
	if err == nil && global.NArg() == 0 {
		err = errors.New("no command")
	}
	if err != nil {
		fmt.Fprintf(e.stderr, "wf: %v\n%s", err, usage())
		return 2
	}
	name, rest := global.Arg(0), global.Args()[1:]
	for _, c := range commands {
		if c.name != name {
			continue
		}
		o, words, err := c.parse(rest)
		if err == nil {
			err = c.run(e, o, words)
		}
		return e.exit(err)
	}
	fmt.Fprintf(e.stderr, "wf: no command %q\n%s", name, usage())
	return 2
}

// exit prints the error and returns the exit status it stands for.
func (e *env) exit(err error) int {
	var usage *usageError
	var commit *store.CommitError
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errNothing):
		return 3
	case errors.As(err, &usage):
		fmt.Fprintln(e.stderr, err)
		return 2
	case errors.As(err, &commit):
		fmt.Fprintln(e.stderr, "wf:", err)
		return commit.Code
	}
	fmt.Fprintln(e.stderr, "wf:", err)
	return 1
}

func main() {
	e := &env{stdout: os.Stdout, stderr: os.Stderr, now: time.Now}
	os.Exit(run(e, os.Args[1:]))
}
