// Package test runs studio as its hosts do: the lens at the end of a pipe,
// and the frame on a tmux server of the test's own.
package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// built is studio made from this tree, as ./build makes it, in a tree of
// the test's own, sys's medium beside its bin, where studio finds page/py
// (`studio/6-main/01-root.go`).
func built(t *testing.T) string {
	dir := t.TempDir()
	tangle := filepath.Join(dir, "tangle")
	run := func(in string, args ...string) {
		c := exec.Command(args[0], args[1:]...)
		c.Dir = in
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err,
				out)
		}
	}
	run("../../tangle", "go", "build", "-o", tangle, "main.go")
	run("..", tangle)
	studio := filepath.Join(dir, "bin", "studio")
	os.Mkdir(filepath.Dir(studio), 0o755)
	run("..", "go", "build", "-o", studio, "main.go")
	medium, err := filepath.Abs(filepath.Join("..", "..", "medium"))
	if err != nil {
		t.Fatal(err)
	}
	err = os.Symlink(medium, filepath.Join(dir, "medium"))
	if err != nil {
		t.Fatal(err)
	}
	return studio
}

// scripts are sys's scripts named, from sh/, put in bin, as ./build puts
// them in sys's.
func scripts(t *testing.T, bin string, names ...string) {
	t.Helper()
	for _, f := range names {
		b, err := os.ReadFile(filepath.Join("..", "..", "sh", f))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(bin, f), b, 0o755)
	}
}

// plant writes files under dir, each at its path, its folders made, a
// script, which starts #!, one that runs.
func plant(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		p := filepath.Join(dir, name)
		mode := os.FileMode(0o644)
		if strings.HasPrefix(text, "#!") {
			mode = 0o755
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
}

// settle waits until ok holds, up to five seconds, for check runs every
// package's tests at once, and a shell starts slowly beside them.
func settle(ok func() bool) bool {
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		if ok() {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return ok()
}

// holds is what comes to want, within a few seconds, and is still a while
// after, for a hook or a click's script may act late.
func holds(what func() string, want string) string {
	settle(func() bool { return what() == want })
	time.Sleep(300 * time.Millisecond)
	return what()
}

// frame is studio's own (`studio/frame`), each program a stand-in that
// says its slot and waits: the lens view, its source and its outline; fm,
// the face; and the shell, the panel.
const frame = `studio: the lens view, fm, and the terminals
view
  source   sh -c 'echo in $STUDIO source; exec cat'
  outline  sh -c 'echo in $STUDIO outline; exec cat'
fm         fm -f
shell
`

// laid is frame as held says it once laid out, fm with the eye.
const laid = `eye: fm
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right
view: *source outline [source outline] top right "in view source"
`

// stand is fm, and ed, as frame runs them: a stand-in that says its slot.
const stand = "#!/bin/sh\necho in $STUDIO\nexec cat\n"

// served is a tmux server of the test's own, on the socket sock, its
// session main 200 by 50 in dir, ended with the test: ask runs a command
// on it as a program in it does, tm the same, failing the test where tmux
// fails, and server names it as $TMUX does.
func served(t *testing.T, sock, dir string, env []string) (
	tm func(args ...string) string,
	ask func(args ...string) (string, error), server string) {
	ask = func(args ...string) (string, error) {
		c := exec.Command("tmux", append([]string{"-L", sock, "-f",
			"/dev/null"}, args...)...)
		c.Env, c.Dir = append(env, "TMUX="), dir
		out, err := c.CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	tm = func(args ...string) string {
		t.Helper()
		out, err := ask(args...)
		if err != nil {
			t.Fatalf("tmux %s: %v: %s", strings.Join(args, " "),
				err, out)
		}
		return out
	}
	tm("new-session", "-d", "-s", "main", "-x", "200", "-y", "50", "-c",
		dir, "sleep 100")
	t.Cleanup(func() { ask("kill-server") })
	return tm, ask, tm("display", "-p", "#{socket_path},#{pid},0")
}

// says is what studio's words say, run in dir as a program in pane runs
// them, on the tmux server given, or from no pane for none: its output,
// then its error.
func says(studio, server, pane, dir string, env []string,
	args ...string) string {
	c := exec.Command(studio, args...)
	c.Dir, c.Env = dir, append(env, "TMUX="+server, "TMUX_PANE="+pane,
		"STUDIO=", "STUDIO_WINDOW=")
	out, err := c.CombinedOutput()
	if err != nil {
		return string(out) + err.Error() + "\n"
	}
	return string(out)
}

// shows is the pane a slot shows in window w.
func shows(tm func(args ...string) string, w, slot string) string {
	return tm("list-panes", "-t", w, "-f", "#{==:#{@slot},"+slot+"}",
		"-F", "#{pane_id}")
}

// styles are tmux's #[...], which a tab line is drawn in.
var styles = regexp.MustCompile(`#\[[^\]]*\]`)

// held is window w as tmux holds it: plain, once it is no frame's, and
// the slot with the eye; then a line a slot, by name, and one "-" for a
// pane in none: its tabs in the order made, * on the one in its place;
// and of that one, the names on the border over it, the sides of the
// window it is on, its folder from dir but dir, and what runs in it, in
// quotes what a program said last and for a shell the command it runs. A
// window gone holds nothing, and one changing as it is read what tmux
// says of it, for a caller to read again.
func held(ask func(args ...string) (string, error), w, dir string) string {
	failed := ""
	tm := func(args ...string) string {
		out, err := ask(args...)
		if err != nil && failed == "" {
			failed = out + "\n"
		}
		return out
	}
	type pane struct {
		n                                    int
		id, win, tab, sides, cwd, cmd, start string
		eye                                  bool
	}
	slots, none := map[string][]pane{}, []pane{}
	eye := "-"
	for _, l := range strings.Split(tm("list-panes", "-a", "-F",
		"#{pane_id}\t#{window_id}\t#{@frame}\t#{@slot}\t#{@tab}\t"+
			"#{?pane_at_top,top ,}#{?pane_at_bottom,bottom ,}"+
			"#{?pane_at_left,left ,}#{?pane_at_right,right ,}\t"+
			"#{pane_current_path}\t#{pane_current_command}\t"+
			"#{pane_start_command}\t#{pane_active}"), "\n") {
		f := strings.Split(l, "\t")
		if len(f) < 10 || f[1] != w && f[2] != w {
			continue
		}
		n, _ := strconv.Atoi(strings.TrimPrefix(f[0], "%"))
		p := pane{n, f[0], f[1], f[4], strings.TrimSpace(f[5]), f[6],
			f[7], f[8], f[1] == w && f[9] == "1"}
		slot := f[3]
		if slot == "" {
			slot, none = "-", append(none, p)
		} else {
			slots[slot] = append(slots[slot], p)
		}
		if p.eye {
			eye = slot
		}
	}
	if len(slots)+len(none) == 0 {
		return ""
	}
	out := ""
	if tm("show", "-wqv", "-t", w, "@studio-frame") == "" {
		out = "plain\n"
	}
	out += "eye: " + eye + "\n"
	sh := filepath.Base(tm("show", "-gv", "default-shell"))
	line := func(name string, ps []pane) string {
		slices.SortFunc(ps, func(a, b pane) int { return a.n - b.n })
		s, shown := name+":", pane{}
		for _, p := range ps {
			mark := " "
			if p.win == w {
				mark, shown = " *", p
			}
			if p.tab != "" {
				s += mark + p.tab
			}
		}
		if shown.id == "" {
			return s + "\n"
		}
		bar := strings.Fields(styles.ReplaceAllString(tm("display",
			"-p", "-t", shown.id, "#{?#{==:#{pane-border-status},"+
				"top},#{E:pane-border-format},}"), ""))
		if len(bar) > 0 {
			s += " [" + strings.Join(bar, " ") + "]"
		}
		s += " " + shown.sides
		if shown.cwd != dir {
			s += " in " + strings.TrimPrefix(shown.cwd, dir+"/")
		}
		switch {
		case shown.start != "":
			screen := strings.TrimSpace(tm("capture-pane", "-p",
				"-t", shown.id))
			s += fmt.Sprintf(" %q",
				screen[strings.LastIndex(screen, "\n")+1:])
		case shown.cmd != sh:
			s += " runs " + shown.cmd
		}
		return strings.TrimSpace(s) + "\n"
	}
	names := make([]string, 0, len(slots))
	for name := range slots {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		out += line(name, slots[name])
	}
	slices.SortFunc(none, func(a, b pane) int { return a.n - b.n })
	for _, p := range none {
		out += line("-", []pane{p})
	}
	if failed != "" {
		return failed
	}
	return out
}

// TestEnd: the face's end ends the frame, but for unsaved work or a command.
func TestEnd(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("no tmux")
	}
	studio := built(t)
	home, bin, dir := t.TempDir(), t.TempDir(), t.TempDir()
	plant(t, bin, map[string]string{"fm": stand})
	env := append(os.Environ(), "TMUX_PANE=", "HOME="+home,
		"PATH="+bin+":"+os.Getenv("PATH"))
	tm, ask, server := served(t, fmt.Sprintf("sys-end-%d", os.Getpid()),
		dir, env)
	note := filepath.Join(t.TempDir(), "frame")
	os.WriteFile(note, []byte(frame), 0o644)
	w := ""
	open := func() {
		if out := says(studio, server, "", dir, env, note); out != "" {
			t.Fatalf("studio: %s", out)
		}
		w = tm("show", "-gv", "@studio")
	}
	keys := func(slot string, keys ...string) func() {
		return func() {
			tm(append([]string{"send-keys", "-t",
				shows(tm, w, slot)}, keys...)...)
		}
	}
	unsaved := func() {
		p := filepath.Join(home, ".config", "sys", "unsaved", w)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("/a/file\n"), 0o644)
	}
	for i, s := range []struct {
		do   func()
		want string
	}{
		{open, laid},
		{keys("fm", "C-d"), ""},
		{open, laid},
		{keys("shell", "exit", "Enter"), `eye: fm
fm: *fm top bottom left "in fm"
view: *source outline [source outline] top bottom right "in view source"
`},
		{func() { unsaved(); keys("fm", "C-d")() }, `eye: view
view: *source outline [source outline] top bottom left right "in view source"
`},
		{open, laid},
		{keys("shell", "sleep 100", "Enter"), `eye: fm
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right runs sleep
view: *source outline [source outline] top right "in view source"
`},
		{keys("fm", "C-d"), `plain
eye: -
-: top bottom left right runs sleep
`},
	} {
		s.do()
		what := func() string { return held(ask, w, dir) }
		if got := holds(what, s.want); got != s.want {
			t.Fatalf("step %d: got\n%s\nwant\n%s", i, got, s.want)
		}
	}
}

// TestMouse: a click on a word opens, pastes or runs it, where it belongs.
func TestMouse(t *testing.T) {
	for _, b := range []string{"tmux", "9"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skip("no " + b)
		}
	}
	studio := built(t)
	home, bin, work := t.TempDir(), t.TempDir(), t.TempDir()
	scripts(t, bin, "bracket", "c", "e", "m", "o", "p", "pause", "spawn")
	os.Symlink(studio, filepath.Join(bin, "studio"))
	plant(t, bin, map[string]string{"fm": stand, "ed": stand})
	plant(t, work, map[string]string{"note": note,
		"view/README": view["README"],
		"build":       "#!/bin/sh\ntouch built\n"})
	env := append(os.Environ(), "TMUX_PANE=", "HOME="+home,
		"PROMPT_COMMAND=", "PS1=$ ", "EDITOR=ed",
		"PATH="+bin+":"+os.Getenv("PATH"))
	tm, ask, server := served(t, fmt.Sprintf("sys-mouse-%d",
		os.Getpid()), work, env)
	f := filepath.Join(t.TempDir(), "frame")
	os.WriteFile(f, []byte(frame), 0o644)
	if out := says(studio, server, "", work, env, f); out != "" {
		t.Fatalf("studio: %s", out)
	}
	w := tm("show", "-gv", "@studio")
	shell := shows(tm, w, "shell")
	if !settle(func() bool {
		return strings.Contains(tm("capture-pane", "-p", "-t", shell),
			"$")
	}) {
		t.Fatal("the shell shows no prompt")
	}
	// click is a button on a word in a slot's pane, as tmux/conf hands it
	// on: p's right, -a its middle, -c its left, which alone selects
	click := func(slot, word string, mode ...string) func() {
		return func() {
			p := shows(tm, w, slot)
			if slices.Contains(mode, "-c") {
				tm("select-pane", "-t", p)
			}
			tm("set-option", "-p", "-t", p, "@p", word)
			tm("run-shell", strings.Join(append([]string{"p", p},
				mode...), " "))
		}
	}
	keys := func(keys ...string) func() {
		return func() {
			tm(append([]string{"send-keys", "-t", shell},
				keys...)...)
		}
	}
	// o is the shell's o on build
	o := func() {
		c := exec.Command(filepath.Join(bin, "o"), "./build")
		c.Dir, c.Env = work, append(env, "TMUX="+server,
			"TMUX_PANE="+shell, "STUDIO=")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("o: %v: %s", err, out)
		}
	}
	// outside is a right click on note in a window of no frame
	outside := func() {
		w = tm("new-window", "-P", "-F", "#{window_id}", "-c", work)
		click("", "note")()
	}
	// seen is what holds: the window, the log, whether build ran, and
	// whether note's path is at the shell's prompt, which is its own
	built := filepath.Join(work, "built")
	seen := func() string {
		s := held(ask, w, work) + strings.ReplaceAll(logged(home),
			work+"/", "")
		if _, err := os.Stat(built); err == nil {
			s += "build ran\n"
		}
		if strings.Contains(tm("capture-pane", "-pJ", "-t", shell),
			filepath.Join(work, "note")) {
			s += "note at the shell\n"
		}
		return s
	}
	for i, s := range []struct {
		do   func()
		want string
	}{
		{click("shell", "note"), `eye: view
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right
view: *source outline [source outline] top right "in view source"
log: e note
`},
		{click("shell", "view,"), `eye: fm
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right
view: *source outline [source outline] top right "in view source"
log: e note | o view
`},
		{click("shell", "./build"), `eye: view
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right
view: *source outline [source outline] top right "in view source"
log: e note | o view | e build
`},
		{click("view", "note", "-a"), `eye: shell
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right
view: *source outline [source outline] top right "in view source"
log: o view | e build | e note
note at the shell
`},
		{keys("C-u", "clear", "Enter", "sleep 100", "Enter"),
			`eye: shell
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right runs sleep
view: *source outline [source outline] top right "in view source"
log: o view | e build | e note
`},
		{click("view", "note", "-a"), `eye: shell
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right runs sleep
view: *source outline [source outline] top right "in view source"
log: o view | e build | e note
`},
		{o, `eye: shell
fm: *fm top left "in fm"
shell: shell *2 [1 2 + ×] bottom left right "[continue]"
view: *source outline [source outline] top right "in view source"
log: o view | e note | o build
build ran
`},
		{func() {
			click("view", "./build", "-a")()
			click("view", "./build", "-c")()
		}, `eye: view
fm: *fm top left "in fm"
shell: shell *2 [1 2 + ×] bottom left right "[continue]"
view: *source outline [source outline] top right "in view source"
log: o view | e note | o build
build ran
`},
		{outside, `plain
eye: -
-: top left right
-: bottom left right "in"
log: o view | o build | e note
build ran
`},
	} {
		s.do()
		if got := holds(seen, s.want); got != s.want {
			t.Errorf("step %d: got\n%s\nwant\n%s", i, got, s.want)
		}
	}
}
