package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"sys/lib/state"
	"sys/lib/win"
)

// A window owns none's state for its life: it removes the unsaved, the unseen,
// the text, the socket, these, prev and the folder said that a window before
// it left, handing the text to take, which puts it in gone, and keeps cur; it
// listens on a socket the user's alone; and a second window, finding none's
// state owned, is refused.
func TestServe(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	asked, said := said(t)
	stand(t, map[string]string{"take": teller(asked)})
	kinds := []string{"cur", "unsaved", "unseen", "text", "socket",
		"these", "prev"}
	for _, k := range kinds {
		state.Write(state.Path(k, "none"), "design/mouse")
	}
	state.Write(filepath.Join(state.Path("said", "none"), "%2"), "$")
	kinds = append(kinds, "said")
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
		return strings.Join(got, ", ")
	}
	s := &fr{events: make(chan news, 1)}
	for _, c := range []struct {
		what string
		do   func() error
		want string
	}{
		{"the window", s.own, "cur 644"},
		{"its socket", s.serve, "cur 644, socket 600"},
		{"a second window", (&fr{}).own, "another window runs"},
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
	if got, want := said(), state.Path("text", "none"); got != want {
		t.Errorf("take got %q, want %q", got, want)
	}
}

// The window lays out the frame on its input, with no fr to read it
// from: a frame of one shell is a terminal of the window's own.
func TestFrameIn(t *testing.T) {
	stand(t, nil)
	t.Setenv("PATH", "/usr/bin:/bin") // no sys's bin, so no fr
	frame := `[{"name":"shell","weight":100,"panel":true}]`
	s, err := start(t.TempDir(), strings.NewReader(frame))
	if err != nil {
		t.Fatal(err)
	}
	hosted(t, "", s, page)
	var got []string
	for _, p := range s.order {
		got = append(got, fmt.Sprintf("%s terminal %t", p.name,
			p.term != nil))
	}
	if want := []string{"shell terminal true"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A key has the window drawn, and so does what a program makes of it, however
// late. At rest it draws nothing, but for a cursor that blinks. Closed, it
// ends.
func TestWake(t *testing.T) {
	stand(t, nil)
	h := framed(t, folder(t))
	h.w.drawn = make(chan bool)
	ended := make(chan bool)
	go func() {
		h.v.run()
		close(ended)
	}()
	frames := func(d time.Duration) (n int) { // it draws in that time
		for end := time.After(d); ; n++ {
			select {
			case <-h.w.drawn:
			case <-end:
				return n
			}
		}
	}
	rest := func() {
		for frames(500*time.Millisecond) > 0 {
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
	frames(300 * time.Millisecond) // the eye's way to the shell
	if n := frames(1200 * time.Millisecond); n < 2 {
		t.Errorf("a cursor's blinks in 1.2s: %d, want 2", n)
	}
	h.came(letters("clear; sleep .3; echo late"), press("ENTER"))
	frames(time.Second)
	got := textOf(screen(h.pane("shell").term))
	if want := lines("late", "$"); got != want {
		t.Errorf("a late answer: %q, want %q", got, want)
	}
	close(h.w.events)
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Error("closed, it goes on")
	}
}
