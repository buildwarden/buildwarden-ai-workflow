package main

// The fixture the command tests run on: a product repository o/r on a bare
// remote, its clone and worktrees, the state branch with its checkout, and
// a GitHub that answers gh from memory. Commands run in this process,
// through run, exactly as main runs them.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/gh"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

const (
	fakeGHEnv = "WF_FAKE_GH"
	fakeGHOut = "WF_FAKE_GH_OUT"
	fakeGHErr = "WF_FAKE_GH_FAIL"
)

// TestMain lets the test binary stand in for gh: run with fakeGHEnv set, it
// prints fakeGHOut, or fails with fakeGHErr.
func TestMain(m *testing.M) {
	if os.Getenv(fakeGHEnv) == "1" {
		if fail := os.Getenv(fakeGHErr); fail != "" {
			fmt.Fprint(os.Stderr, fail)
			os.Exit(1)
		}
		fmt.Print(os.Getenv(fakeGHOut))
		os.Exit(0)
	}
	os.Exit(m.Run())
}

const profileText = `version: 1
trunk: main
fast_gate: [[git, --version]]
native:
  unaffected:
    qemu-any: [driver/hyperv/, docs/]
    windows-hyperv: [driver/qemu/, docs/]
  checks:
    windows-hyperv: [tools/native/hyperv/]
triggers:
  seam: [specs/]
`

const configText = `paused: false
repositories:
  - name: o/r
    profile: loop-profile.yaml
    trunks:
      - {name: main}
      - {name: program/x, merge: loop}
machines:
  - {name: mac, hosts: [qemu-any], repositories: [o/r]}
  - {name: win, hosts: [windows-hyperv], repositories: [o/r]}
limits: {failed_in_a_row: 3}
`

type fixture struct {
	t      *testing.T
	root   string
	clock  time.Time
	github *github
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v: %s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, text string, path ...string) {
	t.Helper()
	file := filepath.Join(path...)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// read is the file's text.
func read(t *testing.T, path ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": os.DevNull,
		"GIT_CONFIG_SYSTEM": os.DevNull, "GIT_AUTHOR_NAME": "t",
		"GIT_AUTHOR_EMAIL": "t@example.com", "GIT_COMMITTER_NAME": "t",
		"GIT_COMMITTER_EMAIL": "t@example.com"} {
		t.Setenv(k, v)
	}
	root := t.TempDir()
	f := &fixture{t: t, root: root, clock: time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)}
	f.github = &github{f: f, prs: map[string]*gh.PR{}, ci: map[string]string{},
		required: []string{"ci-ok"}}

	remote, seed := filepath.Join(root, "remote", "o", "r.git"), filepath.Join(root, "seed")
	git(t, root, "init", "-q", "--bare", "-b", "main", remote)
	git(t, root, "init", "-q", "-b", "main", seed)
	write(t, profileText, seed, "loop-profile.yaml")
	for _, p := range []string{"README.md", "cmd/main.go", "driver/hyperv/h.go",
		"driver/qemu/q.go", "specs/s.md", "docs/guide.md"} {
		write(t, p+"\n", seed, p)
	}
	git(t, seed, "add", "-A")
	git(t, seed, "commit", "-q", "-m", "seed")
	git(t, seed, "push", "-q", remote, "main", "main:program/x")
	git(t, root, "clone", "-q", remote, filepath.Join(root, "checkouts", "o", "r"))

	loop, queue := filepath.Join(root, "loop.git"), filepath.Join(root, "queue-seed")
	git(t, root, "init", "-q", "--bare", "-b", "main", loop)
	git(t, root, "init", "-q", "-b", "queue", queue)
	write(t, configText, queue, "config.yaml")
	git(t, queue, "add", "-A")
	git(t, queue, "commit", "-q", "-m", "queue")
	git(t, queue, "push", "-q", loop, "queue")
	git(t, root, "clone", "-q", "-b", "queue", loop, f.state())
	return f
}

func (f *fixture) state() string { return filepath.Join(f.root, "state") }

func (f *fixture) worktree(name string) string {
	return filepath.Join(f.root, "scratch", "o", "r", name)
}

// wf runs one wf command and returns its standard output, its standard
// error and its exit status. Each command is a minute after the last.
func (f *fixture) wf(args ...string) (stdout, stderr string, code int) {
	f.t.Helper()
	f.clock = f.clock.Add(time.Minute)
	var out, errs bytes.Buffer
	e := &env{stdout: &out, stderr: &errs, now: func() time.Time { return f.clock },
		gh: gh.Client{Command: f.github.command}}
	code = run(e, append([]string{"-state", f.state(), "-checkouts",
		filepath.Join(f.root, "checkouts"), "-scratch", filepath.Join(f.root, "scratch")},
		args...))
	return out.String(), errs.String(), code
}

// ok runs a command that must succeed and returns what it printed.
func (f *fixture) ok(args ...string) string {
	f.t.Helper()
	out, errs, code := f.wf(args...)
	if code != 0 {
		f.t.Fatalf("wf %s: exit %d\n%s%s", strings.Join(args, " "), code, out, errs)
	}
	return out
}

// file is wf new in a sitting with Jeff; args are the item and its flags.
func (f *fixture) file(args ...string) string {
	f.t.Helper()
	return f.ok(append(append([]string{"new"}, args...), "-worker", "jeff")...)
}

// exits runs a command that must end with the exit status and say want, on
// either stream.
func (f *fixture) exits(code int, want string, args ...string) string {
	f.t.Helper()
	out, errs, got := f.wf(args...)
	if got != code || !strings.Contains(out+errs, want) {
		f.t.Fatalf("wf %s: exit %d, want %d saying %q\n%s%s", strings.Join(args, " "), got,
			code, want, out, errs)
	}
	return out + errs
}

// push changes the paths on the item's branch, in its worktree, and pushes;
// it creates the worktree from the trunk when it is not there.
func (f *fixture) push(name, trunk string, paths ...string) string {
	f.t.Helper()
	dir := f.worktree(name)
	if _, err := os.Stat(dir); err != nil {
		clone := filepath.Join(f.root, "checkouts", "o", "r")
		git(f.t, clone, "fetch", "-q", "origin")
		git(f.t, clone, "worktree", "add", "-q", "-b", "feat/"+name, dir, "origin/"+trunk)
	}
	for _, p := range paths {
		write(f.t, fmt.Sprintf("%s at %s\n", p, f.clock.Format(time.RFC3339)), dir, p)
		f.clock = f.clock.Add(time.Second)
	}
	git(f.t, dir, "add", "-A")
	git(f.t, dir, "commit", "-q", "-m", "change "+strings.Join(paths, " "))
	git(f.t, dir, "push", "-q", "origin", "feat/"+name)
	return git(f.t, dir, "rev-parse", "HEAD")
}

// next is what wf next offers the worker, as "item step" pairs.
func (f *fixture) next(worker string) []string {
	f.t.Helper()
	out, errs, code := f.wf("next", "-worker", worker, "-all")
	if code != 0 && code != 3 {
		f.t.Fatalf("wf next -worker %s: exit %d\n%s%s", worker, code, out, errs)
	}
	var offers []string
	for line := range strings.Lines(out) {
		if parts := strings.Split(line, "\t"); code == 0 && len(parts) == 3 {
			offers = append(offers, parts[0]+" "+parts[1])
		}
	}
	return offers
}

// wantNext fails unless the worker is offered exactly the steps.
func (f *fixture) wantNext(worker string, want ...string) {
	f.t.Helper()
	if got := f.next(worker); strings.Join(got, ", ") != strings.Join(want, ", ") {
		f.t.Fatalf("wf next -worker %s offers %q; want %q", worker, got, want)
	}
}

// wantState fails unless wf status gives the item the state.
func (f *fixture) wantState(name, state string) string {
	f.t.Helper()
	out := f.ok("status", name)
	if !strings.HasPrefix(out, "# "+name+": "+state+"\n") {
		f.t.Fatalf("wf status %s: want state %s\n%s", name, state, out)
	}
	return out
}

// take claims the step for the worker, which wf next must offer it.
func (f *fixture) take(worker, name, step string) {
	f.t.Helper()
	f.ok("claim", name, step, "-worker", worker)
}

// item is the open item's file as the state checkout has it.
func (f *fixture) item(name string) *item.Item {
	f.t.Helper()
	it, err := item.Load(filepath.Join(f.state(), "items", name+".yaml"))
	if err != nil {
		f.t.Fatal(err)
	}
	return it
}

// github is the fixture's GitHub: pull requests, the checks of a commit and
// a trunk's required checks. A pull request's head follows its branch on
// the remote, and a commit's check has succeeded unless ci says otherwise.
type github struct {
	f        *fixture
	prs      map[string]*gh.PR // "<number>"
	ci       map[string]string // commit → "name\tstatus\tconclusion" lines
	required []string
}

// open is gh pr create --draft.
func (g *github) open(name, base string) *gh.PR {
	pr := &gh.PR{Number: len(g.prs) + 1, Base: base, Branch: "feat/" + name,
		Mergeable: "clean", Draft: true}
	g.prs[strconv.Itoa(pr.Number)] = pr
	return pr
}

// command is gh.Client's Command: it answers in this process and hands the
// answer to a child that prints it.
func (g *github) command(_ string, args ...string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	out, err := g.answer(args)
	cmd.Env = append(os.Environ(), fakeGHEnv+"=1", fakeGHOut+"="+out)
	if err != nil {
		cmd.Env = append(cmd.Env, fakeGHErr+"="+err.Error())
	}
	return cmd
}

func (g *github) answer(args []string) (string, error) {
	remote := filepath.Join(g.f.root, "remote", "o", "r.git")
	line := strings.Join(args, " ")
	path := args[1]
	for _, a := range args[1:] {
		if strings.HasPrefix(a, "repos/") {
			path = a
		}
	}
	parts := strings.Split(strings.TrimPrefix(path, "repos/o/r/"), "/")
	switch {
	case strings.HasPrefix(parts[0], "pulls?"):
		var open []string
		for n, pr := range g.prs {
			branch := strings.ReplaceAll(pr.Branch, "/", "%2F")
			if !pr.Merged && strings.Contains(parts[0], "head=o%3A"+branch+"&") {
				open = append(open, n)
			}
		}
		return strings.Join(open, "\n"), nil
	case parts[0] == "pulls" && len(parts) == 2:
		pr := g.prs[parts[1]]
		if pr == nil {
			return "", fmt.Errorf("HTTP 404: no pull request %s", parts[1])
		}
		if !pr.Merged {
			pr.Head = git(g.f.t, remote, "rev-parse", "refs/heads/"+pr.Branch)
		}
		data, err := json.Marshal(pr)
		return string(data), err
	case parts[0] == "pulls" && strings.Contains(line, "-X PUT"):
		pr := g.prs[parts[1]]
		if !strings.Contains(line, "sha="+pr.Head) {
			return "", fmt.Errorf("HTTP 409: the head is not %s", pr.Head)
		}
		pr.Merged, pr.MergeCommit = true, "merge-of-"+pr.Head
		return pr.MergeCommit, nil
	case parts[0] == "commits":
		if runs, ok := g.ci[parts[1]]; ok {
			return runs, nil
		}
		return "ci-ok\tcompleted\tsuccess", nil
	case parts[0] == "rules":
		return strings.Join(g.required, "\n"), nil
	}
	return "", fmt.Errorf("the fake GitHub does not answer gh %s", line)
}
