// Package gh reads and merges pull requests with the gh command, every call
// over REST through gh api: GraphQL, and so gh pr, is refused in Claude Code
// sessions.
package gh

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

// Client runs gh. Command, nil for the real gh, is how tests inject its
// output.
type Client struct {
	Command func(name string, args ...string) *exec.Cmd
}

// PR is a pull request as GitHub has it. Mergeable is its mergeable_state,
// "unknown" while GitHub has not computed it. MergeCommit is set once
// Merged, and only then.
type PR struct {
	Number      int    `json:"number"`
	Base        string `json:"base"`
	Head        string `json:"head"`
	Branch      string `json:"branch"`
	Mergeable   string `json:"mergeable"`
	MergeCommit string `json:"merge_commit"`
	Draft       bool   `json:"draft"`
	Merged      bool   `json:"merged"`
}

func (c Client) run(args ...string) (string, error) {
	command := c.Command
	if command == nil {
		command = exec.Command
	}
	out, err := command("gh", args...).Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "", fmt.Errorf("gh %s: %v: %s", strings.Join(args, " "), err,
				strings.TrimSpace(string(ee.Stderr)))
		}
		return "", fmt.Errorf("gh %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// lines runs gh and returns its output's distinct non-empty lines.
func (c Client) lines(args ...string) ([]string, error) {
	out, err := c.run(args...)
	if err != nil {
		return nil, err
	}
	var ls []string
	for l := range strings.SplitSeq(out, "\n") {
		if l = strings.TrimSpace(l); l != "" && !slices.Contains(ls, l) {
			ls = append(ls, l)
		}
	}
	return ls, nil
}

// prQuery shapes a pull request as PR's JSON. An unmerged pull request's
// merge_commit_sha is GitHub's test merge, which is no merge commit.
const prQuery = `{number: .number, base: .base.ref, head: .head.sha, ` +
	`branch: .head.ref, mergeable: (.mergeable_state // "unknown"), ` +
	`merge_commit: (if .merged then (.merge_commit_sha // "") else "" end), ` +
	`draft: (.draft // false), merged: (.merged // false)}`

// PR reads one pull request in one call. An answer without a base and a
// head, or merged without a merge commit, is an error, never read as an
// open or unmerged pull request.
func (c Client) PR(repository string, number int) (PR, error) {
	path := "repos/" + repository + "/pulls/" + strconv.Itoa(number)
	out, err := c.run("api", path, "--jq", prQuery)
	if err != nil {
		return PR{}, err
	}
	var pr PR
	dec := json.NewDecoder(strings.NewReader(out))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&pr); err != nil {
		return PR{}, fmt.Errorf("gh api %s: %q is not a pull request: %v", path, out, err)
	}
	if pr.Number != number || pr.Base == "" || pr.Head == "" || pr.Branch == "" ||
		(pr.Merged && pr.MergeCommit == "") {
		return PR{}, fmt.Errorf("gh api %s: %q lacks a number, base, head, branch or "+
			"merge commit", path, out)
	}
	return pr, nil
}

// Open returns the number of the open pull request of the repository's own
// branch, or 0 when it has none. Two open pull requests of one branch is an
// error: Jeff closes one.
func (c Client) Open(repository, branch string) (int, error) {
	owner, _, _ := strings.Cut(repository, "/")
	q := url.Values{"state": {"open"}, "head": {owner + ":" + branch}}
	path := "repos/" + repository + "/pulls?" + q.Encode()
	ls, err := c.lines("api", path, "--jq", ".[].number")
	if err != nil {
		return 0, err
	}
	switch len(ls) {
	case 0:
		return 0, nil
	case 1:
		n, err := strconv.Atoi(ls[0])
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("gh api %s: %q is not a pull request number", path,
				ls[0])
		}
		return n, nil
	}
	return 0, fmt.Errorf("%s has %d open pull requests of %s (%s): close all but one",
		repository, len(ls), branch, strings.Join(ls, ", "))
}

// Required returns the checks the branch's ruleset requires.
func (c Client) Required(repository, branch string) ([]string, error) {
	return c.lines("api", "repos/"+repository+"/rules/branches/"+branch,
		"--jq", `.[] | select(.type == "required_status_checks") | `+
			`.parameters.required_status_checks[].context`)
}

// run is one check run on a commit.
type run struct{ name, status, conclusion string }

func (c Client) checkRuns(repository, sha string) ([]run, error) {
	path := "repos/" + repository + "/commits/" + sha + "/check-runs"
	ls, err := c.lines("api", "--paginate", path, "--jq",
		`.check_runs[] | [.name, .status, (.conclusion // "")] | @tsv`)
	if err != nil {
		return nil, err
	}
	var rs []run
	for _, l := range ls {
		f := strings.Split(l, "\t")
		if len(f) != 3 && len(f) != 2 { // a trailing empty conclusion is trimmed
			return nil, fmt.Errorf("gh api %s: %q is not a check run", path, l)
		}
		rs = append(rs, run{name: f[0], status: f[1], conclusion: strings.Join(f[2:], "")})
	}
	return rs, nil
}

// passed are the conclusions a check run may end with.
var passed = []string{"success", "skipped", "neutral"}

// CI states.
const (
	Green   = "green"
	Red     = "red"
	Pending = "pending"
)

// CI is the state of the commit's checks for a pull request into base. It
// is red when a completed run concluded other than success, skipped or
// neutral; else pending when a run is incomplete, none exists, or a check
// base's ruleset requires has not succeeded; else green. why names each run
// or required check that keeps it from green.
func (c Client) CI(repository, base, sha string) (state string, why []string, err error) {
	runs, err := c.checkRuns(repository, sha)
	if err != nil {
		return "", nil, err
	}
	required, err := c.Required(repository, base)
	if err != nil {
		return "", nil, err
	}
	state = Green
	for _, r := range runs {
		switch {
		case r.status != "completed":
			why = append(why, r.name+" is "+r.status)
			if state == Green {
				state = Pending
			}
		case !slices.Contains(passed, r.conclusion):
			why = append(why, r.name+" concluded "+r.conclusion)
			state = Red
		}
	}
	if state == Red {
		return state, why, nil
	}
	if len(runs) == 0 {
		state, why = Pending, append(why, "no check has run on "+sha)
	}
	for _, want := range required {
		succeeded := run{name: want, status: "completed", conclusion: "success"}
		if !slices.Contains(runs, succeeded) {
			state, why = Pending, append(why, want+" is required by "+base+
				"'s ruleset and has not succeeded")
		}
	}
	return state, why, nil
}

// Merge merges the pull request with a merge commit, pinned to sha: GitHub
// refuses when the head is no longer sha. It returns the merge commit.
func (c Client) Merge(repository string, number int, sha string) (string, error) {
	if sha == "" {
		return "", errors.New("a merge is pinned to the head that was checked: give " +
			"its sha")
	}
	path := "repos/" + repository + "/pulls/" + strconv.Itoa(number) + "/merge"
	out, err := c.run("api", "-X", "PUT", path, "-f", "merge_method=merge", "-f",
		"sha="+sha, "--jq", `.sha // ""`)
	if err != nil {
		return "", err
	}
	if out == "" {
		return "", fmt.Errorf("gh api -X PUT %s: GitHub named no merge commit: read the "+
			"pull request before merging again", path)
	}
	return out, nil
}

// mergeable are the mergeable_state values in which GitHub merges without
// bypassing a protection; any other, unknown included, is not mergeable.
var mergeable = []string{"clean", "unstable", "has_hooks"}

// Mergeable reports whether a pull request in the mergeable_state may be
// merged.
func Mergeable(state string) bool { return slices.Contains(mergeable, state) }

// Behind reports whether a pull request in the mergeable_state is behind
// its base or conflicts with it: no merge happens until the base is merged
// into its branch.
func Behind(state string) bool { return state == "behind" || state == "dirty" }
