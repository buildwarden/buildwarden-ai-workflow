package store

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// CommitError is a change that stopped short of a push, with wf's exit
// status: 4 when the change, applied again to the state that won a push, is
// refused there; 5 when the session must settle something by hand.
type CommitError struct {
	Code int
	Msg  string
}

func (e *CommitError) Error() string { return e.Msg }

const origin = "origin/" + Branch

// stateGit runs git in a checkout of the state branch.
type stateGit struct{ dir string }

func (g stateGit) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return string(out), fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err,
			strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

// lines runs git and returns its output's non-empty lines.
func (g stateGit) lines(args ...string) ([]string, error) {
	out, err := g.run(args...)
	if err != nil {
		return nil, err
	}
	var ls []string
	for l := range strings.SplitSeq(out, "\n") {
		if l != "" {
			ls = append(ls, l)
		}
	}
	return ls, nil
}

// ready refuses a write with no worker or message, or to a checkout that is
// not on the state branch.
func (g stateGit) ready(worker, message string) error {
	if worker == "" || message == "" {
		return errors.New("a change to the state needs a worker and a message")
	}
	branch, err := g.run("symbolic-ref", "--short", "HEAD")
	if err != nil || strings.TrimSpace(branch) != Branch {
		return fmt.Errorf("%s is not a checkout of the %s branch (git worktree add %s %s)",
			g.dir, Branch, g.dir, Branch)
	}
	return nil
}

// stage stages the paths as the working tree has them, a removed file's
// removal included. A path the working tree and the index both lack is
// left alone: git rm staged its removal already, or the commit refuses it.
func (g stateGit) stage(paths []string) error {
	for _, p := range paths {
		if _, err := os.Stat(filepath.Join(g.dir, filepath.FromSlash(p))); err != nil {
			indexed, err := g.lines("ls-files", "--", p)
			if err != nil || len(indexed) == 0 {
				continue
			}
		}
		if _, err := g.run("add", "-A", "--", p); err != nil {
			return err
		}
	}
	return nil
}

// commit commits the paths, and nothing else that is staged: another
// session's work in the same checkout is never swept in.
func (g stateGit) commit(worker, message string, paths []string) error {
	if err := g.stage(paths); err != nil {
		return err
	}
	_, err := g.run(append([]string{"commit", "-q", "--only", "-m",
		message + "\n\nWorker: " + worker, "--"}, paths...)...)
	return err
}

// push pushes the checkout's head to the state branch, never forced.
// rejected reports a push refused because the remote moved, before git sent
// it or while the remote updated its ref; any other failure is an error.
// push sends HEAD to origin's queue. On success it sets origin/queue to what
// it pushed: git moves that ref itself only where the clone maps the branch,
// and a clone made for one branch does not, which left the next command
// comparing the checkout with the queue as it was before the push.
func (g stateGit) push() (rejected bool, err error) {
	_, err = g.run("push", "-q", "origin", "HEAD:refs/heads/"+Branch)
	if err == nil {
		_, err = g.run("update-ref", "refs/remotes/origin/"+Branch, "HEAD")
		return false, err
	}
	msg := err.Error()
	raced := strings.Contains(msg, "cannot lock ref") && strings.Contains(msg, "but expected")
	if raced || strings.Contains(msg, "[rejected]") || strings.Contains(msg, "fetch first") ||
		strings.Contains(msg, "non-fast-forward") {
		return true, nil
	}
	return false, err
}

// fetch brings origin's queue to origin/queue. It names the refspec: a clone
// made for one branch (a cloud session's, or --depth's) maps no other, and a
// bare "fetch origin queue" would leave origin/queue where it was, or absent.
func (g stateGit) fetch() error {
	_, err := g.run("fetch", "-q", "origin",
		"+refs/heads/"+Branch+":refs/remotes/origin/"+Branch)
	return err
}

// Change is how every wf command that edits items writes. It loads dir,
// runs fn, saves each item fn changed, with the files of an item it added or
// closed, commits those paths only and pushes. On a rejected push it takes
// its commit back, brings the checkout to origin/queue and runs fn again on
// the state that won, Tries times in all. It pushes or changes nothing: on
// any failure the checkout is left without the change, and where a failed
// commit's change cannot be taken back the error names what is left and
// how to clear it, never "nothing is changed". fn's first error
// commits nothing and is returned as it is; a later one is a CommitError
// with Code 4. A change that leaves every item as it was commits nothing.
func Change(dir, worker, message string, fn func(*State) error) error {
	g := stateGit{dir}
	if err := g.ready(worker, message); err != nil {
		return err
	}
	for try := 1; ; try++ {
		paths, err := g.apply(fn)
		if err != nil && try > 1 {
			return &CommitError{4, fmt.Sprintf("the push was rejected, and on the "+
				"state that won the change is refused: %v; nothing is changed",
				err)}
		}
		if err != nil || len(paths) == 0 {
			return err
		}
		if err := g.commit(worker, message, paths); err != nil {
			if left := g.discard(paths); left != "" {
				return fmt.Errorf("%w; %s", err, left)
			}
			return fmt.Errorf("%w; nothing is changed", err)
		}
		rejected, err := g.push()
		if err == nil && !rejected {
			return nil
		}
		if _, undo := g.run("reset", "-q", "--keep", "HEAD^"); undo != nil {
			return &CommitError{5, fmt.Sprintf("the push failed (%v) and its commit "+
				"could not be taken back (%v): take it back by hand", err, undo)}
		}
		if err != nil {
			return fmt.Errorf("%w; nothing is changed", err)
		}
		if try == Tries {
			return &CommitError{5, fmt.Sprintf("the push was rejected %d times: "+
				"nothing is changed; run the command again", Tries)}
		}
		if err := g.forward(); err != nil {
			return err
		}
	}
}

// ConfigPushed refuses a checkout whose config.yaml is not origin/queue's,
// committed or not: who merges, the limits and paused are what is pushed,
// never a session's own copy. Everything that offers or changes calls it.
func ConfigPushed(dir string) error {
	diff, err := stateGit{dir}.lines("diff", "--name-only", origin, "--", ConfigFile)
	if err == nil && len(diff) > 0 {
		err = fmt.Errorf("%s is not %s's: Jeff's change to it goes through wf commit "+
			"-worker jeff first; any other is dropped (git checkout %s -- %s)",
			ConfigFile, origin, origin, ConfigFile)
	}
	return err
}

// apply loads the state, runs fn on it and saves what fn changed. save
// refuses an item file with a hand edit that is not committed, which the
// command's commit would otherwise carry under its own message.
func (g stateGit) apply(fn func(*State) error) ([]string, error) {
	if err := ConfigPushed(g.dir); err != nil {
		return nil, err
	}
	s, err := Load(g.dir)
	if err != nil {
		return nil, err
	}
	dirty, err := g.lines("status", "--porcelain", "--untracked-files=all", "--", itemsDir)
	if err != nil {
		return nil, err
	}
	for _, l := range dirty { // "XY <path>"
		s.uncommitted = append(s.uncommitted, strings.TrimSpace(l[2:]))
	}
	if err := fn(s); err != nil {
		return nil, err
	}
	return s.save()
}

// discard takes the paths' uncommitted changes back, after a commit of
// them failed, without the index, which another git process may hold
// locked: each file is written back from HEAD, or removed where HEAD has
// none, and unstaging is a best effort. It returns "" when the paths stand
// as HEAD has them, and otherwise what is left and how to clear it.
func (g stateGit) discard(paths []string) string {
	var tracked, added []string
	for _, p := range paths {
		file := filepath.Join(g.dir, filepath.FromSlash(p))
		if blob, err := g.run("cat-file", "blob", "HEAD:"+p); err == nil {
			tracked = append(tracked, p)
			_ = os.WriteFile(file, []byte(blob), 0o644)
		} else {
			added = append(added, p)
			_ = os.Remove(file)
		}
	}
	_, _ = g.run(append([]string{"reset", "-q", "--"}, paths...)...)
	status, err := g.lines(append([]string{"--no-optional-locks", "status", "--porcelain",
		"--untracked-files=all", "--"}, paths...)...)
	if err == nil && len(status) == 0 {
		return ""
	}
	left := []string{fmt.Sprintf("whether any is left is not known (%v)", err)}
	if err == nil {
		left = left[:0]
		for _, l := range status { // "XY <path>"
			left = append(left, strings.TrimSpace(l[2:]))
		}
	}
	var clear []string
	if len(tracked) > 0 {
		clear = append(clear, "git checkout HEAD -- "+strings.Join(tracked, " "))
	}
	if len(added) > 0 {
		clear = append(clear, "git rm -qf --cached --ignore-unmatch -- "+
			strings.Join(added, " "), "rm -f -- "+strings.Join(added, " "))
	}
	return fmt.Sprintf("the change is left in %s (%s), where the command run again "+
		"reads it as made: clear it there with %s", g.dir, strings.Join(left, ", "),
		strings.Join(clear, "; "))
}

// forward brings the checkout to origin/queue, by fast-forward only.
func (g stateGit) forward() error {
	if err := g.fetch(); err != nil {
		return err
	}
	if _, err := g.run("merge", "-q", "--ff-only", origin); err != nil {
		return &CommitError{5, fmt.Sprintf("the push was rejected, and the checkout "+
			"cannot be brought to %s: it has unpushed commits, or uncommitted "+
			"changes to files the remote changed (%v); settle them and run the "+
			"command again; nothing is changed", origin, err)}
	}
	return nil
}

// queueKept is Commit's line for a conflict in the generated file.
const queueKept = QueueFile + ": kept the remote's; write it again with wf status -o"

// kept is what Commit says of a commit it could not push.
const kept = "the commit is kept locally: run wf commit again to push it"

// Commit is wf commit, for the files wf does not write itself: a note, a
// design, evidence, QUEUE.md, Jeff's hand edit of an item file. It refuses
// a state wf validate fails and, from any worker but jeff, a change to
// config.yaml or to an item's file; then it commits the paths and pushes. On a rejected push
// it replays its commit on origin/queue by cherry-pick, Tries pushes in
// all: a conflict in QueueFile keeps the remote's copy; any other conflict,
// or a replayed state that fails wf validate, restores the commit, unpushed,
// and is a CommitError with Code 5. It rewrites only its own unpushed
// commit and never force-pushes. It returns the lines to print.
func Commit(dir, worker, message string, paths []string) ([]string, error) {
	g := stateGit{dir}
	if err := g.ready(worker, message); err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, errors.New("wf commit needs the paths to commit")
	}
	if bad := validated(dir); len(bad) > 0 {
		return nil, fmt.Errorf("wf validate fails, so nothing is committed:\n%s",
			strings.Join(bad, "\n"))
	}
	staged, err := g.staged(worker, paths)
	if err != nil {
		return nil, err
	}
	if len(staged) > 0 {
		if err := g.commit(worker, message, paths); err != nil {
			return nil, err
		}
	} else if unpushed, _ := g.lines("rev-list", origin+"..HEAD"); len(unpushed) == 0 {
		return []string{"nothing to commit"}, nil
	}
	var out []string
	for try := 1; ; try++ {
		rejected, err := g.push()
		if err != nil {
			return out, fmt.Errorf("%w; %s", err, kept)
		}
		if !rejected {
			return append(out, "pushed to "+origin), nil
		}
		if try == Tries {
			msg := fmt.Sprintf("the push was rejected %d times; %s", Tries, kept)
			return out, &CommitError{5, msg}
		}
		lines, left, err := g.replay()
		out = append(out, lines...)
		if err != nil || !left {
			return out, err
		}
	}
}

// jeffs reports whether the path is one only Jeff changes by hand:
// config.yaml, or an item's file, which says what is built and in what
// order. Every other worker changes an item through wf's commands.
func jeffs(path string) bool {
	return path == ConfigFile ||
		strings.HasPrefix(path, itemsDir+"/") && strings.HasSuffix(path, ".yaml")
}

// staged stages the paths and returns those that changed. From any worker
// but jeff it refuses a change to a file that is Jeff's, staged among the
// paths or in a commit made by hand that the push would take along, and
// unstages.
func (g stateGit) staged(worker string, paths []string) ([]string, error) {
	if err := g.stage(paths); err != nil {
		return nil, err
	}
	staged, err := g.lines(append([]string{"diff", "--cached", "--name-only", "--"},
		paths...)...)
	if err != nil {
		return nil, err
	}
	unpushed, err := g.lines("diff", "--name-only", origin+"...HEAD")
	carried := slices.IndexFunc(append(unpushed, staged...), jeffs)
	if err != nil || worker == jeff || carried < 0 {
		return staged, err
	}
	_, _ = g.run(append([]string{"reset", "-q", "--"}, paths...)...)
	return nil, fmt.Errorf("%s is Jeff's: wf commit takes a hand edit of %s or of an "+
		"item's file (its kind, brief, work, priority, after, blocks) with -worker "+
		"jeff, in a sitting with him, and any other worker changes an item with "+
		"wf's commands; nothing is committed", append(unpushed, staged...)[carried],
		ConfigFile)
}

// replay brings the checkout's one unpushed commit onto origin/queue. left
// is false when nothing of it is left to push: the remote has it already.
func (g stateGit) replay() (lines []string, left bool, err error) {
	if err := g.fetch(); err != nil {
		return nil, false, err
	}
	head, err := g.run("rev-parse", "HEAD")
	if err != nil {
		return nil, false, err
	}
	own := strings.TrimSpace(head)
	if ahead, err := g.lines("rev-list", origin+".."+own+"^"); err != nil {
		return nil, false, err
	} else if len(ahead) > 0 {
		return nil, false, &CommitError{5, fmt.Sprintf("the push was rejected, and the "+
			"checkout has %d unpushed commits besides this one, which wf commit does "+
			"not rewrite: rebase them on %s by hand", len(ahead), origin)}
	}
	if _, err := g.run("reset", "-q", "--keep", origin); err != nil {
		return nil, false, &CommitError{5, fmt.Sprintf("the push was rejected, and the "+
			"checkout has uncommitted changes to files the remote changed (%v): "+
			"commit or drop them; %s", err, kept)}
	}
	if _, err := g.run("cherry-pick", own); err != nil {
		lines, left, err = g.settle(own, err)
		if err != nil || !left {
			return lines, left, err
		}
	}
	if bad := validated(g.dir); len(bad) > 0 {
		return lines, false, g.restore(own, "wf validate fails on the replayed state:\n"+
			strings.Join(bad, "\n"))
	}
	return append(lines, "replayed onto "+origin), true, nil
}

// settle ends a cherry-pick that stopped: a conflict in QueueFile keeps the
// remote's copy, a pick with nothing left is skipped, and anything else
// restores the session's commit.
func (g stateGit) settle(own string, stopped error) ([]string, bool, error) {
	conflicts, err := g.lines("diff", "--name-only", "--diff-filter=U")
	if err != nil {
		return nil, false, errors.Join(stopped, err)
	}
	var lines, hard []string
	for _, p := range conflicts {
		if p != QueueFile {
			hard = append(hard, p)
			continue
		}
		if _, err := g.run("checkout", "--ours", "--", p); err != nil {
			return nil, false, g.restore(own, err.Error())
		}
		if _, err := g.run("add", "--", p); err != nil {
			return nil, false, g.restore(own, err.Error())
		}
		lines = append(lines, queueKept)
	}
	if len(hard) > 0 {
		return nil, false, g.restore(own, "the replay conflicts in "+
			strings.Join(hard, ", ")+": re-apply the change by hand")
	}
	if _, err := g.run("diff", "--cached", "--quiet"); err == nil {
		// Nothing is staged: the remote's state has all of the commit.
		if _, err := g.run("cherry-pick", "--skip"); err != nil {
			return nil, false, g.restore(own, stopped.Error())
		}
		return append(lines, "nothing left to push: "+origin+" has the change"), false, nil
	}
	if _, err := g.run("-c", "core.editor=true", "cherry-pick", "--continue"); err != nil {
		return nil, false, g.restore(own, err.Error())
	}
	return lines, true, nil
}

// restore puts the checkout back on the session's own commit, ahead of the
// remote, and returns the exit-5 error with why.
func (g stateGit) restore(own, why string) error {
	_, _ = g.run("cherry-pick", "--abort")
	if _, err := g.run("reset", "-q", "--keep", own); err != nil {
		return &CommitError{5, fmt.Sprintf("%s; the session's commit %s could not be "+
			"restored (%v): git reset --keep %s", why, own, err, own)}
	}
	return &CommitError{5, why + "; the session's commit is restored, unpushed"}
}

// validated loads the state in dir and returns wf validate's lines.
func validated(dir string) []string {
	s, err := Load(dir)
	if err != nil {
		return []string{err.Error()}
	}
	var out []string
	for _, e := range s.Validate() {
		out = append(out, e.Error())
	}
	return out
}
