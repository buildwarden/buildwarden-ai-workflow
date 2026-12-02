package repo

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fixture is a bare origin and a clone of it under <checkouts>/o/r, with
// main holding a.txt, b.txt and c.txt.
type fixture struct {
	t         *testing.T
	checkouts string
	repo      Repo
}

// gitCmd is git in dir with a fixed identity and no machine configuration,
// so a test reads the same on every machine.
func gitCmd(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_CONFIG_SYSTEM="+os.DevNull, "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	return cmd
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := gitCmd(dir, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	root := t.TempDir()
	origin := filepath.Join(root, "origin.git")
	f := &fixture{t: t, checkouts: filepath.Join(root, "checkouts")}
	dir := filepath.Join(f.checkouts, "o", "r")
	gitIn(t, root, "init", "-q", "--bare", "-b", "main", origin)
	gitIn(t, root, "clone", "-q", origin, dir)
	gitIn(t, dir, "checkout", "-q", "-b", "main")
	f.repo = Repo{Dir: dir}
	f.commit("main", "a.txt", "b.txt", "c.txt")
	return f
}

// commit changes the paths on the branch, creating it from main when new,
// pushes it and returns the commit.
func (f *fixture) commit(branch string, paths ...string) string {
	f.t.Helper()
	dir := f.repo.Dir
	if _, err := exec.Command("git", "-C", dir, "rev-parse", "--verify", "-q",
		"refs/heads/"+branch).Output(); err != nil && branch != "main" {
		gitIn(f.t, dir, "branch", branch, "main")
	}
	if branch != gitIn(f.t, dir, "symbolic-ref", "--short", "HEAD") {
		gitIn(f.t, dir, "checkout", "-q", branch)
	}
	for _, p := range paths {
		old, _ := os.ReadFile(filepath.Join(dir, p))
		if err := os.WriteFile(filepath.Join(dir, p), append(old, []byte(branch+" "+p+"\n")...),
			0o644); err != nil {
			f.t.Fatal(err)
		}
	}
	gitIn(f.t, dir, "add", "-A")
	gitIn(f.t, dir, "commit", "-q", "-m", "change "+strings.Join(paths, " "))
	gitIn(f.t, dir, "push", "-q", "origin", branch)
	return gitIn(f.t, dir, "rev-parse", "HEAD")
}

func TestAt(t *testing.T) {
	f := newFixture(t)
	if r, err := At(f.checkouts, "o/r"); err != nil || r.Dir != f.repo.Dir {
		t.Fatalf("At = %v, %v", r, err)
	}
	_, err := At(f.checkouts, "o/absent")
	if err == nil || !strings.Contains(err.Error(), "git clone https://github.com/o/absent.git") {
		t.Fatalf("At of a missing clone = %v; want the clone command", err)
	}
}

// TestHeadAndFetch: Head is the remote's branch as the last fetch saw it,
// and "" for a branch the remote lacks.
func TestHeadAndFetch(t *testing.T) {
	f := newFixture(t)
	want := f.commit("feat/x", "a.txt")
	if got, err := f.repo.Head("feat/x"); err != nil || got != want {
		t.Fatalf("Head = %q, %v; want %q", got, err, want)
	}
	if got, err := f.repo.Head("feat/none"); err != nil || got != "" {
		t.Fatalf("Head of an absent branch = %q, %v", got, err)
	}
	// Another clone pushes; this one sees it only after Fetch.
	other := filepath.Join(t.TempDir(), "other")
	gitIn(t, f.repo.Dir, "clone", "-q", gitIn(t, f.repo.Dir, "remote", "get-url", "origin"), other)
	gitIn(t, other, "checkout", "-q", "feat/x")
	if err := os.WriteFile(filepath.Join(other, "new.txt"), []byte("n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, other, "add", "-A")
	gitIn(t, other, "commit", "-q", "-m", "more")
	gitIn(t, other, "push", "-q", "origin", "feat/x")
	moved := gitIn(t, other, "rev-parse", "HEAD")
	if got, _ := f.repo.Head("feat/x"); got != want {
		t.Fatalf("Head moved without a fetch: %q", got)
	}
	if err := f.repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.repo.Head("feat/x"); got != moved {
		t.Fatalf("Head after Fetch = %q; want %q", got, moved)
	}
}

// TestOwnDelta: the branch's own changes count; what a merge of the trunk
// brought does not, whether the merge is clean or needed a resolution.
func TestOwnDelta(t *testing.T) {
	f := newFixture(t)
	dir := f.repo.Dir
	c1 := f.commit("feat/x", "a.txt")
	c2 := f.commit("feat/x", "b.txt")
	check := func(what, from, to string, want ...string) {
		t.Helper()
		got, err := f.repo.OwnDelta("main", from, to)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("%s: OwnDelta = %v, %v; want %v", what, got, err, want)
		}
	}
	check("a commit of its own", c1, c2, "b.txt")
	check("nothing", c2, c2)

	// The trunk changes c.txt and is merged in: not the branch's change.
	f.commit("main", "c.txt")
	gitIn(t, dir, "checkout", "-q", "feat/x")
	gitIn(t, dir, "merge", "-q", "--no-ff", "--no-edit", "main")
	gitIn(t, dir, "push", "-q", "origin", "feat/x")
	merged := gitIn(t, dir, "rev-parse", "HEAD")
	check("a clean merge of the trunk", c2, merged)
	c3 := f.commit("feat/x", "a.txt")
	check("its own change after the merge", c2, c3, "a.txt")

	// The trunk and the branch both change b.txt: the resolution is the
	// branch's own.
	f.commit("main", "b.txt")
	gitIn(t, dir, "checkout", "-q", "feat/x")
	out, err := gitCmd(dir, "merge", "-q", "--no-edit", "main").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "CONFLICT") {
		t.Fatalf("the merge did not stop on a conflict: %v: %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("resolved\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "merge main, resolving b.txt")
	gitIn(t, dir, "push", "-q", "origin", "feat/x")
	check("a merge that needed a resolution", c3, gitIn(t, dir, "rev-parse", "HEAD"), "b.txt")
}

func TestChangedShowIsAncestor(t *testing.T) {
	f := newFixture(t)
	base := gitIn(t, f.repo.Dir, "rev-parse", "main")
	head := f.commit("feat/x", "a.txt", "new.txt")
	f.commit("main", "c.txt")
	got, err := f.repo.Changed("main", "feat/x")
	if err != nil || !slices.Equal(got, []string{"a.txt", "new.txt"}) {
		t.Fatalf("Changed = %v, %v", got, err)
	}
	data, err := f.repo.Show("refs/remotes/origin/feat/x", "new.txt")
	if err != nil || string(data) != "feat/x new.txt\n" {
		t.Fatalf("Show = %q, %v", data, err)
	}
	if _, err := f.repo.Show("refs/remotes/origin/main", "new.txt"); err == nil {
		t.Fatal("Show of a file the revision lacks did not fail")
	}
	for _, c := range []struct {
		a, b string
		want bool
	}{{base, head, true}, {head, base, false}, {head, head, true}} {
		if got, err := f.repo.IsAncestor(c.a, c.b); err != nil || got != c.want {
			t.Fatalf("IsAncestor(%s, %s) = %v, %v", c.a, c.b, got, err)
		}
	}
}

// TestLines: the lines a branch adds and removes against its merge base
// with the trunk, by path; what the trunk gained since is not counted, and a
// binary file, which has no lines, is -1.
func TestLines(t *testing.T) {
	f := newFixture(t)
	f.commit("feat/x", "a.txt", "new_test.go")
	f.commit("feat/x", "a.txt")
	dir := f.repo.Dir
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "commit", "-q", "-am", "empty b.txt")
	gitIn(t, dir, "push", "-q", "origin", "feat/x")
	f.commit("main", "c.txt")
	got, err := f.repo.Lines("main", "feat/x")
	want := map[string]int{"a.txt": 2, "new_test.go": 1, "b.txt": 1}
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("Lines = %v, %v; want %v", got, err, want)
	}
	gitIn(t, dir, "checkout", "-q", "feat/x")
	if err := os.WriteFile(filepath.Join(dir, "x.bin"), []byte{0, 1, 2, 0}, 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "a binary file")
	gitIn(t, dir, "push", "-q", "origin", "feat/x")
	want["x.bin"] = -1
	if got, err := f.repo.Lines("main", "feat/x"); err != nil || !maps.Equal(got, want) {
		t.Fatalf("Lines of a branch with a binary file = %v, %v; want %v", got, err, want)
	}
}

func TestWorktreeAndCleanAt(t *testing.T) {
	f := newFixture(t)
	head := f.commit("feat/x", "a.txt")
	if got, want := Worktree("s", "o/r", "x"), filepath.Join("s", "o", "r", "x"); got != want {
		t.Fatalf("Worktree = %q; want %q", got, want)
	}
	if err := CleanAt(f.repo.Dir, head); err != nil {
		t.Fatalf("CleanAt at the head = %v", err)
	}
	if err := CleanAt(f.repo.Dir, strings.Repeat("0", 40)); err == nil {
		t.Fatal("CleanAt of another commit passed")
	}
	if err := os.WriteFile(filepath.Join(f.repo.Dir, "left.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CleanAt(f.repo.Dir, head); err == nil ||
		!strings.Contains(err.Error(), "uncommitted") {
		t.Fatalf("CleanAt with an untracked file = %v", err)
	}
	if err := CleanAt(filepath.Join(t.TempDir(), "none"), head); err == nil {
		t.Fatal("CleanAt of a missing directory passed")
	}
}
