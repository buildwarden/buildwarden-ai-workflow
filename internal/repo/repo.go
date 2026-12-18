// Package repo reads a product repository's clone: branch heads on the
// remote, what a branch itself changed, and a file at a revision. wf reads
// clones and never makes one (DESIGN.md, "Where things live").
package repo

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Repo is a clone of a product repository.
type Repo struct{ Dir string }

// At is the clone of the repository under checkouts, <checkouts>/<owner>/
// <name>. A clone that is not there is an error naming the command that
// makes it: wf never clones.
func At(checkouts, repository string) (Repo, error) {
	dir := filepath.Join(checkouts, filepath.FromSlash(repository))
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return Repo{}, fmt.Errorf("no clone of %s: run %s", repository,
			CloneCommand(checkouts, repository))
	}
	return Repo{Dir: dir}, nil
}

// CloneCommand is the command that makes the repository's clone under
// checkouts, as At names it.
func CloneCommand(checkouts, repository string) string {
	return fmt.Sprintf("git clone https://github.com/%s.git %s", repository,
		filepath.ToSlash(filepath.Join(checkouts, filepath.FromSlash(repository))))
}

// run runs git in dir and returns its trimmed output and exit status. An
// exit status git chose is not an error here; a git that cannot run is.
func run(dir string, args ...string) (out string, code int, err error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	raw, err := cmd.Output()
	out = strings.TrimSpace(string(raw))
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return out, exit.ExitCode(), fmt.Errorf("git %s in %s: %v: %s",
			strings.Join(args, " "), dir, err, strings.TrimSpace(stderr.String()))
	}
	if err != nil {
		return "", -1, fmt.Errorf("git %s in %s: %w", strings.Join(args, " "), dir, err)
	}
	return out, 0, nil
}

func (r Repo) git(args ...string) (string, error) {
	out, _, err := run(r.Dir, args...)
	return out, err
}

func lines(out string) []string {
	if out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}

// Fetch brings the clone's remote-tracking branches up to date with origin.
func (r Repo) Fetch() error {
	_, err := r.git("fetch", "-q", "--prune", "origin")
	return err
}

// Head is the head of the branch on the remote, as the last fetch saw it;
// "" when the remote has no such branch.
func (r Repo) Head(branch string) (string, error) {
	out, code, err := run(r.Dir, "rev-parse", "--verify", "--quiet",
		"refs/remotes/origin/"+branch+"^{commit}")
	if code == 1 {
		return "", nil
	}
	return out, err
}

// IsAncestor reports whether commit a is b or one of its ancestors.
func (r Repo) IsAncestor(a, b string) (bool, error) {
	_, code, err := run(r.Dir, "merge-base", "--is-ancestor", a, b)
	if code == 1 {
		return false, nil
	}
	return err == nil, err
}

// OwnDelta is the paths the branch itself changed from its commit from to
// its commit to: what a merge of the trunk brought is not counted. base is
// the merge base of to and origin/<trunk>. When from already contains base,
// the delta is from's tree against to's. Otherwise the trunk came in between
// the two, and from's tree is first brought up to base with git's own merge
// (conflicts and all: a path the merge needed resolving in is the branch's
// own change).
func (r Repo) OwnDelta(trunk, from, to string) ([]string, error) {
	base, err := r.git("merge-base", to, "refs/remotes/origin/"+trunk)
	if err != nil {
		return nil, err
	}
	tree := from
	has, err := r.IsAncestor(base, from)
	if err != nil {
		return nil, err
	}
	if !has {
		out, code, err := run(r.Dir, "merge-tree", "--write-tree", "--name-only",
			"--no-messages", from, base)
		if code != 0 && code != 1 || out == "" { // exit 1 is a merge with conflicts
			return nil, fmt.Errorf("git merge-tree %s %s: %v", from, base, err)
		}
		tree = lines(out)[0]
	}
	out, err := r.git("diff", "--name-only", "--no-renames", tree, to)
	return lines(out), err
}

// Changed is the paths the branch changes against its merge base with
// origin/<trunk>: what its pull request shows.
func (r Repo) Changed(trunk, branch string) ([]string, error) {
	out, err := r.git("diff", "--name-only", "--no-renames",
		"refs/remotes/origin/"+trunk+"...refs/remotes/origin/"+branch)
	return lines(out), err
}

// Lines is, for each path the branch changes against its merge base with
// origin/<trunk>, the lines it adds and removes there; -1 for a binary file,
// which has no such count.
func (r Repo) Lines(trunk, branch string) (map[string]int, error) {
	out, err := r.git("diff", "--numstat", "--no-renames",
		"refs/remotes/origin/"+trunk+"...refs/remotes/origin/"+branch)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, l := range lines(out) {
		added, removed := 0, 0
		f := strings.SplitN(l, "\t", 3)
		if len(f) < 3 {
			return nil, fmt.Errorf("git diff --numstat printed %q, with no path", l)
		}
		if _, err := fmt.Sscanf(l, "%d\t%d\t", &added, &removed); err != nil {
			added, removed = -1, 0 // "-" for both: a binary file
		}
		counts[f[2]] = added + removed
	}
	return counts, nil
}

// Show is the file at path as the revision ref has it.
func (r Repo) Show(ref, path string) ([]byte, error) {
	cmd := exec.Command("git", "show", ref+":"+path)
	cmd.Dir = r.Dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s has no %s at %s", r.Dir, path, ref)
	}
	return out, nil
}

// Worktree is where an item's work in a repository happens:
// <scratch>/<owner>/<name>/<item>.
func Worktree(scratch, repository, name string) string {
	return filepath.Join(scratch, filepath.FromSlash(repository), name)
}

// CleanAt checks that the worktree dir is at the commit sha with nothing
// uncommitted, so that what was run there is what the commit holds.
func CleanAt(dir, sha string) error {
	head, _, err := run(dir, "rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("%s is not a worktree of the item: %v", dir, err)
	}
	if head != sha {
		return fmt.Errorf("%s is at %s, but its branch's head on the remote is %s: "+
			"push the worktree's commits, or bring it to the pushed head", dir, head,
			sha)
	}
	dirty, _, err := run(dir, "status", "--porcelain")
	if err != nil {
		return err
	}
	if dirty != "" {
		return fmt.Errorf("%s has uncommitted changes: commit and push them, or "+
			"remove them:\n%s", dir, dirty)
	}
	return nil
}
