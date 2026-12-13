package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/io/key"

	"sys/lib/state"
)

// A window owns none's state for its life: it removes the unsaved, the unseen,
// the text, the socket, these and prev that a window before it left, handing
// the text to take, which puts it in gone, and keeps cur; it listens on a
// socket the user's alone; and a second window, finding none's state owned, is
// refused.
func TestServe(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	asked, said := said(t)
	stand(t, map[string]string{"take": teller(asked)})
	kinds := []string{"cur", "unsaved", "unseen", "text", "socket",
		"these", "prev"}
	for _, k := range kinds {
		state.Write(state.Path(k, "none"), "design/mouse")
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

// Each reply from a program wakes the window, which draws only when woken.
func TestWake(t *testing.T) {
	stand(t, nil)
	h := framed(t, folder(t))
	woken := make(chan struct{}, 1)
	h.v.listen(func() {
		select {
		case woken <- struct{}{}:
		default:
		}
	})
	idle := func() { // a frame a wake, till none comes for a while
		for {
			select {
			case <-woken:
				h.draw()
			case <-time.After(500 * time.Millisecond):
				return
			}
		}
	}
	h.draw()
	h.draw()
	idle()
	for _, c := range []struct{ key, want string }{
		{"j", "arch.txt arch.txt"},
		{"j", "messages messages"},
		{"k", "arch.txt arch.txt"},
	} {
		h.r.Queue(key.EditEvent{Text: c.key})
		h.draw() // the key's own
		idle()
		if got := h.follows(); got != c.want {
			t.Errorf("%s: %q, want %q", c.key, got, c.want)
		}
	}
}
