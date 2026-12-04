// Package tmux holds sys's tmux layer, conf, and its check: what the
// layout hooks do, run on a tmux server of the test's own.
package tmux

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sys/vt"
)

// serve is a tmux server of the test's own, conf sourced, its socket and a
// way to run a command on it. Its programs find no sys on their path but a
// warp that warps nothing, as a hook's warp must, or what it says would
// fill the pane, and a studio that keeps what it was asked, @asked.
func serve(t *testing.T) (string, func(args ...string) string) {
	bin, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("no tmux")
	}
	conf, err := filepath.Abs("conf")
	if err != nil {
		t.Fatal(err)
	}
	stand := t.TempDir()
	warp := filepath.Join(stand, "warp")
	os.WriteFile(warp, []byte("#!/bin/sh\n"), 0o755)
	os.WriteFile(filepath.Join(stand, "studio"),
		[]byte("#!/bin/sh\ntmux set -g @asked \"$*\"\n"), 0o755)
	sock := fmt.Sprintf("sys-test-%d-%s", os.Getpid(), t.Name())
	tm := func(args ...string) string {
		t.Helper()
		c := exec.Command("tmux", append([]string{"-L", sock, "-f",
			"/dev/null"}, args...)...)
		c.Env = append(os.Environ(), "TMUX=", "TMUX_PANE=",
			"PATH="+stand+":"+filepath.Dir(bin)+":/usr/bin:/bin")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %s: %v: %s", strings.Join(args, " "),
				err, out)
		}
		return strings.TrimSpace(string(out))
	}
	tm("new-session", "-d", "-x", "200", "-y", "50", "-s", "t",
		"sleep 100")
	t.Cleanup(func() { tm("kill-server") })
	tm("source-file", conf)
	return sock, tm
}

// A server started in a terminal of gio's window does not tell its panes
// that window: studio's verbs there are tmux's.
func TestTold(t *testing.T) {
	t.Setenv("STUDIO_WINDOW", "none")
	_, tm := serve(t)
	p := tm("new-window", "-P", "-F", "#{pane_id}",
		"echo told ${STUDIO_WINDOW-nothing}.; exec sleep 100")
	got, want := "", "told nothing."
	for end := time.Now().Add(5 * time.Second); got != want &&
		time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		got = tm("capture-pane", "-p", "-t", p)
	}
	if got != want {
		t.Errorf("a pane says %q, want %q", got, want)
	}
}

// A window is laid out again when its panes change in number, no other.
func TestLayout(t *testing.T) {
	_, tm := serve(t)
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

// t under the prefix and f12 are the keys bound for a frame: there each
// asks studio to turn the panel, naming the pane pressed in. Every other
// key is the pane's own, ctrl-w among them, and so are t with no prefix
// and f12 outside a frame. The keys are pressed on a client of its own,
// on a pty.
func TestFrameKeys(t *testing.T) {
	sock, tm := serve(t)
	// each pane shows the keys it is given, as cat -v says them
	shows := "stty -echo -icanon -iexten -isig; echo ready; exec cat -v"
	window := func() string { // a window, and its pane
		return tm("new-window", "-P", "-F", "#{window_id} #{pane_id}",
			"sh", "-c", shows)
	}
	frame, fm, _ := strings.Cut(window(), " ")
	tm("set-option", "-w", "-t", frame, "@studio-frame", "1")
	plain, other, _ := strings.Cut(window(), " ")
	_, shell, _ := strings.Cut(window(), " ")
	c := exec.Command("tmux", "-L", sock, "attach", "-t", "t")
	c.Env = append(os.Environ(), "TERM=xterm-256color", "TMUX=")
	pty, err := vt.Start(c, 200, 50)
	if err != nil {
		t.Fatal(err)
	}
	go io.Copy(io.Discard, pty)
	t.Cleanup(func() { pty.Close(); c.Process.Kill(); c.Wait() })
	given := func(pane string) func() string { // what a pane was given
		return func() string {
			return tm("capture-pane", "-p", "-t", pane)
		}
	}
	asked := func() string { return tm("show", "-gqv", "@asked") }
	waits := func(what string, got func() string, want string) {
		t.Helper()
		end := time.Now().Add(3 * time.Second)
		for got() != want && time.Now().Before(end) {
			time.Sleep(20 * time.Millisecond)
		}
		if g := got(); g != want {
			t.Fatalf("%s: got %q, want %q", what, g, want)
		}
	}
	for _, p := range []string{fm, shell, other} {
		waits("ready", given(p), "ready")
	}
	// a client takes no key till it has done asking its terminal about
	// itself: a z typed till one lands, in the window that is no frame
	waits("the client", func() string {
		pty.WriteString("z")
		if strings.Contains(given(shell)(), "z") {
			return "typed"
		}
		return ""
	}, "typed")
	for _, s := range []struct {
		window, what, keys string
		got                func() string
		want               string
	}{
		{frame, "the prefix, t", "\x02t", asked, "panel -t " + fm},
		{frame, "f12", "\x1b[24~", asked, "panel -t " + fm},
		{frame, "ctrl-w", "\x17", given(fm), "ready\n^W"},
		{frame, "t", "t", given(fm), "ready\n^Wt"},
		{plain, "f12, no frame", "\x1b[24~", given(other),
			"ready\n^[[24~"},
	} {
		tm("set-option", "-gu", "@asked")
		tm("select-window", "-t", s.window)
		pty.WriteString(s.keys)
		waits(s.what, s.got, s.want)
	}
}

// An arrow under the prefix moves one pane and does not repeat.
func TestArrows(t *testing.T) {
	_, tm := serve(t)
	for _, c := range []struct{ key, want string }{
		{"Up", "bind-key -T prefix Up select-pane -U"},
		{"Down", "bind-key -T prefix Down select-pane -D"},
		{"Left", "bind-key -T prefix Left select-pane -L"},
		{"Right", "bind-key -T prefix Right select-pane -R"},
	} {
		got := strings.Join(strings.Fields(
			tm("list-keys", "-T", "prefix", c.key)), " ")
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.key, got, c.want)
		}
	}
}
