package native

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestNativeTag runs native-tag.sh in newPushCheckout's checkout, whose
// config.yaml lists the trunks main and program/x for o/r: each refusal is
// one line and exit 2 before a tag is created; a tag is created as an
// annotated tag at the commit and pushed to the clone's origin; a second run
// is refused, as the remote has it.
func TestNativeTag(t *testing.T) {
	c := newPushCheckout(t)
	tag := script(t, "native-tag.sh")
	for _, kv := range [][2]string{{"user.name", "t"}, {"user.email", "t@t"},
		{"tag.gpgsign", "false"}} {
		git(t, c.clone, "config", kv[0], kv[1])
	}
	in := git(t, c.clone, "rev-parse", "origin/main")
	// A commit on the second trunk, and one on no trunk of origin.
	git(t, c.clone, "commit", "-q", "--allow-empty", "-m", "program")
	program := git(t, c.clone, "rev-parse", "HEAD")
	git(t, c.clone, "push", "-q", "origin", "HEAD:refs/heads/program/x")
	git(t, c.clone, "commit", "-q", "--allow-empty", "-m", "out")
	out := git(t, c.clone, "rev-parse", "HEAD")
	git(t, c.clone, "push", "-q", "origin", "HEAD:refs/heads/feat/out",
		in+":refs/tags/v0.1.0-dev.3")

	for _, tc := range []struct {
		name, dir, want string
		args            []string
	}{
		{"no arguments", "", "takes the repository", nil},
		{"two arguments", "", "takes the repository", []string{"o/r", "v0.1.0"}},
		{"an extra argument", "", "takes the repository", []string{"o/r", "v0.1.0", in, "--force"}},
		{"not owner/name", "", "bad repository", []string{"r", "v0.1.0", in}},
		{"three parts", "", "bad repository", []string{"o/r/x", "v0.1.0", in}},
		{"an option as the tag", "", "bad tag", []string{"o/r", "--delete", in}},
		{"a refspec as the tag", "", "bad tag", []string{"o/r", "+v1:v2", in}},
		{"a branch as the commit", "", "bad commit", []string{"o/r", "v0.1.0", "main"}},
		{"a short commit", "", "bad commit", []string{"o/r", "v0.1.0", in[:12]}},
		{"a repository config.yaml lacks", "", "lists no trunk", []string{"o/none", "v0.1.0", in}},
		{"another repository's clone", "", "not o/s", []string{"o/s", "v0.1.0", in}},
		{"outside every trunk", "", "is in no trunk of o/r on origin (main program/x)",
			[]string{"o/r", "v0.1.0", out}},
		{"the remote has it", "", "already has v0.1.0-dev.3 at " + in,
			[]string{"o/r", "v0.1.0-dev.3", in}},
		{"from a subdirectory", ".dev", "checkout root", []string{"o/r", "v0.1.0", in}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			refused(t, filepath.Join(c.dir, tc.dir), tag, tc.want, tc.args...)
		})
	}
	if got := git(t, c.dir, "ls-remote", "--tags", c.origin); strings.Contains(got, "v0.1.0\n") ||
		strings.HasSuffix(got, "v0.1.0") {
		t.Fatalf("a refusal pushed a tag: %s", got)
	}

	for name, sha := range map[string]string{"v0.1.0": in, "conformance/v0.2.0-rc.1": program} {
		if _, stderr, code := run(t, c.dir, tag, "o/r", name, sha); code != 0 {
			t.Fatalf("%s: exit %d: %s", name, code, stderr)
		}
		obj := git(t, c.dir, "--git-dir", c.origin, "rev-parse", "refs/tags/"+name)
		if kind := git(t, c.dir, "--git-dir", c.origin, "cat-file", "-t", obj); kind != "tag" {
			t.Fatalf("%s is a %s, not an annotated tag", name, kind)
		}
		if at := git(t, c.dir, "--git-dir", c.origin, "rev-parse",
			"refs/tags/"+name+"^{commit}"); at != sha {
			t.Fatalf("%s is at %s, want %s", name, at, sha)
		}
	}
	refused(t, c.dir, tag, "already has v0.1.0 at "+in, "o/r", "v0.1.0", in)
	// A local tag at another commit is not moved or pushed.
	git(t, c.clone, "tag", "v0.2.0", program)
	refused(t, c.dir, tag, "a local tag v0.2.0 is at "+program, "o/r", "v0.2.0", in)
}
