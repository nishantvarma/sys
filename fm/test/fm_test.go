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

	"sys/outline"
	"sys/vt"
)

// canon is the folder each test stands in, or the least of it: numbered
// rows first and in their order, a folder among files, then folders, then
// files (`fm/cheatsheet:/A name that starts with a number/`).
var canon = []string{"01-a", "02-b/", "03-c", "plain/", "README", "zz"}

// built is fm made from this tree, as ./build makes it: tangled, then
// compiled, into a folder of the test's own.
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
	run("..", "go", "build", "-o", filepath.Join(dir, "fm"), "main.go")
	return filepath.Join(dir, "fm")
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
// sh it runs, and zoxide, which a cd tells and which would write in a home
// the test takes away, writing nothing.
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
// answers with what fm shows next, its rows in order, the cursor's marked
// >, and its foot, the bottom line, its word and then its state, or what
// it asks. A key that starts with = answers with the rest, typed. With
// cons fm's error and controlling terminal are a pty, its console, as
// gio's frame gives one (vt.Start), and its other end comes back too.
func started(t *testing.T, args []string, dir string, cons bool,
	env ...string) (func(key, row string) (string, string), *os.File) {
	c := exec.Command(built(t), args...)
	c.Env = append(os.Environ(), "HOME="+t.TempDir(), "TMUX_PANE=",
		"STUDIO=", stand(t, nil))
	c.Env = append(c.Env, env...)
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

// Shift-arrows swap a numbered row's number with its neighbour's.
func TestReorder(t *testing.T) {
	dir := made(t, canon...)
	press := fm(t, dir)
	for _, c := range []struct{ key, row, rows, foot string }{
		{"", "01-a", ". .. >01-a 02-b 03-c plain README zz", ""},
		{"S-DOWN", "", ". .. 01-b >02-a 03-c plain README zz", ""},
		{"S-DOWN", "", ". .. 01-b 02-c >03-a plain README zz", ""},
		{"S-DOWN", "", ". .. 01-b 02-c >03-a plain README zz",
			"not numbered: plain"},
		{"S-UP", "", ". .. 01-b >02-a 03-c plain README zz", ""},
		{"S-UP", "", ". .. >01-a 02-b 03-c plain README zz", ""},
	} {
		rows, foot := press(c.key, c.row)
		if rows != c.rows || foot != c.foot {
			t.Errorf("%s %s: %q %q, want %q %q", c.key, c.row,
				rows, foot, c.rows, c.foot)
		}
	}
	want := "01-a 02-b/ 03-c README plain/ zz"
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
		{[]string{"01-a", "02-a/"}, ". .. 01-a >02-a", "",
			"01-a/ 02-a"},
		{[]string{"01-c", "02-b", "02-c"}, ". .. >01-c 02-b 02-c",
			"taken: 02-c", "01-c 02-b 02-c"},
		{[]string{"01-c", "02-b", "02-c@"}, ". .. >01-c 02-b 02-c",
			"taken: 02-c", "01-c 02-b 02-c@"},
		{[]string{"01-a", "01-b"}, ". .. >01-a 01-b",
			"the same number: 01-a 01-b", "01-a 01-b"},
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
	for _, c := range []struct{ key, row, rows, foot string }{
		{"", "", ". .. >01-a 02-b 03-c plain README zz", ""},
		{"", "README", ". .. 01-a 02-b 03-c plain >README zz", ""},
		{".", "", ". .. 01-a 02-b 03-c plain .gitignore >README zz",
			"dotfiles"},
	} {
		rows, foot := press(c.key, c.row)
		if rows != c.rows || foot != c.foot {
			t.Errorf("%q %s: %q %q, want %q %q", c.key, c.row,
				rows, foot, c.rows, c.foot)
		}
	}
}

// In a frame q asks first while ed holds a file unsaved; else it ends fm.
func TestQuit(t *testing.T) {
	dir := made(t, "README")
	note := filepath.Join(dir, "README")
	asks := "unsaved in ed: README — q again to discard"
	for _, c := range []struct {
		slot       string
		unsaved    bool // ed holds README unsaved
		keys, feet []string
		left       string // the window's unsaved folder after
	}{
		{"fm", true, []string{"q", "j", "q", "q"},
			[]string{asks, "", asks, ended}, ""},
		{"", true, []string{"q"}, []string{ended}, "none"},
		{"fm", false, []string{"q"}, []string{ended}, ""},
	} {
		home := t.TempDir()
		folder := filepath.Join(home, ".config", "sys", "unsaved")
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

// Backspace, or a key on a folder above, goes up, on the folder left.
func TestUp(t *testing.T) {
	dir := made(t, append(canon, "02-b/01-a", "02-b/plain/")...)
	press := fm(t, filepath.Join(dir, "02-b", "plain"))
	for _, c := range []struct{ key, row, rows string }{
		{"BACKSPACE", "", ". .. 01-a >plain"},
		{"", "../..", ". .. 01-a >02-b 03-c plain README zz"},
	} {
		rows, foot := press(c.key, c.row)
		if rows != c.rows || foot != "" {
			t.Errorf("%s %s: %q %q, want %q", c.key, c.row, rows,
				foot, c.rows)
		}
	}
}

// With -f fm goes to the row cur names, and says its row unless cur names it.
func TestFollow(t *testing.T) {
	dir, home := made(t, "plain/README", "plain/zz", "README"), t.TempDir()
	os.Symlink("plain", filepath.Join(dir, "link"))
	cur := filepath.Join(home, ".config", "sys", "cur", "none")
	os.MkdirAll(filepath.Dir(cur), 0o755)
	say := func(row string) {
		os.WriteFile(cur, []byte(filepath.Join(dir, row)+"\n"), 0o644)
	}
	press, _ := started(t, []string{"-s", "-f", dir}, dir, false,
		"HOME="+home)
	// a wake that moves fm draws, and a key draws where a wake would not
	for _, c := range []struct{ said, key, rows, cur string }{
		{"plain/zz:3", "RESIZE", ". .. README >zz", "plain/zz:3"},
		{"plain", "RESIZE", ". .. link >plain README", "plain"},
		{"link", "", ". .. link >plain README", "link"},
		{"gone", "", ". .. link >plain README", "gone"},
		{"", "FOCUS", ". .. link >plain README", "plain"},
		{"plain/zz:3", "BLUR", ". .. README >zz", "plain/zz:3"},
		{"", "FOCUS", ". .. README >zz", "plain/zz:3"},
	} {
		if c.said != "" {
			say(c.said)
		}
		rows, foot := press(c.key, "")
		now, want := read(cur), filepath.Join(dir, c.cur)+"\n"
		if rows != c.rows || foot != "" || now != want {
			t.Errorf("%s %s: %q %q, cur %q; want %q, %q", c.said,
				c.key, rows, foot, now, c.rows, want)
		}
	}
	say("plain/README")
	rows, foot := fm(t, dir, "HOME="+home)("", "")
	if want := ". .. >link plain README"; rows != want || foot != "" {
		t.Errorf("without -f: %q %q, want %q", rows, foot, want)
	}
}

// A paste onto a taken name asks for another; only that name again overwrites.
func TestClash(t *testing.T) {
	dir := made(t, "plain/README", "README")
	os.WriteFile(filepath.Join(dir, "README"), []byte("old"), 0o644)
	os.WriteFile(filepath.Join(dir, "plain", "README"), []byte("new"),
		0o644)
	press := fm(t, filepath.Join(dir, "plain"))
	press("c", "")
	press("BACKSPACE", "")
	for _, c := range []struct{ typed, rows, readme, zz string }{
		{"", ". .. >plain README", "old", ""},
		{"zz", ". .. plain README >zz", "old", "new"},
		{"README", ". .. plain >README zz", "new", "new"},
	} {
		_, asked := press("p", "")
		rows, foot := press("="+c.typed, "")
		readme := read(filepath.Join(dir, "README"))
		zz := read(filepath.Join(dir, "zz"))
		if asked != "README is taken, name: " || rows != c.rows ||
			foot != "cp:1" || readme != c.readme || zz != c.zz {
			t.Errorf("%q: %q, %q %q, %q %q; want %q, cp:1, %q %q",
				c.typed, asked, rows, foot, readme, zz, c.rows,
				c.readme, c.zz)
		}
	}
}

// A prompt is painted again on the bottom line of the pane resized.
func TestPromptResize(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("no tmux")
	}
	fm, dir, path := built(t), made(t, "README"), stand(t, nil)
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
		return strings.Contains(tm("capture-pane", "-p"), " README")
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
	press := fm(t, made(t, "README", "zz"),
		stand(t, map[string]string{"f": "echo zz"}))
	// one row: the rest are the key table's, `fm/3-main/10-bind.go`
	row, help := "?        help", "Shortcuts: esc closes  help"
	rows, foot := press("?", "")
	if !strings.Contains(" "+rows+" ", " "+row+" ") || foot != help {
		t.Errorf("?: %q %q, want a row %q, %q", rows, foot, row, help)
	}
	for _, c := range []struct{ key, rows, foot string }{
		{"ESC", ". .. >README zz", ""},
		{"f", ". .. >README zz", "pick: needs the terminal"},
	} {
		rows, foot := press(c.key, "")
		if rows != c.rows || foot != c.foot {
			t.Errorf("%s: %q %q, want %q %q", c.key, rows, foot,
				c.rows, c.foot)
		}
	}
}

// Given a console, what fm runs runs there, and fm draws once it is done.
func TestConsole(t *testing.T) {
	dir := made(t, "README", "zz")
	path := stand(t, map[string]string{
		"f": "echo zz",
		"fzy": `list=$(cat); echo "fzy has $list" >/dev/tty; ` +
			`read pick </dev/tty; echo "$pick"`,
		"lint":  `echo "lint $*"`,
		"pause": "echo continue; read x",
	})
	press, pty := started(t, []string{"-s", dir}, dir, true, path)
	all := reads(pty)
	// the console's bytes hold its echo; fm's draws come down a pipe
	for _, c := range []struct {
		key   string
		shows []string // on the console, which then has typed
		typed string
		rows  string
	}{
		{"f", []string{"fzy has zz"}, "zz\n", ". .. README >zz"},
		{"F", []string{"lint -f " + filepath.Join(dir, "zz"),
			"continue"}, "\n", ". .. README >zz"},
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

// fm -f hears its own word to cur as its own: moves in a row each land.
func TestOwnWord(t *testing.T) {
	dir, home := made(t, canon...), t.TempDir()
	cur := filepath.Join(home, ".config", "sys", "cur", "none")
	os.MkdirAll(filepath.Dir(cur), 0o755)
	press, _ := started(t, []string{"-s", "-f", dir}, dir, false,
		"HOME="+home)
	for _, c := range []struct{ key, row, rows, cur string }{
		{"FOCUS", "", ". .. >01-a 02-b 03-c plain README zz", "01-a"},
		{"", "02-b", ". .. 01-a >02-b 03-c plain README zz", "02-b"},
		{"", "03-c", ". .. 01-a 02-b >03-c plain README zz", "03-c"},
	} {
		rows, foot := press(c.key, c.row)
		now, want := read(cur), filepath.Join(dir, c.cur)+"\n"
		if rows != c.rows || foot != "" || now != want {
			t.Errorf("%s %s: %q %q, cur %q; want %q, %q", c.key,
				c.row, rows, foot, now, c.rows, want)
		}
	}
}

// fm reads its folder again when it changes: a file made there shows.
func TestChanged(t *testing.T) {
	dir := made(t, "README")
	press := fm(t, dir)
	os.WriteFile(filepath.Join(dir, "zz"), nil, 0o644)
	rows, want := "", ". .. >README zz"
	drawn := func() bool { rows, _ = press("", ""); return rows == want }
	if !until(drawn) {
		t.Errorf("zz made beside README: %q, want %q", rows, want)
	}
}

// A wake that changes nothing draws nothing: fm -f draws once a move.
func TestStill(t *testing.T) {
	dir, home := made(t, "README"), t.TempDir()
	os.MkdirAll(filepath.Join(home, ".config", "sys", "cur"), 0o755)
	c := exec.Command(built(t), "-s", "-f", dir)
	c.Env = append(os.Environ(), "HOME="+home, "TMUX_PANE=", "STUDIO=",
		stand(t, nil))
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
	readme := filepath.Join(dir, "README")
	for _, c := range []struct {
		msg  string
		want int
	}{
		{`{"key":{"name":"FOCUS"}}`, 1},
		{`{"key":{"name":"","node":"` + readme + `"}}`, 1},
		{`{"size":{"w":80,"h":24}}`, 0}, // the size it has
		{`{"size":{"w":100,"h":30}}`, 1},
	} {
		io.WriteString(in, c.msg+"\n")
		if n := draws(); n != c.want {
			t.Errorf("%s: %d draws, want %d", c.msg, n, c.want)
		}
	}
}

// On its own terminal, keys that come together draw once; a file made shows.
func TestTerminal(t *testing.T) {
	dir := made(t, canon[:5]...)
	c := exec.Command(built(t), dir)
	c.Env = append(os.Environ(), "HOME="+t.TempDir(), "TMUX_PANE=",
		"STUDIO=", stand(t, nil))
	pty, err := vt.Start(c, 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Process.Kill(); pty.Close(); c.Wait() })
	all := reads(pty)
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
	if s := written(0); !strings.Contains(s, "README") {
		t.Fatalf("fm drew no folder: %q", s)
	}
	at := len(all())
	pty.Write([]byte("jjj"))
	if n := strings.Count(written(at), "▌"); n != 1 {
		t.Errorf("jjj drew the cursor %d times, want 1", n)
	}
	at = len(all())
	os.WriteFile(filepath.Join(dir, "zz"), nil, 0o644)
	if s := written(at); !strings.Contains(s, "zz") {
		t.Errorf("zz made in the folder did not show: %q", s)
	}
}
