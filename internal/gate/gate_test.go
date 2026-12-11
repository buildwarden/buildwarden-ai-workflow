package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/profile"
)

// TestTaggedFor: a Go file counts for a platform by its name's suffix or
// by a //go:build line that names a system; an untagged file, and a tag
// that is no system, count for none.
func TestTaggedFor(t *testing.T) {
	list := []string{"linux", "windows", "darwin"}
	for _, tc := range []struct {
		name, text string
		want       []string
	}{
		{"driver/firecracker/slots_linux.go", "package x\n", []string{"linux"}},
		{"a/b_windows_test.go", "package x\n", []string{"windows"}},
		{"a/b_darwin_arm64.go", "package x\n", []string{"darwin"}},
		{"a/b.go", "package x\n", nil},
		{"a/b_test.go", "// A comment.\n\npackage x\n", nil},
		{"a/b.go", "//go:build windows\n\npackage x\n", []string{"windows"}},
		{"a/b_unix.go", "//go:build unix\n\npackage x\n", []string{"linux", "darwin"}},
		{"a/b.go", "//go:build !windows\n\npackage x\n", []string{"linux", "darwin"}},
		{"a/b.go", "// Doc.\n\n//go:build linux && !cgo\n\npackage x\n", []string{"linux"}},
		{"a/b.go", "//go:build darwin || (linux && amd64)\n\npackage x\n",
			[]string{"linux", "darwin"}},
		{"a/b.go", "//go:build cgo\n\npackage x\n", nil},
		{"a/b.go", "//go:build freebsd\n\npackage x\n", nil},
		{"a/b.go", "package x\n\n//go:build windows\n", nil},
	} {
		if got := taggedFor(tc.name, tc.text, list); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("taggedFor(%s, %q) = %v, want %v", tc.name, tc.text, got, tc.want)
		}
	}
}

// helperEnv makes this test binary a gate command instead of a test run:
// TestMain prints the GOOS and the trunk it was started with and exits.
const helperEnv = "WF_GATE_TEST_HELPER"

func TestMain(m *testing.M) {
	if os.Getenv(helperEnv) != "" {
		fmt.Printf("GOOS=%s %s=%s\n", os.Getenv("GOOS"), TrunkEnv, os.Getenv(TrunkEnv))
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	file := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestFast: each fast_gate command runs in the checkout, in order, all of
// them whatever fails, and is told the item's trunk; a result carries the
// command's words after its environment, whether it exited 0 and its output.
func TestFast(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module example.test/m\n\ngo 1.24\n")
	p := &profile.Profile{FastGate: [][]string{
		{"go", "list", "-m"}, {"go", "no-such-command"}, {"no-such-binary-wf"}, {},
		{os.Args[0]}}}
	t.Setenv(helperEnv, "1")
	// A value the caller's environment holds does not reach a gate.
	t.Setenv(TrunkEnv, "stale")
	t.Setenv("GOOS", "")
	got := Fast(dir, "program/x", p)
	if len(got) != 5 {
		t.Fatalf("%d results, want 5: %+v", len(got), got)
	}
	if !got[4].OK || got[4].Name != "WF_TRUNK=program/x "+os.Args[0] ||
		got[4].Output != "GOOS= WF_TRUNK=program/x" {
		t.Errorf("a command is told the trunk: %+v", got[4])
	}
	if !got[0].OK || got[0].Name != "WF_TRUNK=program/x go list -m" || got[0].Output != "example.test/m" {
		t.Errorf("a passing command run in dir: %+v", got[0])
	}
	if got[1].OK || !strings.Contains(got[1].Output, "no-such-command") {
		t.Errorf("a failing command: %+v", got[1])
	}
	if got[2].OK || got[2].Output == "" {
		t.Errorf("a command that cannot start says why: %+v", got[2])
	}
	if got[3].OK || !strings.Contains(got[3].Output, "empty command") {
		t.Errorf("an empty command: %+v", got[3])
	}
	if out := Fast(dir, "main", &profile.Profile{}); out != nil {
		t.Errorf("no fast gate: %+v", out)
	}
}

// TestOutputTail: a result keeps the end of a long output.
func TestOutputTail(t *testing.T) {
	r := command(t.TempDir(), []string{"go", "help", "build"})
	if !r.OK || len(r.Output) > tail || len(r.Output) < tail/2 {
		t.Errorf("go help build: ok %v, %d bytes kept, want the last %d", r.OK,
			len(r.Output), tail)
	}
	if strings.Contains(r.Output, "usage: go build") {
		t.Errorf("the output's start was kept, not its end")
	}
}

// TestPlatform: the platform gate's command runs with GOOS and the item's
// trunk set, once for
// each listed system a changed Go file is build-tagged for, and for no
// other; a changed file that is gone was deleted and counts for nothing.
func TestPlatform(t *testing.T) {
	dir := t.TempDir()
	// Two systems no test host is.
	g := profile.PlatformGate{GOOS: []string{"plan9", "solaris"},
		Command: []string{os.Args[0]}}
	t.Setenv(helperEnv, "1")
	write(t, dir, "pkg/plain.go", "package pkg\n")
	write(t, dir, "pkg/slots_plan9.go", "package pkg\n")
	write(t, dir, "pkg/both.go", "//go:build plan9 || solaris\n\npackage pkg\n")

	names := func(changed ...string) []string {
		t.Helper()
		rs, err := Platform(dir, "program/x", g, changed)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range rs {
			if !r.OK {
				t.Errorf("%s failed: %s", r.Name, r.Output)
			}
			out = append(out, r.Name+": "+r.Output)
		}
		return out
	}
	if got := names("spec.md", "pkg/plain.go"); got != nil {
		t.Errorf("no build-tagged file changed: %v", got)
	}
	want := []string{"WF_TRUNK=program/x GOOS=plan9 " + os.Args[0] +
		": GOOS=plan9 WF_TRUNK=program/x"}
	if got := names("pkg/plain.go", "pkg/slots_plan9.go"); !reflect.DeepEqual(got, want) {
		t.Errorf("a plan9 file changed: %v, want %v", got, want)
	}
	want = append(want,
		"WF_TRUNK=program/x GOOS=solaris "+os.Args[0]+": GOOS=solaris WF_TRUNK=program/x")
	if got := names("pkg/both.go"); !reflect.DeepEqual(got, want) {
		t.Errorf("a file tagged for both changed: %v, want %v", got, want)
	}
	if got := names("pkg/gone_solaris.go"); got != nil {
		t.Errorf("a deleted tagged file: %v", got)
	}
	if rs, err := Platform(dir, "main", profile.PlatformGate{}, []string{"pkg/both.go"}); rs != nil ||
		err != nil {
		t.Errorf("no platform gate: %v, %v", rs, err)
	}
}
