package state_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
		{state.Path("cur", "@3"),
			"/home/you/.local/state/sys/cur/@3"},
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

// The files that eds hold unsaved in a window are those whose texts are there,
// each called by its path. A mark of old, a file with the path and another
// with the text, is made such a text, and is not lost.
func TestUnsaved(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	keys, mouse := "/home/you/doc/keys", "/home/you/doc/mouse"
	state.Write(state.Path("unsaved", "@3"), mouse)
	state.Write(state.Path("text", "@3"), "a click opens")
	if got := state.Unsaved("@3"); !slices.Equal(got, []string{mouse}) {
		t.Errorf("of old: %q", got)
	}
	state.Write(state.Text("@3", keys), "a rune")
	for _, c := range []struct {
		window, want string
	}{
		{"@3", "a rune, a click opens"},
		{"@4", ""},
	} {
		var texts []string
		for _, f := range state.Unsaved(c.window) {
			texts = append(texts, state.Read(state.Text(c.window,
				f)))
		}
		if got := strings.Join(texts, ", "); got != c.want {
			t.Errorf("%s: %q, want %q", c.window, got, c.want)
		}
	}
	if _, err := os.Stat(state.Path("text", "@3")); err == nil {
		t.Error("the text of old is still there")
	}
}

// A program of a desk reads its name once, and what it starts reads none, but
// for a run of fr from that name.
func TestName(t *testing.T) {
	t.Setenv("FR", "view/edit")
	got := state.Name()
	_, left := os.LookupEnv("FR")
	told := slices.Contains(state.Fr(got, "go", "fm").Env, "FR=view/edit")
	if got != "view/edit" || left || !told {
		t.Errorf("name %q, FR left %v, fr told %v; want view/edit,"+
			" false, true", got, left, told)
	}
}

// A program on the window's desk is told of no desk, tmux or terminal that the
// window was started in.
func TestOutside(t *testing.T) {
	for _, name := range []string{"TMUX", "TMUX_PANE", "FR", "FR_WINDOW",
		"WINDOWID"} {
		t.Setenv(name, "@3")
	}
	told := slices.DeleteFunc(state.Outside(), func(v string) bool {
		return !strings.HasSuffix(v, "=@3") && v != "FR_WINDOW=none"
	})
	if want := []string{"FR_WINDOW=none"}; !slices.Equal(told, want) {
		t.Errorf("told %q, want %q", told, want)
	}
}

// The window is c's to say (`sh/c:/the file that cur is in/`), and Pane asks
// it: none outside tmux, the desk's in tmux when a program is told it, and
// FR_WINDOW stays, for what the program starts to ask its desk by.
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
		pane, desk string // TMUX_PANE, FR_WINDOW
		window     string
		eye        bool
	}{
		{"", "", "none", true},
		{"", "none", "none", true}, // sys's window
		{"", "@3", "none", true},
		{"%1", "", "@1", true},
		{"%1", "@1", "@1", true},  // a program on a desk
		{"%1", "@3", "@3", false}, // and one out of sight
	} {
		t.Setenv("TMUX_PANE", c.pane)
		t.Setenv("FR_WINDOW", c.desk)
		out, _ := exec.Command("c", "-w").Output()
		said := strings.TrimSpace(string(out))
		w, eye := state.Pane()
		left := os.Getenv("FR_WINDOW")
		want := state.Path("cur", c.window)
		if said != want || w != c.window || eye != c.eye ||
			left != c.desk {
			t.Errorf("%q %q: c -w %s, window %s, eye %v, left %q;"+
				" want %s, %v", c.pane, c.desk, said, w, eye,
				left, want, c.eye)
		}
	}
}
