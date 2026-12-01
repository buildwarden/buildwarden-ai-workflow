package native

import (
	"path/filepath"
	"strings"
	"testing"
)

// pushCheckout is a loop checkout with two product clones and the queue
// state the push and tag scripts read.
//
//   - .dev/checkouts/o/r is a clone of a bare origin at a path naming o/r,
//     whose trunk main holds one commit. Its worktrees under .scratch/o/r/:
//     item on feat/item; other on feat/other-name (its item names
//     feat/other); trunk on main2; flow, d (detached) and done on their own
//     branches.
//   - .dev/checkouts/o/s is a clone of the same origin, so its origin names
//     o/r, with the worktree .scratch/o/s/item.
//   - .scratch/o/r/loop is a worktree of the loop checkout itself, and
//     .scratch/o/r/plain a plain directory.
//   - .dev/queue holds config.yaml and the items the cases name.
type pushCheckout struct {
	dir, origin, clone string
}

func item(name, repository, branch string) string {
	return "item: " + name + "\ntitle: t\nkind: fix\npriority: 1\nbrief:\n  problem: p\n" +
		"work:\n  - repository: o/first\n    trunk: main\n    branch: feat/elsewhere\n" +
		"  - repository: " + repository + "\n    trunk: main\n    branch: " + branch + "\n" +
		"hosts:\n  - qemu-any\n"
}

func newPushCheckout(t *testing.T) pushCheckout {
	t.Helper()
	needGit(t)
	root := t.TempDir()
	c := pushCheckout{dir: filepath.Join(root, "loop"),
		origin: filepath.Join(root, "remote", "o", "r.git")}
	c.clone = filepath.Join(c.dir, ".dev", "checkouts", "o", "r")
	git(t, root, "init", "-q", c.dir)
	writeFile(t, 0o644, ".dev/\n.scratch/\n", c.dir, ".gitignore")
	git(t, c.dir, "add", ".")
	git(t, c.dir, "commit", "-q", "-m", "loop")

	git(t, root, "init", "-q", "--bare", c.origin)
	git(t, root, "clone", "-q", filepath.ToSlash(c.origin), c.clone)
	git(t, c.clone, "commit", "-q", "--allow-empty", "-m", "one")
	git(t, c.clone, "push", "-q", "origin", "HEAD:refs/heads/main")
	scratch := func(name string) string { return filepath.Join(c.dir, ".scratch", "o", "r", name) }
	for name, branch := range map[string]string{"item": "feat/item", "trunk": "main2",
		"other": "feat/other-name", "flow": "feat/flow", "done": "feat/done",
		"lone": "feat/lone"} {
		git(t, c.clone, "worktree", "add", "-q", "-b", branch, scratch(name))
	}
	git(t, c.clone, "worktree", "add", "-q", "--detach", scratch("d"))
	git(t, c.dir, "worktree", "add", "-q", "-b", "feat/loop", scratch("loop"))
	writeFile(t, 0o644, "x\n", scratch("plain"), "f.txt")

	other := filepath.Join(c.dir, ".dev", "checkouts", "o", "s")
	git(t, root, "clone", "-q", filepath.ToSlash(c.origin), other)
	git(t, other, "worktree", "add", "-q", "-b", "feat/item",
		filepath.Join(c.dir, ".scratch", "o", "s", "item"))

	q := filepath.Join(c.dir, ".dev", "queue")
	writeFile(t, 0o644, "paused: false\nrepositories:\n  - name: o/r\n    trunks:\n"+
		"      - {name: main, merge: jeff}\n      - name: program/x\n"+
		"  - name: o/s\n    trunks:\n      - name: main\n"+
		"machines:\n  - {name: m, hosts: [qemu-any], repositories: [o/r]}\n", q, "config.yaml")
	for name, body := range map[string]string{
		"item":      item("item", "o/r", "feat/item") + "  - repository: o/s\n",
		"other":     item("other", "o/r", "feat/other"),
		"trunk":     item("trunk", "o/r", "main2"),
		"d":         item("d", "o/r", "feat/d"),
		"loop":      item("loop", "o/r", "feat/loop"),
		"plain":     item("plain", "o/r", "feat/plain"),
		"lone":      item("lone", "o/elsewhere", "feat/lone"),
		"flow":      "item: flow\nwork: [{repository: o/r, trunk: main, branch: feat/flow}]\n",
		"done/done": item("done", "o/r", "feat/done"),
	} {
		writeFile(t, 0o644, body, q, "items", name+".yaml")
	}
	return c
}

// TestNativePush runs native-push.sh: each refusal is one line and exit 2
// before anything runs; an open item's branch is pushed to its clone's
// origin under its own name, with its upstream set; a non-fast-forward is
// refused by git.
func TestNativePush(t *testing.T) {
	c := newPushCheckout(t)
	push := script(t, "native-push.sh")
	before := git(t, c.dir, "ls-remote", c.origin)
	trunk := git(t, c.dir, "ls-remote", c.origin, "refs/heads/main")
	for _, tc := range []struct {
		name, dir, want string
		args            []string
	}{
		{"no arguments", "", "takes the repository", nil},
		{"one argument", "", "takes the repository", []string{"o/r"}},
		{"a third argument", "", "takes the repository", []string{"o/r", "item", "--force"}},
		{"not owner/name", "", "bad repository", []string{"r", "item"}},
		{"three parts", "", "bad repository", []string{"o/r/x", "item"}},
		{"dot dot", "", "bad repository", []string{"o/..", "item"}},
		{"an option as the item", "", "bad item", []string{"o/r", "--force"}},
		{"upper case", "", "bad item", []string{"o/r", "Item"}},
		{"a path as the item", "", "bad item", []string{"o/r", "done/done"}},
		{"no item file", "", "not an open item", []string{"o/r", "missing"}},
		{"a done item", "", "not an open item", []string{"o/r", "done"}},
		{"no work entry for it", "", "no work entry for o/r", []string{"o/r", "lone"}},
		{"a repository named outside work", "", "no work entry for o/s", []string{"o/s", "item"}},
		{"a hand-written flow list", "", "no work entry for o/r", []string{"o/r", "flow"}},
		{"not feat/", "", "not feat/", []string{"o/r", "trunk"}},
		{"no clone", "", "not a clone", []string{"o/first", "item"}},
		{"no worktree", "", "not a worktree's top level", []string{"o/r", "plain"}},
		{"another repository's worktree", "", "not a worktree of", []string{"o/r", "loop"}},
		{"detached", "", "detached HEAD", []string{"o/r", "d"}},
		{"another branch", "", "not feat/other,", []string{"o/r", "other"}},
		{"from a subdirectory", ".dev", "checkout root", []string{"o/r", "item"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			refused(t, filepath.Join(c.dir, tc.dir), push, tc.want, tc.args...)
		})
	}
	// A clone whose origin names another repository.
	writeFile(t, 0o644, item("item", "o/s", "feat/item"), c.dir, ".dev", "queue", "items",
		"item.yaml")
	refused(t, c.dir, push, "not o/s", "o/s", "item")
	if got := git(t, c.dir, "ls-remote", c.origin); got != before {
		t.Fatalf("a refusal pushed: %s", got)
	}

	writeFile(t, 0o644, item("item", "o/r", "feat/item"), c.dir, ".dev", "queue", "items",
		"item.yaml")
	wt := filepath.Join(c.dir, ".scratch", "o", "r", "item")
	git(t, wt, "commit", "-q", "--allow-empty", "-m", "work")
	if _, stderr, code := run(t, c.dir, push, "o/r", "item"); code != 0 {
		t.Fatalf("push: exit %d: %s", code, stderr)
	}
	head := git(t, wt, "rev-parse", "HEAD")
	if got := git(t, c.dir, "ls-remote", c.origin, "refs/heads/feat/*"); got !=
		head+"\trefs/heads/feat/item" {
		t.Fatalf("origin has %q, want feat/item at %s", got, head)
	}
	if up := git(t, wt, "rev-parse", "--abbrev-ref", "@{upstream}"); up != "origin/feat/item" {
		t.Fatalf("upstream %q", up)
	}
	git(t, wt, "commit", "-q", "--amend", "--allow-empty", "-m", "rewritten")
	if _, _, code := run(t, c.dir, push, "o/r", "item"); code == 0 || code == 2 {
		t.Fatalf("a non-fast-forward push: exit %d, want git's refusal", code)
	}
	if got := git(t, c.dir, "ls-remote", c.origin); !strings.Contains(got, head) {
		t.Fatalf("the non-fast-forward moved origin: %q", got)
	}
	if got := git(t, c.dir, "ls-remote", c.origin, "refs/heads/main"); got != trunk {
		t.Fatalf("the trunk moved: %q, was %q", got, trunk)
	}
}

// TestCommitFromFile runs the commit form a machine's session uses, since
// the deny Bash(git -C * push*) refuses a -m message that contains " push":
// the message in a file beside the worktree, and git -C <wt> commit -F. It
// commits, and the worktree is left clean for the wrapper's cleanup.
func TestCommitFromFile(t *testing.T) {
	c := newPushCheckout(t)
	wt := filepath.Join(".scratch", "o", "r", "item")
	const msg = "a push fix\n\nThe body.\n"
	writeFile(t, 0o644, "two\n", c.dir, wt, "f.txt")
	writeFile(t, 0o644, msg, c.dir, wt+".msg")
	git(t, c.dir, "-C", wt, "add", "f.txt")
	git(t, c.dir, "-C", wt, "commit", "-q", "-F", "../item.msg")
	if got := git(t, c.dir, "-C", wt, "log", "-1", "--format=%B"); got != strings.TrimSpace(msg) {
		t.Fatalf("committed message %q, want %q", got, msg)
	}
	if st := git(t, c.dir, "-C", wt, "status", "--porcelain"); st != "" {
		t.Fatalf("the worktree is not clean: %q", st)
	}
}
