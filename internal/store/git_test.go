package store

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

// mark returns a change that adds a build mark to the item.
func mark(name, sha string) func(*State) error {
	return func(s *State) error {
		it, err := s.Item(name)
		if err != nil {
			return err
		}
		it.AddMark(buildPass(sha))
		return nil
	}
}

// code is the error's CommitError code, 0 when it is none.
func code(err error) int {
	var ce *CommitError
	if errors.As(err, &ce) {
		return ce.Code
	}
	return 0
}

// clean fails the test unless the checkout has nothing uncommitted and
// stands at origin/queue.
func clean(t *testing.T, dir string) {
	t.Helper()
	if st := git(t, dir, "status", "--porcelain"); st != "" {
		t.Errorf("%s has uncommitted changes:\n%s", dir, st)
	}
	git(t, dir, "fetch", "-q", "origin", Branch)
	if head, at := git(t, dir, "rev-parse", "HEAD"), git(t, dir, "rev-parse", origin); head != at {
		t.Errorf("%s is at %s, origin/queue at %s", dir, head, at)
	}
}

// TestChange: a change is one commit of the changed item's file only,
// pushed; one that changes nothing commits nothing; fn's error commits
// nothing and is returned as it is.
func TestChange(t *testing.T) {
	a, _ := remote(t, newItem("one", 1), newItem("two", 2))
	write(t, a, "items/one.md", "A note in progress.\n")
	before := git(t, a, "rev-parse", "HEAD")
	if err := Change(a, "cloud/s1", "mark one build pass", mark("one", "abc")); err != nil {
		t.Fatal(err)
	}
	if msg := git(t, a, "log", "-1", "--format=%B"); msg !=
		"mark one build pass\n\nWorker: cloud/s1" {
		t.Errorf("the commit's message: %q", msg)
	}
	if got := git(t, a, "show", "--name-only", "--format=", "HEAD"); got != "items/one.yaml" {
		t.Errorf("the commit's paths: %q", got)
	}
	if !strings.Contains(pushed(t, a, "items/one.yaml"), "step: build") {
		t.Error("the mark was not pushed")
	}
	if st := git(t, a, "status", "--porcelain"); st != "?? items/one.md" {
		t.Errorf("the note in progress was touched: %q", st)
	}
	if git(t, a, "rev-parse", "HEAD^") != before {
		t.Error("more than one commit")
	}

	head := git(t, a, "rev-parse", "HEAD")
	if err := Change(a, "cloud/s1", "nothing", func(*State) error { return nil }); err != nil {
		t.Fatal(err)
	}
	refused := errors.New("refused")
	err := Change(a, "cloud/s1", "refused", func(s *State) error {
		s.Items[0].Title = "changed and then refused"
		return refused
	})
	if err != refused || git(t, a, "rev-parse", "HEAD") != head ||
		strings.Contains(read(t, a, "items/one.yaml"), "refused") {
		t.Errorf("fn's error: %v; the head or the file moved", err)
	}
}

// TestChangeRefuses: a change needs a worker, a message and a checkout of
// the queue branch, and an item it leaves invalid is written nowhere.
func TestChangeRefuses(t *testing.T) {
	a, _ := remote(t, newItem("one", 1))
	nothing := func(*State) error { return nil }
	if err := Change(a, "", "m", nothing); err == nil {
		t.Error("no worker was accepted")
	}
	if err := Change(a, "jeff", "", nothing); err == nil {
		t.Error("no message was accepted")
	}
	err := Change(a, "jeff", "untitle", func(s *State) error {
		s.Items[0].Title = ""
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "items/one.yaml") ||
		!strings.Contains(read(t, a, "items/one.yaml"), "The one item") {
		t.Errorf("an invalid item: %v", err)
	}
	clean(t, a)
	git(t, a, "checkout", "-q", "-b", "other")
	if err := Change(a, "jeff", "m", mark("one", "abc")); err == nil ||
		!strings.Contains(err.Error(), "not a checkout of the queue branch") {
		t.Errorf("another branch: %v", err)
	}
}

// TestChangeReadsThePushedConfig: who merges, the limits and paused are
// never a session's own copy, so a change is refused while config.yaml is
// not origin/queue's, committed or not; and wf commit takes a change to it
// from jeff alone.
func TestChangeReadsThePushedConfig(t *testing.T) {
	a, _ := remote(t, newItem("one", 1))
	write(t, a, ConfigFile, strings.Replace(testConfig, "paused: false", "paused: true", 1))
	ran := false
	err := Change(a, "cloud/s1", "mark one", func(*State) error { ran = true; return nil })
	if err == nil || ran || !strings.Contains(err.Error(), "config.yaml is not origin/queue's") {
		t.Errorf("a change on an edited config.yaml: %v, fn ran: %v", err, ran)
	}
	head := git(t, a, "rev-parse", "HEAD")
	for _, paths := range [][]string{{ConfigFile}, {"."}} {
		_, err = Commit(a, "cloud/s1", "pause", paths)
		if err == nil || !strings.Contains(err.Error(), "config.yaml is Jeff's") ||
			git(t, a, "rev-parse", "HEAD") != head ||
			git(t, a, "diff", "--cached", "--name-only") != "" {
			t.Errorf("wf commit %v of config.yaml by a cloud worker: %v", paths, err)
		}
	}
	git(t, a, "commit", "-q", "-m", "by hand", ConfigFile)
	write(t, a, "items/one.md", "The note.\n")
	if _, err = Commit(a, "cloud/s1", "note", []string{"items/one.md"}); err == nil ||
		!strings.Contains(err.Error(), "config.yaml is Jeff's") {
		t.Errorf("wf commit pushing a hand commit of config.yaml: %v", err)
	}
	if err := Change(a, "cloud/s1", "mark one", mark("one", "abc")); err == nil {
		t.Error("a change on an unpushed config.yaml was accepted")
	}
	if _, err = Commit(a, "jeff", "pause", []string{ConfigFile}); err != nil ||
		!strings.Contains(pushed(t, a, ConfigFile), "paused: true") {
		t.Errorf("Jeff's wf commit of config.yaml: %v", err)
	}
	if err := Change(a, "cloud/s1", "mark one", mark("one", "abc")); err != nil {
		t.Errorf("a change once config.yaml is pushed: %v", err)
	}
}

// TestChangeLeavesHandEdits: a command does not carry an uncommitted hand
// edit of the item it changes under its own message; another item's is
// left as it is.
func TestChangeLeavesHandEdits(t *testing.T) {
	a, _ := remote(t, newItem("one", 1), newItem("two", 2))
	edited := strings.Replace(read(t, a, "items/one.yaml"), "priority: 1", "priority: 9", 1)
	write(t, a, "items/one.yaml", edited)
	err := Change(a, "cloud/s1", "mark one", mark("one", "abc"))
	if err == nil || !strings.Contains(err.Error(),
		"items/one.yaml has changes that are not committed") ||
		read(t, a, "items/one.yaml") != edited {
		t.Errorf("a change of a hand-edited item: %v", err)
	}
	if err := Change(a, "cloud/s1", "mark two", mark("two", "abc")); err != nil {
		t.Fatal(err)
	}
	if st := git(t, a, "status", "--porcelain"); st != "M items/one.yaml" {
		t.Errorf("the hand edit after another item's change: %q", st)
	}
	write(t, a, "items/two.md", "A note nobody committed.\n")
	err = Change(a, "cloud/s1", "close two", func(s *State) error {
		two, err := s.Item("two")
		s.Close(two)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "items/two.md has changes") ||
		!exists(a, "items/two.yaml") {
		t.Errorf("closing an item whose note is not committed: %v", err)
	}
}

// TestChangeAddClose: an added item is written and committed; a closed
// item's files all move to items/done/ in the one commit, its last change
// with them.
func TestChangeAddClose(t *testing.T) {
	a, b := remote(t, newItem("one", 1))
	err := Change(a, "jeff", "new two", func(s *State) error {
		return s.Add(newItem("two", 2))
	})
	if err != nil || !strings.Contains(pushed(t, a, "items/two.yaml"), "item: two") {
		t.Fatalf("Add: %v", err)
	}
	err = Change(a, "jeff", "new two again", func(s *State) error {
		return s.Add(newItem("two", 3))
	})
	if err == nil || !strings.Contains(err.Error(), "exists already") {
		t.Errorf("a name used twice: %v", err)
	}
	write(t, a, "items/two.md", "The note.\n")
	write(t, a, "items/two.design.md", "The design.\n")
	if _, err := Commit(a, "cloud/s1", "two's note and design",
		[]string{"items/two.md", "items/two.design.md"}); err != nil {
		t.Fatal(err)
	}
	err = Change(a, "cloud/s1", "merge two", func(s *State) error {
		it, err := s.Item("two")
		if err != nil {
			return err
		}
		it.AddMark(buildPass("abc"))
		s.Close(it)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	clean(t, a)
	for _, f := range []string{"two.yaml", "two.md", "two.design.md"} {
		if exists(a, "items/"+f) || !exists(a, "items/done/"+f) {
			t.Errorf("%s did not move to items/done/", f)
		}
	}
	if !strings.Contains(pushed(t, a, "items/done/two.yaml"), "step: build") {
		t.Error("the closed item lost its last change")
	}
	git(t, b, "pull", "-q")
	s, err := Load(b)
	if err != nil || !s.Merged("two") || len(s.Items) != 1 {
		t.Errorf("the other session's view: %v", err)
	}
	if err := Change(b, "jeff", "new two", func(s *State) error {
		return s.Add(newItem("two", 2))
	}); err == nil {
		t.Error("a done item's name was used again")
	}
}

// TestChangeRetries: a push rejected because another session pushed first
// runs fn again on the state that won, so both changes stand, and work in
// the checkout that is not the change's survives.
func TestChangeRetries(t *testing.T) {
	a, b := remote(t, newItem("one", 1), newItem("two", 2))
	if err := Change(b, "cloud/s2", "mark two", mark("two", "bbb")); err != nil {
		t.Fatal(err)
	}
	write(t, a, "items/one.md", "A note in progress.\n")
	runs := 0
	err := Change(a, "cloud/s1", "mark one", func(s *State) error {
		runs++
		return mark("one", "aaa")(s)
	})
	if err != nil || runs != 2 {
		t.Fatalf("Change: %v after %d runs of fn, want 2", err, runs)
	}
	if !strings.Contains(pushed(t, a, "items/one.yaml"), "aaa") ||
		!strings.Contains(pushed(t, a, "items/two.yaml"), "bbb") {
		t.Error("one of the two changes is lost")
	}
	if st := git(t, a, "status", "--porcelain"); st != "?? items/one.md" {
		t.Errorf("the session's other work: %q", st)
	}
	if n := git(t, a, "rev-list", "--count", origin+"..HEAD"); n != "0" {
		t.Errorf("%s unpushed commits are left", n)
	}
}

// TestChangeRefusedOnNewState: when the state that won refuses the change,
// two sessions claiming one step, the loser gets Code 4 and its checkout
// holds the winner's state and nothing of its own.
func TestChangeRefusedOnNewState(t *testing.T) {
	a, b := remote(t, newItem("one", 1))
	claim := func(worker string) func(*State) error {
		return func(s *State) error {
			return s.Claim(s.Items[0], item.Build, worker, now)
		}
	}
	if err := Change(b, "cloud/s2", "claim", claim("cloud/s2")); err != nil {
		t.Fatal(err)
	}
	err := Change(a, "cloud/s1", "claim", claim("cloud/s1"))
	if code(err) != 4 || !strings.Contains(err.Error(), "leased to cloud/s2") {
		t.Fatalf("the losing claim: %v", err)
	}
	clean(t, a)
	if !strings.Contains(read(t, a, "items/one.yaml"), "cloud/s2") {
		t.Error("the loser's checkout lacks the winner's lease")
	}
}

// TestChangeGivesUp: after Tries rejected pushes the change stops with Code
// 5 and leaves nothing behind.
func TestChangeGivesUp(t *testing.T) {
	a, b := remote(t, newItem("one", 1), newItem("two", 2))
	runs := 0
	err := Change(a, "cloud/s1", "mark one", func(s *State) error {
		runs++
		// Another session wins every race.
		if err := Change(b, "cloud/s2", "mark two", mark("two", "bbb")); err != nil {
			t.Fatal(err)
		}
		return mark("one", "aaa")(s)
	})
	if code(err) != 5 || runs != Tries || !strings.Contains(err.Error(), "3 times") {
		t.Fatalf("Change: %v after %d runs", err, runs)
	}
	if strings.Contains(pushed(t, a, "items/one.yaml"), "aaa") ||
		strings.Contains(read(t, a, "items/one.yaml"), "aaa") {
		t.Error("the change that gave up left its mark")
	}
	if st := git(t, a, "status", "--porcelain"); st != "" {
		t.Errorf("uncommitted changes are left: %q", st)
	}
}

// TestChangePushFails: a push that fails for another reason than a moved
// remote is an error, and the change is taken back.
func TestChangePushFails(t *testing.T) {
	a, _ := remote(t, newItem("one", 1))
	head := git(t, a, "rev-parse", "HEAD")
	git(t, a, "remote", "set-url", "origin", a+"-gone")
	err := Change(a, "cloud/s1", "mark one", mark("one", "aaa"))
	if err == nil || code(err) != 0 || !strings.Contains(err.Error(), "nothing is changed") {
		t.Fatalf("Change: %v", err)
	}
	if git(t, a, "rev-parse", "HEAD") != head || git(t, a, "status", "--porcelain") != "" {
		t.Error("the failed change was not taken back")
	}
}

// lockIndex holds the checkout's index lock, as a concurrent git process
// does, until the test removes it with the returned func.
func lockIndex(t *testing.T, dir string) func() {
	t.Helper()
	lock := git(t, dir, "rev-parse", "--path-format=absolute", "--git-path", "index.lock")
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return func() { _ = os.Remove(lock) }
}

// TestChangeCommitFails: a commit that fails on an index locked by another
// git process takes the write back without the index, so the error's
// "nothing is changed" is true and the command run again makes the change.
func TestChangeCommitFails(t *testing.T) {
	a, _ := remote(t, newItem("one", 1))
	head := git(t, a, "rev-parse", "HEAD")
	before := read(t, a, "items/one.yaml")
	unlock := lockIndex(t, a)
	err := Change(a, "cloud/s1", "mark one", mark("one", "aaa"))
	if err == nil || !strings.Contains(err.Error(), "index.lock") ||
		!strings.Contains(err.Error(), "nothing is changed") {
		t.Fatalf("Change: %v", err)
	}
	if read(t, a, "items/one.yaml") != before || git(t, a, "rev-parse", "HEAD") != head {
		t.Error("the failed change's write is left in the checkout")
	}
	err = Change(a, "cloud/s1", "new two", func(s *State) error {
		return s.Add(newItem("two", 2))
	})
	if err == nil || exists(a, "items/two.yaml") {
		t.Errorf("an added item's file is left: %v", err)
	}
	unlock()
	clean(t, a)
	if err := Change(a, "cloud/s1", "mark one", mark("one", "aaa")); err != nil {
		t.Fatalf("the change run again: %v", err)
	}
	if !strings.Contains(pushed(t, a, "items/one.yaml"), "aaa") {
		t.Error("the change run again was not pushed")
	}
}

// TestDiscardLeftover: changes staged before another git process took the
// index lock cannot be unstaged, so the files are restored but the error
// names what is left and the commands that clear it, and those commands do.
func TestDiscardLeftover(t *testing.T) {
	a, _ := remote(t, newItem("one", 1))
	g := stateGit{a}
	paths := []string{"items/one.yaml", "items/two.yaml"}
	if left := g.discard(paths); left != "" {
		t.Fatalf("a clean checkout: %q", left)
	}
	write(t, a, "items/one.yaml", "changed\n")
	write(t, a, "items/two.yaml", "added\n")
	git(t, a, "add", "--", "items/one.yaml", "items/two.yaml")
	unlock := lockIndex(t, a)
	left := g.discard(paths)
	unlock()
	if !strings.Contains(left, "(items/one.yaml, items/two.yaml)") ||
		strings.Contains(read(t, a, "items/one.yaml"), "changed") || exists(a, "items/two.yaml") {
		t.Fatalf("the paths left: %q", left)
	}
	_, clear, ok := strings.Cut(left, "clear it there with ")
	if !ok {
		t.Fatalf("no command: %q", left)
	}
	for c := range strings.SplitSeq(clear, "; ") {
		cmd := exec.Command("sh", "-c", c)
		cmd.Dir = a
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", c, err, out)
		}
	}
	clean(t, a)
}

// TestChangeCannotForward: a checkout with an unpushed commit of its own
// cannot follow the remote; the change stops with Code 5 and is taken back.
func TestChangeCannotForward(t *testing.T) {
	a, b := remote(t, newItem("one", 1), newItem("two", 2))
	write(t, a, "evidence/one/log.txt", "local\n")
	git(t, a, "add", "-A")
	git(t, a, "commit", "-q", "-m", "a hand commit, never pushed")
	hand := git(t, a, "rev-parse", "HEAD")
	if err := Change(b, "cloud/s2", "mark two", mark("two", "bbb")); err != nil {
		t.Fatal(err)
	}
	err := Change(a, "cloud/s1", "mark one", mark("one", "aaa"))
	if code(err) != 5 || !strings.Contains(err.Error(), "unpushed commits") {
		t.Fatalf("Change: %v", err)
	}
	if git(t, a, "rev-parse", "HEAD") != hand {
		t.Error("the hand commit was rewritten or the change kept")
	}
}

// TestCommit: wf commit commits the named paths only and pushes them; with
// nothing changed it says so; it refuses a state wf validate fails.
func TestCommit(t *testing.T) {
	a, _ := remote(t, newItem("one", 1))
	write(t, a, "items/one.md", "The note.\n")
	write(t, a, "evidence/one/run.log", "ok\n")
	out, err := Commit(a, "cloud/s1", "one's note", []string{"items/one.md"})
	if err != nil || strings.Join(out, "|") != "pushed to origin/queue" {
		t.Fatalf("Commit: %v, %v", out, err)
	}
	if pushed(t, a, "items/one.md") != "The note." {
		t.Error("the note was not pushed")
	}
	if st := git(t, a, "status", "--porcelain"); st != "?? evidence/" {
		t.Errorf("a path that was not named was committed: %q", st)
	}
	out, err = Commit(a, "cloud/s1", "again", []string{"items/one.md"})
	if err != nil || strings.Join(out, "|") != "nothing to commit" {
		t.Errorf("an unchanged path: %v, %v", out, err)
	}
	if _, err := Commit(a, "cloud/s1", "no paths", nil); err == nil {
		t.Error("no paths were accepted")
	}

	// A hand edit that breaks an item is refused before it is committed.
	whole := read(t, a, "items/one.yaml")
	write(t, a, "items/one.yaml", strings.Replace(whole, "trunk: main", "trunk: dev", 1))
	head := git(t, a, "rev-parse", "HEAD")
	_, err = Commit(a, "jeff", "retarget", []string{"items/one.yaml"})
	if err == nil || !strings.Contains(err.Error(), `no trunk "dev"`) ||
		git(t, a, "rev-parse", "HEAD") != head {
		t.Errorf("an invalid hand edit: %v", err)
	}
	write(t, a, "items/one.yaml", strings.Replace(whole, "priority: 1", "priority: 7", 1))
	if _, err := Commit(a, "jeff", "reprioritize", []string{"items/one.yaml"}); err != nil ||
		!strings.Contains(pushed(t, a, "items/one.yaml"), "priority: 7") {
		t.Errorf("a valid hand edit: %v", err)
	}
}

// TestCommitReplays: a rejected push replays the commit on the remote's
// state; a conflict in QUEUE.md keeps the remote's copy and says so.
func TestCommitReplays(t *testing.T) {
	a, b := remote(t, newItem("one", 1))
	write(t, b, QueueFile, "b's queue\n")
	write(t, b, "items/one.md", "b's note\n")
	if _, err := Commit(b, "cloud/s2", "b", []string{QueueFile, "items/one.md"}); err != nil {
		t.Fatal(err)
	}
	write(t, a, QueueFile, "a's queue\n")
	write(t, a, "evidence/one/run.log", "a's evidence\n")
	write(t, a, "scratch.txt", "not a's commit\n")
	out, err := Commit(a, "cloud/s1", "a", []string{QueueFile, "evidence/one/run.log"})
	if err != nil {
		t.Fatalf("Commit: %v, %v", out, err)
	}
	if got := strings.Join(out, "|"); got != queueKept+"|replayed onto origin/queue|"+
		"pushed to origin/queue" {
		t.Errorf("lines: %s", got)
	}
	if pushed(t, a, QueueFile) != "b's queue" || pushed(t, a, "items/one.md") != "b's note" ||
		pushed(t, a, "evidence/one/run.log") != "a's evidence" {
		t.Error("the replayed state lacks one side's work")
	}
	if st := git(t, a, "status", "--porcelain"); st != "?? scratch.txt" {
		t.Errorf("the checkout after a replay: %q", st)
	}
	if msg := git(t, a, "log", "-1", "--format=%B"); msg != "a\n\nWorker: cloud/s1" {
		t.Errorf("the replayed commit's message: %q", msg)
	}

	// A commit of QUEUE.md alone that loses has nothing left to push.
	write(t, b, QueueFile, "b's second queue\n")
	if _, err := Commit(b, "cloud/s2", "b2", []string{QueueFile}); err != nil {
		t.Fatal(err)
	}
	write(t, a, QueueFile, "a's second queue\n")
	out, err = Commit(a, "cloud/s1", "a2", []string{QueueFile})
	if err != nil || !strings.Contains(strings.Join(out, "|"), "nothing left to push") {
		t.Fatalf("Commit: %v, %v", out, err)
	}
	if read(t, a, QueueFile) != "b's second queue\n" {
		t.Error("the remote's QUEUE.md was not kept")
	}
	if err := os.Remove(filepath.Join(a, "scratch.txt")); err != nil {
		t.Fatal(err)
	}
	clean(t, a)
}

// TestCommitConflict: a replay that conflicts anywhere but QUEUE.md stops
// with Code 5 and restores the session's commit, unpushed; so does one
// with other unpushed commits under it.
func TestCommitConflict(t *testing.T) {
	a, b := remote(t, newItem("one", 1))
	write(t, b, "items/one.md", "b's note\n")
	if _, err := Commit(b, "cloud/s2", "b", []string{"items/one.md"}); err != nil {
		t.Fatal(err)
	}
	write(t, a, "items/one.md", "a's note\n")
	_, err := Commit(a, "cloud/s1", "a", []string{"items/one.md"})
	if code(err) != 5 || !strings.Contains(err.Error(), "conflicts in items/one.md") {
		t.Fatalf("Commit: %v", err)
	}
	if read(t, a, "items/one.md") != "a's note\n" ||
		git(t, a, "log", "-1", "--format=%s") != "a" ||
		git(t, a, "status", "--porcelain") != "" {
		t.Error("the session's commit was not restored")
	}
	if pushed(t, a, "items/one.md") != "b's note" {
		t.Error("the remote changed")
	}

	write(t, a, "evidence/one/run.log", "more\n")
	_, err = Commit(a, "cloud/s1", "a2", []string{"evidence/one/run.log"})
	if code(err) != 5 || !strings.Contains(err.Error(), "1 unpushed commits besides") {
		t.Errorf("two unpushed commits: %v", err)
	}
}

// TestCommitReplayInvalid: a replay that leaves a state wf validate fails,
// each side valid alone, restores the commit and stops with Code 5.
func TestCommitReplayInvalid(t *testing.T) {
	two := newItem("two", 2)
	two.After = []string{"one"}
	a, b := remote(t, newItem("one", 1), newItem("spare", 3))
	// b removes item one by hand; a adds an item that waits for it.
	git(t, b, "rm", "-q", "items/one.yaml")
	if _, err := Commit(b, "jeff", "drop one", []string{"items/one.yaml"}); err != nil {
		t.Fatal(err)
	}
	if err := two.Save(filepath.Join(a, "items", "two.yaml")); err != nil {
		t.Fatal(err)
	}
	_, err := Commit(a, "jeff", "add two", []string{"items/two.yaml"})
	if code(err) != 5 || !strings.Contains(err.Error(), "after names one") {
		t.Fatalf("Commit: %v", err)
	}
	if !exists(a, "items/one.yaml") || !exists(a, "items/two.yaml") ||
		git(t, a, "log", "-1", "--format=%s") != "add two" {
		t.Error("the session's commit was not restored")
	}
}
