package convert

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/store"
)

// TestNineValidate: the converted items, with testdata/config.yaml, are a
// state wf validate passes: every item file has the shape wf reads, names a
// listed repository and trunk, and each of its hosts has a machine. Each is
// held, and once its hold ends nothing is owed to an unattended worker: the
// design of an item with no brief is Jeff's.
func TestNineValidate(t *testing.T) {
	dir := t.TempDir()
	copies, err := filepath.Glob(filepath.Join("testdata", "new", "items", "*"))
	if err != nil || len(copies) != 2*len(wants) {
		t.Fatalf("testdata/new/items holds %d files, want %d (%v)", len(copies),
			2*len(wants), err)
	}
	if err := os.Mkdir(filepath.Join(dir, "items"), 0o755); err != nil {
		t.Fatal(err)
	}
	copyFile(t, filepath.Join("testdata", "config.yaml"), filepath.Join(dir, store.ConfigFile))
	for _, c := range copies {
		copyFile(t, c, filepath.Join(dir, "items", filepath.Base(c)))
	}
	s, err := store.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range s.Validate() {
		t.Error(bad)
	}
	if len(s.Items) != len(wants) {
		t.Fatalf("the state has %d open items, want %d", len(s.Items), len(wants))
	}
	for _, it := range s.Items {
		if it.Hold() == nil || len(it.Marks) != 0 || it.Brief.Lacks() != "use_cases" {
			t.Errorf("%s is not held, or has a mark or a brief: every converted item "+
				"waits for Jeff's word, then for a scope sitting", it.Name)
		}
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
