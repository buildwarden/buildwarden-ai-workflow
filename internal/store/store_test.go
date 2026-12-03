package store

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

var now = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

const testConfig = `paused: false
repositories:
  - name: o/product
    profile: docs/development/loop-profile.yaml
    trunks:
      - {name: main, merge: jeff}
      - {name: program/x, merge: loop}
      - {name: program/y, merge: macbook}
  - name: o/specs
    trunks:
      - {name: main}
machines:
  - {name: macbook, hosts: [macos-vz, qemu-any], repositories: [o/product]}
  - {name: desktop, hosts: [qemu-any], repositories: [o/product, o/specs]}
`

// newItem is a valid fix item working in o/product.
func newItem(name string, priority int) *item.Item {
	return &item.Item{Name: name, Title: "The " + name + " item", Kind: "fix",
		Priority: priority, Brief: item.Brief{Problem: "It is broken."},
		Work: []item.Work{{Repository: "o/product", Trunk: "main",
			Branch: "feat/" + name}}}
}

// buildPass is a valid build mark of an o/product item.
func buildPass(sha string) item.Mark {
	return item.Mark{Step: item.Build, Result: "pass", By: "cloud/s1", When: now,
		At: item.Heads{"o/product": sha}}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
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

func read(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
	return err == nil
}

// isolate gives git an identity and keeps the machine's configuration out.
func isolate(t *testing.T) {
	t.Helper()
	empty := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": empty,
		"GIT_CONFIG_NOSYSTEM": "1", "GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t",
		"GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
}

// stateDir is a folder holding config.yaml and the items, with no git.
func stateDir(t *testing.T, items ...*item.Item) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, ConfigFile, testConfig)
	for _, it := range items {
		if err := os.MkdirAll(filepath.Join(dir, itemsDir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := it.Save(filepath.Join(dir, itemsDir, it.Name+".yaml")); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// remote makes a bare repository whose queue branch holds config.yaml and
// the items, and returns two clones of it, as two sessions have.
func remote(t *testing.T, items ...*item.Item) (a, b string) {
	t.Helper()
	isolate(t)
	root := t.TempDir()
	bare := filepath.Join(root, "remote.git")
	git(t, root, "init", "-q", "--bare", "-b", Branch, bare)
	seed := stateDir(t, items...)
	git(t, seed, "init", "-q", "-b", Branch)
	git(t, seed, "add", "-A")
	git(t, seed, "commit", "-q", "-m", "seed")
	git(t, seed, "push", "-q", bare, Branch)
	a, b = filepath.Join(root, "a"), filepath.Join(root, "b")
	git(t, root, "clone", "-q", bare, a)
	git(t, root, "clone", "-q", bare, b)
	return a, b
}

// pushed is what the remote's queue branch has at path.
func pushed(t *testing.T, dir, path string) string {
	t.Helper()
	git(t, dir, "fetch", "-q", "origin", Branch)
	return git(t, dir, "show", origin+":"+path)
}

// TestLoad: the open items come in priority order, ties by name, the done
// ones apart; an item is found by name, and a done or unknown one says
// which it is.
func TestLoad(t *testing.T) {
	dir := stateDir(t, newItem("b", 2), newItem("a", 2), newItem("c", 1))
	done := newItem("old", 9)
	write(t, dir, doneDir+"/old.yaml", "")
	if err := done.Save(filepath.Join(dir, "items", "done", "old.yaml")); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, it := range s.Items {
		names = append(names, it.Name)
	}
	if strings.Join(names, " ") != "c a b" || len(s.Done) != 1 || !s.Merged("old") ||
		s.Merged("a") {
		t.Errorf("items %v, done %d", names, len(s.Done))
	}
	if it, err := s.Item("a"); err != nil || it.Name != "a" {
		t.Errorf("Item(a) = %v, %v", it, err)
	}
	if _, err := s.Item("old"); err == nil || !strings.Contains(err.Error(), "merged") {
		t.Errorf("Item(old): %v", err)
	}
	if _, err := s.Item("none"); err == nil || !strings.Contains(err.Error(), "no item") {
		t.Errorf("Item(none): %v", err)
	}
	a, _ := s.Item("a")
	if got := s.File(a, ".md"); got != filepath.Join(dir, "items", "a.md") {
		t.Errorf("File(a, .md) = %s", got)
	}
	if got := s.File(s.Done[0], ".design.md"); got !=
		filepath.Join(dir, "items", "done", "old.design.md") {
		t.Errorf("File(old, .design.md) = %s", got)
	}
	if errs := s.Validate(); len(errs) != 0 {
		t.Errorf("a valid state: %v", errs)
	}
}

// TestLoadRefuses: a folder with no config.yaml is no state; an unknown
// key in config.yaml, and an item file that does not parse or is misnamed,
// is an error naming the file.
func TestLoadRefuses(t *testing.T) {
	if _, err := Load(t.TempDir()); err == nil ||
		!strings.Contains(err.Error(), "git worktree add") {
		t.Errorf("no config.yaml: %v", err)
	}
	dir := stateDir(t)
	write(t, dir, ConfigFile, testConfig+"priority_confirmed: true\n")
	if _, err := Load(dir); err == nil ||
		!strings.Contains(err.Error(), "priority_confirmed") {
		t.Errorf("an unknown config key: %v", err)
	}
	dir = stateDir(t, newItem("a", 1))
	write(t, dir, "items/b.yaml", read(t, dir, "items/a.yaml"))
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "b.yaml") {
		t.Errorf("a misnamed item file: %v", err)
	}
	write(t, dir, "items/b.yaml", "item: b\nphase: design\n")
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "b.yaml") {
		t.Errorf("an unknown item key: %v", err)
	}
}

// TestConfig: the defaults, what config.yaml sets in their place, and who
// merges on each trunk.
func TestConfig(t *testing.T) {
	s, err := Load(stateDir(t))
	if err != nil {
		t.Fatal(err)
	}
	c := &s.Config
	if c.InProgress() != 5 || c.FailedInARow() != 3 || c.Steps("cloud/s1") != 24 ||
		c.Steps("jeff") != 24 || c.Steps("host:qemu-any/macbook.r1") != 8 {
		t.Errorf("default limits: %d %d %d %d", c.InProgress(), c.FailedInARow(),
			c.Steps("cloud/s1"), c.Steps("host:qemu-any/macbook.r1"))
	}
	if c.Lease("cloud/s1") != 2*time.Hour || c.Lease("jeff") != 2*time.Hour ||
		c.Lease("host:qemu-any/macbook.r1") != 20*time.Hour {
		t.Errorf("default leases: %v, %v", c.Lease("cloud/s1"),
			c.Lease("host:qemu-any/macbook.r1"))
	}
	c.Limits = Limits{InProgress: 2, FailedInARow: 4, RunSteps: 6, NativeSteps: 1}
	c.LeaseMinutes, c.HostLeaseMinutes = 30, 60
	if c.InProgress() != 2 || c.FailedInARow() != 4 || c.Steps("cloud/s1") != 6 ||
		c.Steps("host:qemu-any/macbook.r1") != 1 || c.Lease("cloud/s1") != 30*time.Minute ||
		c.Lease("host:qemu-any/macbook.r1") != time.Hour {
		t.Error("config.yaml's limits and lease lengths are not used")
	}
	if got := c.RedMainLimits(); got != (RedMain{10, 50, 20, 100}) {
		t.Errorf("the default red_main limits are %+v", got)
	}
	c.RedMain = RedMain{EstimateCode: 5, DiffTests: 60}
	if got := c.RedMainLimits(); got != (RedMain{5, 50, 20, 60}) {
		t.Errorf("red_main with two keys set is %+v", got)
	}
	for trunk, want := range map[string]string{"main": "jeff", "program/x": "cloud",
		"program/y": "machine:macbook"} {
		got, err := c.MergeBy(item.Work{Repository: "o/product", Trunk: trunk})
		if err != nil || got != want {
			t.Errorf("MergeBy(%s) = %q, %v; want %s", trunk, got, err, want)
		}
	}
	if got, err := c.MergeBy(item.Work{Repository: "o/specs", Trunk: "main"}); err != nil ||
		got != "jeff" {
		t.Errorf("a trunk with no merge: %q, %v; want jeff", got, err)
	}
	if _, err := c.MergeBy(item.Work{Repository: "o/product", Trunk: "dev"}); err == nil {
		t.Error("an unlisted trunk has a merger")
	}
	if _, err := c.MergeBy(item.Work{Repository: "o/other", Trunk: "main"}); err == nil {
		t.Error("an unlisted repository has a merger")
	}
}

// lines joins errors for a test to search.
func lines(errs []error) string {
	var out []string
	for _, e := range errs {
		out = append(out, e.Error())
	}
	return strings.Join(out, "\n")
}

// TestValidateConfig: each thing wrong with config.yaml is named.
func TestValidateConfig(t *testing.T) {
	dir := stateDir(t)
	write(t, dir, ConfigFile, `repositories:
  - name: product
    trunks: []
  - name: o/specs
    trunks: [{name: main, merge: anyone}, {name: main}]
  - name: o/specs
    trunks: [{name: main}]
machines:
  - {name: macbook, hosts: [qemu], repositories: [o/else]}
  - {name: loop, hosts: [qemu-any]}
limits: {run_steps: -1}
red_main: {estimate_code: 3, estimate_tests: 9, diff_code: -2, diff_tests: 40}
`)
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	text := lines(s.Validate())
	for _, want := range []string{`"product" is not <owner>/<name>`, "product has no trunks",
		`merge is jeff, loop or a machine of machines, not "anyone"`, "lists trunk main twice",
		"o/specs is listed twice", `host "qemu" is not shaped`,
		"machine macbook lists o/else", "machine loop: jeff and loop are who", "limits.run_steps is -1", "red_main.diff_code is -2"} {
		if !strings.Contains(text, want) {
			t.Errorf("Validate lacks %q in:\n%s", want, text)
		}
	}
	write(t, dir, ConfigFile, "paused: true\n")
	s, err = Load(dir)
	if err != nil || !strings.Contains(lines(s.Validate()), "no repositories") {
		t.Errorf("a config with no repositories: %v", err)
	}
}

// TestValidateItems: an item's own errors are named by its file, and so is
// what it names that the state lacks: an after item, a repository or
// trunk, a machine for a host.
func TestValidateItems(t *testing.T) {
	after := newItem("after", 1)
	after.After = []string{"after", "nowhere", "old", "fine"}
	trunk := newItem("trunk", 2)
	trunk.Work[0].Trunk = "dev"
	trunk.Work = append(trunk.Work, item.Work{Repository: "o/other", Trunk: "main",
		Branch: "feat/trunk"})
	hosts := newItem("hosts", 3)
	hosts.Hosts = []string{"macos-vz", "qemu-any", "windows-hyperv"}
	hosts.Work = append(hosts.Work, item.Work{Repository: "o/specs", Trunk: "main",
		Branch: "feat/hosts"})
	untitled := newItem("untitled", 4)
	untitled.Title = ""
	idea := &item.Item{Name: "idea", Title: "A title", Priority: 6, Blocks: "nowhere"}
	blocker := &item.Item{Name: "blocker", Title: "A title", Priority: 7, Blocks: "fine"}
	dir := stateDir(t, after, trunk, hosts, untitled, newItem("fine", 5), idea, blocker)
	if err := newItem("old", 9).Save(filepath.Join(dir, "items", "old.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "items", "done"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "items", "old.yaml"),
		filepath.Join(dir, "items", "done", "old.yaml")); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	text := lines(s.Validate())
	for _, want := range []string{
		"items/after.yaml: after names the item itself",
		"items/after.yaml: after names nowhere, which is no item",
		`items/trunk.yaml: config.yaml lists no trunk "dev" for o/product`,
		`items/trunk.yaml: config.yaml lists no repository "o/other"`,
		"items/hosts.yaml: no machine in config.yaml serves host windows-hyperv",
		"items/hosts.yaml: no machine serving host macos-vz (macbook) lists every " +
			"repository of the item (o/product, o/specs)",
		"items/untitled.yaml: ",
		"items/idea.yaml: blocks names nowhere, which is no item",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Validate lacks %q in:\n%s", want, text)
		}
	}
	for _, not := range []string{"names old", "names fine", "host qemu-any",
		"items/fine.yaml", "items/blocker.yaml"} {
		if strings.Contains(text, not) {
			t.Errorf("Validate refuses %q:\n%s", not, text)
		}
	}
}
