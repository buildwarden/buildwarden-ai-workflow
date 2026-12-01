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

// Config is config.yaml.
type Config struct {
	// Paused: unattended workers are offered nothing.
	Paused bool `yaml:"paused"`
	// Repositories are every repository an item may name.
	Repositories []Repository    `yaml:"repositories"`
	Machines     []hosts.Machine `yaml:"machines,omitempty"`
	Limits       Limits          `yaml:"limits,omitempty"`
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
// jeff, which "" also means, or loop.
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

// MergeBy says who merges the work entry's pull request: "jeff", or
// "cloud" on a trunk configured merge: loop. A trunk the repository does
// not list is an error.
func (c *Config) MergeBy(w item.Work) (string, error) {
	r, err := c.Repository(w.Repository)
	if err != nil {
		return "", err
	}
	for _, t := range r.Trunks {
		if t.Name != w.Trunk {
			continue
		}
		if t.Merge == "loop" {
			return "cloud", nil
		}
		return "jeff", nil
	}
	return "", fmt.Errorf("config.yaml lists no trunk %q for %s: Jeff adds it under the "+
		"repository's trunks", w.Trunk, w.Repository)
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

// Steps is how many steps one session of the worker's kind may take:
// native_steps on a machine, run_steps otherwise.
func (c *Config) Steps(worker string) int {
	if isHost(worker) {
		return or(c.Limits.NativeSteps, defaultNativeSteps)
	}
	return or(c.Limits.RunSteps, defaultRunSteps)
}

// Lease is how long a claim by the worker lasts: 120 minutes, or 1200 for
// a machine's, unless config.yaml sets it.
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
			if !slices.Contains([]string{"", "jeff", "loop"}, t.Merge) {
				bad("repository %s: trunk %s: merge is jeff or loop, not %q",
					r.Name, t.Name, t.Merge)
			}
			if slices.ContainsFunc(r.Trunks[:j], func(o Trunk) bool {
				return o.Name == t.Name
			}) {
				bad("repository %s lists trunk %s twice", r.Name, t.Name)
			}
		}
	}
	out = append(out, hosts.Validate(c.Machines)...)
	for _, m := range c.Machines {
		for _, r := range m.Repositories {
			if _, err := c.Repository(r); err != nil {
				bad("machine %s lists %s, which repositories does not", m.Name, r)
			}
		}
	}
	for name, n := range map[string]int{"limits.in_progress": c.Limits.InProgress,
		"limits.failed_in_a_row": c.Limits.FailedInARow,
		"limits.run_steps":       c.Limits.RunSteps,
		"limits.native_steps":    c.Limits.NativeSteps,
		"lease_minutes":          c.LeaseMinutes,
		"host_lease_minutes":     c.HostLeaseMinutes} {
		if n < 0 {
			bad("%s is %d: give a positive number, or leave it out for the default",
				name, n)
		}
	}
	return out
}
