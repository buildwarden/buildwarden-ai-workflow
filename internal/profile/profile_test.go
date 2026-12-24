package profile

import (
	"reflect"
	"strings"
	"testing"
)

// design is DESIGN.md's example profile.
const design = `version: 1
trunk: main
fast_gate: [[make, lint], [make, test]]
platform_gate:
  goos: [linux, windows, darwin]
  command: [make, lint]
toolchain_check: [go, version]
native:
  prepare: {windows-hyperv: [[tools/relay-vm/hyperv/refresh-cache.sh]]}
  check: {qemu-any: [[qemu-system-aarch64, --version]]}
  required: [qemu-any]
  unaffected:
    qemu-any: [driver/hyperv/, docs/]
  checks:
    windows-hyperv: [tools/native/hyperv/]
triggers:
  seam: [specs/, docs/book/src/concepts/seams.md]
  security: [relay/, .github/workflows/]
  surface: [cmd/warden/, docs/book/src/guide/]
`

func parse(t *testing.T, text string) *Profile {
	t.Helper()
	p, err := Parse("profile.yaml@main", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestParse: DESIGN.md's example reads into every key.
func TestParse(t *testing.T) {
	p := parse(t, design)
	if p.Trunk != "main" || len(p.FastGate) != 2 || p.FastGate[1][1] != "test" ||
		!reflect.DeepEqual(p.PlatformGate.GOOS, []string{"linux", "windows", "darwin"}) ||
		!reflect.DeepEqual(p.ToolchainCheck, []string{"go", "version"}) ||
		p.Native.Prepare["windows-hyperv"][0][0] != "tools/relay-vm/hyperv/refresh-cache.sh" ||
		p.Native.Check["qemu-any"][0][1] != "--version" ||
		!reflect.DeepEqual(p.Native.Required, []string{"qemu-any"}) ||
		len(p.Native.Unaffected["qemu-any"]) != 2 || len(p.Triggers.Security) != 2 ||
		!reflect.DeepEqual(p.Native.Checks["windows-hyperv"], []string{"tools/native/hyperv/"}) {
		t.Errorf("parsed %+v", p)
	}
}

// TestParseUnknownKeys: a key this format does not have is refused by name,
// the old loop's seven among them.
func TestParseUnknownKeys(t *testing.T) {
	for _, key := range []string{"fast_gates", "component", "branch", "designs",
		"impact", "reference_docs", "rules", "areas"} {
		_, err := Parse("p.yaml", []byte("version: 1\n"+key+": x\n"))
		if err == nil || !strings.Contains(err.Error(), key) {
			t.Errorf("%s: %v, want it refused by name", key, err)
		}
	}
}

// TestParseRefuses: a file that is empty, of another version, or holds an
// empty command, half a platform gate or a path not from the root is an
// error naming the file, never read as none.
func TestParseRefuses(t *testing.T) {
	for text, want := range map[string]string{
		"":                            "is empty",
		"trunk: main\n":               "version 0",
		"version: 2\n":                "version 2",
		"version: 1\nfast_gate: [[]]": "fast_gate has an empty command",
		"version: 1\nnative: {check: {qemu-any: [[\"\"]]}}":    "native.check.qemu-any",
		"version: 1\nplatform_gate: {goos: [linux]}":           "both goos and command",
		"version: 1\ntriggers: {seam: [/specs/]}":              "triggers.seam",
		"version: 1\nnative: {unaffected: {qemu-any: [\"\"]}}": "native.unaffected.qemu-any",
		"version: 1\nnative: {checks: {qemu-any: [/tools/]}}":  "native.checks.qemu-any",
		"version: [1\n": "p.yaml",
	} {
		_, err := Parse("p.yaml", []byte(text))
		if err == nil || !strings.Contains(err.Error(), want) ||
			!strings.Contains(err.Error(), "p.yaml") {
			t.Errorf("%q: %v, want an error with %q", text, err, want)
		}
	}
}

// TestCheckTrunk: a profile's trunk must equal the repository's first trunk
// in config.yaml; one that leaves it out passes.
func TestCheckTrunk(t *testing.T) {
	p := parse(t, design)
	if err := p.CheckTrunk("p.yaml", "main"); err != nil {
		t.Error(err)
	}
	if err := p.CheckTrunk("p.yaml", "trunk"); err == nil ||
		!strings.Contains(err.Error(), `"trunk"`) {
		t.Errorf("a different trunk: %v", err)
	}
	if err := parse(t, "version: 1\n").CheckTrunk("p.yaml", "trunk"); err != nil {
		t.Error(err)
	}
}

// TestMatch: an entry ending in / matches everything under it and nothing
// beside it; any other entry matches that file only.
func TestMatch(t *testing.T) {
	entries := []string{"docs/", "relay/exit.go"}
	for p, want := range map[string]bool{
		"docs/a.md": true, "docs/book/src/x.md": true, "docs": false, "docsx/a.md": false,
		"relay/exit.go": true, "relay/exit.go.bak": false, "relay/other.go": false,
	} {
		if got := Match(entries, p); got != want {
			t.Errorf("Match(%s) = %v, want %v", p, got, want)
		}
	}
	if Match(nil, "a") {
		t.Error("no entries matched a path")
	}
}

// TestReaches: a host is reached by every changed path not under its
// unaffected entry; a host with no entry is reached by all of them and
// reported unmapped, and an empty entry is mapped.
func TestReaches(t *testing.T) {
	p := parse(t, design)
	changed := []string{"docs/a.md", "driver/hyperv/vm.go", "relay/exit.go"}
	reached, mapped := p.Reaches("qemu-any", changed)
	if !mapped || !reflect.DeepEqual(reached, []string{"relay/exit.go"}) {
		t.Errorf("qemu-any: %v, %v", reached, mapped)
	}
	reached, mapped = p.Reaches("qemu-any", changed[:2])
	if !mapped || reached != nil {
		t.Errorf("qemu-any, unaffected paths only: %v, %v", reached, mapped)
	}
	reached, mapped = p.Reaches("windows-hyperv", changed)
	if mapped || !reflect.DeepEqual(reached, changed) {
		t.Errorf("windows-hyperv, no entry: %v, %v", reached, mapped)
	}
	q := parse(t, "version: 1\nnative: {unaffected: {macos-vz: []}}\n")
	if reached, mapped = q.Reaches("macos-vz", changed); !mapped || len(reached) != 3 {
		t.Errorf("an empty entry: %v, %v", reached, mapped)
	}
}

// TestOutside: a change only under a host's checks is inside them, so a
// round of the host may re-run just the cases it reaches; any other changed
// path is outside, and a host with no entry has every path outside and is
// reported unmapped.
func TestOutside(t *testing.T) {
	p := parse(t, design)
	checks := []string{"tools/native/hyperv/case3.ps1", "tools/native/hyperv/lib_test.go"}
	if outside, mapped := p.Outside("windows-hyperv", checks); !mapped || outside != nil {
		t.Errorf("checks only: %v, %v", outside, mapped)
	}
	app := append(checks, "driver/hyperv/vm.go")
	outside, mapped := p.Outside("windows-hyperv", app)
	if !mapped || !reflect.DeepEqual(outside, []string{"driver/hyperv/vm.go"}) {
		t.Errorf("with application code: %v, %v", outside, mapped)
	}
	if outside, mapped = p.Outside("qemu-any", checks); mapped ||
		!reflect.DeepEqual(outside, checks) {
		t.Errorf("qemu-any, no entry: %v, %v", outside, mapped)
	}
}

// TestTriggered: each kind whose paths the change touches is returned with
// the paths that touch it, and a kind nothing touches is absent.
func TestTriggered(t *testing.T) {
	p := parse(t, design)
	got := p.Triggered([]string{"specs/claim/v1.md", "relay/exit.go", "README.md",
		"docs/book/src/concepts/seams.md"})
	want := map[string][]string{
		"seam":     {"specs/claim/v1.md", "docs/book/src/concepts/seams.md"},
		"security": {"relay/exit.go"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Triggered = %v, want %v", got, want)
	}
	if got := p.Triggered([]string{"README.md"}); len(got) != 0 {
		t.Errorf("nothing listed changed: %v", got)
	}
}

// TestRequires: a required host is owed when a changed path can reach it, one
// with no unaffected list by any change, and none when nothing changed.
func TestRequires(t *testing.T) {
	p := parse(t, `version: 1
native:
  required: [macos-any, linux-any]
  unaffected: {macos-any: [docs/], qemu-any: []}
`)
	for _, c := range []struct{ changed, want []string }{
		{[]string{"docs/a.md", "cmd/main.go"}, []string{"macos-any", "linux-any"}},
		{[]string{"docs/a.md"}, []string{"linux-any"}},
		{nil, nil},
	} {
		if got := p.Requires(c.changed); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v requires %v, want %v", c.changed, got, c.want)
		}
	}
}
