// Package test drives fm as a host does, through its stream (fm -s):
// keys go in as JSON lines and what it shows comes back, so a check reads
// what a person would see, and the folder it changed.
package test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/tty"
	"sys/lib/vt"
)

// canon is the folder each test stands in, or part of it, a course's:
// numbered rows first and in their order, a folder among the files, then
// folders, then files
// (`cmd/fm/cheatsheet:/A name that starts with a number/`). tail is its rows
// past the numbered ones, as fm lists them.
var canon = []string{"01-lecture", "02-lab/", "03-exam", "notes/",
	"readings", "syllabus"}

const tail = " notes readings syllabus"

// built is fm made from this tree as ./build makes it, tangled and then
// compiled once for all the tests, in a folder removed after them.
var built string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fm")
	if err == nil {
		built, err = build(dir, "fm")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	m.Run()
	os.RemoveAll(dir)
}

// build tangles a program of this tree and compiles it into dir, as
// ./build does, and returns its path.
func build(dir, name string) (string, error) {
	tangle, bin := filepath.Join(dir, "tangle"), filepath.Join(dir, name)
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
	return bin, nil
}

// made is a folder holding names as ls -F writes them: a folder's ends in
// /, a link's, to nowhere, in @, and a file's, empty, in neither; a name
// under a folder makes the folder too.
func made(t *testing.T, names ...string) string {
	dir := t.TempDir()
	for _, n := range names {
		p := filepath.Join(dir, strings.TrimRight(n, "/@"))
		os.MkdirAll(filepath.Dir(p), 0o755)
		switch {
		case strings.HasSuffix(n, "/"):
			os.Mkdir(p, 0o755)
		case strings.HasSuffix(n, "@"):
			os.Symlink("nowhere", p)
		default:
			os.WriteFile(p, nil, 0o644)
		}
	}
	return dir
}

// holds is what dir holds, by name, as made takes it: ls -AF.
func holds(dir string) string {
	ents, _ := os.ReadDir(dir)
	var names []string
	for _, e := range ents {
		switch {
		case e.Type()&os.ModeSymlink != 0:
			names = append(names, e.Name()+"@")
		case e.IsDir():
			names = append(names, e.Name()+"/")
		default:
			names = append(names, e.Name())
		}
	}
	return strings.Join(names, " ")
}

// read is the text of the file at p, empty when there is none.
func read(p string) string {
	b, _ := os.ReadFile(p)
	return string(b)
}

// until is whether ok comes to hold within five seconds.
func until(ok func() bool) bool {
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		if ok() {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return ok()
}

// stand is a PATH whose first folder holds stand-ins, each a name and the
// sh it runs, and a zoxide that does nothing, for every cd tells zoxide,
// and the real one would write in a home the test removes.
func stand(t *testing.T, sh map[string]string) string {
	bin := t.TempDir()
	for name, body := range sh {
		os.WriteFile(filepath.Join(bin, name),
			[]byte("#!/bin/sh\n"+body+"\n"), 0o755)
	}
	os.WriteFile(filepath.Join(bin, "zoxide"), []byte("#!/bin/sh\n"),
		0o755)
	return "PATH=" + bin + ":" + os.Getenv("PATH")
}

// reads keeps what is written on a terminal, from its pty's other end:
// all is what it has kept so far.
func reads(pty *os.File) (all func() string) {
	var mu sync.Mutex
	var kept strings.Builder
	go func() {
		for b := make([]byte, 4096); ; {
			n, err := pty.Read(b)
			mu.Lock()
			kept.Write(b[:n])
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		return kept.String()
	}
}

// command is fm run with args as every test runs it: in a home of its
// own, outside tmux and any frame, with zoxide stood in for (stand),
// unless env, put last in its environment, says otherwise.
func command(t *testing.T, env []string, args ...string) *exec.Cmd {
	c := exec.Command(built, args...)
	c.Env = append(os.Environ(), "HOME="+t.TempDir(), "TMUX_PANE=",
		"STUDIO=", stand(t, nil))
	c.Env = append(c.Env, env...)
	return c
}

// ended is fm's foot once it has ended, and shows nothing more.
const ended = "(ended)"

// fm is fm -s on dir, and a way to press a key in it (started).
func fm(t *testing.T, dir string, env ...string) func(key,
	row string) (string, string) {
	press, _ := started(t, []string{"-s", dir}, dir, false, env...)
	return press
}

// started is fm run with args, outside a frame unless env says one, and a
// way to press a key on a row, named from dir, or on the cursor's: it
// answers with what fm shows next, its rows in order, the cursor's
// marked >, and its foot, the bottom line, its word and then its state,
// or what it asks. A key that starts with = answers with the rest,
// typed. With cons fm's error and controlling terminal are a pty, its
// console, as gio's frame gives one (vt.Start), and its other end comes
// back too.
func started(t *testing.T, args []string, dir string, cons bool,
	env ...string) (func(key, row string) (string, string), *os.File) {
	c := command(t, env, args...)
	in, _ := c.StdinPipe()
	out, _ := c.StdoutPipe()
	var pty *os.File
	if cons {
		f, err := vt.Start(c, 80, 24)
		if err != nil {
			t.Fatal(err)
		}
		pty = f
	} else if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if pty != nil {
			pty.Close() // hangs up first: a child may wait there
		}
		in.Close()
		c.Wait()
	})
	dec := json.NewDecoder(bufio.NewReader(out))
	enc := json.NewEncoder(in)
	rows := ""
	shown := func() (string, string) {
		var m struct {
			Draw struct {
				Tree   outline.Node
				Status string
				State  []string
			}
			Ask *struct{ Prompt string }
		}
		switch err := dec.Decode(&m); {
		case err == io.EOF:
			return "", ended
		case err != nil:
			t.Fatal(err)
		case m.Ask != nil:
			return rows, m.Ask.Prompt
		}
		var rs []string
		for _, k := range m.Draw.Tree.Kids {
			if k.Cur {
				rs = append(rs, ">"+k.Text)
			} else {
				rs = append(rs, k.Text)
			}
		}
		rows = strings.Join(rs, " ")
		return rows, strings.TrimSpace(m.Draw.Status + "  " +
			strings.Join(m.Draw.State, " "))
	}
	shown()
	return func(key, row string) (string, string) {
		if typed, ok := strings.CutPrefix(key, "="); ok {
			enc.Encode(map[string]map[string]any{
				"answer": {"text": typed, "ok": true}})
			return shown()
		}
		k := outline.Key{Name: key}
		if row != "" {
			k.Node = filepath.Join(dir, row)
		}
		enc.Encode(map[string]outline.Key{"key": k})
		return shown()
	}, pty
}

// step is a key pressed on a row, named from the folder, or on the
// cursor's, and what fm shows after: its rows, the cursor's marked >, and
// its foot.
type step struct{ key, row, rows, foot string }

// walk presses each step's key in turn, and says where what fm shows is
// not the step's.
func walk(t *testing.T, press func(key, row string) (string, string),
	steps []step) {
	t.Helper()
	for _, s := range steps {
		rows, foot := press(s.key, s.row)
		if rows != s.rows || foot != s.foot {
			t.Errorf("%s %s: %q %q, want %q %q", s.key, s.row,
				rows, foot, s.rows, s.foot)
		}
	}
}

// Shift-arrows swap a numbered row's number with its neighbour's.
func TestReorder(t *testing.T) {
	dir := made(t, canon...)
	walk(t, fm(t, dir), []step{
		{"", "01-lecture", ". .. >01-lecture 02-lab 03-exam" + tail,
			""},
		{"S-DOWN", "", ". .. 01-lab >02-lecture 03-exam" + tail, ""},
		{"S-DOWN", "", ". .. 01-lab 02-exam >03-lecture" + tail, ""},
		{"S-DOWN", "", ". .. 01-lab 02-exam >03-lecture" + tail,
			"not numbered: notes"},
		{"S-UP", "", ". .. 01-lab >02-lecture 03-exam" + tail, ""},
		{"S-UP", "", ". .. >01-lecture 02-lab 03-exam" + tail, ""},
	})
	want := "01-lecture 02-lab/ 03-exam notes/ readings syllabus"
	if got := holds(dir); got != want {
		t.Errorf("the folder holds %q, want %q", got, want)
	}
}

// A swap goes through a third name; a name held, or a number shared, stops it.
func TestReorderNames(t *testing.T) {
	for _, c := range []struct {
		names             []string
		rows, foot, holds string
	}{
		{[]string{"01-lecture", "02-lecture/"},
			". .. 01-lecture >02-lecture", "",
			"01-lecture/ 02-lecture"},
		{[]string{"01-lab", "02-exam", "02-lab"},
			". .. >01-lab 02-exam 02-lab", "taken: 02-lab",
			"01-lab 02-exam 02-lab"},
		{[]string{"01-lab", "02-exam", "02-lab@"},
			". .. >01-lab 02-exam 02-lab", "taken: 02-lab",
			"01-lab 02-exam 02-lab@"},
		{[]string{"01-lab", "01-lecture"}, ". .. >01-lab 01-lecture",
			"the same number: 01-lab 01-lecture",
			"01-lab 01-lecture"},
	} {
		dir := made(t, c.names...)
		press := fm(t, dir)
		press("", c.names[0])
		rows, foot := press("S-DOWN", "")
		if rows != c.rows || foot != c.foot || holds(dir) != c.holds {
			t.Errorf("%s: %q %q %q, want %q %q %q", c.names, rows,
				foot, holds(dir), c.rows, c.foot, c.holds)
		}
	}
}

// . and .. stand on top, the cursor past them, and . shows dotfiles too.
func TestDots(t *testing.T) {
	press := fm(t, made(t, append(canon, ".gitignore")...))
	walk(t, press, []step{
		{"", "", ". .. >01-lecture 02-lab 03-exam" + tail, ""},
		{"", "readings", ". .. 01-lecture 02-lab 03-exam notes" +
			" >readings syllabus", ""},
		{".", "", ". .. 01-lecture 02-lab 03-exam notes .gitignore" +
			" >readings syllabus", "dotfiles"},
	})
}

// In a frame q asks first, naming a file ed holds unsaved; else it ends fm.
func TestQuit(t *testing.T) {
	dir := made(t, "readings")
	note := filepath.Join(dir, "readings")
	asks := "unsaved in ed: readings — q again to discard"
	for _, c := range []struct {
		slot       string
		unsaved    bool // ed holds readings unsaved
		keys, feet []string
		left       string // the window's unsaved folder after
	}{
		{"fm", true, []string{"q", "j", "q", "q"},
			[]string{asks, "", asks, ended}, ""},
		{"", true, []string{"q"}, []string{ended}, "none"},
		{"fm", false, []string{"q", "j", "q", "q"},
			[]string{"q again to quit", "", "q again to quit",
				ended}, ""},
	} {
		home := t.TempDir()
		folder := filepath.Join(home, ".local/state/sys/unsaved")
		os.MkdirAll(folder, 0o755)
		if c.unsaved {
			os.WriteFile(filepath.Join(folder, "none"),
				[]byte(note+"\n"), 0o644)
		}
		press := fm(t, dir, "HOME="+home, "STUDIO="+c.slot)
		var feet []string
		for _, k := range c.keys {
			_, foot := press(k, "")
			feet = append(feet, foot)
		}
		if left := holds(folder); !slices.Equal(feet, c.feet) ||
			left != c.left {
			t.Errorf("%q %t: %q, %q left; want %q, %q", c.slot,
				c.unsaved, feet, left, c.feet, c.left)
		}
	}
}

// Backspace or left, or a key on a folder above, goes up, on the folder
// left; right goes in, as enter does.
func TestUp(t *testing.T) {
	dir := made(t, append(canon, "02-lab/01-lecture", "02-lab/notes/")...)
	walk(t, fm(t, filepath.Join(dir, "02-lab", "notes")), []step{
		{"BACKSPACE", "", ". .. 01-lecture >notes", ""},
		{"", "../..", ". .. 01-lecture >02-lab 03-exam" + tail, ""},
		{"RIGHT", "", ". .. 01-lecture >notes", ""},
		{"LEFT", "", ". .. 01-lecture >02-lab 03-exam" + tail, ""},
	})
}

// With no argument, and cur no path, fm opens the folder it is run in.
func TestHere(t *testing.T) {
	dir := made(t, canon...)
	was, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(was)
	press, _ := started(t, []string{"-s"}, dir, false,
		stand(t, map[string]string{"c": "echo https://example.org"}))
	walk(t, press, []step{
		{"", "", ". .. >01-lecture 02-lab 03-exam" + tail, ""},
	})
}

// With -f fm goes to the row cur names, standing in the folder that
// holds it, and says its row unless cur names it. ' pins a row, and Tab
// goes to it, or, on it or with none pinned, to the row before.
func TestFollow(t *testing.T) {
	dir, home := made(t, "notes/readings", "notes/syllabus", "readings"),
		t.TempDir()
	os.Symlink("notes", filepath.Join(dir, "link"))
	cur := filepath.Join(home, ".local/state/sys", "cur", "none")
	os.MkdirAll(filepath.Dir(cur), 0o755)
	say := func(row string) {
		os.WriteFile(cur, []byte(filepath.Join(dir, row)+"\n"), 0o644)
	}
	press, _ := started(t, []string{"-s", "-f", dir}, dir, false,
		"HOME="+home)
	// the cursor on notes and on readings, fm in dir, and on the
	// syllabus, fm in notes; line3 is a line of the syllabus, and pinned
	// what fm's foot says while the syllabus is pinned
	const onNotes = ". .. link >notes readings"
	const onReadings = ". .. link notes >readings"
	const onSyllabus = ". .. readings >syllabus"
	const line3, pinned = "notes/syllabus:3", "mark:syllabus"
	// a wake that moves fm draws, and a key draws where a wake would not
	for _, c := range []struct{ said, key, rows, cur, foot string }{
		{line3, "RESIZE", onSyllabus, line3, ""},
		{"notes", "RESIZE", onNotes, "notes", ""},
		{"link", "", onNotes, "link", ""},
		{"gone", "", onNotes, "gone", ""},
		{"", "FOCUS", onNotes, "notes", ""},
		{line3, "BLUR", onSyllabus, line3, ""},
		{"", "FOCUS", onSyllabus, line3, ""},
		{"", "'", onSyllabus, line3, pinned},
		{"readings", "RESIZE", onReadings, "readings", pinned},
		{"", "TAB", onSyllabus, "notes/syllabus", pinned},
		{"", "TAB", onReadings, "readings", pinned},
		{"", "'", onReadings, "readings", ""},
		{"", "TAB", onSyllabus, "notes/syllabus", ""},
	} {
		if c.said != "" {
			say(c.said)
		}
		rows, foot := press(c.key, "")
		now, want := read(cur), filepath.Join(dir, c.cur)+"\n"
		if rows != c.rows || foot != c.foot || now != want {
			t.Errorf("%s %s: %q %q, cur %q; want %q %q, %q",
				c.said, c.key, rows, foot, now, c.rows, c.foot,
				want)
		}
	}
	say("notes/readings")
	rows, foot := fm(t, dir, "HOME="+home)("", "")
	if want := ". .. >link notes readings"; rows != want || foot != "" {
		t.Errorf("without -f: %q %q, want %q", rows, foot, want)
	}
}

// d says what it would delete, and only d again deletes it, as acme's Del
// does: another key takes it back. On fm's own terminal, where the view
// keeps keys of its own, y among them, d again reaches fm as well.
func TestDelete(t *testing.T) {
	dir := made(t, canon...)
	rows := ". .. 01-lecture 02-lab 03-exam notes >readings syllabus"
	asks := "readings — d again to delete"
	walk(t, fm(t, dir), []step{
		{"", "readings", rows, ""},
		{"d", "", rows, asks},
		{"u", "", rows, ""},
		{"d", "", rows, asks},
		{"d", "", ". .. 01-lecture 02-lab 03-exam notes" +
			" >syllabus", ""},
	})
	dir = made(t, canon...)
	pty, _ := terminal(t, dir)
	pty.Write([]byte("jjjjdd")) // the cursor past . and .., to readings
	gone := func() bool {
		_, err := os.Stat(filepath.Join(dir, "readings"))
		return os.IsNotExist(err)
	}
	if !until(gone) {
		t.Errorf("jjjjdd on its terminal left %q", holds(dir))
	}
}

// A paste onto a taken name asks for another; only that name again overwrites.
func TestClash(t *testing.T) {
	dir := made(t, "notes/readings", "readings")
	os.WriteFile(filepath.Join(dir, "readings"), []byte("old"), 0o644)
	os.WriteFile(filepath.Join(dir, "notes", "readings"), []byte("new"),
		0o644)
	press := fm(t, filepath.Join(dir, "notes"))
	press("c", "")
	press("BACKSPACE", "")
	for _, c := range []struct{ typed, rows, readings, syllabus string }{
		{"", ". .. >notes readings", "old", ""},
		{"syllabus", ". .. notes readings >syllabus", "old", "new"},
		{"readings", ". .. notes >readings syllabus", "new", "new"},
	} {
		_, asked := press("p", "")
		rows, foot := press("="+c.typed, "")
		readings := read(filepath.Join(dir, "readings"))
		syllabus := read(filepath.Join(dir, "syllabus"))
		if asked != "readings is taken, name: " || rows != c.rows ||
			foot != "cp:1" || readings != c.readings ||
			syllabus != c.syllabus {
			t.Errorf("%q: %q, %q %q, %q %q; want %q, cp:1, %q %q",
				c.typed, asked, rows, foot, readings, syllabus,
				c.rows, c.readings, c.syllabus)
		}
	}
}

// A prompt is painted again on the bottom line of the pane resized.
func TestPromptResize(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("no tmux")
	}
	fm, dir, path := built, made(t, "readings"), stand(t, nil)
	sock := fmt.Sprintf("sys-fm-%d", os.Getpid())
	tm := func(args ...string) string {
		t.Helper()
		c := exec.Command("tmux", append([]string{"-L", sock, "-f",
			"/dev/null"}, args...)...)
		c.Env = append(os.Environ(), "TMUX=", "TMUX_PANE=",
			"HOME="+t.TempDir(), path)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %s: %v: %s", strings.Join(args, " "),
				err, out)
		}
		return strings.TrimRight(string(out), "\n ")
	}
	tm("new-session", "-d", "-x", "80", "-y", "12", fm+" "+dir)
	t.Cleanup(func() { tm("kill-server") })
	bottom := func() string { // the pane's last row, blank or not
		h, _ := strconv.Atoi(tm("display", "-p", "#{pane_height}"))
		at := strconv.Itoa(h - 1)
		return strings.TrimSpace(tm("capture-pane", "-p", "-S", at,
			"-E", at))
	}
	// the pane's head holds the folder's path, which no test knows
	if !until(func() bool {
		return strings.Contains(tm("capture-pane", "-p"), " readings")
	}) {
		t.Fatal("fm never drew its folder")
	}
	for _, c := range []struct {
		do     []string
		bottom string
	}{
		{[]string{"send-keys", "/"}, "/"},
		{[]string{"resize-window", "-y", "24"}, "/"},
	} {
		tm(c.do...)
		if !until(func() bool { return bottom() == c.bottom }) {
			t.Errorf("%s: the bottom line is %q, want %q", c.do,
				bottom(), c.bottom)
		}
	}
}

// Without a terminal ? shows fm's keys as rows, and a pick says it needs one.
func TestWindowed(t *testing.T) {
	press := fm(t, made(t, "readings", "syllabus"),
		stand(t, map[string]string{"f": "echo syllabus"}))
	// one row: the rest are the key table's, `cmd/fm/3-main/10-bind.go`
	row, help := "?        help", "Shortcuts: esc closes  help"
	rows, foot := press("?", "")
	if !strings.Contains(" "+rows+" ", " "+row+" ") || foot != help {
		t.Errorf("?: %q %q, want a row %q, %q", rows, foot, row, help)
	}
	walk(t, press, []step{
		{"ESC", "", ". .. >readings syllabus", ""},
		{"f", "", ". .. >readings syllabus",
			"pick: needs the terminal"},
	})
}

// Given a console, what fm runs runs there, and fm draws once it is done,
// on what a finder picked, in its folder; right reads a file, and opens none.
func TestConsole(t *testing.T) {
	dir := made(t, "readings", "notes/syllabus")
	path := stand(t, map[string]string{
		"f": "echo notes/syllabus",
		"fzy": `list=$(cat); echo "fzy has $list" >/dev/tty; ` +
			`read pick </dev/tty; echo "$pick"`,
		"lint":  `echo "lint $*"`,
		"pause": "echo continue; read x",
		"r":     `echo "r $*"; read x`,
		"v":     `echo "v ran"; read x`,
	})
	press, pty := started(t, []string{"-s", dir}, dir, true, path)
	all := reads(pty)
	// the console's bytes hold its echo; fm's draws come down a pipe
	const onSyllabus = ". .. >syllabus"
	for _, c := range []struct {
		key   string
		shows []string // on the console, which then has typed
		typed string
		rows  string
	}{
		{"f", []string{"fzy has notes/syllabus"}, "notes/syllabus\n",
			onSyllabus},
		{"F", []string{
			"lint -f " + filepath.Join(dir, "notes/syllabus"),
			"continue"}, "\n", onSyllabus},
		{"RIGHT", []string{
			"r " + filepath.Join(dir, "notes/syllabus")}, "\n",
			onSyllabus},
		{"v", []string{"v ran"}, "\n", onSyllabus},
	} {
		drew := make(chan [2]string, 1)
		go func() {
			rows, foot := press(c.key, "")
			drew <- [2]string{rows, foot}
		}()
		for _, s := range c.shows {
			if !until(func() bool {
				return strings.Contains(all(), s)
			}) {
				t.Fatalf("%s: no %q on the console", c.key, s)
			}
		}
		select {
		case got := <-drew:
			t.Fatalf("%s: fm drew %q, nothing typed", c.key, got)
		case <-time.After(200 * time.Millisecond):
		}
		pty.Write([]byte(c.typed))
		select {
		case got := <-drew:
			if want := [2]string{c.rows, ""}; got != want {
				t.Errorf("%s: %q, want %q", c.key, got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: fm never drew again", c.key)
		}
	}
}

// A wake that changes nothing draws nothing: fm -f draws once a move.
func TestStill(t *testing.T) {
	dir, home := made(t, "readings"), t.TempDir()
	os.MkdirAll(filepath.Join(home, ".local/state/sys/cur"), 0o755)
	c := command(t, []string{"HOME=" + home}, "-s", "-f", dir)
	in, _ := c.StdinPipe()
	out, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); c.Wait() })
	lines := make(chan string)
	go func() {
		sc := bufio.NewScanner(out)
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	draws := func() int { // the draws fm makes till it is quiet
		n := 0
		for {
			select {
			case l, ok := <-lines:
				if !ok {
					return n
				}
				if strings.HasPrefix(l, `{"draw"`) {
					n++
				}
			case <-time.After(300 * time.Millisecond):
				return n
			}
		}
	}
	draws()
	readings := filepath.Join(dir, "readings")
	for _, c := range []struct {
		msg  string
		want int
	}{
		{`{"key":{"name":"FOCUS"}}`, 1},
		{`{"key":{"name":"","node":"` + readings + `"}}`, 1},
		{`{"size":{"w":80,"h":24}}`, 0}, // the size it has
		{`{"size":{"w":100,"h":30}}`, 1},
	} {
		io.WriteString(in, c.msg+"\n")
		if n := draws(); n != c.want {
			t.Errorf("%s: %d draws, want %d", c.msg, n, c.want)
		}
	}
}

// A paste on fm's terminal is text, never the keys its letters name: the dd in
// one deletes nothing, where dd typed after it does.
func TestPaste(t *testing.T) {
	dir := made(t, canon...)
	pty, all := terminal(t, dir)
	if !until(func() bool {
		return strings.Contains(all(), tty.PasteOn)
	}) {
		t.Fatal("fm asked for no fenced paste")
	}
	pty.Write([]byte("jjjj\x1b[200~dd\x1b[201~"))
	pty.Write([]byte("jdd")) // the row after readings, syllabus
	gone := func() bool {
		_, err := os.Stat(filepath.Join(dir, "syllabus"))
		return os.IsNotExist(err)
	}
	if !until(gone) {
		t.Errorf("jdd after the paste left %q", holds(dir))
	}
	if _, err := os.Stat(filepath.Join(dir, "readings")); err != nil {
		t.Errorf("a pasted dd deleted readings: %v", err)
	}
}

// terminal is fm on dir run on a terminal of its own, as from a shell: its
// pty, and what fm has written there so far (reads).
func terminal(t *testing.T, dir string) (*os.File, func() string) {
	c := command(t, nil, dir)
	pty, err := vt.Start(c, 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Process.Kill(); pty.Close(); c.Wait() })
	return pty, reads(pty)
}

// On its own terminal, keys that come together draw once; a file made shows.
func TestTerminal(t *testing.T) {
	dir := made(t, canon[:5]...)
	pty, all := terminal(t, dir)
	// written is what fm wrote from byte at on, once it has been quiet a
	// while: a terminal's bytes, which hold escapes no test spells
	written := func(at int) string {
		for n := -1; ; {
			time.Sleep(300 * time.Millisecond)
			s := all()
			if len(s) == n {
				return s[min(at, len(s)):]
			}
			n = len(s)
		}
	}
	if s := written(0); !strings.Contains(s, "readings") {
		t.Fatalf("fm drew no folder: %q", s)
	}
	at := len(all())
	pty.Write([]byte("jjj"))
	// the cursor's row starts with its margin lit, as view paints it
	lit := tty.Paint(" ", palette.Accent, palette.Bar, false)
	if n := strings.Count(written(at), lit); n != 1 {
		t.Errorf("jjj drew the cursor %d times, want 1", n)
	}
	at = len(all())
	os.WriteFile(filepath.Join(dir, "syllabus"), nil, 0o644)
	if s := written(at); !strings.Contains(s, "syllabus") {
		t.Errorf("syllabus made in the folder did not show: %q", s)
	}
}
