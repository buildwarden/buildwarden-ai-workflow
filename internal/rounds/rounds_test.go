package rounds

import (
	"strings"
	"testing"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

// it builds an item with one mark for each "step result" pair and n
// questions.
func it(name string, questions int, marks ...string) *item.Item {
	i := &item.Item{Name: name, Kind: "fix"}
	for _, m := range marks {
		step, result, _ := strings.Cut(m, " ")
		i.Marks = append(i.Marks, item.Mark{Step: step, Result: result})
	}
	for range questions {
		i.Ask(item.Question{Text: "?", Blocks: item.Build})
	}
	return i
}

// TestReport: one line per item, open and done, the most repeated first,
// under a header and above the done items' totals; -top cuts the lines and
// not the totals.
func TestReport(t *testing.T) {
	open := []*item.Item{
		it("calm", 0, "build pass"),
		it("asked", 2, "build pass", "review pass"),
	}
	done := []*item.Item{
		it("smooth", 0, "build pass", "review pass", "merge pass"),
		it("rough", 1, "build pass", "review fail", "build pass", "review pass",
			"merge pass"),
	}
	want := "item\tkind\tstate\tmarks\trepeats\tfails\tquestions\n" +
		"rough\tfix\tdone\t5\t2\t1\t1\n" +
		"asked\tfix\topen\t2\t0\t0\t2\n" +
		"smooth\tfix\tdone\t3\t0\t0\t0\n" +
		"calm\tfix\topen\t1\t0\t0\t0\n" +
		"rounds: 2 done items, 8 marks (4.0 per item), 2 repeats, 1 fails, 1 questions\n"
	if got := Report(open, done, 0); got != want {
		t.Errorf("Report:\n%s\nwant:\n%s", got, want)
	}
	top := Report(open, done, 1)
	if strings.Count(top, "\n") != 3 || !strings.Contains(top, "rough\t") ||
		!strings.Contains(top, "2 done items, 8 marks") {
		t.Errorf("Report with -top 1:\n%s", top)
	}
	if got := Line(nil); got != "rounds: 0 done items, 0 marks (0.0 per item), "+
		"0 repeats, 0 fails, 0 questions" {
		t.Errorf("Line of nothing: %s", got)
	}
}
