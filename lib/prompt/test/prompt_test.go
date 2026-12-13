package prompt_test

import (
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/prompt"
)

// sums is a python file: a function with a blank line in it, a choice, and
// a call.
const sums = `def add(a, b):
    c = a + b

    return c

if add(1, 2):
    print(3)
else:
    print(0)
add(3, 4)`

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, NL) + NL }

// A block is a line, what is indented under it, and an else.
func TestBlock(t *testing.T) {
	lines := strings.Split(sums, NL)
	for _, c := range []struct{ line, end int }{
		{1, 4}, {2, 2}, {4, 4}, {6, 9}, {7, 7}, {10, 10},
	} {
		if got := prompt.Block(lines, c.line-1) + 1; got != c.end {
			t.Errorf("line %d: ends at %d, want %d", c.line, got,
				c.end)
		}
	}
}

// A blank line ends a block at python's prompt, so there is one after each,
// and none inside. Any other program gets the text as it is.
func TestTyped(t *testing.T) {
	for _, c := range []struct{ name, text, want string }{
		{"a line", text("add(3, 4)"), "add(3, 4)"},
		{"an indented line", text("    print(3)"), "print(3)"},
		{"a function",
			text("def add(a, b):", "    c = a + b", "",
				"    return c"),
			text("def add(a, b):", "    c = a + b",
				"    return c")},
		{"the file", sums, `def add(a, b):
    c = a + b
    return c

if add(1, 2):
    print(3)
else:
    print(0)

add(3, 4)`},
		{"nothing", text(""), ""},
	} {
		if got := prompt.Typed("python3", c.text); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
		if got := prompt.Typed("tee", c.text); got != c.text {
			t.Errorf("%s, to tee: %q, want it as it is", c.name,
				got)
		}
	}
}
