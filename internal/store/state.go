package store

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/hosts"
	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

// The folders of the state branch, as git names them.
const (
	itemsDir = "items"
	doneDir  = "items/done"
)

// suffixes are the files an item has side by side: the item, the note of
// its decisions and a scoped item's design.
var suffixes = []string{".yaml", ".md", ".design.md"}

// State is a loaded checkout of the state branch.
type State struct {
	Dir    string
	Config Config
	// Items are the open items, by priority then name; Done, the merged
	// ones in items/done/, by name.
	Items, Done []*item.Item

	// loaded is each open item's canonical text as Load read it, so save
	// writes only what changed; closed names the items Close moved.
	loaded map[string][]byte
	closed []string
	// uncommitted are the paths under items/ the checkout holds changed and
	// not committed, as Change found them before the command ran.
	uncommitted []string
}

// Load reads a checkout of the state branch: config.yaml, items/*.yaml and
// items/done/*.yaml. A file that does not parse is an error naming it.
func Load(dir string) (*State, error) {
	s := &State{Dir: dir, loaded: map[string][]byte{}}
	data, err := os.ReadFile(filepath.Join(dir, ConfigFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s has no %s: it is not a checkout of the %s branch "+
			"(git worktree add %s %s)", dir, ConfigFile, Branch, dir, Branch)
	}
	if err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&s.Config); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %v", ConfigFile, err)
	}
	if s.Items, err = loadItems(dir, itemsDir); err != nil {
		return nil, err
	}
	if s.Done, err = loadItems(dir, doneDir); err != nil {
		return nil, err
	}
	for _, it := range s.Items {
		if s.loaded[it.Name], err = it.Bytes(); err != nil {
			return nil, fmt.Errorf("%s/%s.yaml: %v", itemsDir, it.Name, err)
		}
	}
	s.sort()
	return s, nil
}

// loadItems reads every item file of one folder; a folder that does not
// exist has none.
func loadItems(dir, folder string) ([]*item.Item, error) {
	files, err := filepath.Glob(filepath.Join(dir, filepath.FromSlash(folder), "*.yaml"))
	if err != nil {
		return nil, err
	}
	var out []*item.Item
	for _, f := range files {
		it, err := item.Load(f)
		if err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, nil
}

// sort puts the open items in priority order, ties by name, and the done
// ones by name.
func (s *State) sort() {
	slices.SortFunc(s.Items, func(a, b *item.Item) int {
		return cmp.Or(cmp.Compare(a.Priority, b.Priority), cmp.Compare(a.Name, b.Name))
	})
	slices.SortFunc(s.Done, func(a, b *item.Item) int { return cmp.Compare(a.Name, b.Name) })
}

func find(items []*item.Item, name string) *item.Item {
	for _, it := range items {
		if it.Name == name {
			return it
		}
	}
	return nil
}

// Merged reports whether the item has merged: it is in items/done/.
func (s *State) Merged(name string) bool { return find(s.Done, name) != nil }

// Item returns the open item named name.
func (s *State) Item(name string) (*item.Item, error) {
	if it := find(s.Items, name); it != nil {
		return it, nil
	}
	if s.Merged(name) {
		return nil, fmt.Errorf("%s has merged and is closed: its file is %s/%s.yaml", name,
			doneDir, name)
	}
	return nil, fmt.Errorf("no item %q: wf status lists the open items", name)
}

// Add adds a new open item. It refuses a name already used, open or done.
func (s *State) Add(it *item.Item) error {
	if s.Merged(it.Name) || find(s.Items, it.Name) != nil {
		return fmt.Errorf("an item named %s exists already: pick another name", it.Name)
	}
	s.Items = append(s.Items, it)
	s.sort()
	return nil
}

// Close moves the item to the done ones. Its items/<name>.* files move to
// items/done/ when the change is saved.
func (s *State) Close(it *item.Item) {
	i := slices.Index(s.Items, it)
	if i < 0 {
		return
	}
	s.Items = slices.Delete(s.Items, i, i+1)
	s.Done = append(s.Done, it)
	s.closed = append(s.closed, it.Name)
	s.sort()
}

// folder is the folder of the item's files, as git names it.
func (s *State) folder(it *item.Item) string {
	if slices.Contains(s.Done, it) {
		return doneDir
	}
	return itemsDir
}

// File is the path, under Dir, of one of the item's files: suffix is .yaml,
// .md (the note) or .design.md. A done item's files are in items/done/.
func (s *State) File(it *item.Item, suffix string) string {
	return filepath.Join(s.Dir, filepath.FromSlash(s.folder(it)), it.Name+suffix)
}

// Validate returns everything wrong with the state: config.yaml, every item
// file, and what an item needs of the rest: its after and blocks name items, its
// entries name a listed repository and trunk, and each of its hosts has a
// machine that serves it and lists the item's repositories.
func (s *State) Validate() []error {
	out := s.Config.validate()
	for _, it := range s.Done {
		out = append(out, named(doneDir, it, it.Validate())...)
		if find(s.Items, it.Name) != nil {
			out = append(out, fmt.Errorf("%s is in %s and in %s: remove one file",
				it.Name, itemsDir, doneDir))
		}
	}
	for _, it := range s.Items {
		out = append(out, named(itemsDir, it, it.Validate())...)
		out = append(out, named(itemsDir, it, s.placed(it))...)
	}
	return out
}

// named prefixes each error with the item's file.
func named(folder string, it *item.Item, errs []error) []error {
	for i, e := range errs {
		errs[i] = fmt.Errorf("%s/%s.yaml: %w", folder, it.Name, e)
	}
	return errs
}

// placed returns what an open item names that the state lacks.
func (s *State) placed(it *item.Item) []error {
	var out []error
	for _, a := range it.After {
		switch {
		case a == it.Name:
			out = append(out, errors.New("after names the item itself"))
		case find(s.Items, a) == nil && !s.Merged(a):
			out = append(out, fmt.Errorf("after names %s, which is no item", a))
		}
	}
	if b := it.Blocks; b != "" && find(s.Items, b) == nil && !s.Merged(b) {
		out = append(out, fmt.Errorf("blocks names %s, which is no item", b))
	}
	var repositories []string
	for _, w := range it.Work {
		repositories = append(repositories, w.Repository)
		if _, err := s.Config.MergeBy(w); err != nil {
			out = append(out, err)
		}
	}
	for _, h := range it.Hosts {
		ok, serving := hosts.Takers(s.Config.Machines, h, repositories)
		var err error
		switch {
		case len(serving) == 0:
			err = fmt.Errorf("no machine in config.yaml serves host %s: Jeff adds it "+
				"to a machine's hosts, or the item drops it", h)
		case len(ok) == 0:
			err = fmt.Errorf("no machine serving host %s (%s) lists every repository "+
				"of the item (%s): Jeff adds them to one machine's repositories",
				h, strings.Join(serving, ", "), strings.Join(repositories, ", "))
		}
		if err != nil {
			out = append(out, err)
		}
	}
	return out
}

// save writes each open item whose text changed since Load, moves the
// files of each closed item to items/done/ and writes it there. It returns
// the paths to commit, as git names them, removed files included. A
// changed item that does not validate is refused before anything is
// written.
func (s *State) save() ([]string, error) {
	texts := map[*item.Item][]byte{}
	var invalid []error
	check := func(it *item.Item, folder string) error {
		data, err := it.Bytes()
		if err != nil {
			return fmt.Errorf("%s/%s.yaml: %v", folder, it.Name, err)
		}
		if bytes.Equal(data, s.loaded[it.Name]) && folder == itemsDir {
			return nil
		}
		texts[it] = data
		invalid = append(invalid, named(folder, it, it.Validate())...)
		invalid = append(invalid, s.handEdited(it, folder)...)
		return nil
	}
	for _, it := range s.Items {
		if err := check(it, itemsDir); err != nil {
			return nil, err
		}
	}
	for _, name := range s.closed {
		if err := check(find(s.Done, name), doneDir); err != nil {
			return nil, err
		}
	}
	if len(invalid) > 0 {
		return nil, fmt.Errorf("the change is refused, nothing is written: %w",
			errors.Join(invalid...))
	}
	var paths []string
	for _, name := range s.closed {
		moved, err := s.moveDone(name)
		if err != nil {
			return nil, err
		}
		paths = append(paths, moved...)
	}
	for it, data := range texts {
		file := s.File(it, ".yaml")
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(file, data, 0o644); err != nil {
			return nil, err
		}
		if p := path.Join(s.folder(it), it.Name+".yaml"); !slices.Contains(paths, p) {
			paths = append(paths, p)
		}
	}
	slices.Sort(paths)
	return paths, nil
}

// handEdited is a refusal for each file of the item the change would commit
// that the checkout already holds changed and not committed: its item file,
// and for a closed item its note and design, which move with it.
func (s *State) handEdited(it *item.Item, folder string) []error {
	files := suffixes[:1]
	if folder == doneDir {
		files = suffixes
	}
	var out []error
	for _, suffix := range files {
		if p := path.Join(itemsDir, it.Name+suffix); slices.Contains(s.uncommitted, p) {
			out = append(out, fmt.Errorf("%s has changes that are not committed: wf "+
				"commit them first, or drop them", p))
		}
	}
	return out
}

// moveDone moves a closed item's files from items/ to items/done/ and
// returns both paths of each file it moved.
func (s *State) moveDone(name string) ([]string, error) {
	var paths []string
	for _, suffix := range suffixes {
		from := filepath.Join(s.Dir, itemsDir, name+suffix)
		if _, err := os.Stat(from); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, err
		}
		to := filepath.Join(s.Dir, filepath.FromSlash(doneDir), name+suffix)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return nil, err
		}
		if err := os.Rename(from, to); err != nil {
			return nil, err
		}
		paths = append(paths, path.Join(itemsDir, name+suffix),
			path.Join(doneDir, name+suffix))
	}
	return paths, nil
}
