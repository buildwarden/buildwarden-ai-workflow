package main

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/derive"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/gh"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/hosts"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/profile"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/repo"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/store"
)

// world answers derive's questions from the clones, GitHub, the profiles
// and config.yaml. Within one run of wf each clone is fetched once, and each
// profile and pull request read once.
type world struct {
	e        *env
	cfg      *store.Config
	items    []*item.Item
	fetched  map[string]error
	profiles map[string]*profile.Profile
	prs      map[string]derive.PR
}

// worldOf is the run's world, reading the configuration of the state given.
func (e *env) worldOf(s *store.State) *world {
	if e.world == nil {
		e.world = &world{e: e, fetched: map[string]error{},
			profiles: map[string]*profile.Profile{}, prs: map[string]derive.PR{}}
	}
	e.world.cfg, e.world.items = &s.Config, s.Items
	return e.world
}

// InFlight reports whether the item named is open and scoped.
func (w *world) InFlight(name string) bool {
	return slices.ContainsFunc(w.items, func(it *item.Item) bool {
		return it.Name == name && !it.Unscoped()
	})
}

// clone is the repository's clone, fetched.
func (w *world) clone(repository string) (repo.Repo, error) {
	r, err := repo.At(w.e.checkouts, repository)
	if err != nil {
		return r, err
	}
	if _, done := w.fetched[repository]; !done {
		w.fetched[repository] = r.Fetch()
	}
	return r, w.fetched[repository]
}

func (w *world) Head(k item.Work) (string, error) {
	r, err := w.clone(k.Repository)
	if err != nil {
		return "", err
	}
	return r.Head(k.Branch)
}

func (w *world) OwnDelta(k item.Work, from, to string) ([]string, error) {
	r, err := w.clone(k.Repository)
	if err != nil {
		return nil, err
	}
	return r.OwnDelta(k.Trunk, from, to)
}

// profile is the repository's profile as the entry's trunk has it on the
// remote; nil when config.yaml names no profile for the repository.
func (w *world) profile(k item.Work) (*profile.Profile, error) {
	entry, err := w.cfg.Repository(k.Repository)
	if err != nil || entry.Profile == "" {
		return nil, err
	}
	key := k.Repository + "@" + k.Trunk
	if p, ok := w.profiles[key]; ok {
		return p, nil
	}
	r, err := w.clone(k.Repository)
	if err != nil {
		return nil, err
	}
	name := fmt.Sprintf("%s:%s at origin/%s", k.Repository, entry.Profile, k.Trunk)
	data, err := r.Show("refs/remotes/origin/"+k.Trunk, entry.Profile)
	if err != nil {
		return nil, fmt.Errorf("config.yaml names the profile %s: %w", name, err)
	}
	p, err := profile.Parse(name, data)
	if err == nil {
		err = p.CheckTrunk(name, entry.Trunks[0].Name)
	}
	if err != nil {
		return nil, err
	}
	w.profiles[key] = p
	return p, nil
}

// unlisted is the default taken where the entry's repository configures
// less than the loop reads: no profile, or no paths for a trigger kind. It
// is reported in wf status and in the build mark's note; "" with none.
func unlisted(k item.Work, p *profile.Profile) string {
	if p == nil {
		return "config.yaml names no profile for " + k.Repository + ", so no gate " +
			"runs there and no changed path raises a design review"
	}
	var none []string
	lists := p.Triggers.Paths()
	for _, kind := range slices.Sorted(maps.Keys(lists)) {
		if len(lists[kind]) == 0 {
			none = append(none, "triggers."+kind)
		}
	}
	if len(none) == 0 {
		return ""
	}
	return fmt.Sprintf("the profile of %s at %s lists no %s: for these no changed "+
		"path raises Jeff's design review, only an agent's word", k.Repository, k.Trunk,
		strings.Join(none, ", "))
}

// defaults are the unlisted lines of the item's entries, each once.
func (w *world) defaults(it *item.Item) []string {
	var out []string
	for _, k := range it.Work {
		p, err := w.profile(k)
		if err != nil {
			continue // Derive reports a profile that cannot be read
		}
		if note := unlisted(k, p); note != "" && !slices.Contains(out, note) {
			out = append(out, note)
		}
		out = append(out, unchecked(k, p, it.Hosts)...)
	}
	return out
}

// unchecked is the default taken for each host the entry's profile lists no
// native.checks for: a round of it after any change re-runs its whole suite.
// A repository with no profile has none, which unlisted reports.
func unchecked(k item.Work, p *profile.Profile, hosts []string) []string {
	if p == nil {
		return nil
	}
	var out []string
	for _, host := range hosts {
		if _, mapped := p.Native.Checks[host]; !mapped {
			out = append(out, fmt.Sprintf("validate/%s: the profile of %s at %s "+
				"lists no native.checks.%s, so a round after any change of the "+
				"branch re-runs the whole suite", host, k.Repository, k.Trunk,
				host))
		}
	}
	return out
}

func (w *world) Reaches(k item.Work, host string, paths []string) ([]string, bool, error) {
	p, err := w.profile(k)
	if err != nil || p == nil {
		return paths, false, err
	}
	reached, mapped := p.Reaches(host, paths)
	return reached, mapped, nil
}

func prKey(k item.Work) string { return fmt.Sprintf("%s#%d", k.Repository, k.PR) }

func (w *world) PR(k item.Work) (derive.PR, error) {
	if k.PR == 0 {
		return derive.PR{}, nil
	}
	if pr, ok := w.prs[prKey(k)]; ok {
		return pr, nil
	}
	g, err := w.e.gh.PR(k.Repository, k.PR)
	if err != nil {
		return derive.PR{}, err
	}
	if g.Base != k.Trunk || g.Branch != k.Branch {
		return derive.PR{}, fmt.Errorf("%s is %s into %s, but the item's work entry says "+
			"%s into %s: correct the entry's pr", prKey(k), g.Branch, g.Base, k.Branch,
			k.Trunk)
	}
	pr := derive.PR{Head: g.Head, MergeCommit: g.MergeCommit, Draft: g.Draft,
		Merged: g.Merged, Mergeable: gh.Mergeable(g.Mergeable),
		Behind: gh.Behind(g.Mergeable)}
	if !g.Merged {
		if pr.CI, _, err = w.e.gh.CI(k.Repository, g.Base, g.Head); err != nil {
			return derive.PR{}, err
		}
	}
	w.prs[prKey(k)] = pr
	return pr, nil
}

func (w *world) MergeBy(k item.Work) (string, error) { return w.cfg.MergeBy(k) }

// testPath matches a path that is a test's: a file named ..._test..., or
// one under a directory named test, tests or testdata.
var testPath = regexp.MustCompile(`(^|/)(tests?|testdata)/|_test\.[^/]*$`)

// over measures a fix for a red trunk as it was built: the lines its
// branches change against their trunks, outside tests and in them. It says
// how the sums are over config.yaml's red_main limit, naming the branch that
// holds the attempt; "" within the limit. A binary file is over any limit.
// wf mark asks this once for a fix; nothing derives it afterwards.
func (w *world) over(it *item.Item) (string, error) {
	code, tests, branch := 0, 0, it.Work[0].Branch
	for _, k := range it.Work {
		r, err := w.clone(k.Repository)
		if err != nil {
			return "", err
		}
		lines, err := r.Lines(k.Trunk, k.Branch)
		if err != nil {
			return "", err
		}
		for _, path := range slices.Sorted(maps.Keys(lines)) {
			switch n := lines[path]; {
			case n < 0:
				return fmt.Sprintf("its attempt, on %s, changes %s, a binary "+
					"file, which has no lines to count", branch, path), nil
			case testPath.MatchString(path):
				tests += n
			default:
				code += n
			}
		}
	}
	lim := w.cfg.RedMainLimits()
	if code <= lim.DiffCode && tests <= lim.DiffTests {
		return "", nil
	}
	return fmt.Sprintf("its attempt, on %s, changes %d lines outside tests and %d of "+
		"tests; the limit is %d and %d (config.yaml, red_main)", branch, code, tests,
		lim.DiffCode, lim.DiffTests), nil
}

// survey derives every open item's view. An item whose derivation fails
// has no view, so nothing of it is offered; its error is returned as a line.
func (e *env) survey(s *store.State) (map[string]*derive.View, []string) {
	w := e.worldOf(s)
	views := map[string]*derive.View{}
	var failed []string
	for _, it := range s.Items {
		v, err := derive.Derive(it, w)
		if err != nil {
			failed = append(failed, err.Error())
			continue
		}
		views[it.Name] = waits(s, it, v)
	}
	return views, failed
}

// waits names, on each owed step nothing else blocks, the item the whole
// item waits for (its after:, or that item's blocks:), so that every view
// says why an item that reads as ready does not move.
func waits(s *store.State, it *item.Item, v *derive.View) *derive.View {
	for i := range v.Owed {
		if on := derive.Waiting(it, s.Items, s.Merged); len(on) > 0 {
			v.Owed[i].Blocked = cmp.Or(v.Owed[i].Blocked, on[0])
		}
	}
	return v
}

// repositories are the repositories of the item's work entries.
func repositories(it *item.Item) []string {
	var out []string
	for _, k := range it.Work {
		out = append(out, k.Repository)
	}
	return out
}

// machineOf is the machine a host worker runs on, host:<host>/<machine>.
// <run>, which must serve the host.
func machineOf(s *store.State, worker string) (*hosts.Machine, error) {
	host := strings.TrimPrefix(item.Kind(worker), "host:")
	for i := range s.Config.Machines {
		m := &s.Config.Machines[i]
		if !strings.HasPrefix(item.Session(worker), m.Name+".") {
			continue
		}
		if !slices.Contains(m.Hosts, host) {
			return nil, fmt.Errorf("the machine %s does not serve the host %s "+
				"(config.yaml, machines)", m.Name, host)
		}
		return m, nil
	}
	return nil, fmt.Errorf("%s names no machine of config.yaml: a host worker is "+
		"host:<host>/<machine>.<run>", worker)
}

// offers is wf next for the worker: the steps it may claim, and for
// everything passed over the reason, one line each.
func (e *env) offers(s *store.State, worker string) ([]derive.Offer, []string, error) {
	if err := checkWorker(worker); err != nil {
		return nil, nil, err
	}
	if err := store.ConfigPushed(s.Dir); err != nil {
		return nil, nil, err
	}
	lim := derive.Limits{Paused: s.Config.Paused, InProgress: s.Config.InProgress()}
	if worker != item.Jeff { // Jeff's sittings have no step cap
		lim.Steps = s.Config.Steps(worker)
	}
	takes := func(*item.Item) bool { return false }
	if strings.HasPrefix(worker, "host:") {
		m, err := machineOf(s, worker)
		if err != nil {
			return nil, nil, err
		}
		takes = func(it *item.Item) bool { return len(m.Missing(repositories(it))) == 0 }
	}
	views, failed := e.survey(s)
	offers, idle := derive.Next(s.Items, views, lim, worker, e.now(), s.Merged, takes)
	return offers, append(idle, failed...), nil
}

// change is how a command edits items: store.Change, with fn given the
// state's world. What fn says is printed once the change is pushed, or when
// fn found nothing to do.
func (e *env) change(worker, message string, fn func(*store.State, *world) error) error {
	if err := checkWorker(worker); err != nil {
		return err
	}
	err := store.Change(e.state, worker, message, func(s *store.State) error {
		e.lines = nil
		return fn(s, e.worldOf(s))
	})
	if err == nil || err == errNothing {
		e.flush()
	}
	return err
}

// headsLine is the heads on one line, by repository.
func headsLine(at item.Heads) string {
	var parts []string
	for _, r := range slices.Sorted(maps.Keys(at)) {
		parts = append(parts, r+" "+at[r])
	}
	return strings.Join(parts, ", ")
}
