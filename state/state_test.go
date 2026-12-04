package state

import (
	"os"
	"path/filepath"
	"testing"
)

// A window's state of a kind is a file under the user's config.
func TestPath(t *testing.T) {
	t.Setenv("HOME", "/home/you")
	want := "/home/you/.config/sys/cur/@3"
	if got := Path("cur", "@3"); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// A state file holds what is put in it whole, and reads as its first line.
func TestFiles(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cur, text, ask := Path("cur", "@3"), Path("text", "@3"),
		Path("ask", "@3")
	title := "sys: one tree, one pronoun, and messages"
	held := title + "\n  One tree holds all you work on, from the root" +
		" down to a note's parts,\n"
	tab := `{"verb":"tab","slot":"view","words":["outline"]}`
	panel := `{"verb":"panel","slot":"."}`
	for _, c := range []struct {
		p          string
		do         func() error
		file, read string
	}{
		{cur, nil, "", ""},
		{cur, func() error { return Write(cur, "design/arch") },
			"design/arch\n", "design/arch"},
		{text, func() error { return Put(text, []byte(held)) },
			held, title},
		{ask, func() error { return Add(ask, tab) }, tab + "\n", tab},
		{ask, func() error { return Add(ask, panel) },
			tab + "\n" + panel + "\n", tab},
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

// Outside tmux the window is none, the eye here, and STUDIO_WINDOW gone.
func TestPane(t *testing.T) {
	t.Setenv("TMUX_PANE", "")
	t.Setenv("STUDIO_WINDOW", "@3")
	w, eye := Pane()
	_, left := os.LookupEnv("STUDIO_WINDOW")
	if w != "none" || !eye || left {
		t.Errorf("window %s, eye %v, STUDIO_WINDOW left %v; want"+
			" none, true, not left", w, eye, left)
	}
}
