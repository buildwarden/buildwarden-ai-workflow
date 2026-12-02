// Package store is the loop's state: a checkout of the queue branch holding
// config.yaml and the item files. It loads them, leases steps, and writes
// every change as one commit pushed to the branch, where git push is the
// only compare-and-swap all workers share (DESIGN.md, "Where things live").
package store

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/hosts"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

const (
	// Branch is the state branch, and the only one wf pushes.
	Branch = "queue"
	// QueueFile is the generated summary, written by wf status -o.
	QueueFile = "QUEUE.md"
	// Tries is how many pushes a change makes before it stops.
	Tries = 3
)

// ConfigFile is the configuration, at the root of the state branch.
const ConfigFile = "config.yaml"

// The defaults of config.yaml's limits and lease lengths.
const (
	defaultInProgress   = 5
	defaultFailedInARow = 3
	defaultRunSteps     = 24
	defaultNativeSteps  = 8
	defaultLease        = 120
	defaultHostLease    = 1200
)

// defaultRedMain is the default of each of config.yaml's red_main keys.
var defaultRedMain = RedMain{EstimateCode: 10, EstimateTests: 50, DiffCode: 20, DiffTests: 100}

// Config is config.yaml.
type Config struct {
	// Paused: no worker but jeff is offered anything.
	Paused bool `yaml:"paused"`
	// Repositories are every repository an item may name.
	Repositories []Repository    `yaml:"repositories"`
	Machines     []hosts.Machine `yaml:"machines,omitempty"`
	Limits       Limits          `yaml:"limits,omitempty"`
	RedMain      RedMain         `yaml:"red_main,omitempty"`
	// LeaseMinutes is a cloud or attended claim's length, HostLeaseMinutes
	// a machine's; 0 is the default.
	LeaseMinutes     int `yaml:"lease_minutes,omitempty"`
	HostLeaseMinutes int `yaml:"host_lease_minutes,omitempty"`
}

// Repository is one repository items work in.
type Repository struct {
	Name string `yaml:"name"`
	// Profile is the profile file's path in the repository; absent, no
	// gates run there.
	Profile string `yaml:"profile,omitempty"`
	// Trunks are the branches an entry may name; the first is the default.
	Trunks []Trunk `yaml:"trunks"`
}

// Trunk is a branch pull requests merge into. Merge says who merges there:
// jeff, which "" also means; loop, a cloud worker; or the name of a machine
// of machines, whose wrapper merges.
type Trunk struct {
	Name  string `yaml:"name"`
	Merge string `yaml:"merge,omitempty"`
}

// Limits are config.yaml's limits; 0 is the default: 5, 3, 24, 8.
type Limits struct {
	InProgress   int `yaml:"in_progress,omitempty"`
	FailedInARow int `yaml:"failed_in_a_row,omitempty"`
	RunSteps     int `yaml:"run_steps,omitempty"`
	NativeSteps  int `yaml:"native_steps,omitempty"`
}

// RedMain bounds, in changed lines outside tests and in them, the one fix
// that is built without Jeff's check-in, a fix for a red trunk: what its
// filing agent may estimate for the loop to start it, and the size over
// which wf mark, checking once, hands the built fix to Jeff instead of
// recording its pass. 0 is the default: 10, 50, 20, 100.
type RedMain struct {
	EstimateCode  int `yaml:"estimate_code,omitempty"`
	EstimateTests int `yaml:"estimate_tests,omitempty"`
	DiffCode      int `yaml:"diff_code,omitempty"`
	DiffTests     int `yaml:"diff_tests,omitempty"`
}

// RedMainLimits is red_main with each default filled in.
func (c *Config) RedMainLimits() RedMain {
	r, d := c.RedMain, defaultRedMain
	return RedMain{or(r.EstimateCode, d.EstimateCode), or(r.EstimateTests, d.EstimateTests),
		or(r.DiffCode, d.DiffCode), or(r.DiffTests, d.DiffTests)}
}

// Repository returns the entry named name.
func (c *Config) Repository(name string) (*Repository, error) {
	for i := range c.Repositories {
		if c.Repositories[i].Name == name {
			return &c.Repositories[i], nil
		}
	}
	return nil, fmt.Errorf("config.yaml lists no repository %q: Jeff adds it under "+
		"repositories", name)
}

// MergeBy says who merges the work entry's pull request: "jeff"; "cloud"
// on a trunk configured merge: loop; "machine:<name>" on one configured
// merge: <name>. A trunk the repository does not list is an error.
func (c *Config) MergeBy(w item.Work) (string, error) {
	r, err := c.Repository(w.Repository)
	if err != nil {
		return "", err
	}
	for _, t := range r.Trunks {
		if t.Name != w.Trunk {
			continue
		}
		switch t.Merge {
		case "", "jeff":
			return "jeff", nil
		case "loop":
			return "cloud", nil
		}
		return MachinePrefix + t.Merge, nil
	}
	return "", fmt.Errorf("config.yaml lists no trunk %q for %s: Jeff adds it under the "+
		"repository's trunks", w.Trunk, w.Repository)
}

// validateMachines returns what is wrong with the machines beside their
// own shape: a name a trunk's merge reads otherwise, a repository not listed.
func (c *Config) validateMachines() []error {
	var out []error
	bad := func(format string, args ...any) {
		out = append(out, fmt.Errorf("config.yaml: machine "+format, args...))
	}
	for _, m := range c.Machines {
		if m.Name == "jeff" || m.Name == "loop" {
			bad("%s: jeff and loop are who a trunk's merge names: give the machine "+
				"another name", m.Name)
		}
		for _, r := range m.Repositories {
			if _, err := c.Repository(r); err != nil {
				bad("%s lists %s, which repositories does not", m.Name, r)
			}
		}
	}
	return out
}

// merger reports whether a trunk's merge names one who merges.
func (c *Config) merger(merge string) bool {
	_, err := hosts.Find(c.Machines, merge)
	return err == nil || slices.Contains([]string{"", "jeff", "loop"}, merge)
}

func or(n, def int) int {
	if n == 0 {
		return def
	}
	return n
}

// InProgress is how many started items may be open at once.
func (c *Config) InProgress() int { return or(c.Limits.InProgress, defaultInProgress) }

// FailedInARow is how many fail marks of one step in a row ask Jeff.
func (c *Config) FailedInARow() int { return or(c.Limits.FailedInARow, defaultFailedInARow) }

// isHost reports whether the worker is a native machine's.
func isHost(worker string) bool { return strings.HasPrefix(worker, "host:") }

// MachinePrefix starts the kind of a machine's wrapper, the worker
// machine:<machine>/<machine>.<run>, which takes only the merges of the
// trunks config.yaml gives its machine.
const MachinePrefix = "machine:"

// Steps is how many steps one session of the worker's kind may take:
// native_steps in a native session (a host worker), run_steps otherwise, a
// machine's wrapper included.
func (c *Config) Steps(worker string) int {
	if isHost(worker) {
		return or(c.Limits.NativeSteps, defaultNativeSteps)
	}
	return or(c.Limits.RunSteps, defaultRunSteps)
}

// Lease is how long a claim by the worker lasts: 120 minutes, or 1200 for
// a native session's (a host worker's), unless config.yaml sets it.
func (c *Config) Lease(worker string) time.Duration {
	minutes := or(c.LeaseMinutes, defaultLease)
	if isHost(worker) {
		minutes = or(c.HostLeaseMinutes, defaultHostLease)
	}
	return time.Duration(minutes) * time.Minute
}

var repositoryRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// validate returns what is wrong with the configuration on its own.
func (c *Config) validate() []error {
	var out []error
	bad := func(format string, args ...any) {
		out = append(out, fmt.Errorf("config.yaml: "+format, args...))
	}
	if len(c.Repositories) == 0 {
		bad("no repositories: list every repository an item may name")
	}
	for i, r := range c.Repositories {
		if !repositoryRe.MatchString(r.Name) {
			bad("repository %q is not <owner>/<name>", r.Name)
		}
		if slices.ContainsFunc(c.Repositories[:i], func(o Repository) bool {
			return o.Name == r.Name
		}) {
			bad("repository %s is listed twice: keep one entry", r.Name)
		}
		if len(r.Trunks) == 0 {
			bad("repository %s has no trunks: name at least its default", r.Name)
		}
		for j, t := range r.Trunks {
			if t.Name == "" {
				bad("repository %s: trunk %d has no name", r.Name, j+1)
			}
			if !c.merger(t.Merge) {
				bad("repository %s: trunk %s: merge is jeff, loop or a machine "+
					"of machines, not %q", r.Name, t.Name, t.Merge)
			}
			if slices.ContainsFunc(r.Trunks[:j], func(o Trunk) bool {
				return o.Name == t.Name
			}) {
				bad("repository %s lists trunk %s twice", r.Name, t.Name)
			}
		}
	}
	out = append(out, hosts.Validate(c.Machines)...)
	out = append(out, c.validateMachines()...)
	for name, n := range map[string]int{"limits.in_progress": c.Limits.InProgress,
		"limits.failed_in_a_row":  c.Limits.FailedInARow,
		"limits.run_steps":        c.Limits.RunSteps,
		"limits.native_steps":     c.Limits.NativeSteps,
		"lease_minutes":           c.LeaseMinutes,
		"host_lease_minutes":      c.HostLeaseMinutes,
		"red_main.estimate_code":  c.RedMain.EstimateCode,
		"red_main.estimate_tests": c.RedMain.EstimateTests,
		"red_main.diff_code":      c.RedMain.DiffCode,
		"red_main.diff_tests":     c.RedMain.DiffTests} {
		if n < 0 {
			bad("%s is %d: give a positive number, or leave it out for the default",
				name, n)
		}
	}
	return out
}
