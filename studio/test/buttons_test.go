package test

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestButtons: a press on a tab line's name does what studio tab does.
func TestButtons(t *testing.T) {
	tmux, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("no tmux")
	}
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("no script, to give a client a terminal")
	}
	studio := built(t)
	home, bin, dir := t.TempDir(), t.TempDir(), t.TempDir()
	plant(t, bin, map[string]string{"fm": stand})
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
	conf, err := filepath.Abs("../../tmux/conf")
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
		"tab", "new"); out != "" {
		t.Fatalf("studio tab new: %s", out)
	}

	client := exec.Command("script", "-qfc",
		"stty rows 50 cols 200; exec tmux -L "+sock+" attach -t main",
		"/dev/null")
	client.Env = append(env, "TMUX=")
	keys, err := client.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	client.Stdout = io.Discard
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		keys.Close()
		client.Process.Kill()
		client.Wait()
	})
	// the window takes the client's size, less the status line
	if !settle(func() bool {
		return tm("display", "-p", "-t", w, "#{window_height}") == "49"
	}) {
		t.Fatal("the window never took the client's size")
	}

	// press is a left click on a name on a slot's tab line, the border
	// over its pane, which the format starts two cells in, as a terminal
	// sends one, once the name is drawn there
	press := func(slot, name string) func() {
		return func() {
			i, p := -1, ""
			settle(func() bool {
				p = shows(tm, w, slot)
				bar := tm("show", "-pqv", "-t", p, "@bar")
				i = strings.Index(styles.ReplaceAllString(bar,
					""), " "+name+" ")
				return i >= 0
			})
			at := strings.Fields(tm("display", "-p", "-t", p,
				"#{pane_left} #{pane_top}"))
			if i < 0 || len(at) != 2 {
				t.Fatalf("no %q on %s's tab line", name, slot)
			}
			left, _ := strconv.Atoi(at[0])
			top, _ := strconv.Atoi(at[1])
			x, y := left+2+i+1, top-1
			fmt.Fprintf(keys, "\x1b[<0;%d;%dM", x+1, y+1)
			time.Sleep(50 * time.Millisecond)
			fmt.Fprintf(keys, "\x1b[<0;%d;%dm", x+1, y+1)
		}
	}
	for i, s := range []struct {
		do   func()
		want string
	}{
		{func() {}, `eye: shell
fm: *fm top left "in fm"
shell: shell *2 [1 2 + ×] bottom left right in here
view: *source outline [source outline] top right "in view source"
`},
		{press("view", "outline"), `eye: view
fm: *fm top left "in fm"
shell: shell *2 [1 2 + ×] bottom left right in here
view: source *outline [source outline] top right "in view outline"
`},
		{press("shell", "1"), `eye: shell
fm: *fm top left "in fm"
shell: *shell 2 [1 2 + ×] bottom left right in here
view: source *outline [source outline] top right "in view outline"
`},
		{press("shell", "+"), `eye: shell
fm: *fm top left "in fm"
shell: shell 2 *3 [1 2 3 + ×] bottom left right in here
view: source *outline [source outline] top right "in view outline"
`},
		{press("shell", "×"), `eye: shell
fm: *fm top left "in fm"
shell: *shell 2 [1 2 + ×] bottom left right in here
view: source *outline [source outline] top right "in view outline"
`},
	} {
		s.do()
		got := ""
		settle(func() bool {
			got = held(ask, w, dir)
			return got == s.want
		})
		if got != s.want {
			t.Fatalf("step %d: got\n%s\nwant\n%s", i, got, s.want)
		}
	}
}
