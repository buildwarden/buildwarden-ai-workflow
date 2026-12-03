// Package rounds reports how much of the loop's work was repeated: for each
// item its marks, the marks that repeat a step, its fail marks and its
// questions. It reads item files and changes nothing. wf rounds prints it.
package rounds

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/buildwarden/buildwarden-ai-workflow/internal/item"
)

// Row is one item's counts.
type Row struct {
	item.Rounds
	Questions int
	Done      bool
}

// Of returns a row for each item, open and done, the most repeated first:
// by repeats, then fails, then questions, then marks, then name.
func Of(open, done []*item.Item) []Row {
	rows := make([]Row, 0, len(open)+len(done))
	for _, it := range open {
		rows = append(rows, Row{Rounds: it.Rounds(), Questions: len(it.Questions)})
	}
	for _, it := range done {
		rows = append(rows, Row{Rounds: it.Rounds(), Questions: len(it.Questions),
			Done: true})
	}
	slices.SortFunc(rows, func(a, b Row) int {
		return cmp.Or(
			cmp.Compare(b.Repeats, a.Repeats),
			cmp.Compare(b.Fails, a.Fails),
			cmp.Compare(b.Questions, a.Questions),
			cmp.Compare(b.Marks, a.Marks),
			cmp.Compare(a.Item, b.Item))
	})
	return rows
}

// Line is the totals across the done items on one line.
func Line(rows []Row) string {
	var t Row
	n := 0
	for _, r := range rows {
		if !r.Done {
			continue
		}
		n++
		t.Marks += r.Marks
		t.Repeats += r.Repeats
		t.Fails += r.Fails
		t.Questions += r.Questions
	}
	per := 0.0
	if n > 0 {
		per = float64(t.Marks) / float64(n)
	}
	return fmt.Sprintf("rounds: %d done items, %d marks (%.1f per item), %d repeats, "+
		"%d fails, %d questions", n, t.Marks, per, t.Repeats, t.Fails, t.Questions)
}

// Report is one tab-separated line per item, the top most repeated ones or
// all of them when top is 0, under a header and above Line.
func Report(open, done []*item.Item, top int) string {
	rows := Of(open, done)
	shown := rows
	if top > 0 && top < len(rows) {
		shown = rows[:top]
	}
	var b strings.Builder
	b.WriteString("item\tkind\tstate\tmarks\trepeats\tfails\tquestions\n")
	for _, r := range shown {
		state := "open"
		if r.Done {
			state = "done"
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%d\t%d\t%d\t%d\n", r.Item, r.Kind, state, r.Marks,
			r.Repeats, r.Fails, r.Questions)
	}
	b.WriteString(Line(rows) + "\n")
	return b.String()
}
