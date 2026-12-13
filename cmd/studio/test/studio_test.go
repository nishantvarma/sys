// Package test runs studio as its hosts do: the frame on a tmux server of
// the test's own.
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

// studio is the program built from this tree once for all the tests, in a
// tree of their own with sys's frame beside its bin, where studio finds it
// (`cmd/studio/4-main/01-root.go`).
var studio string

// TestMain builds studio and runs the tests as from a terminal in no
// frame, wherever they are run: the $STUDIO and $STUDIO_WINDOW that gio's
// window tells its programs would send studio's verbs to the window, not
// to the test's tmux server.
func TestMain(m *testing.M) {
	os.Unsetenv("STUDIO")
	os.Unsetenv("STUDIO_WINDOW")
	dir, err := os.MkdirTemp("", "studio")
	if err == nil {
		studio, err = build(dir)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	m.Run()
	os.RemoveAll(dir)
}

// build tangles studio and compiles it into dir's bin, as ./build does,
// links sys's frame beside it, and returns studio's path.
func build(dir string) (string, error) {
	tangle := filepath.Join(dir, "tangle")
	bin := filepath.Join(dir, "bin", "studio")
	for _, c := range [][]string{
		{"../../tangle", "go", "build", "-o", tangle, "main.go"},
		{"..", tangle},
		{"..", "go", "build", "-o", bin, "main.go"},
	} {
		cmd := exec.Command(c[1], c[2:]...)
		cmd.Dir = c[0]
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("%s: %v\n%s",
				strings.Join(c[1:], " "), err, out)
		}
	}
	frame, err := filepath.Abs(filepath.Join("..", "frame"))
	if err == nil {
		err = os.MkdirAll(filepath.Join(dir, "cmd", "studio"), 0o755)
	}
	if err == nil {
		err = os.Symlink(frame,
			filepath.Join(dir, "cmd", "studio", "frame"))
	}
	return bin, err
}

// scripts copies the sys scripts named from sh/ into bin, as ./build does.
func scripts(t *testing.T, bin string, names ...string) {
	t.Helper()
	for _, f := range names {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "sh", f))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(bin, f), b, 0o755)
	}
}

// stubs plants the programs of stubs/ in dir, as copied does, and says in
// $ASKED, the file returned, where those that write down what they are
// asked write it.
func stubs(t *testing.T, dir string, names ...string) string {
	t.Helper()
	asked := filepath.Join(t.TempDir(), "asked")
	t.Setenv("ASKED", asked)
	copied(t, dir, names...)
	return asked
}

// copied plants the programs of stubs/ in dir, each "name", or "name=file"
// for a file of another name, a name with no file being a copy of told.
func copied(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		file := name
		if n, f, ok := strings.Cut(name, "="); ok {
			name, file = n, f
		}
		b, err := os.ReadFile(filepath.Join("stubs", file))
		if os.IsNotExist(err) {
			b, err = os.ReadFile("stubs/told")
		}
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, name), b, 0o755)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

// plant writes files under dir, making their folders; a file that starts
// #! is made to run.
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

// same fails t, saying what it was and got and want, where they differ.
func same(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got\n%s\nwant\n%s", what, got, want)
	}
}

// lines is a text of these rows, one a line, without a last newline.
func lines(rows ...string) string { return strings.Join(rows, "\n") }

// holds waits up to a few seconds for what to say want, and returns what
// it says a while after, so that a want that does not stay fails. A hook
// or a click's script may act late.
func holds(what func() string, want string) string {
	settle(func() bool { return what() == want })
	time.Sleep(300 * time.Millisecond)
	return what()
}

// step is a thing done, and what comes to hold after it.
type step struct {
	do   func()
	want string
}

// walk does each step in turn, and stops at one whose want does not hold.
func walk(t *testing.T, now func() string, steps []step) {
	t.Helper()
	for i, s := range steps {
		s.do()
		if got := holds(now, s.want); got != s.want {
			t.Fatalf("step %d: got\n%s\nwant\n%s", i, got, s.want)
		}
	}
}

// note is the case carried through, doc/design/view in its own words, as ol's
// tests have it (`cmd/ol/test/lens_test.go:/const note/`): a title, and a
// section of a paragraph and a row.
const note = `view: a program and its view

Messages
  plain data, a line each
  to the view  draw, ask
`

// frame is studio's own (`cmd/studio/frame`), each program a stand-in that
// says its slot and waits: the lens view, its source and its render; fm,
// the face; and the shell, the panel.
const frame = `studio: the lens view, fm, and the terminals
view
  source   sh -c 'echo in $STUDIO source; exec cat'
  render   sh -c 'echo in $STUDIO render; exec cat'
fm         fm -f
shell
`

// laid is frame as held says it once laid out, fm with the eye.
const laid = `eye: fm
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: *source render [source render] top "in view source"
`

// served starts a tmux server of the test's own on socket sock, its
// session main 200 by 50 in dir, and kills it when the test ends. ask
// runs a command on it as a program in it does, tm does the same but
// fails the test where tmux fails, and server names it as $TMUX does.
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

func shows(tm func(args ...string) string, w, slot string) string {
	return tm("list-panes", "-t", w, "-f", "#{==:#{@slot},"+slot+"}",
		"-F", "#{pane_id}")
}

// styles are tmux's #[...], which a tab line is drawn in.
var styles = regexp.MustCompile(`#\[[^\]]*\]`)

// held is window w as tmux holds it: plain, once it is no frame's, and the
// slot with the eye, zoomed where its pane fills the window; then a line a
// slot, by name, and "-" for a pane in none, with its tabs in the order
// made, * on each the window shows. For
// the last of those it adds the names on the border over it; the sides of
// the window it touches, left and right only where the slot shows more
// than one pane, for the layout across is TestEnd's; its folder, when it
// is not dir; and in quotes what a program said last, or for a shell the
// command it runs. A window gone holds nothing, and one that changes as
// it is read gives what tmux says, for the caller to read again.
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
			"#{pane_start_command}\t"+
			"#{?window_zoomed_flag, zoomed,}\t"+
			"#{pane_active}"), "\n") {
		f := strings.Split(l, "\t")
		if len(f) < 11 || f[1] != w && f[2] != w {
			continue
		}
		n, _ := strconv.Atoi(strings.TrimPrefix(f[0], "%"))
		p := pane{n, f[0], f[1], f[4], strings.TrimSpace(f[5]), f[6],
			f[7], f[8], f[1] == w && f[10] == "1"}
		slot := f[3]
		if slot == "" {
			slot, none = "-", append(none, p)
		} else {
			slots[slot] = append(slots[slot], p)
		}
		if p.eye {
			eye = slot + f[9]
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
		s, shown, n := name+":", pane{}, 0
		for _, p := range ps {
			mark := " "
			if p.win == w {
				mark, shown, n = " *", p, n+1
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
		sides := strings.Fields(shown.sides)
		if n == 1 {
			sides = slices.DeleteFunc(sides, func(x string) bool {
				return x == "left" || x == "right"
			})
		}
		s += " " + strings.Join(sides, " ")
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
	home, bin, dir := t.TempDir(), t.TempDir(), t.TempDir()
	copied(t, bin, "fm=stand")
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
		p := filepath.Join(home, ".local/state/sys", "unsaved", w)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("/a/file\n"), 0o644)
	}
	now := func() string { return held(ask, w, dir) }
	walk(t, now, []step{{open, laid}})
	// held leaves out where a slot of one pane stands across: here, once,
	// the frame's top holds fm, then the view, as the layout has them
	top := tm("list-panes", "-t", w, "-f", "#{pane_at_top}", "-F",
		"#{@slot}")
	if top != "fm\nview" {
		t.Fatalf("across the top: %q, want fm, then the view", top)
	}
	walk(t, now, []step{
		{keys("fm", "C-d"), ""},
		{open, laid},
		{keys("shell", "exit", "Enter"), `eye: fm
fm: *fm top bottom "in fm"
view: *source render [source render] top bottom "in view source"
`},
		{func() { unsaved(); keys("fm", "C-d")() }, `eye: view
view: *source render [source render] top bottom "in view source"
`},
		{open, laid},
		{keys("shell", "sleep 100", "Enter"), `eye: fm
fm: *fm top "in fm"
shell: *shell [1 +] bottom runs sleep
view: *source render [source render] top "in view source"
`},
		{keys("fm", "C-d"), `plain
eye: -
-: top bottom runs sleep
`},
	})
}

// TestMouse: a click on a word opens, pastes or runs it, where it belongs.
func TestMouse(t *testing.T) {
	for _, b := range []string{"tmux", "9"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skip("no " + b)
		}
	}
	home, bin, work := t.TempDir(), t.TempDir(), t.TempDir()
	scripts(t, bin, "bracket", "c", "e", "m", "o", "p", "pause", "spawn")
	os.Symlink(studio, filepath.Join(bin, "studio"))
	opened := stubs(t, bin, "fm=stand", "ed=stand", "zathura")
	copied(t, work, "build")
	plant(t, work, map[string]string{"note": note, "note.pdf": "",
		"view/README": "view: a program and its view\n"})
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
	// alone is a middle click on note in a window of no frame, on its
	// one pane, a shell
	alone := func() {
		w = tm("new-window", "-P", "-F", "#{window_id}", "-c", work)
		shell = tm("display", "-p", "-t", w, "#{pane_id}")
		click("", "note", "-a")()
	}
	// outside is a right click on note there, its prompt cleared
	outside := func() {
		keys("C-u")()
		click("", "note")()
	}
	// beside is a middle click on note in the pane ed opened in
	beside := func() {
		p := tm("display", "-p", "-t", w, "#{pane_id}")
		tm("set-option", "-p", "-t", p, "@p", "note")
		tm("run-shell", "p "+p+" -a")
	}
	// window is a middle click on note in a window beside the terminal,
	// ed -w's, which runs in no pane: p -a alone
	window := func() {
		c := exec.Command(filepath.Join(bin, "p"), "-a", "note")
		c.Dir, c.Env = work, append(env, "TMUX="+server, "STUDIO=")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("p -a: %v: %s", err, out)
		}
	}
	// seen is what holds: the window, the log, whether build ran,
	// whether note.pdf's viewer opened it and whether cur went there, and
	// whether note's path is at the shell's prompt, which is its own
	built := filepath.Join(work, "built")
	seen := func() string {
		s := held(ask, w, work) + strings.ReplaceAll(logged(home),
			work+"/", "")
		if _, err := os.Stat(built); err == nil {
			s += "build ran\n"
		}
		if _, err := os.Stat(opened); err == nil {
			s += "note.pdf opened\n"
		}
		curs, _ := filepath.Glob(filepath.Join(home,
			".local/state/sys/cur", "*"))
		for _, f := range curs {
			if b, _ := os.ReadFile(f); strings.Contains(string(b),
				"note.pdf") {
				s += "cur is note.pdf\n"
			}
		}
		if strings.Contains(tm("capture-pane", "-pJ", "-t", shell),
			filepath.Join(work, "note")) {
			s += "note at the shell\n"
		}
		return s
	}
	walk(t, seen, []step{
		{click("shell", "note"), `eye: view
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: *source render [source render] top "in view source"
log: e note
`},
		{click("shell", "view,"), `eye: fm
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: *source render [source render] top "in view source"
log: e note
`},
		{click("shell", "./build"), `eye: view
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: *source render [source render] top "in view source"
log: e note | e build
`},
		{click("view", "note", "-a"), `eye: shell
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: *source render [source render] top "in view source"
log: e note | e build
note at the shell
`},
		{keys("C-u", "clear", "Enter", "sleep 100", "Enter"),
			`eye: shell
fm: *fm top "in fm"
shell: *shell [1 +] bottom runs sleep
view: *source render [source render] top "in view source"
log: e note | e build
`},
		{click("view", "note", "-a"), `eye: shell
fm: *fm top "in fm"
shell: *shell [1 +] bottom runs sleep
view: *source render [source render] top "in view source"
log: e note | e build
`},
		{o, `eye: shell
fm: *fm top "in fm"
shell: shell *%6 [1 2 + ×] bottom "[continue]"
view: *source render [source render] top "in view source"
log: e note | e build
build ran
`},
		{func() {
			click("view", "./build", "-a")()
			click("view", "./build", "-c")()
		}, `eye: view
fm: *fm top "in fm"
shell: shell *%6 [1 2 + ×] bottom "[continue]"
view: *source render [source render] top "in view source"
log: e note | e build
build ran
`},
		{click("shell", "note.pdf"), `eye: view
fm: *fm top "in fm"
shell: shell *%6 [1 2 + ×] bottom "[continue]"
view: *source render [source render] top "in view source"
log: e note | e build
build ran
note.pdf opened
`},
		{alone, `plain
eye: -
-: top bottom
log: e note | e build
build ran
note.pdf opened
note at the shell
`},
		{outside, `plain
eye: -
-: top
-: bottom "in"
log: e note | e build | e note
build ran
note.pdf opened
`},
		{beside, `plain
eye: -
-: top
-: bottom "in"
log: e note | e build | e note
build ran
note.pdf opened
note at the shell
`},
		{func() { keys("C-u")() }, `plain
eye: -
-: top
-: bottom "in"
log: e note | e build | e note
build ran
note.pdf opened
`},
		{window, `plain
eye: -
-: top
-: bottom "in"
log: e note | e build | e note
build ran
note.pdf opened
note at the shell
`},
	})
}
