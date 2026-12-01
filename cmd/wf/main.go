// Command wf is the loop's tool: it reads and writes the queue's item files
// and derives what each item is owed next. The commands and their flags are
// API.md's "The wf command"; the rules they apply are DESIGN.md's.
//
// This file is the placeholder that lets the module build before the
// command is written; the command replaces it whole.
package main

import (
	"fmt"
	"os"

	// Holds the module's one dependency in go.mod until a package imports
	// it; the command that replaces this file drops the line.
	_ "go.yaml.in/yaml/v3"
)

func main() {
	fmt.Fprintln(os.Stderr, "wf: not built yet; see API.md for the commands it will have")
	os.Exit(2)
}
