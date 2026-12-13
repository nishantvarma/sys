package state_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/state"
)

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, NL) + NL }

// A window's state of a kind is a file under the user's state, and the
// window outside tmux listens on one.
func TestPath(t *testing.T) {
	t.Setenv("HOME", "/home/you")
	for _, c := range [][2]string{
		{state.Path("cur", "@3"), "/home/you/.local/state/sys/cur/@3"},
		{state.Socket(), "/home/you/.local/state/sys/socket/none"},
	} {
		if c[0] != c[1] {
			t.Errorf("got %s, want %s", c[0], c[1])
		}
	}
}

// A state file holds what is put in it whole, and reads as its first line.
func TestFiles(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cur, typed := state.Path("cur", "@3"), state.Path("text", "@3")
	const title = "mouse: a click opens what it falls on"
	held := text(title, "  a word, a selection or a row")
	for _, c := range []struct {
		p          string
		do         func() error
		file, read string
	}{
		{cur, nil, "", ""},
		{cur, func() error { return state.Write(cur, "design/mouse") },
			text("design/mouse"), "design/mouse"},
		{typed, func() error { return state.Put(typed, []byte(held)) },
			held, title},
	} {
		if c.do != nil {
			if err := c.do(); err != nil {
				t.Fatal(err)
			}
		}
		b, _ := os.ReadFile(c.p)
		read := state.Read(c.p)
		left, _ := filepath.Glob(filepath.Dir(c.p) + "?*")
		if string(b) != c.file || read != c.read || len(left) > 0 {
			t.Errorf("%s: %q, reads %q, left %q; want %q, %q",
				c.p, b, read, left, c.file, c.read)
		}
	}
}

// A slot's program reads its slot once, and what it starts reads none.
func TestSlot(t *testing.T) {
	t.Setenv("FR", "view")
	got := state.Slot()
	_, left := os.LookupEnv("FR")
	if got != "view" || left {
		t.Errorf("slot %q, FR left %v; want view, not left", got,
			left)
	}
}

// The window is c's to say (`sh/c:/the file that cur is in/`), and Pane asks
// it: none outside tmux, the frame's in tmux when a program is told it, and
// FR_WINDOW stays, for what the program starts to ask its frame by.
func TestPane(t *testing.T) {
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9")
	}
	// tmux, as it answers for pane %1, the active one of window @1
	bin := t.TempDir()
	sh, _ := filepath.Abs("../../../sh")
	os.WriteFile(filepath.Join(bin, "tmux"), []byte(text("#!/bin/sh",
		"case $* in *pane_active*) echo @1 1;; *) echo @1;; esac")),
		0o755)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", sh+":"+bin+":"+os.Getenv("PATH"))
	for _, c := range []struct {
		pane, frame string // TMUX_PANE, FR_WINDOW
		window      string
		eye         bool
	}{
		{"", "", "none", true},
		{"", "none", "none", true}, // sys's window
		{"", "@3", "none", true},
		{"%1", "", "@1", true},
		{"%1", "@1", "@1", true},  // a frame's tab
		{"%1", "@3", "@3", false}, // a frame's tab, out of sight
	} {
		t.Setenv("TMUX_PANE", c.pane)
		t.Setenv("FR_WINDOW", c.frame)
		out, _ := exec.Command("c", "-w").Output()
		said := strings.TrimSpace(string(out))
		w, eye := state.Pane()
		left := os.Getenv("FR_WINDOW")
		want := state.Path("cur", c.window)
		if said != want || w != c.window || eye != c.eye ||
			left != c.frame {
			t.Errorf("%q %q: c -w %s, window %s, eye %v, left %q;"+
				" want %s, %v", c.pane, c.frame, said, w, eye,
				left, want, c.eye)
		}
	}
}
