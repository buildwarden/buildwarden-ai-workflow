package store

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

const (
	cloud1 = "cloud/s1"
	cloud2 = "cloud/s2"
	mac1   = "host:qemu-any/macbook.r1"
)

var heads = item.Heads{"o/product": "aaa"}

func loaded(t *testing.T, items ...*item.Item) *State {
	t.Helper()
	s, err := Load(stateDir(t, items...))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestClaim: a claim lasts the worker's lease length; the holder's second
// claim extends it; another worker is refused while it is live and replaces
// it once it has expired.
func TestClaim(t *testing.T) {
	s := loaded(t, newItem("one", 1))
	it := s.Items[0]
	if err := s.Claim(it, item.Build, cloud1, now); err != nil {
		t.Fatal(err)
	}
	l := it.Live(item.Build, now)
	if l == nil || l.By != cloud1 || !l.Until.Equal(now.Add(2*time.Hour)) {
		t.Fatalf("the lease: %+v", l)
	}
	if !it.Started() {
		t.Error("a claimed item is not started")
	}
	err := s.Claim(it, item.Build, cloud2, now.Add(time.Hour))
	if err == nil || !strings.Contains(err.Error(), "leased to cloud/s1 until 2026-12-02T12:00:00Z") {
		t.Errorf("a second worker's claim: %v", err)
	}
	if err := s.Claim(it, item.Review, cloud2, now); err != nil {
		t.Errorf("another step of the item: %v", err)
	}
	if err := s.Claim(it, item.Build, cloud1, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if l := it.Live(item.Build, now); !l.Until.Equal(now.Add(3*time.Hour)) || len(it.Leases) != 2 {
		t.Errorf("a renewal: %+v of %d leases", l, len(it.Leases))
	}
	late := now.Add(4 * time.Hour)
	if it.Live(item.Build, late) != nil {
		t.Fatal("the lease outlived its until")
	}
	if err := s.Claim(it, item.Build, mac1, late); err != nil {
		t.Fatal(err)
	}
	if l := it.Live(item.Build, late); l.By != mac1 || !l.Until.Equal(late.Add(20*time.Hour)) ||
		len(it.Leases) != 2 {
		t.Errorf("a claim of an expired lease: %+v of %d leases", l, len(it.Leases))
	}
}

// release claims the step and gives it back at the heads, and returns
// whether that stalled it.
func release(t *testing.T, s *State, it *item.Item, worker string, at item.Heads,
	when time.Time) bool {
	t.Helper()
	if err := s.Claim(it, item.Build, worker, when); err != nil {
		t.Fatal(err)
	}
	stalled, err := s.Release(it, item.Build, worker, at, "ran out of context", when)
	if err != nil {
		t.Fatal(err)
	}
	return stalled
}

// TestRelease: a release keeps the lease as an entry with the heads and
// why, frees the step, and refuses a worker that does not hold it.
func TestRelease(t *testing.T) {
	s := loaded(t, newItem("one", 1))
	it := s.Items[0]
	if _, err := s.Release(it, item.Build, cloud1, heads, "why", now); err == nil ||
		!strings.Contains(err.Error(), "nobody") {
		t.Errorf("a release of an unclaimed step: %v", err)
	}
	if err := s.Claim(it, item.Build, cloud1, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Release(it, item.Build, cloud2, heads, "why", now); err == nil ||
		!strings.Contains(err.Error(), "but to cloud/s1") {
		t.Errorf("a release of another worker's lease: %v", err)
	}
	stalled, err := s.Release(it, item.Build, cloud1, heads, "ran out of context", now)
	if err != nil || stalled {
		t.Fatalf("Release = %v, %v", stalled, err)
	}
	l := it.Leases[0]
	if l.Released == nil || !l.Released.Equal(now) || !reflect.DeepEqual(l.At, heads) ||
		l.Why != "ran out of context" || it.Live(item.Build, now) != nil {
		t.Errorf("the release entry: %+v", l)
	}
	if err := s.Claim(it, item.Build, cloud2, now); err != nil {
		t.Errorf("a claim after a release: %v", err)
	}
	// An expired lease is still its holder's to release.
	late := now.Add(48 * time.Hour)
	if _, err := s.Release(it, item.Build, cloud2, heads, "late", late); err != nil {
		t.Errorf("a release of one's own expired lease: %v", err)
	}
}

// TestStall: a second release in a row at the same heads, both unattended,
// asks Jeff a question that blocks all; counting starts again after it, and
// a mark clears the releases.
func TestStall(t *testing.T) {
	s := loaded(t, newItem("one", 1))
	it := s.Items[0]
	if release(t, s, it, cloud1, heads, now) {
		t.Fatal("the first release stalled")
	}
	if !release(t, s, it, mac1, item.Heads{"o/product": "aaa"}, now.Add(time.Hour)) {
		t.Fatal("the second release at the same heads did not stall")
	}
	if len(it.Questions) != 1 {
		t.Fatalf("%d questions, want 1", len(it.Questions))
	}
	q := it.Questions[0]
	if q.ID != "q1" || q.Blocks != item.All || q.Resumes != "" || q.By != mac1 ||
		!strings.Contains(q.Text, "build was given back twice") ||
		!strings.Contains(q.Text, "o/product aaa") ||
		!strings.Contains(q.Text, "ran out of context") ||
		!reflect.DeepEqual(q.Options, []string{retry}) || it.Hold() != nil {
		t.Errorf("the stall's question: %+v", q)
	}
	if !it.Leases[1].Stalled {
		t.Error("the stalling release is not marked")
	}
	// While the question is open a release records no heads.
	if release(t, s, it, cloud1, heads, now.Add(2*time.Hour)) || it.Leases[2].At != nil {
		t.Errorf("a release under an open question: %+v", it.Leases[2])
	}
	it.Questions[0].Answer = retry
	// Counting starts again: the next release at those heads is a first.
	if release(t, s, it, cloud1, heads, now.Add(3*time.Hour)) {
		t.Error("the first release after a stall stalled")
	}
	if !release(t, s, it, cloud1, heads, now.Add(4*time.Hour)) || len(it.Questions) != 2 {
		t.Error("the second release after a stall did not stall")
	}
	it.Questions[1].Answer = retry
	it.AddMark(buildPass("aaa"))
	if len(it.Leases) != 0 {
		t.Fatalf("a mark left %d lease entries", len(it.Leases))
	}
	if release(t, s, it, cloud1, heads, now.Add(5*time.Hour)) {
		t.Error("the first release after a mark stalled")
	}
}

// TestNoStall: new heads, no heads, Jeff's release and another step's
// release each stall nothing.
func TestNoStall(t *testing.T) {
	for name, second := range map[string]struct {
		worker string
		at     item.Heads
	}{
		"the branch moved": {cloud2, item.Heads{"o/product": "bbb"}},
		"no heads":         {cloud2, nil},
		"jeff":             {jeff, heads},
	} {
		s := loaded(t, newItem("one", 1))
		it := s.Items[0]
		release(t, s, it, cloud1, heads, now)
		if release(t, s, it, second.worker, second.at, now.Add(time.Hour)) ||
			len(it.Questions) != 0 {
			t.Errorf("%s: the release stalled", name)
		}
	}
	s := loaded(t, newItem("one", 1))
	it := s.Items[0]
	release(t, s, it, jeff, heads, now)
	if release(t, s, it, cloud1, heads, now.Add(time.Hour)) {
		t.Error("a release after Jeff's at the same heads stalled")
	}
	if err := s.Claim(it, item.Review, cloud2, now); err != nil {
		t.Fatal(err)
	}
	if stalled, err := s.Release(it, item.Review, cloud2, heads, "why", now); stalled ||
		err != nil {
		t.Errorf("another step's first release at the heads: %v, %v", stalled, err)
	}
}

// TestReleaseSession: a session's end releases its live leases, on every
// item, and no other's; nothing stalls.
func TestReleaseSession(t *testing.T) {
	s := loaded(t, newItem("one", 1), newItem("two", 2))
	one, two := s.Items[0], s.Items[1]
	for _, c := range []struct {
		it           *item.Item
		step, worker string
		when         time.Time
	}{
		{one, item.Build, cloud1, now},
		{two, item.Build, cloud1, now.Add(-3 * time.Hour)}, // expired
		{two, item.Review, cloud1, now},
		{one, item.Review, cloud2, now},
		{one, item.ValidateStep("qemu-any"), mac1, now},
	} {
		if err := s.Claim(c.it, c.step, c.worker, c.when); err != nil {
			t.Fatal(err)
		}
	}
	got := s.ReleaseSession("s1", "the session ended", now)
	want := []Released{{"one", item.Build, cloud1}, {"two", item.Review, cloud1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReleaseSession = %v, want %v", got, want)
	}
	if one.Live(item.Build, now) != nil || one.Live(item.Review, now) == nil ||
		one.Live(item.ValidateStep("qemu-any"), now) == nil || len(one.Questions) != 0 {
		t.Error("the wrong leases were released")
	}
	if l := one.Leases[0]; l.Why != "the session ended" || l.At != nil {
		t.Errorf("the release entry: %+v", l)
	}
	if got := s.ReleaseSession("", "x", now); got != nil {
		t.Errorf("no session released %v", got)
	}
}

// TestReleaseStale: a machine's wrapper releases what its earlier scheduled
// sessions left, and neither its own run's leases, an attended session's,
// another machine's, nor a cloud session's.
func TestReleaseStale(t *testing.T) {
	var items []*item.Item
	workers := []string{
		"host:qemu-any/macbook.r1",
		"host:macos-vz/macbook.r2",
		"host:qemu-any/macbook.attended-7",
		"host:qemu-any/desktop.r1",
		"host:qemu-any/macbook2.r1",
		"cloud/macbook.r1",
	}
	for i := range workers {
		items = append(items, newItem(string(rune('a'+i)), i))
	}
	s := loaded(t, items...)
	for i, w := range workers {
		if err := s.Claim(s.Items[i], item.Build, w, now); err != nil {
			t.Fatal(err)
		}
	}
	got := s.ReleaseStale("macbook", "macbook.r2", "left by an earlier session", now)
	want := []Released{{"a", item.Build, workers[0]}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReleaseStale = %v, want %v", got, want)
	}
}
