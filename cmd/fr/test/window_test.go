package test

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestWindow: fr -w raises a window that answers and hands it the word; with
// none, cur says the word and a window starts on its folder, light with -l,
// the frame's slots on its input. Outside tmux a bare fr is fr -w. Each
// program is told the window's frame, none, and no tmux pane, which each fake
// writes down; what fr itself says comes first.
func TestWindow(t *testing.T) {
	const in, out = "default,1,0", "" // $TMUX, inside and outside it
	slots := func() string {
		out, err := exec.Command(fr, "slots").Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}()
	for _, c := range []struct {
		tmux    string
		say     string
		answers bool
		display string
		want    string
	}{
		{in, "-w view/note:4", true, ":0",
			text("wmctrl -x -a window.window none",
				"click view/note:4 none")},
		{in, "-w", true, ":0",
			text("wmctrl -x -a window.window none",
				"click . none")},
		{in, "-w view/note:4", false, ":0",
			lines("c view/note:4 none", "window view none",
				slots)},
		{in, "-w view", false, ":0",
			lines("c view none", "window view none", slots)},
		{in, "-w", false, ":0",
			lines("c . none", "window . none", slots)},
		{in, "-w -l view", false, ":0",
			lines("c view none", "window view none light", slots)},
		{in, "-w", false, "", text("no display for a window")},
		{out, "", true, ":0",
			text("wmctrl -x -a window.window none",
				"click . none")},
		{out, "", false, ":0",
			lines("c . none", "window . none", slots)},
		{out, "", false, "", text("no display for a window")},
	} {
		home, bin, dir := t.TempDir(), t.TempDir(), t.TempDir()
		said := stubs(t, bin, "c", "click", "window", "wmctrl")
		plant(t, dir, map[string]string{"view/note": note})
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
		cmd := exec.Command(fr, strings.Fields(c.say)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "HOME="+home, "TMUX="+c.tmux,
			"TMUX_PANE=%9", "FR_WINDOW=", "DISPLAY="+c.display,
			"PATH="+bin+":"+os.Getenv("PATH"))
		words, _ := cmd.CombinedOutput()
		got := ""
		settle(func() bool {
			b, _ := os.ReadFile(said)
			got = string(words) + string(b)
			return got == c.want
		})
		if got != c.want {
			t.Errorf("fr %s, $TMUX %q, $DISPLAY %q, answers %v:"+
				"\ngot\n%swant\n%s", c.say, c.tmux, c.display,
				c.answers, got, c.want)
		}
	}
}
