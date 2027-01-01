// Package tmux_test runs sys's tmux layer, tmux/conf, on a tmux server of
// the test's own: what its hooks and keys do.
package tmux_test

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	. "sys/lib/char"
	"sys/lib/vt"
)

// serve starts a tmux server of the test's own, with conf sourced, and
// gives its folder and a way to run a command on it. On their path its
// programs find no sys but a warp that warps nothing, as a hook's warp
// must, or what it says would fill the pane, a fr that keeps what it was
// asked in @asked, a click that adds to @said the word it was handed and how,
// and an xclip that adds to @held what it was given and how, to its last
// newline.
func serve(t *testing.T) (string, func(args ...string) string) {
	bin, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("no tmux")
	}
	conf, err := filepath.Abs("../conf")
	if err != nil {
		t.Fatal(err)
	}
	stand := t.TempDir()
	warp := filepath.Join(stand, "warp")
	os.WriteFile(warp, []byte("#!/bin/sh"+NL), 0o755)
	for name, body := range map[string]string{
		"fr": `tmux set -g @asked "$*"`,
		"click": `w=$(tmux show -pqv $1 $2 @p)
[ "$4" = - ] && w=$(cat)
tmux set -ga @said "$3 $w, "`,
		"xclip": `s=$(cat; echo .)
tmux set -ga @held "$*: ${s%.}, "`,
	} {
		os.WriteFile(filepath.Join(stand, name),
			[]byte("#!/bin/sh"+NL+body+NL), 0o755)
	}
	tm := func(args ...string) string {
		t.Helper()
		c := exec.Command("tmux", append([]string{"-f", "/dev/null"},
			args...)...)
		c.Env = append(os.Environ(), "TMUX=", "TMUX_PANE=",
			"TMUX_TMPDIR="+stand,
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
	return stand, tm
}

// A server started in a terminal of sys's window does not tell its panes
// that window: fr's verbs there are tmux's.
func TestTold(t *testing.T) {
	t.Setenv("FR_WINDOW", "none")
	_, tm := serve(t)
	p := tm("new-window", "-P", "-F", "#{pane_id}",
		"echo told ${FR_WINDOW-nothing}.; exec sleep 100")
	waits(t, "a pane says", func() string {
		return tm("capture-pane", "-p", "-t", p)
	}, "told nothing.")
}

// A window is laid out again when its panes change in number, and on no
// other change.
func TestLayout(t *testing.T) {
	_, tm := serve(t)
	layout := func(w string) string {
		return tm("display", "-p", "-t", w, "#{window_layout}")
	}
	window := func(args ...string) string {
		return tm(append([]string{"new-window", "-P", "-F",
			"#{window_id}"}, args...)...)
	}
	// the desk, laid out by hand as fr lays it, its hook emptied
	desk := window("sleep 100")
	tm("set-hook", "-w", "-t", desk, "window-layout-changed", "")
	tm("split-window", "-d", "-v", "-t", desk, "-l", "38%", "sleep 100")
	tm("split-window", "-d", "-h", "-t", desk+".0", "-l", "62%",
		"sleep 100")
	// stacked makes a new window of three panes stacked, the last to end
	// soon, and gives it and that pane; with looked, it is the window
	// looked at, else the desk is
	stacked := func(looked bool) (string, string) {
		w := window("sleep 100")
		if !looked {
			tm("select-window", "-t", desk)
		}
		tm("split-window", "-d", "-t", w, "sleep 100")
		p := tm("split-window", "-d", "-P", "-F", "#{pane_id}", "-t",
			w, "sleep 0.3")
		tm("select-layout", "-t", w, "even-vertical")
		return w, p
	}
	var o string
	kept := map[string]string{desk: layout(desk)}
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
			tm("select-window", "-t", desk)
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

// attached is a client of the server in dir, there to look at its panes, on a
// terminal 200 by 50: what is written there tmux reads as typed.
func attached(t *testing.T, dir string,
	tm func(args ...string) string) *os.File {
	c := exec.Command("tmux", "attach", "-t", "t")
	c.Env = append(os.Environ(), "TERM=xterm-256color", "TMUX=",
		"TMUX_TMPDIR="+dir)
	pty, err := vt.Start(c, 200, 50)
	if err != nil {
		t.Fatal(err)
	}
	go io.Copy(io.Discard, pty)
	t.Cleanup(func() { pty.Close(); c.Process.Kill(); c.Wait() })
	waits(t, "the client", func() string {
		return tm("list-clients", "-F", "#{session_name}")
	}, "t")
	return pty
}

// lands waits for a client to take keys, for it takes none till it has done
// asking its terminal about itself: a z typed till given, what the pane it
// looks at shows, has one.
func lands(t *testing.T, pty *os.File, given func() string) {
	t.Helper()
	waits(t, "the client", func() string {
		pty.WriteString("z")
		if strings.Contains(given(), "z") {
			return "typed"
		}
		return ""
	}, "typed")
}

// on is the mouse's bytes: button b at column x of row y, 32 more as it moves,
// and 35 with none held, M at its end, and m as it is let go.
func on(b, x, y int, end string) string {
	return fmt.Sprintf("\x1b[<%d;%d;%d%s", b, x, y, end)
}

// waits is the test failing unless got gives want within three seconds.
func waits(t *testing.T, what string, got func() string, want string) {
	t.Helper()
	end := time.Now().Add(3 * time.Second)
	for got() != want && time.Now().Before(end) {
		time.Sleep(20 * time.Millisecond)
	}
	if g := got(); g != want {
		t.Fatalf("%s: got %q, want %q", what, g, want)
	}
}

// t under the prefix and f12 are the keys bound for a desk: there each asks fr
// to put the terminals away, or to bring them back, and names the pane pressed
// in. Every other key is the pane's own, ctrl-w among them, and so are t with
// no prefix and f12 outside a desk.
func TestDeskKeys(t *testing.T) {
	dir, tm := serve(t)
	// each pane shows the keys it is given, as cat -v says them
	shows := "stty -echo -icanon -iexten -isig; echo ready; exec cat -v"
	window := func() string { // a window, and its pane
		return tm("new-window", "-P", "-F", "#{window_id} #{pane_id}",
			"sh", "-c", shows)
	}
	desk, fm, _ := strings.Cut(window(), " ")
	tm("set-option", "-w", "-t", desk, "@layout", "abcd,200x50,0,0,0")
	plain, other, _ := strings.Cut(window(), " ")
	_, shell, _ := strings.Cut(window(), " ")
	pty := attached(t, dir, tm)
	given := func(pane string) func() string { // what a pane was given
		return func() string {
			return tm("capture-pane", "-p", "-t", pane)
		}
	}
	asked := func() string { return tm("show", "-gqv", "@asked") }
	for _, p := range []string{fm, shell, other} {
		waits(t, "ready", given(p), "ready")
	}
	lands(t, pty, given(shell))
	away := "away -t " + fm + " $SHELL*"
	const (
		prefix = "\x02"
		f12    = "\x1b[24~"
		ctrlW  = "\x17"
	)
	for _, s := range []struct {
		window, what, keys string
		got                func() string
		want               string
	}{
		{desk, "the prefix, t", prefix + "t", asked, away},
		{desk, "f12", f12, asked, away},
		{desk, "ctrl-w", ctrlW, given(fm), lines("ready", "^W")},
		{desk, "t", "t", given(fm), lines("ready", "^Wt")},
		{plain, "f12, no desk", f12, given(other), lines("ready",
			"^[[24~")},
	} {
		tm("set-option", "-gu", "@asked")
		tm("select-window", "-t", s.window)
		pty.WriteString(s.keys)
		waits(t, s.what, s.got, s.want)
	}
}

// A left click says the word under it, on the screen and in copy mode alike,
// and a drag says nothing. What a drag selects, a double click, the word, or a
// triple one, the line, is X's primary selection and its clipboard, but blanks
// alone leave the clipboard.
func TestClick(t *testing.T) {
	dir, tm := serve(t)
	tm("set", "-g", "mouse", "on")
	tm("set", "-g", "mode-keys", "vi")
	p := tm("new-window", "-P", "-F", "#{pane_id}", "sh", "-c",
		"stty -echo; echo arch.txt messages; echo '    page'; "+
			"exec cat")
	first := func() string {
		s, _, _ := strings.Cut(tm("capture-pane", "-p", "-t", p), NL)
		return s
	}
	waits(t, "ready", first, "arch.txt messages")
	pty := attached(t, dir, tm)
	time.Sleep(300 * time.Millisecond)
	// drag is a drag from column x of row y to column to
	drag := func(x, to, y int) string {
		return on(0, x, y, "M") + on(32, x+2, y, "M") +
			on(32, to, y, "M") + on(0, to, y, "m")
	}
	told := func() string {
		return strings.TrimSpace(tm("show", "-gqv", "@said") + " " +
			tm("show", "-gqv", "@held"))
	}
	copied := func(s string) string {
		return "-selection primary: " + s +
			", -selection clipboard: " + s + ","
	}
	click := on(0, 12, 1, "M") + on(0, 12, 1, "m")
	for _, s := range []struct {
		what string
		do   func()
		want string
	}{
		{"a press", func() { pty.WriteString(on(0, 2, 1, "M")) }, ""},
		{"its release", func() { pty.WriteString(on(0, 2, 1, "m")) },
			"-c arch.txt,"},
		{"a drag over messages", func() {
			pty.WriteString(drag(10, 17, 1))
		}, copied("messages")},
		{"a drag over the blanks before page", func() {
			pty.WriteString(drag(1, 4, 2))
		}, "-selection primary:     ,"},
		{"a double click", func() {
			pty.WriteString(click + click)
		}, "-c messages, -c messages, " + copied("messages")},
		{"a triple click", func() {
			pty.WriteString(click + click + click)
		}, "-c messages, -c messages, -c messages, " +
			copied("arch.txt messages")},
		{"a click in copy mode", func() {
			tm("copy-mode", "-t", p)
			pty.WriteString(click)
		}, "-c messages,"},
		{"a double click there", func() {
			pty.WriteString(click + click)
		}, "-c messages, -c messages, " + copied("messages")},
	} {
		tm("set", "-gu", "@said") // each step's own
		tm("set", "-gu", "@held")
		time.Sleep(500 * time.Millisecond) // no double click
		s.do()
		waits(t, s.what, told, s.want)
	}
}

// In copy mode o opens the word at the cursor and p puts it at the prompt, as
// they do everywhere; p takes what is selected whole, and o goes to its other
// end, as in ed.
func TestCopyMode(t *testing.T) {
	dir, tm := serve(t)
	tm("set", "-g", "mode-keys", "vi")
	p := tm("new-window", "-P", "-F", "#{pane_id}", "sh", "-c",
		"stty -echo; echo arch.txt messages; exec cat")
	pty := attached(t, dir, tm)
	tm("copy-mode", "-t", p)
	tm("send-keys", "-X", "-t", p, "history-top")
	told := func() string { return tm("show", "-gqv", "@said") }
	column := func() string {
		return tm("display", "-p", "-t", p, "#{copy_cursor_x}")
	}
	for _, s := range []struct {
		what, keys string
		got        func() string
		want       string
	}{
		{"o", "o", told, "arch.txt,"},
		{"p", "p", told, "arch.txt, -a arch.txt,"},
		{"both words, selected", " EE", column, "16"},
		{"o there", "o", column, "0"},
		{"p there", "p", told, "arch.txt, -a arch.txt, " +
			"-a arch.txt messages,"},
	} {
		pty.WriteString(s.keys)
		waits(t, s.what, s.got, s.want)
	}
}

// Shift goes back in what a pane has said, by a page or to its first row, and
// on again, or to the prompt.
func TestBack(t *testing.T) {
	tm, _, back := long(t)
	for _, c := range []struct{ key, back string }{
		{"S-PPage", "47/252"},
		{"S-PPage", "94/252"},
		{"S-NPage", "47/252"},
		{"S-NPage", "/252"},
		{"S-Home", "252/252"},
		{"S-End", "/252"},
	} {
		tm("send-keys", "-K", c.key)
		waits(t, c.key, back, c.back)
	}
}

// Back by either key, the wheel down to the prompt ends it too.
func TestWheel(t *testing.T) {
	tm, pty, back := long(t)
	for _, key := range []string{"S-PPage", "S-Home"} {
		tm("send-keys", "-K", key)
		pty.WriteString(strings.Repeat(on(65, 100, 20, "M"), 60))
		waits(t, key, back, "/252")
	}
}

// A drag up a pane's right edge goes back as far as the hand does.
func TestEdge(t *testing.T) {
	_, pty, back := long(t)
	// it comes to the edge, and the bar is drawn; then it presses at the
	// foot, goes to the top, and lets go
	pty.WriteString(on(35, 200, 49, "M"))
	time.Sleep(100 * time.Millisecond)
	pty.WriteString(on(0, 200, 49, "M") + on(32, 200, 1, "M") +
		on(0, 200, 1, "m"))
	waits(t, "at the top", back, "252/252")
}

// long is a pane that has said 300 rows and shows 49: tm for its server, the
// client that looks at it, and how many it is back of the rows above.
func long(t *testing.T) (tm func(...string) string, pty *os.File,
	back func() string) {
	dir, tm := serve(t)
	tm("set", "-g", "mouse", "on")
	p := tm("new-window", "-P", "-F", "#{pane_id}", "seq 300; exec cat")
	pty = attached(t, dir, tm)
	lands(t, pty, func() string {
		return tm("capture-pane", "-p", "-t", p)
	})
	back = func() string {
		return tm("display", "-p", "-t", p,
			"#{scroll_position}/#{history_size}")
	}
	waits(t, "300 rows", back, "/252")
	return tm, pty, back
}

// Of these keys a program is given all on the other screen, as less is, and
// none at its prompt.
func TestGiven(t *testing.T) {
	dir, tm := serve(t)
	attached(t, dir, tm)
	for _, c := range []struct{ screen, given string }{
		{"smcup", "^[[5;2~^[[6;2~^[[1;2H^[[1;2Fz"},
		{"rmcup", "z"},
	} {
		p := tm("new-window", "-P", "-F", "#{pane_id}", "tput "+
			c.screen+"; stty -echo -icanon; echo ready; cat -v")
		given := func() string {
			return tm("capture-pane", "-p", "-t", p)
		}
		waits(t, "ready", given, "ready")
		tm("send-keys", "-K", "S-PPage", "S-NPage", "S-Home", "S-End",
			"z")
		waits(t, c.screen, given, lines("ready", c.given))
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

// lines is a text of these rows, one a line, without a last newline.
func lines(rows ...string) string { return strings.Join(rows, NL) }
