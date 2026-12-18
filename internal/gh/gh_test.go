package gh

import (
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// ghOutEnv carries the output the fake gh prints, ghFailEnv what it prints
// to stderr before exiting 1, and ghHelperEnv marks the test binary's run
// as that fake.
const (
	ghOutEnv    = "WF_FAKE_GH_OUT"
	ghFailEnv   = "WF_FAKE_GH_FAIL"
	ghHelperEnv = "WF_FAKE_GH"
)

// TestMain lets the test binary stand in for gh: run with ghHelperEnv set,
// it prints ghOutEnv and exits.
func TestMain(m *testing.M) {
	if os.Getenv(ghHelperEnv) == "1" {
		if fail := os.Getenv(ghFailEnv); fail != "" {
			fmt.Fprint(os.Stderr, fail)
			os.Exit(1)
		}
		fmt.Print(os.Getenv(ghOutEnv))
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// fake is a Client whose gh prints what answer returns for the arguments
// it is run with, or fails with the text after "FAIL:". calls records each
// run's arguments.
func fake(answer func(args []string) string) (Client, *[][]string) {
	var calls [][]string
	return Client{Command: func(name string, args ...string) *exec.Cmd {
		calls = append(calls, append([]string{name}, args...))
		cmd := exec.Command(os.Args[0], "-test.run=^$")
		out := answer(args)
		env := ghOutEnv + "=" + out
		if msg, failed := strings.CutPrefix(out, "FAIL:"); failed {
			env = ghFailEnv + "=" + msg
		}
		cmd.Env = append(os.Environ(), ghHelperEnv+"=1", env)
		return cmd
	}}, &calls
}

// fixed is a fake that prints out whatever it is asked.
func fixed(out string) (Client, *[][]string) {
	return fake(func([]string) string { return out })
}

const open = `{"number":42,"base":"main","head":"abc123","branch":"feat/demo",` +
	`"mergeable":"clean","merge_commit":"","draft":true,"merged":false}`

// TestPR: PR reads the pull request over REST in one call, a null
// mergeable_state read as unknown and an unmerged one's test merge commit
// dropped, and refuses an answer that is not a whole pull request.
func TestPR(t *testing.T) {
	c, calls := fixed(open + "\n")
	got, err := c.PR("o/r", 42)
	want := PR{Number: 42, Base: "main", Head: "abc123", Branch: "feat/demo",
		Mergeable: "clean", Draft: true}
	if err != nil || got != want {
		t.Fatalf("PR = %+v, %v; want %+v", got, err, want)
	}
	args := (*calls)[0]
	if len(*calls) != 1 || strings.Join(args[:3], " ") != "gh api repos/o/r/pulls/42" {
		t.Fatalf("PR ran %v, want one gh api repos/o/r/pulls/42", *calls)
	}
	jq := args[len(args)-1]
	for _, field := range []string{`.mergeable_state // "unknown"`, "if .merged then",
		".head.sha", ".base.ref", ".draft"} {
		if !strings.Contains(jq, field) {
			t.Errorf("PR's --jq %q does not read %s", jq, field)
		}
	}
	merged := strings.NewReplacer(`"merge_commit":""`, `"merge_commit":"def456"`,
		`"merged":false`, `"merged":true`).Replace(open)
	c, _ = fixed(merged)
	if got, err := c.PR("o/r", 42); err != nil || !got.Merged || got.MergeCommit != "def456" {
		t.Errorf("a merged pull request: %+v, %v", got, err)
	}
	for _, out := range []string{"", "null", "main abc123 feat/demo clean",
		strings.Replace(open, `"merged":false`, `"merged":true`, 1),
		strings.Replace(open, `"head":"abc123"`, `"head":""`, 1),
		strings.Replace(open, `"number":42`, `"number":7`, 1),
		strings.Replace(open, `"draft":true`, `"draft":true,"extra":1`, 1)} {
		c, _ := fixed(out)
		if got, err := c.PR("o/r", 42); err == nil ||
			!strings.Contains(err.Error(), "gh api repos/o/r/pulls/42") {
			t.Errorf("%q: %+v, %v; want a refusal naming the REST call", out, got, err)
		}
	}
}

// TestRunError: a gh that fails is an error with its arguments and what it
// said, never an empty answer.
func TestRunError(t *testing.T) {
	c, _ := fixed("FAIL:HTTP 404: Not Found")
	_, err := c.PR("o/r", 42)
	if err == nil || !strings.Contains(err.Error(), "HTTP 404") ||
		!strings.Contains(err.Error(), "repos/o/r/pulls/42") {
		t.Errorf("a failing gh: %v", err)
	}
	if _, _, err := c.CI("o/r", "main", "abc"); err == nil {
		t.Error("CI read a failing gh as a state")
	}
	if n, err := c.Open("o/r", "feat/demo"); err == nil || n != 0 {
		t.Errorf("Open read a failing gh as %d", n)
	}
}

// TestOpen: Open returns the branch's one open pull request, 0 when it has
// none, and refuses two.
func TestOpen(t *testing.T) {
	c, calls := fixed("171\n")
	n, err := c.Open("o/r", "feat/demo x")
	if err != nil || n != 171 {
		t.Fatalf("Open = %d, %v", n, err)
	}
	if path := (*calls)[0][2]; path !=
		"repos/o/r/pulls?head=o%3Afeat%2Fdemo+x&state=open" {
		t.Errorf("Open asked %s", path)
	}
	c, _ = fixed("")
	if n, err := c.Open("o/r", "feat/demo"); err != nil || n != 0 {
		t.Errorf("no open pull request: %d, %v", n, err)
	}
	c, _ = fixed("171\n180\n")
	if _, err := c.Open("o/r", "feat/demo"); err == nil ||
		!strings.Contains(err.Error(), "171, 180") {
		t.Errorf("two open pull requests: %v", err)
	}
	c, _ = fixed("x\n")
	if _, err := c.Open("o/r", "feat/demo"); err == nil {
		t.Error("a number that is none was accepted")
	}
}

// ci is a fake answering the check runs and the required checks.
func ci(runs, required string) Client {
	c, _ := fake(func(args []string) string {
		if slices.ContainsFunc(args, func(a string) bool {
			return strings.HasSuffix(a, "/check-runs")
		}) {
			return runs
		}
		return required
	})
	return c
}

// TestCI: red when a completed run concluded badly, whatever else; else
// pending when a run is incomplete, none exists or a required check has
// not succeeded; else green.
func TestCI(t *testing.T) {
	for _, tc := range []struct {
		name, runs, required, want string
		why                        []string
	}{
		{"all passed", "test\tcompleted\tsuccess\nlint\tcompleted\tskipped\n" +
			"docs\tcompleted\tneutral\n", "test\n", Green, nil},
		{"none required", "test\tcompleted\tsuccess\n", "", Green, nil},
		{"a failure", "test\tcompleted\tfailure\nlint\tin_progress\t\n", "test\n", Red,
			[]string{"test concluded failure", "lint is in_progress"}},
		{"cancelled", "test\tcompleted\tcancelled\n", "", Red,
			[]string{"test concluded cancelled"}},
		{"running", "test\tcompleted\tsuccess\nlint\tqueued\t\n", "", Pending,
			[]string{"lint is queued"}},
		{"no run", "", "", Pending, []string{"no check has run on abc123"}},
		{"required and absent", "lint\tcompleted\tsuccess\n", "test\nlint\n", Pending,
			[]string{"test is required by main's ruleset and has not succeeded"}},
		{"required and skipped", "test\tcompleted\tskipped\n", "test\n", Pending,
			[]string{"test is required by main's ruleset and has not succeeded"}},
	} {
		state, why, err := ci(tc.runs, tc.required).CI("o/r", "main", "abc123")
		if err != nil || state != tc.want || !reflect.DeepEqual(why, tc.why) {
			t.Errorf("%s: %s, %v, %v; want %s, %v", tc.name, state, why, err, tc.want,
				tc.why)
		}
	}
	if _, _, err := ci("not a run line at all\n", "").CI("o/r", "main", "abc"); err == nil {
		t.Error("a line that is no check run was accepted")
	}
}

// TestRequired: the ruleset's required checks, each once.
func TestRequired(t *testing.T) {
	c, calls := fixed("test\nlint\ntest\n")
	got, err := c.Required("o/r", "program/x")
	if err != nil || !reflect.DeepEqual(got, []string{"test", "lint"}) {
		t.Errorf("Required = %v, %v", got, err)
	}
	if path := (*calls)[0][2]; path != "repos/o/r/rules/branches/program/x" {
		t.Errorf("Required asked %s", path)
	}
}

// TestMerge: Merge is one PUT pinned to the head that was checked, and
// returns the merge commit; with no sha it asks GitHub nothing.
func TestMerge(t *testing.T) {
	c, calls := fixed("def456\n")
	commit, err := c.Merge("o/r", 42, "abc123")
	if err != nil || commit != "def456" {
		t.Fatalf("Merge = %q, %v", commit, err)
	}
	args := strings.Join((*calls)[0], " ")
	for _, want := range []string{"gh api -X PUT repos/o/r/pulls/42/merge",
		"-f sha=abc123", "-f merge_method=merge"} {
		if !strings.Contains(args, want) {
			t.Errorf("Merge ran %q, without %q", args, want)
		}
	}
	c, calls = fixed("def456")
	if _, err := c.Merge("o/r", 42, ""); err == nil || len(*calls) != 0 {
		t.Errorf("an unpinned merge: %v, %d calls", err, len(*calls))
	}
	c, _ = fixed("")
	if _, err := c.Merge("o/r", 42, "abc123"); err == nil {
		t.Error("a merge that names no commit was accepted")
	}
	c, _ = fixed("FAIL:HTTP 409: Head branch was modified")
	if _, err := c.Merge("o/r", 42, "abc123"); err == nil ||
		!strings.Contains(err.Error(), "Head branch was modified") {
		t.Errorf("a moved head: %v", err)
	}
}

// TestMergeable: only clean, unstable and has_hooks merge; unknown does
// not.
func TestMergeable(t *testing.T) {
	for state, want := range map[string]bool{"clean": true, "unstable": true,
		"has_hooks": true, "unknown": false, "blocked": false, "dirty": false,
		"behind": false, "": false} {
		if Mergeable(state) != want {
			t.Errorf("Mergeable(%q) = %v", state, !want)
		}
	}
}

// TestBehind: behind and dirty need the trunk merged in; no other state
// does.
func TestBehind(t *testing.T) {
	for state, want := range map[string]bool{"behind": true, "dirty": true, "clean": false,
		"unstable": false, "has_hooks": false, "blocked": false, "unknown": false, "": false} {
		if Behind(state) != want {
			t.Errorf("Behind(%q) = %v", state, !want)
		}
	}
}

// TestRESTOnly: no method runs gh pr or GraphQL, which Claude Code sessions
// refuse.
func TestRESTOnly(t *testing.T) {
	c, calls := fixed(open)
	_, _ = c.PR("o/r", 42)
	_, _ = c.Open("o/r", "feat/demo")
	_, _, _ = c.CI("o/r", "main", "abc123")
	_, _ = c.Required("o/r", "main")
	_, _ = c.Merge("o/r", 42, "abc123")
	if len(*calls) < 5 {
		t.Fatalf("%d calls, want at least 5", len(*calls))
	}
	for _, args := range *calls {
		if args[0] != "gh" || args[1] != "api" || slices.Contains(args, "graphql") ||
			slices.Contains(args, "pr") {
			t.Errorf("%s: not a REST call", strings.Join(args, " "))
		}
	}
}
