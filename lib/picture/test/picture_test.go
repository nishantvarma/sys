package picture_test

import (
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/picture"
)

// lines are rows as a text holds them.
func lines(rows ...string) string { return strings.Join(rows, NL) }

// A chart runs down or to the right, a box a rank past those it is reached
// from; an arrow has its word in its line, and one that comes back goes up
// beside the rest; a line with no head has none; and what says only how a
// chart looks is left out.
func TestDraw(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{lines(
			"flowchart TD",
			"  read --> check",
			"  check -->|no| fix",
			"  check -->|yes| done",
			"  fix --> read"), lines(
			"      ╭───────╮",
			"      │ read  │",
			"      ╰──┬────╯",
			"         │  ▲",
			"       ╭─╯  ╰──╮",
			"       ▼       │",
			"   ╭───────╮   │",
			"   │ check │   │",
			"   ╰──┬──┬─╯   │",
			"  ╭───╯  ╰╮    ╰╮",
			"  │       │     │",
			" no      yes    │",
			"  │       │     │",
			"  ╰─╮ ╭───┼─────╯",
			"    │ │   ╰─────╮",
			"    ▼ │         ▼",
			"  ╭───┴─╮   ╭───────╮",
			"  │ fix │   │ done  │",
			"  ╰─────╯   ╰───────╯")},
		{lines(
			"graph LR",
			"  %% this, and who follows it",
			"  you -- point --> cur",
			"  cur --> ed[ed, where<br/>you type]; ",
			"  cur --- fm(fm)",
			"  style cur fill:red"), lines(
			"                               ╭───────────╮",
			"                               │ ed, where │",
			"                    ╭─────╮ ╭─▶│ you type  │",
			"╭─────╮             │     ├─╯  ╰───────────╯",
			"│ you ├─── point ──▶│ cur │",
			"╰─────╯             │     ├─╮     ╭────╮",
			"                    ╰─────╯ ╰─────┤ fm │",
			"                                  ╰────╯")},
		{lines("flowchart TD", "  a --> b --> c", "  a --> c"), lines(
			"   ╭───╮",
			"   │ a │",
			"   ╰┬─┬╯",
			"  ╭─╯ ╰─╮",
			"  ▼     │",
			"╭───╮   │",
			"│ b │   │",
			"╰─┬─╯   │",
			"  ╰──╮ ╭╯",
			"     ▼ ▼",
			"    ╭───╮",
			"    │ c │",
			"    ╰───╯")},
	} {
		got, err := picture.Draw(c.src)
		if err != nil || got != c.want {
			t.Errorf("%s: %v\n%s\nwant\n%s", c.src, err, got,
				c.want)
		}
	}
}

// A text with a line that is none of a chart's is no chart, and why names
// the line, for half a chart would say something else.
func TestNone(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"", "no chart"},
		{"flowchart TD", "no chart"},
		{"read --> check", "no line of a flowchart: read --> check"},
		{lines("sequenceDiagram", "  fm->>ed: open"),
			"no line of a flowchart: sequenceDiagram"},
		{lines("flowchart TD", "  read ==> check"),
			"no line of a flowchart: read ==> check"},
		{lines("flowchart TD", "  read[a file"),
			"no line of a flowchart: read[a file"},
		{lines("flowchart TD", "  read --> read"),
			"no line of a flowchart: read --> read"},
	} {
		got, err := picture.Draw(c.src)
		if got != "" || err == nil || err.Error() != c.want {
			t.Errorf("%q: %q %v, want %q", c.src, got, err, c.want)
		}
	}
}
