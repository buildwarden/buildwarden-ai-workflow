// Package gate runs a profile's gates in a checkout: the fast gate's
// commands, and the platform gate for each other system whose build-tagged
// Go files a change touches (DESIGN.md, "Configuration"). wf mark build runs
// them, so a gate is never left to the agent that made the change. Every
// command is told the trunk its item targets, in TrunkEnv.
package gate

import (
	"errors"
	"fmt"
	"go/build/constraint"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/profile"
)

// TrunkEnv is the environment variable every gate command is run with: the
// name of the trunk the item's work entry targets, as config.yaml has it.
// It says which trunk and nothing else; what a repository's gate does with
// it (a diff's base, say) is that repository's.
const TrunkEnv = "WF_TRUNK"

// tail is how much of a command's output a Result keeps.
const tail = 2000

// Result is one command's outcome: its words, with the environment added
// to them first, whether it exited 0, and the end of its output.
type Result struct {
	Name   string
	OK     bool
	Output string
}

// Fast runs each fast_gate command of the profile in dir, in order, all of
// them whatever fails, with TrunkEnv set to trunk.
func Fast(dir, trunk string, p *profile.Profile) []Result {
	var out []Result
	for _, argv := range p.FastGate {
		out = append(out, command(dir, argv, TrunkEnv+"="+trunk))
	}
	return out
}

// Platform runs the platform gate's command in dir with TrunkEnv set to
// trunk and GOOS=<os>, for each listed system, the host's apart, that a
// changed Go file is build-tagged for. changed are paths from dir's root;
// one that dir no longer has was deleted and counts for nothing. A system
// no changed file is tagged for adds no result.
func Platform(dir, trunk string, g profile.PlatformGate, changed []string) ([]Result, error) {
	if len(g.GOOS) == 0 || len(g.Command) == 0 {
		return nil, nil
	}
	touched := map[string]bool{}
	for _, p := range changed {
		if !strings.HasSuffix(p, ".go") {
			continue
		}
		text, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("platform gate: %v", err)
		}
		for _, goos := range taggedFor(p, string(text), g.GOOS) {
			touched[goos] = true
		}
	}
	var out []Result
	for _, goos := range g.GOOS {
		if touched[goos] && goos != runtime.GOOS {
			out = append(out, command(dir, g.Command, TrunkEnv+"="+trunk,
				"GOOS="+goos))
		}
	}
	return out, nil
}

// command runs one command in dir with env added to the environment and to
// the result's name.
func command(dir string, argv []string, env ...string) Result {
	r := Result{Name: strings.Join(append(slices.Clone(env), argv...), " ")}
	if len(argv) == 0 {
		r.Output = "an empty command: remove it from the profile or name its words"
		return r
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	if len(out) > tail {
		out = out[len(out)-tail:]
	}
	r.OK = err == nil
	r.Output = strings.TrimSpace(string(out))
	if err != nil && r.Output == "" {
		r.Output = err.Error()
	}
	return r
}

// unixOS are the systems the build tag unix stands for among those a
// profile is likely to list.
var unixOS = []string{"aix", "android", "darwin", "dragonfly", "freebsd", "illumos",
	"ios", "linux", "netbsd", "openbsd", "solaris"}

// taggedFor returns which of the systems in list a Go file is build-tagged
// for: by its name's _<os> suffix, or by a //go:build line that names a
// system and can hold on that one. A file with neither is every
// platform's, which the fast gate covers on the host, and returns none.
func taggedFor(name, text string, list []string) []string {
	if goos := nameOS(name, list); goos != "" {
		return []string{goos}
	}
	expr := buildLine(text)
	if expr == nil {
		return nil
	}
	var out []string
	for _, goos := range list {
		named := false
		eval := func(other bool) bool {
			return expr.Eval(func(tag string) bool {
				switch {
				case tag == "unix":
					named = true
					return slices.Contains(unixOS, goos)
				case slices.Contains(list, tag) || slices.Contains(unixOS, tag):
					named = true
					return tag == goos
				}
				return other
			})
		}
		// A tag that is not a system (an architecture, cgo) may be either.
		if (eval(true) || eval(false)) && named {
			out = append(out, goos)
		}
	}
	return out
}

// nameOS is the system a Go file's name restricts it to, as go build reads
// it: x_<os>.go, x_<os>_<arch>.go, and either before _test.
func nameOS(name string, list []string) string {
	base := strings.TrimSuffix(strings.TrimSuffix(path.Base(name), ".go"), "_test")
	parts := strings.Split(base, "_")
	for _, i := range []int{len(parts) - 1, len(parts) - 2} {
		if i >= 1 && slices.Contains(list, parts[i]) {
			return parts[i]
		}
	}
	return ""
}

// buildLine is the file's //go:build constraint, nil when it has none. The
// line stands before the package clause.
func buildLine(text string) constraint.Expr {
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package ") {
			return nil
		}
		if constraint.IsGoBuild(line) {
			expr, err := constraint.Parse(line)
			if err != nil {
				return nil
			}
			return expr
		}
	}
	return nil
}
