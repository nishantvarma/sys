package outline

import (
	"bytes"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
)

// show is nodes as text, a line each, indented two spaces a level: kind, text
// and line.
func show(ns []*Node, in string) string {
	s := ""
	for _, n := range ns {
		_, line := Address(n.ID)
		s += text(fmt.Sprint(in, n.Kind, " ", n.Text, "   :", line)) +
			show(n.Kids, in+"  ")
	}
	return s
}

// The rules of Text, in the order of its comment, each shown by the least
// of one note, a program and its view. Every node is of kind line, so the
// rows leave the kind out.
func TestText(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		// a line's kids are the lines indented under it
		{text("view", "  draw", "    the tree", "  ask"),
			text("view   :1", "  draw   :2", "    the tree   :3",
				"  ask   :4")},
		// a line hung past a bullet joins the bullet's line
		{text("- a view", "  draws", "  them"),
			text("- a view draws them   :1")},
		// a line hung past a box joins the box's line
		{text("- [ ] a view", "      draws them"),
			text("- [ ] a view draws them   :1")},
		// a line hung past a row's name joins the row
		{text("state    [2]  cut:3", "         mark:x"),
			text("state    [2]  cut:3 mark:x   :1")},
		// a line at another column than the text above does not join
		{text("- a view", "    draws", "  them"),
			text("- a view   :1", "  draws   :2", "  them   :3")},
		// a line hung after a blank one does not join
		{text("- a view", "", "  draws them"),
			text("- a view   :1", "  draws them   :3")},
		// a line hung with a mark of its own does not join
		{text("- a view", "  - draws them"),
			text("- a view   :1", "  - draws them   :2")},
		// a rune counts one column, a tab to the next multiple of 8
		{text("→ the view\tdraw", TAB+TAB+"the tree"),
			text("→ the view      draw the tree   :1")},
		// lines with no mark stay apart
		{text("a view", "draws them"),
			text("a view   :1", "draws them   :2")},
	} {
		got := show(Text(strings.NewReader(c.in), "note"), "")
		got = strings.ReplaceAll(got, "line ", "")
		if got != c.want {
			t.Error(text(c.in, "reads as", got, "want", c.want))
		}
	}
}

// a blank line is kept, as the gap of the line after it
func TestTextGap(t *testing.T) {
	in := text("a view", "draws", "", "them")
	var got []bool
	for _, n := range Text(strings.NewReader(in), "note") {
		got = append(got, n.Gap)
	}
	if want := []bool{false, false, true}; !slices.Equal(got, want) {
		t.Errorf("%q: %v, want %v", in, got, want)
	}
}

// a line is as long as a text may be
func TestTextLong(t *testing.T) {
	in := strings.Repeat("a", Big)
	if got := said(Text(strings.NewReader(in), "note")); got != in+" " {
		t.Errorf("of a line of %d letters: %d", len(in), len(got))
	}
}

// said is the words of items and of what is under them.
func said(items []*Node) string {
	var words []string
	for _, n := range items {
		words = append(words, n.Text, said(n.Kids))
	}
	return strings.Join(words, " ")
}

// The nodes of every text in sys say its words, in order.
func TestTextWords(t *testing.T) {
	// :/ is the top of the repository, from any folder in it
	files, err := exec.Command("git", "ls-files", ":/").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range strings.Fields(string(files)) {
		b, _ := File(p) // empty, if p holds no text
		got := strings.Fields(said(Text(bytes.NewReader(b), p)))
		if !slices.Equal(got, strings.Fields(string(b))) {
			t.Errorf("%s: the nodes say other than the file", p)
		}
	}
}
