package tty

import (
	"bufio"
	"strings"
	"testing"

	"golang.org/x/term"
)

// A frame writes the rows that differ from the last, all once forgotten.
func TestFrame(t *testing.T) {
	var out strings.Builder
	tm := &Term{out: bufio.NewWriter(&out)}
	row := func(n int, s string) string { return Goto(n, 1) + ClrEol + s }
	m := []string{"> m", "  o", "  outline"}
	o := []string{"  m", "> o", "  outline"}
	for _, c := range []struct {
		forget bool
		rows   []string
		want   string
	}{
		// the first frame writes every row
		{false, m, row(1, m[0]) + row(2, m[1]) + row(3, m[2])},
		// the same frame writes none
		{false, m, ""},
		// then only the rows that changed
		{false, o, row(1, o[0]) + row(2, o[1])},
		// and every row once forgotten
		{true, o, row(1, o[0]) + row(2, o[1]) + row(3, o[2])},
	} {
		if c.forget {
			tm.forget()
		}
		out.Reset()
		tm.Frame(c.rows, Cnorm)
		if got := out.String(); got != Civis+c.want+Cnorm {
			t.Errorf("%q, forget %v: wrote %q, want %q", c.rows,
				c.forget, got, Civis+c.want+Cnorm)
		}
	}
}

// A program has the screen, and what it asked for, from Open to Close, and a
// child it runs between the two has the screen blank and none of that.
func TestOpen(t *testing.T) {
	var out strings.Builder
	tm := &Term{fd: -1, state: &term.State{}, out: bufio.NewWriter(&out),
		modes: []Mode{Mouse, Paste}}
	taken := AltOn + Civis + Clear + Mouse.on + Paste.on
	given := Mouse.off + Paste.off + Cnorm
	for _, c := range []struct {
		step string
		do   func()
		want string
	}{
		{"open", tm.take, taken},
		{"suspend", tm.Suspend, given + Clear},
		{"resume", tm.Resume, taken},
		{"close", tm.Close, given + AltOff},
	} {
		out.Reset()
		c.do()
		if got := out.String(); got != c.want {
			t.Errorf("%s: wrote %q, want %q", c.step, got, c.want)
		}
	}
}
