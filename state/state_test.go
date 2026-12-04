package state

import (
	"os"
	"path/filepath"
	"testing"
)

// A window's state of a kind is a file under the user's state, and the
// window outside tmux listens on one.
func TestPath(t *testing.T) {
	t.Setenv("HOME", "/home/you")
	for _, c := range [][2]string{
		{Path("cur", "@3"), "/home/you/.local/state/sys/cur/@3"},
		{Socket(), "/home/you/.local/state/sys/socket/none"},
	} {
		if c[0] != c[1] {
			t.Errorf("got %s, want %s", c[0], c[1])
		}
	}
}

// A state file holds what is put in it whole, and reads as its first line.
func TestFiles(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cur, text := Path("cur", "@3"), Path("text", "@3")
	title := "sys: one tree, one pronoun, and messages"
	held := title + "\n  One tree holds all you work on, from the root" +
		" down to a note's parts,\n"
	for _, c := range []struct {
		p          string
		do         func() error
		file, read string
	}{
		{cur, nil, "", ""},
		{cur, func() error { return Write(cur, "design/mouse") },
			"design/mouse\n", "design/mouse"},
		{text, func() error { return Put(text, []byte(held)) },
			held, title},
	} {
		if c.do != nil {
			if err := c.do(); err != nil {
				t.Fatal(err)
			}
		}
		b, _ := os.ReadFile(c.p)
		read := Read(c.p)
		left, _ := filepath.Glob(c.p + ".*")
		if string(b) != c.file || read != c.read || len(left) > 0 {
			t.Errorf("%s: %q, reads %q, left %q; want %q, %q",
				c.p, b, read, left, c.file, c.read)
		}
	}
}

// A slot's program reads its slot once, and what it starts reads none.
func TestSlot(t *testing.T) {
	t.Setenv("STUDIO", "view")
	got := Slot()
	_, left := os.LookupEnv("STUDIO")
	if got != "view" || left {
		t.Errorf("slot %q, STUDIO left %v; want view, not left", got,
			left)
	}
}

// Outside tmux the window is none and the eye here, and STUDIO_WINDOW
// stays, for what the program starts to ask its frame by.
func TestPane(t *testing.T) {
	t.Setenv("TMUX_PANE", "")
	t.Setenv("STUDIO_WINDOW", "@3")
	w, eye := Pane()
	if left := os.Getenv("STUDIO_WINDOW"); w != "none" || !eye ||
		left != "@3" {
		t.Errorf("window %s, eye %v, STUDIO_WINDOW %q; want none,"+
			" true, @3", w, eye, left)
	}
}
