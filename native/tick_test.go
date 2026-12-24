package native

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// testKey stands in for the API key: nothing may print it.
const testKey = "sk-ant-test-0000"

// fakeSecurity is a security that records its arguments in $CALLS and, as
// $SECURITY says, prints testKey ("key"), prints nothing ("empty") or fails
// with exit 44 ("missing"). The fake uname prints $UNAME, so Linux can run
// the Darwin branch.
func writeFakeSecurity(t *testing.T, dir string) {
	t.Helper()
	writeFile(t, 0o755, "#!/bin/sh\necho \"security $*\" >>\"$CALLS\"\ncase \"$SECURITY\" in\n"+
		"key) printf '%s\\n' \""+testKey+"\" ;;\nempty) ;;\n"+
		"*) echo 'security: The specified item could not be found in the keychain.' >&2; exit 44 ;;\n"+
		"esac\n", dir, "security")
	writeFile(t, 0o755, "#!/bin/sh\nprintf '%s\\n' \"$UNAME\"\n", dir, "uname")
}

// keyEnv returns the test's environment without the variables that steer
// the key's source, plus extra.
func keyEnv(extra ...string) []string {
	var env []string
	for _, e := range os.Environ() {
		name, _, _ := strings.Cut(e, "=")
		switch name {
		case "ANTHROPIC_API_KEY", "BW_KEYCHAIN_SERVICE", "BW_KEYCHAIN_ACCOUNT":
			continue
		}
		env = append(env, e)
	}
	return append(env, extra...)
}

// The keychain item's default names, and what the scripts say about them.
const (
	defSvc  = "com.buildwarden.native-tick"
	defAcct = "anthropic-api-key"
	defItem = "(service " + defSvc + ", account " + defAcct
	defFix  = "add it with security add-generic-password -s " + defSvc +
		" -a " + defAcct + " -w"
	defRead    = "security find-generic-password -s " + defSvc + " -a " + defAcct + " -w"
	fromChain  = "auth: API key from the login keychain " + defItem + ")"
	cannotRead = "stop: cannot read the Anthropic API key from the login keychain " + defItem
)

// TestTickAPIKey runs native-tick.sh's api_key against a fake security: on
// Darwin it reads the named keychain item, logs where the key came from and
// never the key, and a key it cannot read stops the run with one line naming
// the item and the fix; off Darwin, and with ANTHROPIC_API_KEY set, it reads
// nothing.
func TestTickAPIKey(t *testing.T) {
	bash := posixBash(t)
	// The wrapper's stop prints its reason and exits 1; the last line
	// reports key for the test alone.
	body := "set -euo pipefail\n" + `stop() { echo "stop: $1"; exit 1; }` + "\n" +
		tickFunc(t, "api_key") + `PATH=$FAKES; api_key; printf 'key=[%s]\n' "$key"`
	overrides := []string{"BW_KEYCHAIN_SERVICE=bw-test-svc", "BW_KEYCHAIN_ACCOUNT=bw-test-acct"}
	fromEnv := []string{"ANTHROPIC_API_KEY=sk-ant-test-from-env"}
	for _, c := range []struct {
		name, uname, security string
		env                   []string
		code                  int
		line                  string // what api_key prints
		key                   string // "" when it stops
		calls                 string
	}{
		{"keychain", "Darwin", "key", nil, 0, fromChain, testKey, defRead},
		{"overrides", "Darwin", "key", overrides, 0,
			"auth: API key from the login keychain (service bw-test-svc, account bw-test-acct)",
			testKey, "security find-generic-password -s bw-test-svc -a bw-test-acct -w"},
		{"missing", "Darwin", "missing", nil, 1,
			cannotRead + "; security exit 44): " + defFix, "", defRead},
		{"empty", "Darwin", "empty", nil, 1,
			cannotRead + "; security exit 0): " + defFix, "", defRead},
		{"not macOS", "Linux", "key", nil, 0, "auth: claude's own login (not macOS)", "", ""},
		{"environment", "Darwin", "key", fromEnv, 0,
			"auth: ANTHROPIC_API_KEY from the environment", "sk-ant-test-from-env", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			fakes := t.TempDir()
			writeFakeSecurity(t, fakes)
			calls := filepath.Join(fakes, "calls")
			cmd := exec.Command(bash, "-c", body)
			cmd.Env = keyEnv(append([]string{"FAKES=" + fakes, "CALLS=" + calls,
				"UNAME=" + c.uname, "SECURITY=" + c.security}, c.env...)...)
			out, code := runCode(t, cmd)
			if code != c.code {
				t.Errorf("exit %d, want %d: %s", code, c.code, out)
			}
			want := c.line
			if c.code == 0 {
				want += "\nkey=[" + c.key + "]"
			}
			if got := strings.TrimRight(out, "\n"); got != want {
				t.Errorf("printed\n%s\nwant\n%s", got, want)
			}
			got, err := os.ReadFile(calls)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
			if strings.TrimSpace(string(got)) != c.calls {
				t.Errorf("security calls %q, want %q", got, c.calls)
			}
		})
	}
}

// TestInstallMacosAPIKey sources install-macos.sh and runs api_key_check
// against the fake security: a readable key is ok, a missing one a warn
// naming the fix, never a FAIL, and the key is never printed.
func TestInstallMacosAPIKey(t *testing.T) {
	bash := posixBash(t)
	installer := script(t, "install-macos.sh")
	const (
		noKey    = "warn  no readable API key in the login keychain "
		stopping = "): scheduled runs stop before claude starts; "
	)
	for _, c := range []struct {
		name, security string
		env            []string
		want           string
	}{
		{"present", "key", nil, "ok    API key in the login keychain " + defItem + ")"},
		{"missing", "missing", nil, noKey + defItem + stopping + defFix},
		{"override", "missing", []string{"BW_KEYCHAIN_SERVICE=bw-test-missing"},
			noKey + "(service bw-test-missing, account " + defAcct + stopping +
				"add it with security add-generic-password -s bw-test-missing -a " +
				defAcct + " -w"},
	} {
		t.Run(c.name, func(t *testing.T) {
			fakes := t.TempDir()
			writeFakeSecurity(t, fakes)
			// The script prepends Homebrew's directories to PATH when it
			// is sourced, so the fakes' PATH is set after it.
			cmd := exec.Command(bash, "-c", `source "$1"; PATH=$FAKES; api_key_check`, "test",
				installer)
			cmd.Env = keyEnv(append([]string{"FAKES=" + fakes, "SECURITY=" + c.security,
				"CALLS=" + filepath.Join(fakes, "calls")}, c.env...)...)
			out, code := runCode(t, cmd)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, out)
			}
			if got := strings.TrimSpace(out); got != c.want {
				t.Errorf("printed\n%s\nwant\n%s", got, c.want)
			}
			if strings.Contains(out, "FAIL") || strings.Contains(out, testKey) {
				t.Errorf("printed a FAIL or the key: %s", out)
			}
		})
	}
}

// TestInstallMacosPlistEnv sources install-macos.sh and runs plist_env: the
// plist holds the keychain item's names when they are set at install time,
// escaped, and never the key, whatever the environment holds.
func TestInstallMacosPlistEnv(t *testing.T) {
	bash := posixBash(t)
	installer := script(t, "install-macos.sh")
	fromEnv := "ANTHROPIC_API_KEY=sk-ant-test-from-env"
	for _, c := range []struct {
		name string
		env  []string
		want string
	}{
		{"no names", []string{fromEnv}, ""},
		{"names", []string{fromEnv, "BW_KEYCHAIN_SERVICE=bw-test-svc", "BW_KEYCHAIN_ACCOUNT=bw&acct"},
			"<key>EnvironmentVariables</key>\n  <dict>" +
				"<key>BW_KEYCHAIN_SERVICE</key><string>bw-test-svc</string>" +
				"<key>BW_KEYCHAIN_ACCOUNT</key><string>bw&amp;acct</string></dict>"},
	} {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command(bash, "-c", `source "$1"; plist_env`, "test", installer)
			cmd.Env = keyEnv(c.env...)
			out, code := runCode(t, cmd)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, out)
			}
			if got := strings.TrimSpace(out); got != c.want {
				t.Errorf("plist_env printed\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

// cleanupCheckout makes a loop directory whose product clone
// .dev/checkouts/o/r has, on its origin, the trunks main and program/x and
// the branches feat/x (merged into main), feat/y (merged into neither) and
// feat/z (merged into program/x only), each with a worktree
// .scratch/o/r/<name>; feat/u is on no remote, with the worktree u. It
// returns the loop directory.
func cleanupCheckout(t *testing.T) string {
	t.Helper()
	needGit(t)
	root := t.TempDir()
	origin, loop := filepath.Join(root, "remote", "o", "r.git"), filepath.Join(root, "loop")
	clone := filepath.Join(loop, ".dev", "checkouts", "o", "r")
	git(t, root, "init", "-q", "--bare", origin)
	git(t, root, "clone", "-q", origin, clone)
	git(t, clone, "commit", "-q", "--allow-empty", "-m", "main")
	for _, b := range []string{"x", "y", "z", "u"} {
		git(t, clone, "checkout", "-q", "-b", "feat/"+b, "main")
		git(t, clone, "commit", "-q", "--allow-empty", "-m", b)
	}
	git(t, clone, "checkout", "-q", "main")
	git(t, clone, "merge", "-q", "--ff-only", "feat/x")
	git(t, clone, "push", "-q", "origin", "main", "feat/x", "feat/y", "feat/z",
		"feat/z:refs/heads/program/x")
	for _, b := range []string{"x", "y", "z", "u"} {
		git(t, clone, "worktree", "add", "-q", filepath.Join(loop, ".scratch", "o", "r", b),
			"feat/"+b)
	}
	return loop
}

// TestTickCleanWorktrees runs native-tick.sh's clean_worktrees: a done
// item's clean worktree goes, and its branch only when a trunk holds it; an
// open item's stays while origin has its branch; a worktree with changes is
// named and fails the run; a directory that is no worktree is named.
func TestTickCleanWorktrees(t *testing.T) {
	bash := posixBash(t)
	body := "set -euo pipefail\n" +
		`note_leftover() { leftover="${leftover:+$leftover; }$1"; }` + "\n" +
		tickFunc(t, "item_done") + tickFunc(t, "clean_worktrees") +
		`repo=$PWD queue=.dev/queue leftover="" dirty_worktree=""` + "\n" +
		`clean_worktrees o/r main program/x >/dev/null 2>&1` + "\n" +
		`printf 'leftover=[%s] dirty=[%s]\n' "$leftover" "$dirty_worktree"`
	const unpushed = "branch feat/u of o/r not deleted (merged into none of: main program/x)"
	for _, c := range []struct {
		name       string
		done       []string // items under items/done/
		dirty      string   // a worktree left with a change
		plain      bool     // a plain directory beside the worktrees
		gone, kept []string // worktrees after the run
		deleted    []string // local branches deleted
		leftover   string   // besides unpushed, which every case has
		dirtyMark  string
	}{
		{name: "done and merged", done: []string{"x"}, gone: []string{"x", "u"},
			kept: []string{"y", "z"}, deleted: []string{"x"}},
		{name: "open", gone: []string{"u"}, kept: []string{"x", "y", "z"}},
		{name: "done, merged into the second trunk", done: []string{"z"},
			gone: []string{"z", "u"}, kept: []string{"x", "y"}, deleted: []string{"z"}},
		{name: "done, not merged", done: []string{"y"}, gone: []string{"y", "u"},
			kept:     []string{"x", "z"},
			leftover: "; branch feat/y of o/r not deleted (merged into none of: main program/x)"},
		{name: "done, with changes", done: []string{"x"}, dirty: "x", gone: []string{"u"},
			kept:     []string{"x", "y", "z"},
			leftover: "; leftover worktree .scratch/o/r/x has changes", dirtyMark: "1"},
		{name: "a plain directory", plain: true, gone: []string{"u"},
			kept: []string{"x", "y", "z", "plain"}, leftover: ".scratch/o/r/plain is not a worktree; "},
	} {
		t.Run(c.name, func(t *testing.T) {
			loop := cleanupCheckout(t)
			scratch := filepath.Join(loop, ".scratch", "o", "r")
			for _, d := range c.done {
				writeFile(t, 0o644, "item: "+d+"\n", loop, ".dev", "queue", "items", "done", d+".yaml")
			}
			if c.dirty != "" {
				writeFile(t, 0o644, "wip\n", scratch, c.dirty, "wip.txt")
			}
			want := unpushed + c.leftover
			if c.plain {
				writeFile(t, 0o644, "x\n", scratch, "plain", "f.txt")
				want = c.leftover + unpushed
			}
			cmd := exec.Command(bash, "-c", body)
			cmd.Dir, cmd.Env = loop, gitEnv()
			out, code := runCode(t, cmd)
			want = "leftover=[" + want + "] dirty=[" + c.dirtyMark + "]"
			if code != 0 || strings.TrimSpace(out) != want {
				t.Errorf("exit %d, printed %q, want %q", code, out, want)
			}
			for _, w := range c.gone {
				if _, err := os.Stat(filepath.Join(scratch, w)); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("%s not removed (%v)", w, err)
				}
			}
			for _, w := range c.kept {
				if _, err := os.Stat(filepath.Join(scratch, w)); err != nil {
					t.Errorf("%s removed: %v", w, err)
				}
			}
			for _, b := range []string{"x", "y", "z", "u"} {
				err := exec.Command("git", "-C", filepath.Join(loop, ".dev", "checkouts", "o", "r"),
					"rev-parse", "-q", "--verify", "refs/heads/feat/"+b).Run()
				want := false
				for _, d := range c.deleted {
					want = want || d == b
				}
				if gone := err != nil; gone != want {
					t.Errorf("feat/%s deleted %v, want %v", b, gone, want)
				}
			}
		})
	}
}

// fakeWF stands in for dist/wf in TestTick: it records each call in $WF_LOG
// and answers the commands the wrapper runs, as API.md's table of commands
// gives them. commit does what wf commit does.
const fakeWF = `#!/bin/sh
echo "wf $*" >>"$WF_LOG"
case "$1 $2" in
"native -machine")
	case "$4" in
	-clones) printf 'o/r\tmain\tprogram/x\n' ;;
	-prepare) printf 'prepared\tqemu-any\tok\n%s' "$WF_STALE" ;;
	-settings) echo '{"from": "wf native -settings"}' ;;
	esac ;;
"release -stale")
	echo "merge lock held by $(cat "$BW_STATE_DIR/merge/lock/pid" 2>/dev/null)" >>"$WF_LOG"
	exit 3 ;;
"next -all")
	if [ -n "$WF_WAITS" ]; then
		printf 'q: working, with no step for machine:m\np merge: it waits for %s\n' "$WF_WAITS"
		exit 3
	fi
	[ -n "$WF_MERGE" ] || exit 3
	printf 'p\tmerge\to/r#1 into program/x\n' ;;
"claim p")
	echo "claim: ${WF_CLAIM:-0}"
	exit "${WF_CLAIM:-0}" ;;
"merge p")
	[ "$WF_MERGE" = 0 ] || echo "GitHub does not report o/r#1 mergeable"
	exit "$WF_MERGE" ;;
"release -session")
	[ -n "$WF_LEFT" ] || exit 3
	printf 'released\titem\tvalidate/qemu-any\n' ;;
"gate -machine")
	[ "$WF_GATE" = 0 ] || echo "nothing is owed to m's hosts"
	exit "$WF_GATE" ;;
"commit -worker")
	msg=$5
	shift 5
	git -C .dev/queue add "$@" && git -C .dev/queue commit -q -m "$msg" &&
		git -C .dev/queue push -q origin HEAD:queue ;;
*) exit 2 ;;
esac
`

// fakeClaude records its arguments and the session variable, leaves a file
// in the queue state when $CLAUDE_LEAVES is set, and exits $CLAUDE_EXIT.
const fakeClaude = `#!/bin/sh
printf '%s\n' "session=$BW_NATIVE_SESSION" "$@" >>"$CLAUDE_LOG"
[ -z "$CLAUDE_LEAVES" ] || echo note >.dev/queue/"$CLAUDE_LEAVES"
exit "${CLAUDE_EXIT:-0}"
`

// tickCheckout makes what one run of native-tick.sh needs: the loop's
// origin, with native-tick.sh as this checkout has it, a Makefile whose
// build installs fakeWF as dist/wf, and the queue branch; a dedicated
// checkout of it; and the product clone .dev/checkouts/o/r, left on a
// branch with a change, as a session might. It returns the checkout and a
// directory for the fakes, the logs and the wrapper's state.
func tickCheckout(t *testing.T) (loop, tmp string) {
	t.Helper()
	needGit(t)
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make not found")
	}
	root := t.TempDir()
	origin, seed := filepath.Join(root, "origin.git"), filepath.Join(root, "seed")
	loop, tmp = filepath.Join(root, "loop"), filepath.Join(root, "tmp")
	tick, err := os.ReadFile("native-tick.sh")
	if err != nil {
		t.Fatal(err)
	}
	git(t, root, "init", "-q", "--bare", origin)
	git(t, root, "init", "-q", seed)
	writeFile(t, 0o755, string(tick), seed, "native", "native-tick.sh")
	writeFile(t, 0o644, "{}\n", seed, "native", "settings.native.json")
	writeFile(t, 0o755, fakeWF, seed, "fake-wf.sh")
	writeFile(t, 0o644, "build:\n\tmkdir -p dist && cp fake-wf.sh dist/wf && "+
		"echo built >>\"$${BUILD_LOG:-/dev/null}\"\n", seed, "Makefile")
	writeFile(t, 0o644, ".dev/\n.scratch/\ndist/\n", seed, ".gitignore")
	git(t, seed, "add", ".")
	git(t, seed, "commit", "-q", "-m", "loop")
	git(t, seed, "push", "-q", origin, "HEAD:refs/heads/main")
	git(t, seed, "checkout", "-q", "--orphan", "queue")
	git(t, seed, "rm", "-q", "-rf", ".")
	writeFile(t, 0o644, "paused: false\n", seed, "config.yaml")
	git(t, seed, "add", "config.yaml")
	git(t, seed, "commit", "-q", "-m", "queue")
	git(t, seed, "push", "-q", origin, "HEAD:refs/heads/queue")
	git(t, root, "clone", "-q", "-b", "main", origin, loop)

	product := filepath.Join(root, "remote", "o", "r.git")
	clone := filepath.Join(loop, ".dev", "checkouts", "o", "r")
	git(t, root, "init", "-q", "--bare", product)
	git(t, root, "clone", "-q", product, clone)
	writeFile(t, 0o644, "one\n", clone, "f.txt")
	git(t, clone, "add", ".")
	git(t, clone, "commit", "-q", "-m", "main")
	git(t, clone, "push", "-q", "origin", "main")
	git(t, clone, "checkout", "-q", "-b", "feat/left")
	writeFile(t, 0o644, "changed\n", clone, "f.txt")

	// The script puts its own directories ahead of the caller's PATH, and one
	// of them may hold a real claude (Homebrew's, on a Mac). So the fake is in
	// the first of them, and a claude that must never run is in a later one.
	writeFile(t, 0o755, fakeClaude, tmp, ".local", "bin", "claude")
	writeFile(t, 0o755, "#!/bin/sh\necho 'not the fake claude' >&2\nexit 1\n",
		tmp, ".cargo", "bin", "claude")
	return loop, tmp
}

// TestTick runs native-tick.sh whole against a fake wf and a fake claude: an
// idle gate starts no agent; a run starts claude on the native skill with
// the session's id and the unattended settings; a session that left a
// lease, a change in the queue state or a failed exit is a failed run; each
// run leaves the clone on its trunk and records its outcome in
// machines/<machine>.yaml on the queue branch.
func TestTick(t *testing.T) {
	bash := posixBash(t)
	for _, c := range []struct {
		name          string
		env           []string
		code          int
		outcome, want string // the status file's outcome, and text in its reason
		claude        bool
		calls         []string // wf calls the run makes besides those of every run
	}{
		{"idle", []string{"WF_GATE=3"}, 0, "idle", "idle: nothing is owed to m's hosts", false, nil},
		{"a merge", []string{"WF_GATE=3", "WF_MERGE=0"}, 0, "idle", "idle: nothing is owed", false,
			[]string{"wf claim p merge -worker machine:m/m.", "wf merge p -worker machine:m/m."}},
		{"a merge refused", []string{"WF_GATE=3", "WF_MERGE=1"}, 0, "idle", "idle: nothing is owed", false,
			[]string{"wf merge p -worker machine:m/m.", "wf release -session m."}},
		{"a merge not claimed", []string{"WF_GATE=3", "WF_MERGE=1", "WF_CLAIM=1"}, 0, "idle",
			"idle: nothing is owed", false, nil},
		{"worked", []string{"WF_GATE=0"}, 0, "worked", "claude exited 0", true, nil},
		{"forced", []string{"WF_GATE=3", "BW_FORCE=1"}, 0, "worked", "claude exited 0", true, nil},
		{"gate failed", []string{"WF_GATE=1"}, 1, "failed", "stop: wf gate failed", false, nil},
		{"claude failed", []string{"WF_GATE=0", "CLAUDE_EXIT=5"}, 5, "failed", "claude exited 5", true, nil},
		{"left a lease", []string{"WF_GATE=0", "WF_LEFT=1"}, 1, "failed",
			"session ended unfinished: left 1 leases, released; claude exited 0", true, nil},
		{"left a change in the queue state", []string{"WF_GATE=0", "CLAUDE_LEAVES=evidence.txt"}, 1,
			"failed", "session ended unfinished: left changes in .dev/queue", true, nil},
		{"a stale host", []string{"WF_GATE=0", "WF_STALE=stale\tqemu-any\trefresh failed\n"}, 0,
			"worked", "stale hosts: qemu-any: refresh failed", true, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			loop, tmp := tickCheckout(t)
			wfLog, claudeLog := filepath.Join(tmp, "wf.log"), filepath.Join(tmp, "claude.log")
			cmd := exec.Command(bash, filepath.Join(loop, "native", "native-tick.sh"), "m")
			cmd.Env = gitEnv(append([]string{"HOME=" + tmp, "BW_STATE_DIR=" + filepath.Join(tmp, "state"),
				"BW_MIN_FREE_GB=0", "WF_LOG=" + wfLog, "CLAUDE_LOG=" + claudeLog,
				// The run reads no keychain: on macOS the real one has no item.
				"ANTHROPIC_API_KEY=" + testKey,
				"PATH=" + filepath.Join(tmp, ".local", "bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
			}, c.env...)...)
			out, code := runCode(t, cmd)
			logs, _ := filepath.Glob(filepath.Join(tmp, "state", "logs", "*.log"))
			var log []byte
			if len(logs) == 1 {
				log, _ = os.ReadFile(logs[0])
			}
			if code != c.code {
				t.Fatalf("exit %d, want %d\n%s\n%s", code, c.code, out, log)
			}
			t.Logf("the run's log:\n%s", log)
			status := git(t, loop, "show", "origin/queue:machines/m.yaml")
			if !strings.Contains(status, "\noutcome: "+c.outcome+"\n") || !strings.Contains(status, c.want) {
				t.Errorf("status file:\n%s\nwant outcome %s and %q\n%s", status, c.outcome, c.want, log)
			}
			session := strings.TrimSuffix(filepath.Base(logs[0]), ".log")
			said, err := os.ReadFile(claudeLog)
			if started := err == nil; started != c.claude {
				t.Fatalf("claude started %v, want %v\n%s", started, c.claude, log)
			}
			if c.claude {
				for _, want := range []string{"session=m." + session + "\n",
					`Invoke the native skill with the arguments "unattended m"`,
					"Worker session id: m." + session + ".",
					"--settings\n" + filepath.Join(tmp, "state", "settings.native.json") + "\n"} {
					if !strings.Contains(string(said), want) {
						t.Errorf("claude was not given %q:\n%s", want, said)
					}
				}
				// The session's settings are wf's, the machine's applied.
				given, _ := os.ReadFile(filepath.Join(tmp, "state", "settings.native.json"))
				if string(given) != "{\"from\": \"wf native -settings\"}\n" {
					t.Errorf("the settings claude was given: %q", given)
				}
				if stale := strings.Contains(string(said), "Stale hosts"); stale !=
					(c.name == "a stale host") {
					t.Errorf("the prompt names stale hosts: %v\n%s", stale, said)
				}
			}
			calls, _ := os.ReadFile(wfLog)
			notMerged := "not merged: p (GitHub does not report o/r#1 mergeable)"
			if got := strings.Contains(status, notMerged); got != (c.name == "a merge refused") {
				t.Errorf("the status names the merge that did not happen: %v\n%s", got, status)
			}
			if c.name == "a merge not claimed" && strings.Contains(string(calls), "wf merge p") {
				t.Errorf("wf merge ran without the claim:\n%s", calls)
			}
			for _, want := range append([]string{"wf native -machine m -clones",
				"wf release -stale -machine m -session m." + session,
				"wf next -all -worker machine:m/m." + session,
				"wf commit -worker host:native-tick/m." + session}, c.calls...) {
				if !strings.Contains(string(calls), want) {
					t.Errorf("wf was not called with %q:\n%s", want, calls)
				}
			}
			clone := filepath.Join(loop, ".dev", "checkouts", "o", "r")
			if b := git(t, clone, "rev-parse", "--abbrev-ref", "HEAD"); b != "main" {
				t.Errorf("the clone is left on %s", b)
			}
			if st := git(t, clone, "status", "--porcelain"); st != "" {
				t.Errorf("the clone is left with changes: %s", st)
			}
			if c.name == "left a change in the queue state" {
				saved, _ := filepath.Glob(filepath.Join(tmp, "state", "leftover", "*", "untracked.tar"))
				if len(saved) != 1 {
					t.Errorf("the session's change was not saved: %v\n%s", saved, log)
				}
			}
			if _, err := os.Stat(filepath.Join(tmp, "state", "lock")); err == nil {
				t.Error("the lock is left")
			}
		})
	}
}

// TestTickRefusal: the wrapper stops before it changes anything, and starts
// no agent, when the dedicated checkout has local changes.
func TestTickRefusal(t *testing.T) {
	bash := posixBash(t)
	want := "stop: the dedicated checkout has local changes"
	loop, tmp := tickCheckout(t)
	writeFile(t, 0o644, "x\n", loop, "Makefile")
	cmd := exec.Command(bash, filepath.Join(loop, "native", "native-tick.sh"), "m")
	cmd.Env = gitEnv("HOME="+tmp, "BW_STATE_DIR="+filepath.Join(tmp, "state"),
		"BW_MIN_FREE_GB=0", "WF_LOG="+filepath.Join(tmp, "wf.log"), "WF_GATE=0",
		"ANTHROPIC_API_KEY="+testKey,
		"CLAUDE_LOG="+filepath.Join(tmp, "claude.log"),
		"PATH="+filepath.Join(tmp, ".local", "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, code := runCode(t, cmd)
	logs, _ := filepath.Glob(filepath.Join(tmp, "state", "logs", "*.log"))
	if code != 1 || len(logs) != 1 {
		t.Fatalf("exit %d, logs %v: %s", code, logs, out)
	}
	log, _ := os.ReadFile(logs[0])
	if !strings.Contains(string(log), want) {
		t.Errorf("the log lacks %q:\n%s", want, log)
	}
	if _, err := os.Stat(filepath.Join(tmp, "claude.log")); err == nil {
		t.Error("claude was started")
	}
}

// TestTickMerge runs native-tick.sh in merge mode, as the merge poller does,
// poll after poll against the fake wf: a poll runs wf's merge stage alone
// (no clone reset, no stale release, no gate, no agent) and records its
// outcome in machines/<machine>.merge.yaml, pushed only when it changes; a
// poll that finds main and queue as the last one saw them, and that one
// offered no merge and was told of none that waits, writes nothing; a merge
// offered, made or not, or one that waits for CI is looked at again, but a
// merge that failed after its claim is not claimed again for an hour; a
// failed git ls-remote is not quiet; and wf is built again only when main
// moves.
func TestTickMerge(t *testing.T) {
	bash := posixBash(t)
	for _, c := range []struct {
		name, merge     string // WF_MERGE; empty: no merge is owed
		waits           string // WF_WAITS: what wf next says a merge waits for
		outcome, reason string
		quiet           bool // the third poll writes nothing
	}{
		{"nothing owed", "", "", "idle", `reason: "idle: no merge owed"`, true},
		{"merged", "0", "", "merged", `reason: "merged: p"`, false},
		{"held", "1", "", "waiting", `reason: "waiting: a merge was offered and not made; ` +
			`not merged: p (GitHub does not report o/r#1 mergeable)"`, false},
		{"waits for CI", "", "CI on o/r#1", "waiting", `reason: "waiting: p waits for CI on o/r#1"`,
			false},
	} {
		t.Run(c.name, func(t *testing.T) {
			loop, tmp := tickCheckout(t)
			state := filepath.Join(tmp, "state")
			wfLog, buildLog := filepath.Join(tmp, "wf.log"), filepath.Join(tmp, "build.log")
			origin := filepath.Join(filepath.Dir(loop), "origin.git")
			read := func(path string) string {
				raw, _ := os.ReadFile(path)
				return string(raw)
			}
			logs := func() string {
				files, _ := filepath.Glob(filepath.Join(state, "merge", "logs", "*.log"))
				all := ""
				for _, f := range files {
					all += read(f)
				}
				return all
			}
			// poll runs one poll and returns the wf calls it made and
			// whether it pushed the queue branch.
			poll := func(n int) (string, bool) {
				calls, queue, before := read(wfLog), git(t, origin, "rev-parse", "queue"), logs()
				cmd := exec.Command(bash, filepath.Join(loop, "native", "native-tick.sh"), "m", "merge")
				cmd.Env = gitEnv("HOME="+tmp, "BW_STATE_DIR="+state, "WF_LOG="+wfLog,
					"BUILD_LOG="+buildLog, "WF_MERGE="+c.merge, "WF_WAITS="+c.waits, "WF_GATE=0",
					"CLAUDE_LOG="+filepath.Join(tmp, "claude.log"),
					"PATH="+filepath.Join(tmp, ".local", "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
				out, code := runCode(t, cmd)
				if code != 0 {
					t.Fatalf("poll %d: exit %d: %s\n%s", n, code, out, logs()[len(before):])
				}
				t.Logf("poll %d's log:\n%s", n, logs()[len(before):])
				return read(wfLog)[len(calls):], git(t, origin, "rev-parse", "queue") != queue
			}
			builds := func() int { return strings.Count(read(buildLog), "built\n") }

			calls, pushed := poll(1)
			for _, want := range []string{"wf next -all -worker machine:m/m.", "wf release -session m.",
				"wf commit -worker host:native-tick/m."} {
				if !strings.Contains(calls, want) {
					t.Errorf("wf was not called with %q:\n%s", want, calls)
				}
			}
			for _, not := range []string{"wf native", "wf gate", "wf release -stale"} {
				if strings.Contains(calls, not) {
					t.Errorf("the poll ran %q:\n%s", not, calls)
				}
			}
			status := git(t, loop, "show", "origin/queue:machines/m.merge.yaml")
			if !pushed || !strings.Contains(status, "\noutcome: "+c.outcome+"\n") ||
				!strings.Contains(status, c.reason) {
				t.Errorf("pushed %v, status file:\n%s\nwant outcome %s and %s", pushed, status,
					c.outcome, c.reason)
			}
			if err := exec.Command("git", "-C", loop, "cat-file", "-e",
				"origin/queue:machines/m.yaml").Run(); err == nil {
				t.Error("the poll wrote the scheduled session's status file")
			}
			clone := filepath.Join(loop, ".dev", "checkouts", "o", "r")
			if b := git(t, clone, "rev-parse", "--abbrev-ref", "HEAD"); b != "feat/left" {
				t.Errorf("the poll moved the clone to %s", b)
			}
			if _, err := os.Stat(filepath.Join(tmp, "claude.log")); err == nil {
				t.Error("the poll started claude")
			}
			if _, err := os.Stat(filepath.Join(state, "merge", "lock")); err == nil {
				t.Error("the lock is left")
			}

			// Its own status push moved the queue: the next poll looks, and
			// pushes nothing, the outcome being the same. A merge that failed
			// after its claim is not claimed again within the hour.
			reclaimed := func(calls string) bool {
				return c.name == "held" && strings.Contains(calls, "wf claim")
			}
			if calls, pushed := poll(2); calls == "" || pushed || reclaimed(calls) {
				t.Errorf("poll 2 called wf %q, pushed %v; want calls and no push", calls, pushed)
			}
			before := logs()
			calls, pushed = poll(3)
			if quiet := calls == "" && logs() == before; quiet != c.quiet || pushed ||
				reclaimed(calls) {
				t.Errorf("poll 3 quiet %v, want %v; pushed %v; it called wf:\n%s", quiet, c.quiet,
					pushed, calls)
			}
			if failed := filepath.Join(state, "merge", "failed", "p"); c.name == "held" {
				old := time.Now().Add(-61 * time.Minute)
				if err := os.Chtimes(failed, old, old); err != nil {
					t.Fatal(err)
				}
				if calls, _ := poll(30); !strings.Contains(calls, "wf claim p merge") {
					t.Errorf("an hour on, the failed merge is not claimed again:\n%s", calls)
				}
			}
			if c.quiet {
				// A failed ls-remote is not quiet: the poll goes on, and
				// says so in its log.
				moved := origin + ".away"
				if err := os.Rename(origin, moved); err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command(bash, filepath.Join(loop, "native", "native-tick.sh"), "m", "merge")
				cmd.Env = gitEnv("HOME="+tmp, "BW_STATE_DIR="+state, "WF_LOG="+wfLog)
				before := logs()
				if _, code := runCode(t, cmd); code == 0 ||
					!strings.Contains(logs()[len(before):], "git ls-remote origin failed") {
					t.Errorf("a poll whose ls-remote failed: exit %d, log:\n%s", code,
						logs()[len(before):])
				}
				if err := os.Rename(moved, origin); err != nil {
					t.Fatal(err)
				}
			}
			if n := builds(); n != 1 {
				t.Errorf("wf built %d times by three polls on one main, want 1", n)
			}
			git(t, loop, "commit", "-q", "--allow-empty", "-m", "main moves")
			git(t, loop, "push", "-q", "origin", "HEAD:main")
			if calls, _ := poll(4); calls == "" || builds() != 2 {
				t.Errorf("after main moved: wf called %q, built %d times, want 2", calls, builds())
			}
		})
	}
}

// TestTickWaitsForAPoll: a scheduled session takes the merge poller's lock
// before it releases what earlier sessions of its machine left, so a live
// poll's merge lease is never released under it; it waits for the poll to
// end, then holds the lock through its merges and gives it up.
func TestTickWaitsForAPoll(t *testing.T) {
	bash := posixBash(t)
	loop, tmp := tickCheckout(t)
	state, wfLog := filepath.Join(tmp, "state"), filepath.Join(tmp, "wf.log")
	poll := exec.Command("sleep", "3")
	if err := poll.Start(); err != nil {
		t.Fatal(err)
	}
	// Reaped as it ends, so that no zombie answers kill -0.
	ended := make(chan struct{})
	go func() { _ = poll.Wait(); close(ended) }()
	t.Cleanup(func() { <-ended })
	pid := strconv.Itoa(poll.Process.Pid)
	writeFile(t, 0o644, pid+"\n", state, "merge", "lock", "pid")
	cmd := exec.Command(bash, filepath.Join(loop, "native", "native-tick.sh"), "m")
	cmd.Env = gitEnv("HOME="+tmp, "BW_STATE_DIR="+state, "BW_MIN_FREE_GB=0", "WF_LOG="+wfLog,
		"WF_GATE=3", "ANTHROPIC_API_KEY="+testKey,
		"PATH="+filepath.Join(tmp, ".local", "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, code := runCode(t, cmd)
	logs, _ := filepath.Glob(filepath.Join(state, "logs", "*.log"))
	var log []byte
	if len(logs) == 1 {
		log, _ = os.ReadFile(logs[0])
	}
	if code != 0 || !strings.Contains(string(log), "waiting for the merge poller") {
		t.Fatalf("exit %d, want 0 and a wait for the poll\n%s\n%s", code, out, log)
	}
	calls, _ := os.ReadFile(wfLog)
	held := regexp.MustCompile(`merge lock held by (\d*)`).FindStringSubmatch(string(calls))
	if held == nil || held[1] == "" || held[1] == pid {
		t.Errorf("the stale release ran with the poller's lock held by %q, want the session's "+
			"(the poll was %s):\n%s", held, pid, calls)
	}
	if _, err := os.Stat(filepath.Join(state, "merge", "lock")); err == nil {
		t.Error("the session left the poller's lock")
	}
}

// TestTickMode: a mode other than merge is refused before anything runs.
func TestTickMode(t *testing.T) {
	bash := posixBash(t)
	tmp := t.TempDir()
	cmd := exec.Command(bash, script(t, "native-tick.sh"), "m", "sesion")
	cmd.Env = gitEnv("HOME="+tmp, "BW_STATE_DIR="+filepath.Join(tmp, "state"))
	out, code := runCode(t, cmd)
	if code != 2 || strings.TrimSpace(out) != "usage: native-tick.sh <machine> [merge]" {
		t.Errorf("exit %d, printed %q", code, out)
	}
	if _, err := os.Stat(filepath.Join(tmp, "state")); err == nil {
		t.Error("the refused run made its state directory")
	}
}
