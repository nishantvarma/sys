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

	"sys/lib/vt"
)

// lit is the tab a tab line shows, in its chip: the one name drawn bold.
var lit = regexp.MustCompile(`bold\]([^#]*)`)

// TestButtons: a press on a tab line's name does what studio tab does.
func TestButtons(t *testing.T) {
	tmux, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("no tmux")
	}
	home, bin, dir := t.TempDir(), t.TempDir(), t.TempDir()
	copied(t, bin, "fm=stand")
	// the server's programs run this tmux, as the test does: another on
	// /usr/bin speaks another version of tmux's protocol; and no sys
	// script is on their path, so no hook moves a pointer
	os.Symlink(tmux, filepath.Join(bin, "tmux"))
	path := filepath.Dir(studio) + ":" + bin + ":/usr/bin:/bin"
	sock := fmt.Sprintf("sys-buttons-%d", os.Getpid())
	env := append(os.Environ(), "TMUX_PANE=", "HOME="+home, "DISPLAY=",
		"PS1=$ ", "TERM=xterm-256color", "PATH="+path)
	tm, ask, server := served(t, sock, dir, env)
	if out, err := ask("bind", "-n", "MouseDown1Control0",
		"select-pane"); err != nil {
		t.Skipf("tmux has no control ranges: %s", out)
	}
	conf, err := filepath.Abs("../../../tmux/conf")
	if err != nil {
		t.Fatal(err)
	}
	tm("set-environment", "-g", "PATH", path)
	tm("source-file", conf)
	note := filepath.Join(t.TempDir(), "frame")
	os.WriteFile(note, []byte(frame), 0o644)
	if out := says(studio, server, "", dir, env, note); out != "" {
		t.Fatalf("studio: %s", out)
	}
	w := tm("show", "-gv", "@studio")
	here := filepath.Join(dir, "here") // the shell's folder, where + opens
	os.Mkdir(here, 0o755)
	tm("send-keys", "-t", shows(tm, w, "shell"), "cd "+here, "Enter")
	if !settle(func() bool {
		return tm("display", "-p", "-t", shows(tm, w, "shell"),
			"#{pane_current_path}") == here
	}) {
		t.Fatal("the shell never went to the folder")
	}
	if out := says(studio, server, shows(tm, w, "shell"), dir, env,
		"tab", "new"); out != "%6\n" {
		t.Fatalf("studio tab new: %q, want %%6, its name", out)
	}

	// the client is on a terminal of the test's own, whose screen is
	// what tmux drew there
	client := exec.Command("tmux", "-L", sock, "attach", "-t", "main")
	client.Env = append(env, "TMUX=")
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
		return tm("display", "-p", "-t", w, "#{window_height}") == "49"
	}) {
		t.Fatal("the window never took the client's size")
	}

	// at is where name is on slot's tab line, the border over its pane,
	// once that line is drawn with the pane's own tab lit: tmux finds
	// the button pressed in what it last drew over a pane, and a pane
	// just shown is yet to be drawn
	at := func(slot, name string) (x, y int, ok bool) {
		p := shows(tm, w, slot)
		bar := tm("show", "-pqv", "-t", p, "@bar")
		box := strings.Fields(tm("display", "-p", "-t", p,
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
	// press is a left click on a name on a slot's tab line, as a
	// terminal sends one, once it is drawn there (at)
	press := func(slot, name string) func() {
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
			fmt.Fprintf(keys, "\x1b[<0;%d;%dM", x+1, y+1)
			time.Sleep(50 * time.Millisecond)
			fmt.Fprintf(keys, "\x1b[<0;%d;%dm", x+1, y+1)
		}
	}
	walk(t, func() string { return held(ask, w, dir) }, []step{
		{func() {}, `eye: shell
fm: *fm top "in fm"
shell: shell *%6 [1 2 + ×] bottom in here
view: *source render [source render] top "in view source"
`},
		{press("view", "render"), `eye: view
fm: *fm top "in fm"
shell: shell *%6 [1 2 + ×] bottom in here
view: source *render [source render] top "in view render"
`},
		{press("shell", "1"), `eye: shell
fm: *fm top "in fm"
shell: *shell %6 [1 2 + ×] bottom in here
view: source *render [source render] top "in view render"
`},
		{press("shell", "+"), `eye: shell
fm: *fm top "in fm"
shell: shell %6 *%7 [1 2 3 + ×] bottom in here
view: source *render [source render] top "in view render"
`},
		{press("shell", "×"), `eye: shell
fm: *fm top "in fm"
shell: *shell %6 [1 2 + ×] bottom in here
view: source *render [source render] top "in view render"
`},
	})
}
