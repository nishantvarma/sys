package test

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestWindow: an agent in a tmux pane names a/x.go:42 and studio -w
// opens it in gio's window. A window that answers is raised and handed
// the word, as a right click hands one (p); with none, cur says it and a
// window starts on its folder, light with -l. Either way the frame told
// is the window's, none, and no tmux pane: each fake writes down its
// words and that, and the palette it is told, if any.
func TestWindow(t *testing.T) {
	for _, c := range []struct {
		answers bool
		args    []string
		want    string
	}{
		{true, []string{"a/x.go:42"},
			"wmctrl -a studio (gio) none\np a/x.go:42 none\n"},
		{true, nil, "wmctrl -a studio (gio) none\np . none\n"},
		{false, []string{"a/x.go:42"},
			"c -v o a/x.go:42 none\nwindow -studio a none\n"},
		{false, []string{"a"},
			"c -v o a none\nwindow -studio a none\n"},
		{false, nil, "c -v o . none\nwindow -studio . none\n"},
		{false, []string{"-l", "a"},
			"c -v o a none\nwindow -studio a none light\n"},
	} {
		home, bin, dir := t.TempDir(), t.TempDir(), t.TempDir()
		said := filepath.Join(home, "said")
		for _, f := range []string{"wmctrl", "p", "c", "window"} {
			plant(t, bin, map[string]string{f: "#!/bin/sh\n" +
				"echo " + f +
				` "$@" "$STUDIO_WINDOW$TMUX_PANE"` +
				` $SYS_PALETTE >>` +
				said + "\n"})
		}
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
