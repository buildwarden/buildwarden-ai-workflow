package native

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// stubBody is a script that prints its name and WARDEN_A, and exits with
// WARDEN_EXIT.
func stubBody(name string) string {
	return "#!/bin/sh\necho \"" + name + " WARDEN_A=$WARDEN_A\"\nexit ${WARDEN_EXIT:-0}\n"
}

// goPkg is a Go test that fails unless WARDEN_A reaches it.
const goPkg = "package gopkg\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\n" +
	"func TestVar(t *testing.T) {\n\tif os.Getenv(\"WARDEN_A\") == \"\" {\n" +
	"\t\tt.Fatal(\"WARDEN_A unset\")\n\t}\n}\n"

// newLoopCheckout returns a temporary loop checkout: a repository tracking
// tools/x.sh and the Go package gopkg, with
//
//   - .dev/checkouts/w/r, a product clone tracking tools/x.sh,
//     tools/workflow/z.sh and gopkg;
//   - .scratch/w/r/i, that clone's worktree, with an untracked tools/y.sh,
//     tools/x* (not on Windows) and dist/warden;
//   - .scratch/w/r/j, a worktree of the loop checkout itself, which tracks
//     tools/x.sh too, with an untracked dist/warden;
//   - .scratch/w/r/p, a plain directory with a tools/x.sh;
//   - .scratch/n/r/i, a worktree of a repository with no clone under
//     .dev/checkouts, tracking tools/x.sh, with an untracked dist/warden.
func newLoopCheckout(t *testing.T) string {
	t.Helper()
	needGit(t)
	repo := t.TempDir()
	clone := filepath.Join(repo, ".dev", "checkouts", "w", "r")
	wt := func(name ...string) string {
		return filepath.Join(append([]string{repo, ".scratch"}, name...)...)
	}
	git(t, repo, "init", "-q")
	writeFile(t, 0o755, stubBody("loop-x"), repo, "tools", "x.sh")
	writeFile(t, 0o644, "module example.test/loop\n\ngo 1.21\n", repo, "go.mod")
	writeFile(t, 0o644, goPkg, repo, "gopkg", "v_test.go")
	writeFile(t, 0o644, ".dev/\n.scratch/\n", repo, ".gitignore")
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-q", "-m", "loop")

	writeFile(t, 0o755, stubBody("x"), clone, "tools", "x.sh")
	writeFile(t, 0o755, stubBody("z"), clone, "tools", "workflow", "z.sh")
	writeFile(t, 0o644, "module example.test/product\n\ngo 1.21\n", clone, "go.mod")
	writeFile(t, 0o644, goPkg, clone, "gopkg", "v_test.go")
	git(t, clone, "init", "-q")
	git(t, clone, "add", ".")
	git(t, clone, "commit", "-q", "-m", "product")
	git(t, clone, "worktree", "add", "-q", "--detach", wt("w", "r", "i"))
	writeFile(t, 0o755, stubBody("y"), wt("w", "r", "i", "tools", "y.sh"))
	if runtime.GOOS != "windows" {
		writeFile(t, 0o755, stubBody("glob"), wt("w", "r", "i", "tools", "x*"))
	}
	writeFile(t, 0o755, stubBody("warden"), wt("w", "r", "i", "dist", "warden"))

	git(t, repo, "worktree", "add", "-q", "--detach", wt("w", "r", "j"))
	writeFile(t, 0o755, stubBody("j-warden"), wt("w", "r", "j", "dist", "warden"))
	writeFile(t, 0o755, stubBody("p"), wt("w", "r", "p", "tools", "x.sh"))

	far := t.TempDir()
	git(t, far, "init", "-q")
	writeFile(t, 0o755, stubBody("n-x"), far, "tools", "x.sh")
	git(t, far, "add", ".")
	git(t, far, "commit", "-q", "-m", "far")
	git(t, far, "worktree", "add", "-q", "--detach", wt("n", "r", "i"))
	writeFile(t, 0o755, stubBody("n-warden"), wt("n", "r", "i", "dist", "warden"))
	return repo
}

// TestNativeRun runs native-run.sh in newLoopCheckout's checkout. An empty
// want is a refusal: exit 2, nothing run, one line on stderr.
func TestNativeRun(t *testing.T) {
	repo := newLoopCheckout(t)
	launcher := script(t, "native-run.sh")
	const (
		i = ".scratch/w/r/i"
		x = i + "/tools/x.sh"
		w = i + "/dist/warden"
		a = "WARDEN_A=1"
	)
	args := func(a ...string) []string { return a }
	tests := []struct {
		name string
		args []string
		want string
		code int
	}{
		{"script", args("--", x), "x WARDEN_A=\n", 0},
		{"script with variable", args("WARDEN_A=a b", "--", x), "x WARDEN_A=a b\n", 0},
		{"warden with variable", args(a, "--", w), "warden WARDEN_A=1\n", 0},
		{"exit status", args("WARDEN_EXIT=7", "--", w), "warden WARDEN_A=\n", 7},
		{"non-WARDEN name", args("PATH=/x", "--", w), "", 2},
		{"lower-case name", args("WARDEN_a=1", "--", w), "", 2},
		{"secret name", args("WARDEN_X_PASSWORD=1", "--", w), "", 2},
		{"token name", args("WARDEN_X_TOKEN=1", "--", x), "", 2},
		{"word before --", args(a, w), "", 2},
		{"assignment only", args(a), "", 2},
		{"no command", args(a, "--"), "", 2},
		{"other command", args(a, "--", "sh", "-c", "echo bad"), "", 2},
		{"the loop's own script", args(a, "--", "tools/x.sh"), "", 2},
		{"go run", args(a, "--", "go", "run", "."), "", 2},
		{"go -C not .scratch", args(a, "--", "go", "-C", "..", "test"), "", 2},
		{"go -C two components", args(a, "--", "go", "-C", ".scratch/w/r", "test"), "", 2},
		{"go -C other repository", args(a, "--", "go", "-C", ".scratch/w/r/j", "test"), "", 2},
		{"go -C no clone", args(a, "--", "go", "-C", ".scratch/n/r/i", "test"), "", 2},
		{"dotdot component", args("--", i+"/tools/../tools/x.sh"), "", 2},
		{"dot component", args("--", i+"/tools/./x.sh"), "", 2},
		{"empty component", args("--", i+"/tools//x.sh"), "", 2},
		{"dotdot name", args("--", ".scratch/w/../r/tools/x.sh"), "", 2},
		{"dotdot after warden", args(a, "--", w+"/../x"), "", 2},
		{"untracked script", args("--", i+"/tools/y.sh"), "", 2},
		{"branch tools/workflow", args("--", i+"/tools/workflow/z.sh"), "", 2},
		{"warden without variable", args("--", w), "", 2},
		{"script name with space", args("--", i+"/x.sh foo/tools/bar"), "", 2},
		// Each of the next three passes every check but one: tools/x.sh is
		// tracked in each, by the loop checkout for the plain directory.
		{"plain directory", args("--", ".scratch/w/r/p/tools/x.sh"), "", 2},
		{"other repository", args("--", ".scratch/w/r/j/tools/x.sh"), "", 2},
		{"no clone", args("--", ".scratch/n/r/i/tools/x.sh"), "", 2},
		{"warden, other repository", args(a, "--", ".scratch/w/r/j/dist/warden"), "", 2},
		{"warden, no clone", args(a, "--", ".scratch/n/r/i/dist/warden"), "", 2},
		{"one component", args("--", ".scratch/w/tools/x.sh"), "", 2},
		{"two components", args("--", ".scratch/w/r/tools/x.sh"), "", 2},
		{"four components", args("--", i+"/k/tools/x.sh"), "", 2},
	}
	// An untracked file named "x*" matches the tracked x.sh as a glob.
	// Windows file names cannot hold "*".
	if runtime.GOOS != "windows" {
		tests = append(tests, tests[0])
		tests[len(tests)-1].name, tests[len(tests)-1].args = "glob name", args("--", i+"/tools/x*")
		tests[len(tests)-1].want, tests[len(tests)-1].code = "", 2
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.want == "" {
				refused(t, repo, launcher, "accepted:", tc.args...)
				return
			}
			stdout, stderr, code := run(t, repo, launcher, tc.args...)
			if code != tc.code || stdout != tc.want {
				t.Fatalf("exit %d, stdout %q; want exit %d, stdout %q (stderr %q)",
					code, stdout, tc.code, tc.want, stderr)
			}
		})
	}
	// The relative paths it checks are the session's only from the root.
	refused(t, filepath.Join(repo, "tools"), launcher, "checkout root", "--", x)
}

// TestNativeRunGo runs the go forms on the package gopkg, whose test fails
// unless WARDEN_A reaches it. go test's output carries a timing, so only its
// start is compared.
func TestNativeRunGo(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found")
	}
	repo := newLoopCheckout(t)
	launcher := script(t, "native-run.sh")
	const a, p = "WARDEN_A=1", "./gopkg"
	for _, tc := range []struct {
		name string
		args []string
		want string
		code int
	}{
		{"go test", []string{a, "--", "go", "test", p}, "ok", 0},
		{"go -C test", []string{a, "--", "go", "-C", ".scratch/w/r/i", "test", p}, "ok", 0},
		{"variable empty", []string{"WARDEN_A=", "--", "go", "test", p}, "--- FAIL", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := run(t, repo, launcher, tc.args...)
			if code != tc.code || !strings.HasPrefix(stdout, tc.want) {
				t.Fatalf("exit %d, stdout %q; want exit %d, stdout from %q (%q)",
					code, stdout, tc.code, tc.want, stderr)
			}
		})
	}
}

// TestNativeRunPush: the one push a native session makes is the item's
// branch, git -C <wt> push origin feat/<item>, word for word. Every other
// shape is refused before git runs, so a trunk, queue, a tag, a forced or
// deleting refspec and any flag stay out of the session's reach.
func TestNativeRunPush(t *testing.T) {
	repo := newLoopCheckout(t)
	launcher := script(t, "native-run.sh")
	const i = ".scratch/w/r/i"
	// origin's path ends in w/r.git, the repository .scratch/w/r names, as
	// github.com/<owner>/<name>.git does; elsewhere is w/x.git, another
	// repository a push could be sent to by config.
	remotes := t.TempDir()
	git(t, remotes, "init", "-q", "--bare", "w/r.git")
	git(t, remotes, "init", "-q", "--bare", "w/x.git")
	origin := filepath.ToSlash(filepath.Join(remotes, "w", "r.git"))
	elsewhere := filepath.ToSlash(filepath.Join(remotes, "w", "x.git"))
	git(t, filepath.Join(repo, ".dev", "checkouts", "w", "r"), "remote", "add", "origin", origin)
	wt := filepath.Join(repo, i)
	git(t, wt, "switch", "-q", "-c", "feat/i")
	push := func(words ...string) []string {
		return append([]string{"--", "git", "-C"}, words...)
	}
	for name, args := range map[string][]string{
		"a trunk":               push(i, "push", "origin", "main"),
		"another feat branch":   push(i, "push", "origin", "feat/x"),
		"forced by a flag":      push(i, "push", "--force", "origin", "feat/i"),
		"forced by a refspec":   push(i, "push", "origin", "+feat/i"),
		"onto a trunk":          push(i, "push", "origin", "feat/i:main"),
		"a remote branch gone":  push(i, "push", "origin", ":feat/i"),
		"two refspecs":          push(i, "push", "origin", "feat/i", "main"),
		"a flag after":          push(i, "push", "origin", "feat/i", "--tags"),
		"another remote":        push(i, "push", "upstream", "feat/i"),
		"not a push":            push(i, "fetch", "origin", "feat/i"),
		"not a worktree path":   push("..", "push", "origin", "feat/i"),
		"another repository":    push(".scratch/w/r/j", "push", "origin", "feat/j"),
		"with an assignment":    append([]string{"WARDEN_A=1"}, push(i, "push", "origin", "feat/i")...),
		"from the loop's clone": push(".dev/checkouts/w/r", "push", "origin", "feat/i"),
	} {
		t.Run(name, func(t *testing.T) { refused(t, repo, launcher, "accepted:", args...) })
	}
	// The right words with config that would turn them into another push:
	// each is refused, and origin gets no branch at all.
	clone := filepath.Join(repo, ".dev", "checkouts", "w", "r")
	for key, value := range map[string]string{
		"remote.origin.push":                    "+refs/heads/feat/i:refs/heads/main",
		"remote.origin.pushurl":                 t.TempDir(),
		"remote.origin.mirror":                  "true",
		"url." + t.TempDir() + ".pushInsteadOf": origin,
	} {
		t.Run(key, func(t *testing.T) {
			git(t, clone, "config", key, value)
			defer git(t, clone, "config", "--unset", key)
			refused(t, repo, launcher, "git config sets", push(i, "push", "origin", "feat/i")...)
			if refs := git(t, origin, "for-each-ref"); refs != "" {
				t.Fatalf("origin has %q after a refused push", refs)
			}
		})
	}
	// Config that leads the push to another repository through origin's URL
	// rather than a push key: the URL itself, or an insteadOf that rewrites
	// it. Each is refused, and neither repository gets a branch.
	for name, config := range map[string][]string{
		"remote.origin.url": {"remote.origin.url", elsewhere},
		"url.*.insteadOf":   {"url." + elsewhere + ".insteadOf", origin},
		// git pushes to every URL of the remote, so one wrong one is enough.
		"a second push URL": {"--add", "remote.origin.url", elsewhere},
	} {
		t.Run(name, func(t *testing.T) {
			key := config[len(config)-2]
			git(t, clone, append([]string{"config"}, config...)...)
			defer func() {
				git(t, clone, "config", "--unset-all", key)
				if key == "remote.origin.url" {
					git(t, clone, "config", key, origin)
				}
			}()
			refused(t, repo, launcher, "is not w/r's", push(i, "push", "origin", "feat/i")...)
			for _, r := range []string{origin, elsewhere} {
				if refs := git(t, r, "for-each-ref"); refs != "" {
					t.Fatalf("%s has %q after a refused push", r, refs)
				}
			}
		})
	}
	// An insteadOf that leads to the same repository, as a machine's https to
	// ssh rewrite does, is not refused: only where the push lands is judged.
	git(t, clone, "config", "url."+origin+".insteadOf", "https://example.test/w/r")
	git(t, clone, "config", "remote.origin.url", "https://example.test/w/r")
	// Config the script overrides rather than refuses: an annotated tag on
	// the head stays behind although push.followTags asks for it.
	git(t, clone, "config", "push.followTags", "true")
	git(t, wt, "tag", "-a", "-m", "t", "v1")
	if out, stderr, code := run(t, repo, launcher, push(i, "push", "origin", "feat/i")...); code != 0 {
		t.Fatalf("the item's branch: exit %d, %s%s", code, out, stderr)
	}
	if got, want := git(t, origin, "rev-parse", "feat/i"), git(t, wt, "rev-parse", "HEAD"); got != want {
		t.Fatalf("origin's feat/i is %s, the worktree's head %s", got, want)
	}
	if refs := git(t, origin, "for-each-ref", "--format=%(refname)"); refs != "refs/heads/feat/i" {
		t.Fatalf("origin has %q, want refs/heads/feat/i alone", refs)
	}
}
