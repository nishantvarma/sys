// Package test runs lay, built from this tree, as a pipe does.
package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	. "sys/lib/char"
)

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, NL) + NL }

// TestLay: a desk goes in, and comes out as it is asked for. What is wrong
// goes to stderr, and then nothing comes out.
func TestLay(t *testing.T) {
	dir := t.TempDir()
	lay, names := filepath.Join(dir, "lay"), filepath.Join(dir, "names")
	os.WriteFile(names, []byte(text("desk", "  +  fr add", "*",
		"  ×  fr close")), 0o644)
	for _, c := range [][]string{
		{"..", "go", "run", "../tangle"},
		{"..", "go", "build", "-o", lay, "main.go"},
	} {
		cmd := exec.Command(c[1], c[2:]...)
		cmd.Dir = c[0]
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", c, err, out)
		}
	}
	desk := text("= _ | _", "a", "b   3,1 20x9", "c")
	was := filepath.Join(dir, "was")
	os.WriteFile(was, []byte(text("a", "b", "  d  cat", "  e  cat")),
		0o644)
	for _, c := range []struct{ asks, in, says string }{
		{"", desk, desk},
		{"_", desk, text("= _", "a", "b", "c")},
		{"40x10", desk, text("= _ | _", "a  2,1 16x7", "b  3,1 20x7",
			"c  21,1 17x7")},
		{"40x10 _ / _", desk, text("= _ / _", "a  2,1 36x3",
			"b  2,5 36x3", "c  -")},
		{"-t 40x10 _ / _", desk, text(
			"2,1 36x3   a                                ×",
			"2,5 36x3   b                                ×",
			"0,9 40x1   a  b  c                              +")},
		{"-e " + was, text("a", "c", "  d  cat"), text("%e")},
		{"", desk + desk, "lay: line 5: a second = _ | _" + NL},
		{"_ | nosuch", desk,
			"lay: line 1: nosuch names nothing" + NL},
		{"", text("= _ | _"), "lay: nothing to lay" + NL},
	} {
		cmd := exec.Command(lay, append([]string{"-n", names},
			strings.SplitN(c.asks, " ", 3)...)...)
		cmd.Stdin = strings.NewReader(c.in)
		out, err := cmd.CombinedOutput()
		if got := string(out); got != c.says ||
			(err != nil) != strings.HasPrefix(c.says, "lay: ") {
			t.Errorf("lay %s: %v\n%s\nwant\n%s", c.asks, err, got,
				c.says)
		}
	}
}
