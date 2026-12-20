// Package native holds only tests: the files it checks are the scheduled
// native session's permissions (settings.native.json), its wrapper
// (native-tick.sh, the merge poller too), the three scripts a session
// reaches a branch, a push and a tag through, and the macOS installer.
package native

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// settings reads settings.native.json's allow and deny rules.
func settings(t *testing.T) (allow, deny []string) {
	t.Helper()
	raw, err := os.ReadFile("settings.native.json")
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Permissions struct {
			Allow []string `json:"allow"`
			Deny  []string `json:"deny"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("settings.native.json: %v", err)
	}
	return s.Permissions.Allow, s.Permissions.Deny
}

// matches is the reading of the Claude Code matcher these tests hold the
// settings to: a trailing ":*" matches the prefix alone or followed by a space
// and anything, and every other "*" matches any text, spaces, slashes and
// colons included. Nothing recorded of the matcher says a "*" stops at a colon.
func matches(rule, command string) bool {
	p := strings.TrimSuffix(strings.TrimPrefix(rule, "Bash("), ")")
	if prefix, ok := strings.CutSuffix(p, ":*"); ok {
		return command == prefix || strings.HasPrefix(command, prefix+" ")
	}
	parts := strings.Split(p, "*")
	re := "^"
	for i, part := range parts {
		if i > 0 {
			re += ".*"
		}
		re += regexp.QuoteMeta(part)
	}
	return regexp.MustCompile(re + "$").MatchString(command)
}

// anyRule reports whether a Bash rule of rules matches command.
func anyRule(rules []string, command string) bool {
	for _, r := range rules {
		if strings.HasPrefix(r, "Bash(") && matches(r, command) {
			return true
		}
	}
	return false
}

// assignment is one leading NAME=value word of a command.
var assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=\S*\s+`)

// denied reads the deny rules as the matcher does: a deny matches past any
// leading assignment, an allow does not past one outside its safe list.
func denied(deny []string, command string) bool {
	for {
		if anyRule(deny, command) {
			return true
		}
		loc := assignment.FindStringIndex(command)
		if loc == nil {
			return false
		}
		command = command[loc[1]:]
	}
}

// TestSettingsRules guards settings.native.json against the rule shapes the
// old loop's record fixed or rejected.
func TestSettingsRules(t *testing.T) {
	allow, deny := settings(t)
	for _, rule := range []string{"Bash(native/native-run.sh:*)", "Bash(dist/wf:*)"} {
		if !slices.Contains(allow, rule) {
			t.Errorf("allow lacks %s", rule)
		}
	}
	for _, r := range allow {
		// A "prefix/:*" rule never matches a path below prefix.
		if strings.HasSuffix(r, "/:*)") {
			t.Errorf("allow rule %q ends in /:*", r)
		}
		// "*" spans any text, so this would admit any .scratch/ command.
		if strings.HasPrefix(r, "Bash(.scratch/*/tools") {
			t.Errorf("allow rule %q admits a branch's scripts unchecked", r)
		}
		// No rule lets the session type a push: wf pushes the state branch,
		// and native-run.sh the item's branch, which it checks word for word.
		if strings.HasPrefix(r, "Bash(git push") || strings.Contains(r, " push ") ||
			strings.HasSuffix(r, " push)") {
			t.Errorf("allow rule %q allows a push", r)
		}
	}
	for _, rule := range append([]string{
		"Bash(git push*)",
		"Bash(git -C * push*)",
		"Bash(gh pr merge:*)",
		"Bash(gh api:*)",
		// The wrapper's API key is in the session's environment and the
		// login keychain.
		"Bash(security find-generic-password:*)",
		"Bash(security find-internet-password:*)",
		"Bash(security dump-keychain:*)",
		"Bash(printenv:*)",
		"Bash(env)",
	}, realHomeDenies...) {
		if !slices.Contains(deny, rule) {
			t.Errorf("deny lacks %s", rule)
		}
	}
	// Bare env prints the environment, and the key in it; env with an
	// assignment runs a command.
	if !matches("Bash(env)", "env") || matches("Bash(env)", "env GOOS=windows go vet ./...") {
		t.Error("Bash(env) should refuse bare env and only it")
	}
}

// realHomeDenies are the rules that keep the unattended session from clearing
// or changing state keyed to the real HOME: Go's caches and configuration,
// warden's cache, the container runtimes' stores, mise's installs and
// settings, and the home directory's dot files. The Edit rules are checked
// for presence only, since matches reads Bash rules.
var realHomeDenies = []string{
	"Bash(go clean*)",
	"Bash(go -C * clean*)",
	"Bash(mise*go clean*)",
	"Bash(mise*go -C * clean*)",
	"Bash(powershell*go clean*)",
	"Bash(powershell*go -C * clean*)",
	"Bash(pwsh*go clean*)",
	"Bash(pwsh*go -C * clean*)",
	"Bash(wsl*go clean*)",
	"Bash(wsl*go -C * clean*)",
	"Bash(go env*-w*)",
	"Bash(go env*-u*)",
	"Bash(.scratch/*/dist/warden* clean*--cache*)",
	"Bash(native/native-run.sh* clean*--cache*)",
	"Bash(go run* clean*--cache*)",
	"Bash(go -C * run* clean*--cache*)",
	"Bash(finch system prune*)",
	"Bash(finch image prune*)",
	"Bash(finch builder prune*)",
	"Bash(finch volume prune*)",
	"Bash(docker system prune*)",
	"Bash(docker image prune*)",
	"Bash(docker builder prune*)",
	"Bash(docker volume prune*)",
	"Bash(podman system prune*)",
	"Bash(podman image prune*)",
	"Bash(podman builder prune*)",
	"Bash(podman volume prune*)",
	"Bash(docker buildx prune*)",
	"Bash(finch vm remove*)",
	"Bash(podman system reset*)",
	"Bash(podman machine rm*)",
	"Bash(podman machine reset*)",
	"Bash(mise cache*)",
	"Bash(mise prune*)",
	"Bash(mise uninstall*)",
	"Bash(mise implode*)",
	"Bash(mise self-update*)",
	"Bash(mise use*)",
	"Bash(mise unuse*)",
	"Bash(mise settings set*)",
	"Bash(mise settings unset*)",
	"Bash(mise settings add*)",
	"Bash(rm *~*)",
	"Bash(rm *$HOME*)",
	"Bash(rm *${HOME}*)",
	"Bash(cp *~*)",
	"Bash(cp *$HOME*)",
	"Bash(cp *${HOME}*)",
	"Bash(mv *~*)",
	"Bash(mv *$HOME*)",
	"Bash(mv *${HOME}*)",
	"Bash(tee *~*)",
	"Bash(tee *$HOME*)",
	"Bash(tee *${HOME}*)",
	"Bash(rm */go/pkg/mod*)",
	"Bash(rm */go-build*)",
	"Bash(rm */.cache/*)",
	"Bash(rm */Library/Caches/*)",
	"Bash(rm */AppData/*)",
	"Bash(find*-delete*)",
	"Edit(~/.finch/**)",
	"Edit(~/.docker/**)",
	"Edit(~/.config/**)",
	"Edit(~/.local/**)",
	"Edit(~/.cache/**)",
	"Edit(~/go/pkg/**)",
	"Edit(~/go/bin/**)",
	"Edit(~/Library/**)",
	"Edit(~/AppData/**)",
	"Edit(~/.ssh/**)",
	"Edit(~/.gitconfig)",
}

// TestRealHomeDenies holds the real-HOME denies to their purpose under
// matches: the incident's command (go clean -modcache, which emptied the
// machine's module cache) and the other clears and changes are refused, and
// the routine commands a session runs are still allowed.
func TestRealHomeDenies(t *testing.T) {
	allow, deny := settings(t)
	for _, command := range []string{
		"go clean -modcache",
		"go clean -x -modcache",
		"go clean -cache",
		"go clean -i ./...",
		"go -C .scratch/o/r/x clean -testcache",
		"GOMODCACHE=.scratch/o/r/x/m go clean -modcache",
		"mise exec -- go clean -modcache",
		`powershell -Command "go clean -modcache"`,
		`pwsh -Command "go -C .scratch/o/r/x clean -cache"`,
		"wsl -- go clean -fuzzcache",
		"go env -w GOFLAGS=-mod=mod",
		"go env -u GOFLAGS",
		".scratch/o/r/x/dist/warden clean --cache",
		".scratch/o/r/x/dist/warden.exe clean --driver hyperv --cache",
		"native/native-run.sh WARDEN_A=1 -- .scratch/o/r/x/dist/warden clean --cache",
		"go run ./cmd/warden clean --cache",
		"go -C .scratch/o/r/x run ./cmd/warden clean",
		"finch system prune -a",
		"docker image prune -a",
		"podman volume prune",
		"docker buildx prune -a",
		"podman system reset",
		"podman machine rm",
		"finch vm remove",
		"mise cache clear",
		"mise prune",
		"mise uninstall go@1.26",
		"mise use -g go@1.26",
		"mise settings set experimental true",
		"rm -rf ~/go/pkg/mod",
		"rm -rf /Users/u/go/pkg/mod",
		"rm -rf $HOME/.cache/warden",
		"rm -rf ${HOME}/Library/Caches/warden",
		`rm -rf C:/Users/u/AppData/Local/warden`,
		"mv ~/.finch x",
		"tee ~/.config/warden/config.toml",
		// A read, refused with the writes; cat still serves.
		"cp ~/.finch/finch.yaml .scratch/o/r/x/",
		"find ~/go -delete",
		// Removals inside .scratch the rm and find denies also refuse: a
		// second HOME goes whole, by its scratch Makefile's clean target.
		"rm -rf .scratch/o/r/x/home2/go/pkg/mod",
		"rm -rf .scratch/o/r/x/home2/.cache/warden",
		"rm -rf .scratch/go-build-1",
		"find .scratch/o/r/x -name '*.o' -delete",
	} {
		if !denied(deny, command) {
			t.Errorf("%q is not denied", command)
		}
	}
	for _, command := range []string{
		"go test ./...",
		"go -C .scratch/o/r/x test ./...",
		"go env GOMODCACHE",
		"go env -json",
		"make build",
		"dist/wf next -worker host:qemu-any/macbook.r1",
		".scratch/o/r/x/dist/warden clean",
		".scratch/o/r/x/dist/warden clean --driver container",
		"native/native-run.sh -- .scratch/o/r/x/tools/x.sh",
		"finch vm status",
		"finch image rm warden-holder:x",
		"mise exec -- go test ./...",
		"mise install",
		"rm -rf .scratch/o/r/x",
		"cp .scratch/o/r/x/a .scratch/o/r/x/b",
		"cat ~/.finch/finch.yaml",
		"make -C .scratch/o/r/x clean",
		"git -C .scratch/o/r/x status",
		"git -C .dev/queue status",
	} {
		if !anyRule(allow, command) || denied(deny, command) {
			t.Errorf("%q is not allowed", command)
		}
	}
}

// TestPushAndCloneRules: every push the session would type itself is denied,
// so wf, which pushes the state branch, and native-run.sh, which pushes the
// item's branch a session built and nothing else (TestNativeRunPush), are the
// only routes: a native session pushes no trunk, no other branch and no tag
// (LOOP.md, "Never"). In a product clone it runs only fetch and worktree, and
// no rule lets it run the wrapper or an installer.
func TestPushAndCloneRules(t *testing.T) {
	allow, deny := settings(t)
	for _, c := range []struct {
		command      string
		allow, denie bool
	}{
		{"git push origin feat/x:queue", false, true},
		{"git push origin feat/x --force", false, true},
		{"git push origin :feat/other", false, true},
		{"git -C .scratch/o/r/x push origin feat/x:main", true, true},
		{"git -C .scratch/o/r/x push origin feat/x", true, true},
		{"native/native-run.sh -- git -C .scratch/o/r/x push origin feat/x", true, false},
		{"git -C .dev/queue push origin queue", true, true},
		{"git -C .dev/checkouts/o/r push origin refs/tags/v1:refs/tags/v1", false, true},
		{"git -C .dev/checkouts/o/r push --force origin feat/x", false, true},
		{"git -C .dev/checkouts/o/r fetch origin", true, false},
		{"git -C .dev/checkouts/o/r worktree add ../../../../.scratch/o/r/x feat/x", true, false},
		{"git -C .dev/checkouts/o/r commit -m x", false, false},
		{"git -C .dev/checkouts/o/r checkout main", false, false},
		{"git -C .dev/checkouts/o/r reset --hard", false, false},
		// The cost of the second deny: a commit message that contains
		// " push". The -F form avoids it.
		{`git -C .scratch/o/r/x commit -m "a push fix"`, true, true},
		{"git -C .scratch/o/r/x commit -F ../x.msg", true, false},
		{"native/native-tick.sh macbook", false, false},
		{"native/native-tick.sh macbook merge", false, false},
		{"native/install-macos.sh install", false, false},
		{"gh pr merge 12", false, true},
	} {
		if got := anyRule(allow, c.command); got != c.allow {
			t.Errorf("%q allowed %v, want %v", c.command, got, c.allow)
		}
		if got := denied(deny, c.command); got != c.denie {
			t.Errorf("%q denied %v, want %v", c.command, got, c.denie)
		}
	}
}

// TestScriptShapes reads the scripts for two shapes the old loop's record
// shows going wrong. No script pipes a command into grep -q: under pipefail
// grep -q exits at its first match, the writer takes SIGPIPE, and the
// pipeline's 141 read as "no match". And neither the wrapper nor the macOS
// installer turns on xtrace, which would print the API key to the run log;
// the plist holds the keychain item's names, never the key.
func TestScriptShapes(t *testing.T) {
	scripts, err := filepath.Glob("*.sh")
	if err != nil || len(scripts) != 3 {
		t.Fatalf("native scripts: %v, %v", scripts, err)
	}
	grepQ := regexp.MustCompile(`\| *grep +-[a-zA-Z]*q`)
	xtrace := regexp.MustCompile(`(?m)^[^#]*\bset\s+(-[a-zA-Z]*x|-o\s+xtrace)`)
	for _, f := range scripts {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(raw, []byte("\r")) {
			t.Errorf("%s has a carriage return", f)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if grepQ.MatchString(line) {
				t.Errorf("%s:%d pipes into grep -q: %s", f, i+1, strings.TrimSpace(line))
			}
		}
		if m := xtrace.Find(raw); m != nil {
			t.Errorf("%s turns on xtrace: %s", f, m)
		}
		// The old loop's paths and commands are gone.
		for _, old := range []string{"tools/workflow", ".dev/workflow", "origin/workflow",
			"tags-due", "wf trunk"} {
			if f != "native-run.sh" && bytes.Contains(raw, []byte(old)) {
				t.Errorf("%s still names %s", f, old)
			}
		}
	}
	raw, err := os.ReadFile("install-macos.sh")
	if err != nil {
		t.Fatal(err)
	}
	plist := regexp.MustCompile(`(?ms)<<PLIST\n.*?^PLIST$`).Find(raw)
	env := regexp.MustCompile(`(?ms)^plist_env\(\) \{\n.*?^\}\n`).Find(raw)
	if plist == nil || env == nil {
		t.Fatal("install-macos.sh has no plist heredoc or no plist_env")
	}
	for _, part := range [][]byte{plist, env} {
		if bytes.Contains(part, []byte("ANTHROPIC_API_KEY")) {
			t.Errorf("the plist names ANTHROPIC_API_KEY:\n%s", part)
		}
	}
	// The shapes are what the test looks for.
	for line, want := range map[string]bool{
		`pmset -g batt | grep -q "AC Power"`: true, `x |grep -qi wake`: true,
		`grep -qx 'status: done' "$q"`: false, `ls | grep x`: false,
	} {
		if got := grepQ.MatchString(line); got != want {
			t.Errorf("grep -q shape on %q: %v, want %v", line, got, want)
		}
	}
	for line, want := range map[string]bool{"set -x": true, "set -euxo pipefail": true,
		"set -o xtrace": true, "set -euo pipefail": false, "# never set -x": false} {
		if got := xtrace.MatchString(line); got != want {
			t.Errorf("xtrace shape on %q: %v, want %v", line, got, want)
		}
	}
}

// posixBash returns bash, skipping the test where there is none or where
// fakes cannot be put on a POSIX PATH.
func posixBash(t *testing.T) string {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not found")
	}
	if runtime.GOOS == "windows" {
		t.Skip("the fakes need a POSIX PATH")
	}
	return bash
}

// needGit skips the test without sh or git.
func needGit(t *testing.T) {
	t.Helper()
	for _, tool := range []string{"sh", "git"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not found", tool)
		}
	}
}

// script returns a native script's absolute path.
func script(t *testing.T, name string) string {
	t.Helper()
	p, err := filepath.Abs(name)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// tickFunc returns shell function name's definition from native-tick.sh.
func tickFunc(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("native-tick.sh")
	if err != nil {
		t.Fatal(err)
	}
	fn := regexp.MustCompile(`(?ms)^` + regexp.QuoteMeta(name) + `\(\) \{.*?^\}\n`).Find(raw)
	if fn == nil {
		t.Fatalf("native-tick.sh has no %s", name)
	}
	return string(fn)
}

// writeFile writes body to path under dir, making its directories; mode
// 0o755 makes it a script.
func writeFile(t *testing.T, mode os.FileMode, body string, path ...string) {
	t.Helper()
	p := filepath.Join(path...)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

// gitEnv is the environment the tests run git and the scripts in: a fixed
// identity and no configuration of the machine's.
func gitEnv(extra ...string) []string {
	env := append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_0=init.defaultBranch", "GIT_CONFIG_VALUE_0=main",
		"GIT_CONFIG_KEY_1=core.autocrlf", "GIT_CONFIG_VALUE_1=false")
	return append(env, extra...)
}

// git runs git in dir and returns its trimmed output, failing the test on
// an error.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = gitEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

// run runs a script with sh in dir and returns its stdout, stderr and exit
// status.
func run(t *testing.T, dir, script string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command("sh", append([]string{script}, args...)...)
	cmd.Dir = dir
	cmd.Env = gitEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		return stdout.String(), stderr.String(), ee.ExitCode()
	case err != nil:
		t.Fatal(err)
	}
	return stdout.String(), stderr.String(), 0
}

// refused runs a script and fails unless it refused with exit 2, nothing on
// stdout and one line on stderr that starts with its name and holds want.
func refused(t *testing.T, dir, script, want string, args ...string) {
	t.Helper()
	out, stderr, code := run(t, dir, script, args...)
	if code != 2 || out != "" || strings.Count(stderr, "\n") != 1 ||
		!strings.HasPrefix(stderr, filepath.Base(script)+": ") || !strings.Contains(stderr, want) {
		t.Fatalf("exit %d, stdout %q, stderr %q; want one refusal line with %q", code, out,
			stderr, want)
	}
}

// runCode runs cmd and returns its combined output and exit code.
func runCode(t *testing.T, cmd *exec.Cmd) (string, int) {
	t.Helper()
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return string(out), exit.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(out), 0
}
