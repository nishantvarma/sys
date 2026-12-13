package test

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestWindow: studio -w raises a window that answers and hands it the
// word; with none, cur says the word and a window starts on its folder,
// light with -l, the frame's slots on its input. Each program is told the
// window's frame, none, and no tmux pane, which each fake writes down.
func TestWindow(t *testing.T) {
	out, err := exec.Command(studio, "slots").Output()
	if err != nil {
		t.Fatal(err)
	}
	slots := string(out)
	for _, c := range []struct {
		answers bool
		args    []string
		want    string
	}{
		{true, []string{"a/x.go:42"},
			"wmctrl -a studio (gio) none\np a/x.go:42 none\n"},
		{true, nil, "wmctrl -a studio (gio) none\np . none\n"},
		{false, []string{"a/x.go:42"}, "c a/x.go:42 none\n" +
			"window -studio a none\n" + slots},
		{false, []string{"a"}, "c a none\n" +
			"window -studio a none\n" + slots},
		{false, nil, "c . none\n" +
			"window -studio . none\n" + slots},
		{false, []string{"-l", "a"}, "c a none\n" +
			"window -studio a none light\n" + slots},
	} {
		home, bin, dir := t.TempDir(), t.TempDir(), t.TempDir()
		said := stubs(t, bin, "wmctrl", "p", "c", "window")
		plant(t, dir, map[string]string{"a/x.go": "package a\n"})
		if c.answers {
			at := filepath.Join(home, ".local/state/sys/socket",
				"none")
			os.MkdirAll(filepath.Dir(at), 0o700)
			l, err := net.Listen("unix", at)
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
		}
		cmd := exec.Command(studio,
			append([]string{"-w"}, c.args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "HOME="+home, "TMUX=x",
			"TMUX_PANE=%9", "STUDIO_WINDOW=", "PATH="+bin+":"+
				os.Getenv("PATH"))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", c.args, err, out)
		}
		got := ""
		settle(func() bool {
			b, _ := os.ReadFile(said)
			got = string(b)
			return got == c.want
		})
		if got != c.want {
			t.Errorf("%v, answers %v:\ngot\n%swant\n%s", c.args,
				c.answers, got, c.want)
		}
	}
}
