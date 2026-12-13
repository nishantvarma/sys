package watch_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"sys/lib/watch"
)

// A watcher hears a change where it was made or follows, and nowhere else.
func TestHeard(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"cur", "design", "sh", "other"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	err := os.Symlink(filepath.Join(root, "cur"),
		filepath.Join(root, "link"))
	if err != nil {
		t.Fatal(err)
	}
	w, err := watch.New(filepath.Join(root, "cur"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		follow   []string // followed first, if any
		from, to string   // a file moved, or written when from is ""
		heard    bool
	}{
		{nil, "", "other/@3", false},
		{nil, "other/@3", "cur/@3", true},
		{nil, "cur/@3", "other/@3", true},
		{[]string{"design"}, "", "design/mouse", true},
		{[]string{"design", "sh"}, "", "sh/o", true},
		{nil, "", "design/mouse", true},
		{[]string{"sh"}, "", "design/mouse", false},
		{nil, "", "sh/o", true},
		{[]string{"link"}, "", "cur/@3", true},
		{[]string{"sh"}, "", "cur/@3", true},
	} {
		if c.follow != nil {
			var dirs []string
			for _, d := range c.follow {
				dirs = append(dirs, filepath.Join(root, d))
			}
			w.Follow(dirs...)
		}
		// what is still said of the change before goes first
		for quiet := false; !quiet; {
			select {
			case <-w.On:
			case <-time.After(50 * time.Millisecond):
				quiet = true
			}
		}
		to := filepath.Join(root, c.to)
		if c.from == "" {
			err = os.WriteFile(to, nil, 0o644)
		} else {
			err = os.Rename(filepath.Join(root, c.from), to)
		}
		if err != nil {
			t.Fatal(err)
		}
		heard := false
		select {
		case <-w.On:
			heard = true
		case <-time.After(300 * time.Millisecond):
		}
		if heard != c.heard {
			t.Errorf("follow %q, %q to %q: heard %v, want %v",
				c.follow, c.from, c.to, heard, c.heard)
		}
	}
}

// A folder that cannot be watched is an error that names it.
func TestNamed(t *testing.T) {
	cur := filepath.Join(t.TempDir(), "cur")
	_, err := watch.New(cur)
	want := "watch " + cur + ": no such file or directory"
	if fmt.Sprint(err) != want {
		t.Errorf("got %v, want %s", err, want)
	}
}

// Wake makes its folder, and a file written there wakes the program.
func TestWake(t *testing.T) {
	cur := filepath.Join(t.TempDir(), "cur")
	woke := make(chan bool, 1)
	err := watch.Wake(cur, func() {
		select {
		case woke <- true:
		default:
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(filepath.Join(cur, "@3"),
		[]byte("design/mouse:3\n"), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-woke:
	case <-time.After(2 * time.Second):
		t.Error("a write in the folder woke nothing")
	}
}
