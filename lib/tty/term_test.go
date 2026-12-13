package tty

import (
	"bufio"
	"strings"
	"testing"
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
			tm.Forget()
		}
		out.Reset()
		tm.Frame(c.rows, Cnorm)
		if got := out.String(); got != Civis+c.want+Cnorm {
			t.Errorf("%q, forget %v: wrote %q, want %q", c.rows,
				c.forget, got, Civis+c.want+Cnorm)
		}
	}
}
