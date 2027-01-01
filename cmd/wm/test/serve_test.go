package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sys/lib/state"
	"sys/lib/win"
)

// A window owns none's state for its life: it removes the unseen, the socket,
// these, prev and the folder said that a window before it left, hands the
// texts that eds held unsaved in it to take, which puts them in gone, and
// keeps cur; it listens on a socket the user's alone; and a second window,
// finding none's state owned, is refused. Started in tmux, it is none all the
// same, and so is the gone that take asks for.
func TestServe(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TMUX", "in tmux: ")
	asked, said := said(t)
	stand(t, map[string]string{
		"take": `echo "$TMUX$*" >>` + asked + `; mv "$@" ~`})
	kinds := []string{"cur", "unseen", "socket", "these", "prev"}
	for _, k := range kinds {
		state.Write(state.Path(k, "none"), "design/mouse")
	}
	state.Write(filepath.Join(state.Path("said", "none"), "%2"), "$")
	kinds = append(kinds, "said")
	held := []string{"/design/keys", "/design/mouse"}
	for _, f := range held {
		state.Write(state.Text("none", f), "typed")
	}
	// left is none's files and their modes
	left := func() string {
		var got []string
		for _, k := range kinds {
			fi, err := os.Stat(state.Path(k, "none"))
			if err == nil {
				got = append(got, fmt.Sprintf("%s %o", k,
					fi.Mode().Perm()))
			}
		}
		for _, f := range state.Unsaved("none") {
			got = append(got, f+" unsaved")
		}
		return strings.Join(got, ", ")
	}
	s := &host{events: make(chan news, 1)}
	for _, c := range []struct {
		what string
		do   func() error
		want string
	}{
		{"the window", s.own, "cur 644"},
		{"its socket", s.serve, "cur 644, socket 600"},
		{"a second window", (&host{}).own, "another window runs"},
	} {
		err := c.do()
		got := left()
		if err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("%s: %s, want %s", c.what, got, c.want)
		}
	}
	want := state.Text("none", held[0]) + " " + state.Text("none", held[1])
	if got := said(); got != want {
		t.Errorf("take got %q, want %q", got, want)
	}
}

// The window reads the desk itself, with no fr on the path: a terminal of
// yours runs there, its words quoted as sh has them. A text that is written
// while it is open is shown as it is then, a program that cannot start saying
// why; and one that cannot be read leaves all as it was, which is nothing as
// the window begins.
func TestDeskIn(t *testing.T) {
	stand(t, nil)
	t.Setenv("PATH", "/usr/bin:/bin") // no sys's bin, so no fr
	shell := text("shell", `  1  $SHELL -c echo\ \"it\'s\"\;\ cat`)
	wrong := text("= shell | page", "shell", "  1  $SHELL")
	h := opened(t, t.TempDir(), wrong)
	at := func() string {
		if h.s.wrong != nil {
			return h.seen() + ", " + h.s.wrong.Error()
		}
		return h.seen()
	}
	h.walk([]step{
		{"a shape of a name that is none", nil, at,
			", line 1: page names nothing"},
		{"a terminal", h.writes(shell), at, ">1"},
		{"what it says", nil, func() string {
			return h.on("1").read()
		}, "it's"},
		{"its group away, and another", h.writes(strings.Replace(shell,
			"shell", "shell  -", 1) + text("log  cat")), at,
			">log"},
		{"which rc would run", nil, func() string {
			return h.on("log").read()
		}, "cat: 1: rc: not found"},
		{"what is wrong again", h.writes(wrong), at,
			">log, line 1: page names nothing"},
		{"the first again", h.writes(shell), at, ">1"},
		{"another, with nothing on the path", func() {
			os.Setenv("PATH", "/")
			h.writes(text("page  $SHELL"))()
		}, at, ">page"},
		{"which sh would run", nil, func() string {
			return h.on("page").read()
		}, `exec: "sh": executable file not found in $PATH`},
	})
}

// A key has the window drawn, and so do what a program makes of it, however
// late, and another text of the desk. At rest it draws nothing, but for a
// cursor that blinks. Closed, it ends.
func TestWake(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), work)
	h.w.drawn = make(chan bool)
	ended := make(chan bool)
	go func() {
		h.v.run()
		close(ended)
	}()
	pictures := func(d time.Duration) (n int) { // it draws in that time
		for end := time.After(d); ; n++ {
			select {
			case <-h.w.drawn:
			case <-end:
				return n
			}
		}
	}
	rest := func() {
		for pictures(500*time.Millisecond) > 0 {
		}
	}
	h.came(win.Event{Size: &h.size})
	rest()
	for _, c := range []struct{ key, want string }{
		{"j", "arch.txt arch.txt"},
		{"j", "messages messages"},
		{"k", "arch.txt arch.txt"},
	} {
		h.came(letters(c.key))
		rest()
		if got := h.follows(); got != c.want {
			t.Errorf("%s: %q, want %q", c.key, got, c.want)
		}
	}
	h.came(letters("`"), letters("o"), letters("`"), letters("o"))
	pictures(300 * time.Millisecond) // the eye's way to the shell
	if n := pictures(1200 * time.Millisecond); n < 2 {
		t.Errorf("a cursor's blinks in 1.2s: %d, want 2", n)
	}
	h.came(letters("clear; sleep .3; echo late"), press("ENTER"))
	pictures(time.Second)
	got := h.on("shell").read()
	if want := lines("late", "$"); got != want {
		t.Errorf("a late answer: %q, want %q", got, want)
	}
	state.Put(state.Path("desk", "none"), []byte(away))
	rest()
	if got := h.seen(); got != viewAlone {
		t.Errorf("the shell away: %s, want %s", got, viewAlone)
	}
	close(h.w.events)
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Error("closed, it goes on")
	}
}
