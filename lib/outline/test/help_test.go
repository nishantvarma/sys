package outline

import (
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/tty"
)

// A row for each key with words; a landing moves to it, esc closes.
func TestHelp(t *testing.T) {
	v := &shown{keys: []Key{
		{Node: At("ed — keys", 2)}, // lands on space
		{Name: "t"},                // the view's, not a close
		{Name: tty.KEsc},           // closes, drawing nothing more
	}}
	Help(v, "ed — keys", [][2]string{{"h", "left"}, {tty.KUp, ""},
		{" ", "collapse"}, {tty.KInt, "copy"}})
	want := []string{
		text("> h      left", "  space  collapse", "  C-c    copy"),
		text("  h      left", "> space  collapse", "  C-c    copy"),
		text("  h      left", "> space  collapse", "  C-c    copy"),
	}
	if !slices.Equal(v.draws, want) {
		t.Errorf("drew:\n%s\nwant:\n%s", strings.Join(v.draws, NL),
			strings.Join(want, NL))
	}
}

// Verbs prints a row a verb, in columns, and none for one that says nothing.
func TestVerbs(t *testing.T) {
	var b strings.Builder
	Verbs(&b, [][3]string{{"y", "copy", "copy the row"},
		{tty.KUp, "up", ""}, {" ", "choose", "select"}})
	want := text("y      copy    copy the row", "space  choose  select")
	if b.String() != want {
		t.Errorf("printed:\n%s\nwant:\n%s", b.String(), want)
	}
}
