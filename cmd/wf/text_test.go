package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	// inlineWF is a wf command in a code span; blockWF, one on a line of
	// its own in a code block, with its continuation lines.
	inlineWF = regexp.MustCompile("(?s)`(?:dist/)?wf ([a-z-]+)([^`]*)`")
	blockWF  = regexp.MustCompile(`(?m)^\s*dist/wf ([a-z-]+)((?:.*\\\n)*.*)$`)
	flagWF   = regexp.MustCompile(`\s-([a-z]+)\b`)
)

// TestTextNamesRealCommands: every wf command the rules, the agents and
// the skills name exists, with the flags they give it; and every command
// but the report is named by one of them.
func TestTextNamesRealCommands(t *testing.T) {
	root := filepath.Join("..", "..")
	files := []string{"LOOP.md", "DESIGN.md", "README.md", "AGENTS.md"}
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
