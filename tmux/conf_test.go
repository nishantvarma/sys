// Package tmux holds sys's tmux layer, conf, and its check: what the
// layout hooks do, run on a tmux server of the test's own.
package tmux

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A window is laid out again when its panes change in number, no other.
func TestLayout(t *testing.T) {
	bin, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("no tmux")
	}
	conf, err := filepath.Abs("conf")
	if err != nil {
		t.Fatal(err)
	}
	// its programs find no sys on their path: a hook's warp warps nothing
	sock := fmt.Sprintf("sys-test-%d", os.Getpid())
	tm := func(args ...string) string {
		t.Helper()
		c := exec.Command("tmux", append([]string{"-L", sock, "-f",
			"/dev/null"}, args...)...)
		c.Env = append(os.Environ(), "TMUX=", "TMUX_PANE=",
			"PATH="+filepath.Dir(bin)+":/usr/bin:/bin")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %s: %v: %s", strings.Join(args, " "),
				err, out)
		}
		return strings.TrimSpace(string(out))
	}
	tm("new-session", "-d", "-x", "200", "-y", "50", "sleep 100")
	t.Cleanup(func() { tm("kill-server") })
	tm("source-file", conf)
	layout := func(w string) string {
		return tm("display", "-p", "-t", w, "#{window_layout}")
	}
	window := func(args ...string) string {
		return tm(append([]string{"new-window", "-P", "-F",
			"#{window_id}"}, args...)...)
	}
	// the frame, laid out by hand as studio lays it, its hook emptied
	frame := window("sleep 100")
	tm("set-hook", "-w", "-t", frame, "window-layout-changed", "")
	tm("split-window", "-d", "-v", "-t", frame, "-l", "38%", "sleep 100")
	tm("split-window", "-d", "-h", "-t", frame+".0", "-l", "62%",
		"sleep 100")
	// stacked is a new window of three panes stacked, the last to end
	// soon, and that pane; looked, the window looked at, else the frame
	stacked := func(looked bool) (string, string) {
		w := window("sleep 100")
		if !looked {
			tm("select-window", "-t", frame)
		}
		tm("split-window", "-d", "-t", w, "sleep 100")
		p := tm("split-window", "-d", "-P", "-F", "#{pane_id}", "-t",
			w, "sleep 0.3")
		tm("select-layout", "-t", w, "even-vertical")
		return w, p
	}
	var o string
	kept := map[string]string{frame: layout(frame)}
	for _, c := range []struct {
		step string
		do   func() string // the window acted in
		laid bool          // laid out again, or else kept from here
	}{
		{"a pane ends in a window not looked at", func() string {
			o, _ = stacked(false)
			return o
		}, true},
		{"a pane is killed in a window not looked at", func() string {
			var p string
			o, p = stacked(false)
			tm("kill-pane", "-t", p)
			return o
		}, true},
		{"a pane ends in the window looked at", func() string {
			o, _ = stacked(true)
			return o
		}, true},
		{"that window is resized by hand", func() string {
			tm("resize-pane", "-t", o+".1", "-L", "30")
			tm("select-window", "-t", frame)
			return o
		}, false},
		{"a window ends whole, then a pane in another", func() string {
			window("-d", "sleep 0.1")
			w, _ := stacked(false)
			return w
		}, true},
	} {
		w := c.do()
		if !c.laid {
			kept[w] = layout(w)
		}
		// main-vertical is side by side, a {, whatever the sizes
		for end := time.Now().Add(time.Second); c.laid &&
			!strings.Contains(layout(w), "{"); {
			if time.Now().After(end) {
				t.Errorf("%s: %s, not main-vertical", c.step,
					layout(w))
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		for k, was := range kept {
			if now := layout(k); now != was {
				t.Errorf("%s: %s went from %s to %s",
					c.step, k, was, now)
			}
		}
	}
}
