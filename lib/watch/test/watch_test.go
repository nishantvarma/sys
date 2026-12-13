package watch_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"sys/lib/state"
	"sys/lib/watch"
)

// TestMain runs the tests as from a terminal in no frame, whatever the one
// they are run from.
func TestMain(m *testing.M) {
	os.Unsetenv("FR_WINDOW")
	m.Run()
}

// heard is whether w says anything of a change, once what it still says of
// the one before is gone.
func heard(w *watch.Watcher, change func()) bool {
	for quiet := false; !quiet; {
		select {
		case <-w.On:
		case <-time.After(50 * time.Millisecond):
			quiet = true
		}
	}
	change()
	select {
	case <-w.On:
		return true
	case <-time.After(300 * time.Millisecond):
		return false
	}
}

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
		from := filepath.Join(root, c.from)
		to := filepath.Join(root, c.to)
		got := heard(w, func() {
			if c.from == "" {
				err = os.WriteFile(to, nil, 0o644)
			} else {
				err = os.Rename(from, to)
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		if got != c.heard {
			t.Errorf("follow %q, %q to %q: heard %v, want %v",
				c.follow, c.from, c.to, got, c.heard)
		}
	}
}

// A frame's program hears nothing while its tab is out of sight, and hears
// the tab come into sight.
func TestUnseen(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("FR_WINDOW", "@3")
	state.Write(state.Path("cur", "@3"), "design/fr")
	w, err := watch.New(filepath.Dir(state.Path("cur", "@3")))
	if err != nil {
		t.Fatal(err)
	}
	sid, _ := unix.Getsid(0)
	own := strconv.Itoa(sid) // the tab this test runs in
	other := own + "0"
	for _, c := range []struct {
		unseen     string // the tabs out of sight, then
		kind, line string // what is written
		heard      bool
	}{
		{"", "cur", "design/mouse", true},
		{other, "cur", "design/fr", true},
		{other + " " + own, "cur", "design/mouse", false},
		{other + " " + own, "unseen", other, true},
		{other, "cur", "design/fr", true},
	} {
		state.Write(state.Path("unseen", "@3"), c.unseen)
		got := heard(w, func() {
			state.Write(state.Path(c.kind, "@3"), c.line)
		})
		if got != c.heard {
			t.Errorf("unseen %q, %s to %q: heard %v, want %v",
				c.unseen, c.kind, c.line, got, c.heard)
		}
	}
}

// Whoever writes cur, a write is heard once, so who follows it wakes once.
func TestOnce(t *testing.T) {
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9")
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TMUX_PANE", "")
	cur := state.Path("cur", "none")
	state.Write(cur, "design/fr")
	w, err := watch.New(filepath.Dir(cur))
	if err != nil {
		t.Fatal(err)
	}
	sh, _ := filepath.Abs("../../../sh/c")
	const writes = 10
	for by, write := range map[string]func() error{
		"lib/state": func() error {
			return state.Write(cur, "design/mouse")
		},
		"sh/c": func() error { return exec.Command(sh, "/").Run() },
	} {
		got := 0
		for range writes {
			go write()
			for wait := 5 * time.Second; ; {
				select {
				case <-w.On:
					got, wait = got+1, 30*time.Millisecond
					continue
				case <-time.After(wait):
				}
				break
			}
		}
		if got != writes {
			t.Errorf("%s: %d writes were heard %d times", by,
				writes, got)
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
	err = os.WriteFile(filepath.Join(cur, "@3"), nil, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-woke:
	case <-time.After(2 * time.Second):
		t.Error("a write in the folder woke nothing")
	}
}
