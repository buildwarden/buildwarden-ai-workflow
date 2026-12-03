package store

import (
	"path/filepath"
	"testing"
)

// TestFetchInAOneBranchClone: a clone made for main alone (a cloud session's,
// or one made with --depth) maps no other branch, so a bare "fetch origin
// queue" leaves origin/queue absent. fetch names the refspec and brings it.
func TestFetchInAOneBranchClone(t *testing.T) {
	isolate(t)
	tmp := t.TempDir()
	origin, seed := filepath.Join(tmp, "origin.git"), filepath.Join(tmp, "seed")
	git(t, tmp, "init", "-q", "--bare", "-b", "main", origin)
	git(t, tmp, "init", "-q", "-b", "main", seed)
	write(t, seed, "README.md", "loop\n")
	git(t, seed, "add", "-A")
	git(t, seed, "commit", "-q", "-m", "main")
	git(t, seed, "push", "-q", origin, "main")
	git(t, seed, "checkout", "-q", "--orphan", Branch)
	write(t, seed, "config.yaml", "paused: true\n")
	git(t, seed, "add", "-A")
	git(t, seed, "commit", "-q", "-m", "queue")
	git(t, seed, "push", "-q", origin, Branch)
	want := git(t, seed, "rev-parse", "HEAD")

	clone := filepath.Join(tmp, "clone")
	git(t, tmp, "clone", "-q", "--single-branch", "--branch", "main", "file://"+origin, clone)
	g := stateGit{dir: clone}
	if _, err := g.run("rev-parse", "-q", "--verify", "origin/"+Branch); err == nil {
		t.Fatal("the clone already maps origin/queue: the case is not the one-branch one")
	}
	if err := g.fetch(); err != nil {
		t.Fatal(err)
	}
	if got := git(t, clone, "rev-parse", "origin/"+Branch); got != want {
		t.Errorf("origin/%s = %s after fetch, want %s", Branch, got, want)
	}
}

// TestPushInAOneBranchClone: after a push from such a clone origin/queue is
// what was pushed, so the next command does not see a stale queue.
func TestPushInAOneBranchClone(t *testing.T) {
	isolate(t)
	tmp := t.TempDir()
	origin, seed := filepath.Join(tmp, "origin.git"), filepath.Join(tmp, "seed")
	git(t, tmp, "init", "-q", "--bare", "-b", "main", origin)
	git(t, tmp, "init", "-q", "-b", "main", seed)
	write(t, seed, "README.md", "loop\n")
	git(t, seed, "add", "-A")
	git(t, seed, "commit", "-q", "-m", "main")
	git(t, seed, "push", "-q", origin, "main")
	git(t, seed, "checkout", "-q", "--orphan", Branch)
	write(t, seed, ConfigFile, "paused: true\n")
	git(t, seed, "add", "-A")
	git(t, seed, "commit", "-q", "-m", "queue")
	git(t, seed, "push", "-q", origin, Branch)

	clone := filepath.Join(tmp, "clone")
	git(t, tmp, "clone", "-q", "--single-branch", "--branch", "main", "file://"+origin, clone)
	g := stateGit{dir: clone}
	if err := g.fetch(); err != nil {
		t.Fatal(err)
	}
	git(t, clone, "checkout", "-q", "-B", Branch, "origin/"+Branch)
	write(t, clone, ConfigFile, "paused: false\n")
	git(t, clone, "commit", "-q", "-am", "unpause")
	if rejected, err := g.push(); err != nil || rejected {
		t.Fatalf("push: rejected %v, %v", rejected, err)
	}
	if head, at := git(t, clone, "rev-parse", "HEAD"), git(t, clone, "rev-parse",
		"origin/"+Branch); head != at {
		t.Errorf("origin/%s is %s after the push, want the pushed %s", Branch, at, head)
	}
	if err := ConfigPushed(clone); err != nil {
		t.Errorf("ConfigPushed after the push: %v", err)
	}
}
