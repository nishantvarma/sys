package main

import (
	"slices"
	"testing"

	"sys/lib/look"
	"sys/lib/tree"
)

// The cursor on the w of work is a block, or in insert a beam at the left
// of the run the w starts. Its line looks like the rest: after a blank
// gutter, on the same ground.
func TestCursor(t *testing.T) {
	work := &tree.Node{Text: "work", Runs: []*tree.Node{
		{Text: "w", Cur: true}, {Text: "ork"},
	}}
	for _, c := range []struct {
		mode string
		want []run
	}{
		{"normal", []run{
			{text: " ", fg: look.Fore},
			{text: "w", fg: look.Fore, cur: block},
			{text: "ork", fg: look.Fore},
		}},
		{"insert", []run{
			{text: " ", fg: look.Fore},
			{text: "work", fg: look.Fore, cur: beam},
		}},
	} {
		p := &program{cols: gutter + len(work.Text)}
		p.rows, p.state = []*tree.Node{work}, []string{c.mode}
		if got := p.line(0).runs; !slices.Equal(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.mode, got, c.want)
		}
	}
}

// A text shows as ed shows it on a terminal: a control rune as ?, and scrolled
// to a long line's end, a short one still whole.
func TestShows(t *testing.T) {
	p := &program{cols: gutter + 5, high: 3}
	p.tree = &tree.Node{Text: "arch"}
	p.rows = []*tree.Node{
		{Text: "programs", Runs: []*tree.Node{{Text: "program"},
			{Text: "s", Cur: true}}},
		{Text: "\x1bcat", Runs: []*tree.Node{{Text: "\x1bca"},
			{Text: "t", Cur: true}}},
	}
	for i, want := range []string{" grams", " ?cat"} {
		p.cur = i
		if got := textOf(p.source()[i : i+1]); got != want {
			t.Errorf("on line %d: %q, want %q", i+1, got, want)
		}
	}
}

// ed's status line, as the window draws it, ends in its name, where there is
// room, the cursor's line and column, and how far down the text that line is:
// four lines in all.
func TestFoot(t *testing.T) {
	rows := []*tree.Node{{Text: "work"}, {Text: "programs"},
		{Text: "tree"}, {Text: "messages"}}
	for _, c := range []struct {
		cols, cur int
		want      string
	}{
		{30, 0, " normal  arch   edit  1:1 25%"},
		{30, 3, " normal  arch  edit  4:1 100%"},
		{24, 0, " normal  arch   1:1 25%"},
	} {
		p := &program{cols: c.cols, high: 6}
		p.rows, p.cur = rows, c.cur
		p.tree = &tree.Node{Text: "arch"}
		p.state = []string{"normal"}
		drawn := p.source()
		if got := textOf(drawn[len(drawn)-1:]); got != c.want {
			t.Errorf("line %d: %q, want %q", c.cur+1, got, c.want)
		}
	}
}
