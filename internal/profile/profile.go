// Package profile reads a product repository's loop profile: its gates, its
// native commands, the paths that cannot reach each host, the paths of each
// host's own checks, and the paths
// whose change requires Jeff's final design review (DESIGN.md,
// "Configuration"). A key the file leaves out is none: its field is the zero
// value, never a default taken from another repository.
package profile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Version is the profile format this wf reads.
const Version = 1

// Profile is a profile file.
type Profile struct {
	Version int `yaml:"version"`
	// Trunk repeats the repository's first trunk in config.yaml, which is
	// the one wf uses; CheckTrunk fails a file that differs from it.
	Trunk string `yaml:"trunk"`
	// FastGate is the commands run at the head, each an argv that must
	// exit 0.
	FastGate [][]string `yaml:"fast_gate"`
	// PlatformGate is run for another system's build-tagged files.
	PlatformGate PlatformGate `yaml:"platform_gate"`
	// ToolchainCheck is the native install's check of the toolchain.
	ToolchainCheck []string `yaml:"toolchain_check"`
	Native         Native   `yaml:"native"`
	Triggers       Triggers `yaml:"triggers"`
}

// PlatformGate is the profile's platform_gate key: Command is run once more
// with GOOS=<os> for each of GOOS, the host's apart, whose build-tagged Go
// files the branch changes.
type PlatformGate struct {
	GOOS    []string `yaml:"goos"`
	Command []string `yaml:"command"`
}

// Native is the profile's native key, each map keyed by host name.
type Native struct {
	// Prepare and Check are the commands run for a host before a session
	// and at install.
	Prepare map[string][][]string `yaml:"prepare"`
	Check   map[string][][]string `yaml:"check"`
	// Required are the hosts a change to this repository always owes a run
	// of, when a changed path can reach them (Requires).
	Required []string `yaml:"required"`
	// Unaffected lists, for a host, the paths that cannot reach it. A host
	// with no entry is reached by every change.
	Unaffected map[string][]string `yaml:"unaffected"`
	// Checks lists, for a host, the paths of its validation program and the
	// program's tests: a round after a change only under them may re-run
	// just the cases the change reaches. A host with no entry re-runs the
	// whole suite after any change.
	Checks map[string][]string `yaml:"checks"`
}

// Triggers lists, for each kind, the paths whose change requires Jeff's
// final design review.
type Triggers struct {
	Seam     []string `yaml:"seam"`
	Security []string `yaml:"security"`
	Surface  []string `yaml:"surface"`
}

// Paths is each trigger kind that is raised by paths, with its list.
func (t Triggers) Paths() map[string][]string {
	return map[string][]string{"seam": t.Seam, "security": t.Security,
		"surface": t.Surface}
}

// Parse reads a profile file. name is what an error names: the file's path
// and the revision it was read at. A file that does not parse, has a key
// this format does not have, a version this wf does not read, an empty
// command or an empty path is an error, never read as none.
func Parse(name string, data []byte) (*Profile, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var p Profile
	if err := dec.Decode(&p); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("profile file %s is empty: give it version: 1",
				name)
		}
		return nil, fmt.Errorf("profile file %s: %v", name, err)
	}
	if p.Version != Version {
		return nil, fmt.Errorf("profile file %s: version %d is not one this wf reads "+
			"(it reads %d)", name, p.Version, Version)
	}
	if err := p.check(); err != nil {
		return nil, fmt.Errorf("profile file %s: %v", name, err)
	}
	return &p, nil
}

// check refuses what would otherwise be read as something else: an empty
// command, an empty path, and half a platform gate.
func (p *Profile) check() error {
	commands := map[string][][]string{"fast_gate": p.FastGate}
	for host, cs := range p.Native.Prepare {
		commands["native.prepare."+host] = cs
	}
	for host, cs := range p.Native.Check {
		commands["native.check."+host] = cs
	}
	for key, cs := range commands {
		for _, argv := range cs {
			if len(argv) == 0 || argv[0] == "" {
				return fmt.Errorf("%s has an empty command: name its words", key)
			}
		}
	}
	if (len(p.PlatformGate.GOOS) == 0) != (len(p.PlatformGate.Command) == 0) {
		return errors.New("platform_gate needs both goos and command, or neither")
	}
	paths := map[string][]string{}
	for kind, ps := range p.Triggers.Paths() {
		paths["triggers."+kind] = ps
	}
	for host, ps := range p.Native.Unaffected {
		paths["native.unaffected."+host] = ps
	}
	for host, ps := range p.Native.Checks {
		paths["native.checks."+host] = ps
	}
	for key, ps := range paths {
		for _, e := range ps {
			if e == "" || strings.HasPrefix(e, "/") {
				return fmt.Errorf("%s: %q is not a path from the repository root",
					key, e)
			}
		}
	}
	return nil
}

// CheckTrunk fails a profile whose trunk differs from the repository's
// first trunk in config.yaml, which is the one wf uses. A file that leaves
// trunk out repeats nothing and passes.
func (p *Profile) CheckTrunk(name, firstTrunk string) error {
	if p.Trunk != "" && p.Trunk != firstTrunk {
		return fmt.Errorf("profile file %s gives trunk %q, but the repository's first "+
			"trunk in config.yaml is %q, which wf uses: make them equal", name,
			p.Trunk, firstTrunk)
	}
	return nil
}

// Match reports whether a path entry of paths matches the path p: an entry
// ending in "/" matches everything under it, any other entry that file.
func Match(paths []string, p string) bool {
	return slices.ContainsFunc(paths, func(entry string) bool {
		if strings.HasSuffix(entry, "/") {
			return strings.HasPrefix(p, entry)
		}
		return p == entry
	})
}

// Reaches returns the changed paths that can reach the host: those not
// under native.unaffected.<host>. mapped is false when the profile has no
// entry for the host; every change then reaches it, and the caller says so.
func (p *Profile) Reaches(host string, changed []string) (reached []string, mapped bool) {
	unaffected, mapped := p.Native.Unaffected[host]
	for _, c := range changed {
		if !Match(unaffected, c) {
			reached = append(reached, c)
		}
	}
	return reached, mapped
}

// Requires returns the hosts of native.required that a changed path can
// reach, in the profile's order.
func (p *Profile) Requires(changed []string) []string {
	var out []string
	for _, host := range p.Native.Required {
		if reached, _ := p.Reaches(host, changed); len(reached) > 0 {
			out = append(out, host)
		}
	}
	return out
}

// Outside returns the changed paths outside the host's native.checks: those
// that make a round of the host re-run its whole suite. mapped is false when
// the profile has no entry for the host; every change is then outside it.
func (p *Profile) Outside(host string, changed []string) (outside []string, mapped bool) {
	checks, mapped := p.Native.Checks[host]
	for _, c := range changed {
		if !Match(checks, c) {
			outside = append(outside, c)
		}
	}
	return outside, mapped
}

// Triggered returns, for each trigger kind whose paths the change touches,
// the changed paths that touch them. A kind nothing touches has no entry.
func (p *Profile) Triggered(changed []string) map[string][]string {
	out := map[string][]string{}
	for kind, paths := range p.Triggers.Paths() {
		for _, c := range changed {
			if Match(paths, c) {
				out[kind] = append(out[kind], c)
			}
		}
	}
	return out
}
