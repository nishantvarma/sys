package format_test

import (
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/format"
)

// The rules of Parts, in the order of its comment, each shown by the least
// of one note, a program and its view.
func TestParts(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		// the title is the note's first paragraph
		{text("a view", "draws"),
			text("title a view draws   :1")},
		// or its first line, with what is indented under it
		{text("a view", "  draws"),
			text("title a view   :1", "  para draws   :2")},
		// a section is a later line with lines indented under it
		{text("a view", "", "a key", "  draws"),
			text("title a view   :1", "section a key   :3",
				"  para draws   :4")},
		// or a line of #s, up to one of as many or fewer
		{text("# a view", "draws", "## a key", "asks", "# a program"),
			text("section a view   :1", "  para draws   :2",
				"  section a key   :3", "    para asks   :4",
				"section a program   :5")},
		// a para is lines that run on, up to a blank one
		{text("# a view", "draws", "the tree", "", "asks"),
			text("section a view   :1",
				"  para draws the tree   :2",
				"  para asks   :5")},
		// or to an item or a row
		{text("# a view", "draws", "- the tree", "asks",
			"key  a rune"),
			text("section a view   :1", "  para draws   :2",
				"  item the tree   :3", "  para asks   :4",
				"  row key   :5", "    para a rune   :5")},
		// a row is a name, two spaces or more, and what is said of it
		{text("view     draws", "program  answers"),
			text("row view   :1", "  para draws   :1",
				"row program   :2", "  para answers   :2")},
		// a line hung under what is said runs on with it
		{text("view  draws", "      the tree"),
			text("row view   :1", "  para draws the tree   :1")},
		// a tab counts to the next multiple of 8
		{text("view\tdraws", TAB+"the tree"),
			text("row view   :1", "  para draws the tree   :1")},
		// an item is a line with a bullet
		{text("- a view", "* a key", "+ a node"),
			text("item a view   :1", "item a key   :2",
				"item a node   :3")},
		// two spaces after the bullet make it a row's name
		{text("*  the wheel"),
			text("row *   :1", "  para the wheel   :1")},
		// a number marks an item too, and is kept
		{text("1. a view", "2) a key"),
			text("item ‹1. ›a view   :1", "item ‹2) ›a key   :2")},
		// a line hung under an item's text runs on with it
		{text("1. a view", "   draws"),
			text("item ‹1. ›a view draws   :1")},
		// an item holds what is under it, past a blank line too
		{text("- a view", "  - draws", "", "  the tree"),
			text("item a view   :1", "  item draws   :2",
				"  para the tree   :4")},
		// a step is an item with a box, done when an x is in it
		{text("- [ ] a view", "- [x] a key"),
			text("step a view   :1", "step a key [done]   :2")},
		// code is the lines between two fences, as written
		{text("```", "# a view", "  draws", "```", "a key"),
			text("code # a view", "  draws   :1",
				"para a key   :5")},
		// only a fence of its kind closes it
		{text("~~~", "```", "~~~"),
			text("code ```   :1")},
		// a flowchart is drawn, and as written where a line is none
		{text("```mermaid", "flowchart LR", "  a --> b", "```"),
			text("code ╭───╮   ╭───╮", "│ a ├──▶│ b │",
				"╰───╯   ╰───╯   :1")},
		{text("```mermaid", "pie", "```"), text("code pie   :1")},
		// a # in it heads nothing
		{text("# a view", "~~~", "# a key", "~~~", "draws"),
			text("section a view   :1", "  code # a key   :2",
				"  para draws   :5")},
		// a table is lines that start with |, dashes under its head
		{text("| key | verb |", "|-----|------|", "| o   |      |",
			"a view"),
			text("table    :1",
				"  line    :1", "    cell key   :1",
				"    cell verb   :1",
				"  line    :3", "    cell o   :3",
				"    cell    :3",
				"para a view   :4")},
		// a \| is a letter of its cell, and the last | may be left out
		{text(`| o \| e`, "|---"),
			text("table    :1", "  line    :1",
				"    cell o | e   :1")},
		// backticks hold an address, a pair of ** what is stressed
		{text("- key `o` **opens**"),
			text("item key `o` **opens**   :1")},
		// a link and a url are addresses, but not the stop after one
		{text("- [o](sh/o), https://gioui.org."),
			text("item [o](sh/o), `https://gioui.org`.   :1")},
		// front matter's keys are rows, a line under one more of it
		{text("---", "name: view", "says: it draws", "  the tree",
			"---", "# a view"),
			text("row name   :2", "  para view   :2",
				"row says   :3",
				"  para it draws the tree   :3",
				"section a view   :6")},
		// a paragraph's later line holds nothing: a block is its own
		{text("# a view", "draws", "the tree", "  key  a rune",
			"asks"),
			text("section a view   :1",
				"  para draws the tree   :2",
				"  row key   :4", "    para a rune   :4",
				"  para asks   :5")},
		// nor does any line but an item's hold one past a blank line
		{text("a view", "", "  key  a rune"),
			text("title a view   :1", "row key   :3",
				"  para a rune   :3")},
	} {
		got := tree(format.Parts(strings.NewReader(c.in), "note"))
		if got != c.want {
			t.Error(text(c.in, "reads as", got, "want", c.want))
		}
	}
}

// A note has a name with no dot and is no script, or is markdown.
func TestNoted(t *testing.T) {
	for _, c := range []struct {
		name, text string
		note       bool
	}{
		{"design/view", "view: a program and its view", true},
		{"README", "", true},
		{"README.md", "# sys", true},
		{"sh/o", "#!/usr/bin/env rc", false},
		{"outline/note.go", "package outline", false},
		{"lib/format/3-python/03-script.py", "", false},
		{".gitignore", "bin", false},
	} {
		if got := format.Noted(c.name, []byte(c.text)); got != c.note {
			t.Errorf("%s: a note %v, want %v", c.name, got, c.note)
		}
	}
}
