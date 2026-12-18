package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/hosts"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/profile"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/repo"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/store"
)

// cmdNative is the native wrapper's and the installers' reading of the
// repositories a machine lists in config.yaml.
//
//   - -clones prints, for each, "<owner>/<name>" and its trunks, the first
//     one first, tab-separated: the clones the wrapper resets.
//   - -prepare runs, for each host the machine serves, the native.prepare
//     commands of each listed repository's profile, in its clone, their
//     output on stderr. It prints "prepared\t<host>\t<what>" or, for a
//     command that fails, "stale\t<host>\t<cause>": the session skips that
//     host. It fails only when it cannot run at all.
//   - -check is the install check: each clone is there, names its
//     repository and is clean; each profile's toolchain_check passes; each
//     served host's native.check runs, a failure a warning (native.prepare
//     rebuilds the asset). Nothing is cloned or installed.
//   - -settings prints the session's Claude Code settings: the shared
//     native/settings.native.json with the machine's own
//     native/machines/<machine>.json, if any, applied (nativeSettings).
func cmdNative(e *env, o *opts, _ []string) error {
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
	switch fmt.Sprint(o.clones, o.prepare, o.check, o.settings) {
	case "true false false false":
		return e.nativeClones(s, m)
	case "false true false false":
		return e.nativePrepare(s, m)
	case "false false true false":
		return e.nativeCheck(s, m)
	case "false false false true":
		return e.nativeSettings(m.Name)
	}
	return usagef("wf native: give -clones, -prepare, -check or -settings, one of them")
}

// nativeClones is wf native -clones.
func (e *env) nativeClones(s *store.State, m *hosts.Machine) error {
	for _, r := range m.Repositories {
		entry, err := s.Config.Repository(r)
		if err != nil {
			return err
		}
		line := r
		for _, t := range entry.Trunks {
			line += "\t" + t.Name
		}
		fmt.Fprintln(e.stdout, line)
	}
	return nil
}

// listed is one repository the machine lists: its clone, and its profile as
// its first trunk has it on the remote, nil when config.yaml names none.
type listed struct {
	name, dir string
	profile   *profile.Profile
}

func (e *env) listed(s *store.State, m *hosts.Machine, only []string) ([]listed, error) {
	w := e.worldOf(s)
	var out []listed
	for _, r := range m.Repositories {
		if only != nil && !slices.Contains(only, r) {
			continue
		}
		entry, err := s.Config.Repository(r)
		if err != nil {
			return nil, err
		}
		p, err := w.profile(item.Work{Repository: r, Trunk: entry.Trunks[0].Name})
		if err != nil {
			return nil, err
		}
		dir := filepath.Join(e.checkouts, filepath.FromSlash(r))
		out = append(out, listed{name: r, dir: dir, profile: p})
	}
	return out, nil
}

// runIn runs one command in dir, through its script's interpreter on
// Windows, its output on wf's stderr: wf's stdout carries only its report
// lines. A failure's error is its cause on one line.
func (e *env) runIn(dir string, argv []string) error {
	argv, err := interpreter(runtime.GOOS, dir, argv, exec.LookPath)
	if err == nil {
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir = dir
		cmd.Stdout, cmd.Stderr = e.stderr, e.stderr
		err = cmd.Run()
	}
	if err != nil {
		return errors.New(strings.Join(strings.Fields(err.Error()), " "))
	}
	return nil
}

// interpreter returns the command to run for argv on goos. Windows has no
// #! exec, so there, when argv[0] names a file (relative to dir) whose first
// line starts with #!, the command is that line's interpreter, found on PATH
// by its base name with env skipped and at most one argument kept, followed
// by argv. That is what the kernel does elsewhere, so a profile command
// means the same on every machine.
func interpreter(goos, dir string, argv []string,
	lookPath func(string) (string, error),
) ([]string, error) {
	if goos != "windows" {
		return argv, nil
	}
	file := argv[0]
	if !filepath.IsAbs(file) {
		file = filepath.Join(dir, file)
	}
	f, err := os.Open(file)
	if err != nil {
		return argv, nil
	}
	defer func() { _ = f.Close() }()
	first, _ := bufio.NewReader(f).ReadString('\n')
	line, ok := strings.CutPrefix(first, "#!")
	if !ok {
		return argv, nil
	}
	fields := strings.Fields(line)
	if len(fields) > 0 && path.Base(fields[0]) == "env" {
		fields = fields[1:]
	}
	if len(fields) == 0 {
		return nil, fmt.Errorf("%s: its #! line names no interpreter", argv[0])
	}
	name := path.Base(fields[0])
	found, err := lookPath(name)
	if err != nil {
		return nil, fmt.Errorf("%s: its interpreter %s is not on PATH", argv[0], name)
	}
	return slices.Concat([]string{found}, fields[1:min(len(fields), 2)], argv), nil
}

// nativePrepare is wf native -prepare. A host's prepare that fails stales
// only that host for the run.
func (e *env) nativePrepare(s *store.State, m *hosts.Machine) error {
	ls, err := e.listed(s, m, nil)
	if err != nil {
		return err
	}
	for _, h := range m.Hosts {
		for _, l := range ls {
			if l.profile == nil {
				continue
			}
			for _, argv := range l.profile.Native.Prepare[h] {
				what := strings.Join(argv, " ") + " in " + l.name
				if err := e.runIn(l.dir, argv); err != nil {
					fmt.Fprintf(e.stdout, "stale\t%s\t%s failed "+
						"(native.prepare): %v\n", h, what, err)
					break
				}
				fmt.Fprintf(e.stdout, "prepared\t%s\t%s\n", h, what)
			}
		}
	}
	return nil
}

// nativeCheck is wf native -check. It prints ok, warn and FAIL lines and
// fails when any check does.
func (e *env) nativeCheck(s *store.State, m *hosts.Machine) error {
	problems := 0
	report := func(ok bool, format string, a ...any) {
		word := "ok  "
		if !ok {
			word = "FAIL"
			problems++
		}
		fmt.Fprintf(e.stdout, "  %s  %s\n", word, fmt.Sprintf(format, a...))
	}
	var present []string
	for _, r := range m.Repositories {
		clone, err := repo.At(e.checkouts, r)
		if err != nil {
			report(false, "%v, and install its toolchain", err)
			continue
		}
		git := func(args ...string) string {
			cmd := exec.Command("git", args...)
			cmd.Dir = clone.Dir
			out, err := cmd.Output()
			if err != nil {
				return "git " + args[0] + ": " + err.Error()
			}
			return strings.TrimSpace(string(out))
		}
		url := git("remote", "get-url", "origin")
		bare := strings.TrimSuffix(filepath.ToSlash(url), ".git")
		named := strings.HasSuffix(bare, "/"+r) || strings.HasSuffix(bare, ":"+r)
		report(named, "the clone %s has origin %s", filepath.ToSlash(clone.Dir), url)
		report(git("status", "--porcelain", "--untracked-files=no") == "",
			"the clone of %s is clean", r)
		if named {
			present = append(present, r)
		}
	}
	ls, err := e.listed(s, m, present)
	if err != nil {
		return err
	}
	for _, l := range ls {
		if l.profile == nil {
			continue
		}
		if tc := l.profile.ToolchainCheck; len(tc) > 0 {
			err := e.runIn(l.dir, tc)
			report(err == nil, "%s toolchain: %s%s", l.name, strings.Join(tc, " "),
				because(err))
		}
		for _, h := range m.Hosts {
			for _, argv := range l.profile.Native.Check[h] {
				word := "ok  "
				err := e.runIn(l.dir, argv)
				if err != nil {
					word = "warn"
				}
				fmt.Fprintf(e.stdout, "  %s  %s %s: %s%s\n", word, l.name, h,
					strings.Join(argv, " "), because(err))
			}
		}
	}
	if problems > 0 {
		return fmt.Errorf("%d problems", problems)
	}
	return nil
}

// because is ": <cause>" for a failed command, empty for one that passed.
func because(err error) string {
	if err == nil {
		return ""
	}
	return ": " + err.Error()
}
