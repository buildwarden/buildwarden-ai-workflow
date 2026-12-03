package budget

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The budgets, in lines: this file is their one check, run by make test.
// Change one here and where LOOP.md, DESIGN.md and AGENTS.md state it.
const (
	goLines = 6100 // every non-test .go file of the module, summed
	oneFile = 160  // each agent and each skill file
)

// texts are the documents with a budget of their own; a name that ends in a
// slash is a directory, every file under it summed but those of records. One
// that does not exist yet is reported and passes.
var texts = map[string]int{
	"LOOP.md":   480,
	"DESIGN.md": 360,
	"API.md":    240,
	"docs/":     160, // the scheduled tasks' prompts; records and docs/program aside
}

// records are the directories no budget counts: what they hold is kept
// whole, and is not the loop's guidance, so a limit on it would only cut it.
// docs/history is history; docs/program is the componentization program's
// design, a product document kept here while the program runs and moved to
// docs/history/designs when it ends.
var records = []string{filepath.Join("docs", "history"), filepath.Join("docs", "program")}

// skipped are the directories of the module that are not its source: local
// state, build output and a session's own worktrees (.gitignore).
var skipped = []string{".git", ".dev", ".scratch", ".tmp", "dist", "bin",
	filepath.Join(".claude", "worktrees")}

func lines(t *testing.T, path string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	n := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && !bytes.HasSuffix(data, []byte("\n")) {
		n++
	}
	return n
}

// under is the lines of every file under the directory, summed, the records
// left out.
func under(t *testing.T, dir string) int {
	t.Helper()
	total := 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			for _, r := range records {
				if path == filepath.Join("..", r) {
					return filepath.SkipDir
				}
			}
			return nil
		}
		total += lines(t, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return total
}

// TestTexts: each budgeted document is within its budget.
func TestTexts(t *testing.T) {
	for name, budget := range texts {
		path := filepath.Join("..", name)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Logf("%s does not exist yet: nothing to count", name)
			continue
		}
		n := 0
		if strings.HasSuffix(name, "/") {
			n = under(t, path)
		} else {
			n = lines(t, path)
		}
		t.Logf("%d lines of %d: %s", n, budget, name)
		if n > budget {
			t.Errorf("%s has %d lines; its budget is %d: a limit is a brake, so cut what "+
				"is not guidance, or raise it here and where it is stated, saying why",
				name, n, budget)
		}
	}
}

// TestAgentsAndSkills: each agent and skill file is within the one-file
// budget.
func TestAgentsAndSkills(t *testing.T) {
	var files []string
	for _, pattern := range []string{
		"../.claude/agents/*.md", "../.claude/skills/*/SKILL.md",
	} {
		found, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, found...)
	}
	if len(files) == 0 {
		t.Log("no agent or skill file exists yet: nothing to count")
	}
	for _, path := range files {
		n := lines(t, path)
		t.Logf("%d lines of %d: %s", n, oneFile, strings.TrimPrefix(path, "../"))
		if n > oneFile {
			t.Errorf("%s has %d lines; the budget for one agent or skill file is %d",
				strings.TrimPrefix(path, "../"), n, oneFile)
		}
	}
}

// TestGo: the module's non-test Go is within its budget.
func TestGo(t *testing.T) {
	total := 0
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel("..", path)
		if d.IsDir() {
			for _, s := range skipped {
				if rel == s {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			total += lines(t, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d non-test Go lines of %d", total, goLines)
	if total > goLines {
		t.Errorf("the module has %d non-test Go lines; its budget is %d: cut scope "+
			"before adding", total, goLines)
	}
}
