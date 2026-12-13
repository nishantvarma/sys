package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	. "sys/lib/char"
	"sys/lib/vt"
)

// lit is the tab a tab line shows, in its chip: the one name drawn bold.
var lit = regexp.MustCompile(`bold\]([^#]*)`)

// TestButtons: a press on a tab line's name does what fr tab does, a middle
// press closes the tab, and the prefix and , label the terminal.
func TestButtons(t *testing.T) {
	needs(t, "tmux")
	tmux, _ := exec.LookPath("tmux")
	// the server's programs run this tmux, as the test does: another on
	// /usr/bin speaks another version of tmux's protocol; and no sys
	// script is on their path, so no hook moves a pointer
	bin := t.TempDir()
	os.Symlink(tmux, filepath.Join(bin, "tmux"))
	copied(t, bin, "fm=stand")
	path := filepath.Dir(fr) + ":" + bin + ":/usr/bin:/bin"
	h := hosted(t, "TERM=xterm-256color", "PATH="+path)
	if out, err := h.ask("bind", "-n", "MouseDown1Control0",
		"select-pane"); err != nil {
		t.Skipf("tmux has no control ranges: %s", out)
	}
	conf, err := filepath.Abs("../../../tmux/conf")
	if err != nil {
		t.Fatal(err)
	}
	h.tm("set-environment", "-g", "PATH", path)
	h.tm("source-file", conf)
	h.open()
	// the shell's folder, where + opens
	here := filepath.Join(h.dir, "here")
	os.Mkdir(here, 0o755)
	h.keys(h.shown("shell"), "cd "+here, "Enter")
	if !settle(func() bool {
		return h.tm("display", "-p", "-t", h.shown("shell"),
			"#{pane_current_path}") == here
	}) {
		t.Fatal("the shell never went to the folder")
	}
	same(t, "fr tab new", h.fr(h.shown("shell"), "tab", "new"), text("%6"))

	// the client is on a terminal of the test's own, whose screen is
	// what tmux drew there
	client := exec.Command("tmux", "attach", "-t", "main")
	client.Env = append(h.env, "TMUX=")
	keys, err := vt.Start(client, 200, 50)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		keys.Close()
		client.Process.Kill()
		client.Wait()
	})
	var mu sync.Mutex
	screen := vt.New(200, 50, keys)
	go func() {
		for b := make([]byte, 4096); ; {
			n, err := keys.Read(b)
			mu.Lock()
			screen.Write(b[:n])
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	// drawn is n cells of the screen's row y from x on, and those of
	// them drawn bold
	drawn := func(x, y, n int) (text, bold string) {
		mu.Lock()
		defer mu.Unlock()
		line := screen.Line(y)
		for _, c := range line[x:min(x+n, len(line))] {
			text += string(c.Rune)
			if c.Attr&vt.Bold != 0 {
				bold += string(c.Rune)
			}
		}
		return text, bold
	}
	// the window takes the client's size, less the status line
	if !settle(func() bool {
		return h.tm("display", "-p", "-t", h.window,
			"#{window_height}") == "49"
	}) {
		t.Fatal("the window never took the client's size")
	}

	// at is where name is on slot's tab line, the border over its pane,
	// once that line is drawn with the pane's own tab lit: tmux finds
	// the button pressed in what it last drew over a pane, and a pane
	// just shown is yet to be drawn
	at := func(slot, name string) (x, y int, ok bool) {
		p := h.shown(slot)
		bar := h.tm("show", "-pqv", "-t", p, "@bar")
		box := strings.Fields(h.tm("display", "-p", "-t", p,
			"#{pane_left} #{pane_top} #{pane_width}"))
		m := lit.FindStringSubmatch(bar)
		if len(box) != 3 || box[1] == "0" || m == nil {
			return 0, 0, false // no tab line over it yet
		}
		left, _ := strconv.Atoi(box[0])
		top, _ := strconv.Atoi(box[1])
		width, _ := strconv.Atoi(box[2])
		line, bold := drawn(left, top-1, width)
		i := strings.Index(line, " "+name+" ")
		return left + len([]rune(line[:max(i, 0)])) + 1, top - 1,
			i >= 0 && bold == m[1] && strings.Contains(line,
				styles.ReplaceAllString(bar, ""))
	}
	// press is a click of button b, 0 the left and 1 the middle, on a
	// name on a slot's tab line, as a terminal sends one, once it is
	// drawn there (at)
	press := func(b int, slot, name string) func() {
		return func() {
			x, y, ok := 0, 0, false
			settle(func() bool {
				x, y, ok = at(slot, name)
				return ok
			})
			if !ok {
				t.Fatalf("no %q drawn on %s's tab line",
					name, slot)
			}
			fmt.Fprintf(keys, "\x1b[<%d;%d;%dM", b, x+1, y+1)
			time.Sleep(50 * time.Millisecond)
			fmt.Fprintf(keys, "\x1b[<%d;%d;%dm", b, x+1, y+1)
		}
	}
	// typed is keys, each on its own, for tmux takes a burst as a paste
	typed := func(each ...string) func() {
		return func() {
			for _, k := range each {
				fmt.Fprint(keys, k)
				time.Sleep(50 * time.Millisecond)
			}
		}
	}
	const (
		one   = "*%2 %6 [2 6 + ×] bottom in here"
		two   = "%2 *%6 [2 6 + ×] bottom in here"
		three = "%2 %6 *%7 [2 6 7 + ×] bottom in here"
		alone = "*%2 [2 +] bottom in here"
	)
	walk(t, h.held, []step{
		{func() {}, slots("shell", two, edit)},
		{press(0, "view", "render"), slots("view", two, render)},
		{press(0, "shell", "2"), slots("shell", one, render)},
		{press(0, "shell", "+"), slots("shell", three, render)},
		{press(0, "shell", "×"), slots("shell", one, render)},
		{press(1, "shell", "6"), slots("shell", alone, render)},
		{typed("\x02", ",", "mine, don't"+CR), slots("shell",
			"*%2 [2 mine, don't +] bottom in here", render)},
	})
}
