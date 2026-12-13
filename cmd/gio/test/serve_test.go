package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"sys/lib/state"
)

// A window owns none's state for its life: it removes the unsaved, the
// text and the socket a window before it left, and keeps cur; it listens
// on a socket the user's alone; and a second window, finding none's state
// owned, is refused.
func TestServe(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	kinds := []string{"cur", "unsaved", "text", "socket"}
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
	s := &studio{events: make(chan news, 1)}
	for _, c := range []struct {
		what string
		do   func() error
		want string
	}{
		{"the window", s.own, "cur 644"},
		{"its socket", s.serve, "cur 644, socket 600"},
		{"a second window", (&studio{}).own, "another window runs"},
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
}
