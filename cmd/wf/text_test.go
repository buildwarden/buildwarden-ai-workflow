package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/profile"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/store"
)

var (
	// inlineWF is a wf command in a code span; blockWF, one on a line of
	// its own in a code block, with its continuation lines.
	inlineWF = regexp.MustCompile("(?s)`(?:dist/)?wf ([a-z-]+)([^`]*)`")
	blockWF  = regexp.MustCompile(`(?m)^\s*dist/wf ([a-z-]+)((?:.*\\\n)*.*)$`)
	flagWF   = regexp.MustCompile(`\s-([a-z]+)\b`)
)

// TestTextNamesRealCommands: every wf command the rules, the agents, the
// skills and the scheduled prompts name exists, with the flags they give it;
// and every command but the report is named by one of them.
func TestTextNamesRealCommands(t *testing.T) {
	root := filepath.Join("..", "..")
	files := []string{"LOOP.md", "DESIGN.md", "README.md", "AGENTS.md", "docs/schedules.md"}
	for _, pattern := range []string{".claude/agents/*.md", ".claude/skills/*/SKILL.md"} {
		found, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern)))
		if err != nil || len(found) == 0 {
			t.Fatalf("%s matches no file (%v)", pattern, err)
		}
		for _, f := range found {
			rel, _ := filepath.Rel(root, f)
			files = append(files, rel)
		}
	}
	seen := map[string]bool{}
	for _, file := range files {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		// DESIGN.md ends with the old loop's commands that were not carried over.
		text, _, _ := strings.Cut(string(data), "## Not carried over")
		for _, m := range append(inlineWF.FindAllStringSubmatch(text, -1),
			blockWF.FindAllStringSubmatch(text, -1)...) {
			name, rest := m[1], m[2]
			i := slices.IndexFunc(commands, func(c command) bool { return c.name == name })
			if i < 0 {
				t.Errorf("%s names `wf %s`, which is no command", file, name)
				continue
			}
			seen[name] = true
			for _, f := range flagWF.FindAllStringSubmatch(rest, -1) {
				if !slices.Contains(strings.Fields(commands[i].flags), f[1]) {
					t.Errorf("%s gives `wf %s` the flag -%s, which it does not take", file,
						name, f[1])
				}
			}
		}
	}
	for _, c := range commands {
		if !seen[c.name] && c.name != "rounds" {
			t.Errorf("no rule, agent or skill names `wf %s`", c.name)
		}
	}
}

// linesStarting counts the lines of text that start with prefix.
func linesStarting(text, prefix string) int {
	n := 0
	for line := range strings.Lines(text) {
		if strings.HasPrefix(line, prefix) {
			n++
		}
	}
	return n
}

// TestDesignExamplesParse: DESIGN.md's three examples, the item file,
// config.yaml and the profile, are read by the parsers as they stand, so
// every key the design names is a key wf reads.
func TestDesignExamplesParse(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?s)```yaml\n(.*?)```").FindAllStringSubmatch(string(data), -1)
	if len(blocks) != 3 {
		t.Fatalf("DESIGN.md has %d yaml examples, want the item, the config and the profile",
			len(blocks))
	}
	it, err := item.Parse("DESIGN.md's item", []byte(blocks[0][1]))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range it.Validate() {
		t.Error(bad)
	}
	// The example names red_main in a comment: on its own item, a fix for a
	// red trunk, the key is read as it is written there.
	red := regexp.MustCompile(`(?m)^# (red_main: \{.*\})`).FindStringSubmatch(blocks[0][1])
	if red == nil {
		t.Fatal("DESIGN.md's item example names no red_main")
	}
	fix, err := item.Parse("DESIGN.md's red_main", []byte("item: a-fix\ntitle: T\npriority: 1\n"+
		red[1]+"\nwork: [{repository: o/r, trunk: main, branch: feat/a-fix}]\n"))
	if err != nil || fix.RedMain == nil || fix.RedMain.Code != 8 || len(fix.Validate()) != 0 {
		t.Fatalf("the red_main line of DESIGN.md's example: %+v, %v", fix, err)
	}
	if it.Blocks == "" || linesStarting(blocks[1][1], "red_main:") != 1 {
		t.Fatal("DESIGN.md's examples name no blocks, or no red_main in config.yaml")
	}
	dir := t.TempDir()
	write(t, blocks[1][1], dir, "config.yaml")
	s, err := store.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range s.Validate() {
		t.Error(bad)
	}
	p, err := profile.Parse("DESIGN.md's profile", []byte(blocks[2][1]))
	if err != nil {
		t.Fatal(err)
	}
	if _, mapped := p.Reaches("qemu-any", nil); !mapped || len(p.Triggers.Surface) == 0 ||
		len(p.Native.Prepare) == 0 || len(p.FastGate) != 2 || len(p.PlatformGate.GOOS) != 3 {
		t.Fatalf("the profile example was read as %+v", p)
	}
}
