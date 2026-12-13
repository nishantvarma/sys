package format_test

import (
	"fmt"
	"strings"

	. "sys/lib/char"
	"sys/lib/outline"
)

// What the tests share.

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, NL) + NL }

// tree is what a reader makes of a text: its parts (show), and last, on a row
// of its own, why it stopped, if it did.
func tree(ps []*outline.Node, err error) string {
	s := show(ps, "")
	if err != nil {
		s += text(err.Error())
	}
	return s
}

// show is parts as text, a row each, two spaces in under the one that holds
// it: its kind, its text, its tags and the line it starts on.
func show(ps []*outline.Node, in string) string {
	s := ""
	for _, p := range ps {
		_, line := outline.Address(p.ID)
		s += text(fmt.Sprint(in, p.Kind, " ", said(p), "   :", line)) +
			show(p.Kids, in+"  ")
	}
	return s
}

// marks are what a run of each kind is shown between.
var marks = map[string][2]string{
	"addr":   {"`", "`"},
	"strong": {"**", "**"},
	"name":   {"*", "*"},
	"mark":   {"‹", "›"},
}

// said is a part's text, its runs in their marks, and its tags.
func said(p *outline.Node) string {
	s := ""
	for _, r := range p.Runs {
		m := marks[r.Kind]
		if r.To != "" && r.To != r.Text {
			m = [2]string{"[", "](" + r.To + ")"}
		}
		s += m[0] + r.Text + m[1]
	}
	if len(p.Runs) == 0 {
		s = p.Text
	}
	if len(p.Tags) > 0 {
		s += fmt.Sprint(" ", p.Tags)
	}
	return s
}
