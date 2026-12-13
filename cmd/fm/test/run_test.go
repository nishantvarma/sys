package test

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/tty"
)

// fm as it runs (5-run): how it starts, its terminal, how it ends, and what
// passes through its window's state.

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

// Down a pipe ? shows fm's keys as rows, and the wipe asks first.
func TestPiped(t *testing.T) {
	press := fm(t, made(t, "readings", "syllabus"), stand(t, nil))
	// one row: the rest are the key table's, `cmd/fm/5-run/02-bind.go`
	row, help := "?        help", "Shortcuts: esc closes  help"
	rows, foot := press("?", "")
	if !strings.Contains(" "+rows+" ", " "+row+" ") || foot != help {
		t.Errorf("?: %q %q, want a row %q, %q", rows, foot, row, help)
	}
	walk(t, press, []step{
		{"ESC", "", ". .. >readings syllabus", ""},
		{"w", "", ". .. >readings syllabus", "wipe? "},
		{"n", "", ". .. >readings syllabus", ""},
	})
}

// On its own terminal, keys that come together draw once, a click and its
// release too, the light on the row that a question among them asks of; a file
// made shows.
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
	// the cursor's row starts with its margin lit, as view paints it
	lit := tty.Paint(" ", palette.Accent, palette.Bar, false)
	for _, c := range []struct{ typed, foot string }{
		{"jjj", "6/7"},
		{"jw", "wipe?"},
		{"n", "7/7"},
		{"kxp", "notes is here, name: notes"},
		{"\x1b", "6/7"},
		{"\x1b[<0;6;6M\x1b[<0;6;6m", "3/7"},
	} {
		at := len(all())
		pty.Write([]byte(c.typed))
		s := written(at)
		n := strings.Count(s, lit)
		if n != 1 || !strings.Contains(s, c.foot) {
			t.Errorf("%s drew the cursor %d times, want 1 and %q",
				c.typed, n, c.foot)
		}
	}
	at := len(all())
	put(filepath.Join(dir, "syllabus"), "")
	if s := written(at); !strings.Contains(s, "syllabus") {
		t.Errorf("syllabus made in the folder did not show: %q", s)
	}
}

// A paste on fm's terminal is text, never the keys its letters name: the Xy in
// one removes nothing, where Xy typed after it does.
func TestPaste(t *testing.T) {
	dir := made(t, canon...)
	pty, all := terminal(t, dir)
	if !until(func() bool {
		return strings.Contains(all(), tty.PasteOn)
	}) {
		t.Fatal("fm asked for no fenced paste")
	}
	const pasted = "\x1b[200~Xy\x1b[201~" // as a terminal fences it
	pty.Write([]byte("jjjj" + pasted))
	pty.Write([]byte("jXy")) // the row after readings, syllabus
	gone := func() bool {
		_, err := os.Stat(filepath.Join(dir, "syllabus"))
		return os.IsNotExist(err)
	}
	if !until(gone) {
		t.Errorf("jXy after the paste left %q", holds(dir))
	}
	if _, err := os.Stat(filepath.Join(dir, "readings")); err != nil {
		t.Errorf("a pasted Xy removed readings: %v", err)
	}
}

// A prompt for a line or a key is painted again on the bottom line of the pane
// resized, and goes from it once answered.
func TestPromptResize(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("no tmux")
	}
	dir, home, path := made(t, "readings"), t.TempDir(), stand(t, nil)
	tm := func(args ...string) string {
		t.Helper()
		c := exec.Command("tmux", append([]string{"-f", "/dev/null"},
			args...)...)
		c.Env = append(os.Environ(), "HOME="+home, "TMUX=",
			"TMUX_PANE=", "TMUX_TMPDIR="+home, "DISPLAY=", path)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %s: %v: %s", strings.Join(args, " "),
				err, out)
		}
		return strings.TrimRight(string(out), "\n ")
	}
	tm("new-session", "-d", "-x", "80", "-y", "12", built+" "+dir)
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
		{[]string{"send-keys", "Escape"}, "3/3"},
		{[]string{"send-keys", "w"}, "wipe?"},
		{[]string{"send-keys", "n"}, "3/3"},
		{[]string{"send-keys", "w"}, "wipe?"},
		{[]string{"resize-window", "-y", "12"}, "wipe?"},
		{[]string{"send-keys", "n"}, "3/3"},
	} {
		tm(c.do...)
		if !until(func() bool { return bottom() == c.bottom }) {
			t.Errorf("%s: the bottom line is %q, want %q", c.do,
				bottom(), c.bottom)
		}
	}
}

// q ends fm. In a frame where ed holds a file unsaved it asks first, by name,
// and y ends fm; any other key is no.
func TestQuit(t *testing.T) {
	dir := made(t, "readings")
	asks := "discard unsaved readings? "
	for _, c := range []struct {
		slot       string
		unsaved    bool // ed holds readings unsaved
		keys, feet []string
		left       string // the window's unsaved folder after
	}{
		{"fm", true, []string{"q", "n", "q", "y"},
			[]string{asks, "", asks, ended}, ""},
		{"", true, []string{"q"}, []string{ended}, "none"},
		{"fm", false, []string{"q"}, []string{ended}, ""},
	} {
		home := t.TempDir()
		unsaved := kept(home, "unsaved")
		if c.unsaved {
			put(unsaved, text(filepath.Join(dir, "readings")))
		}
		press := fm(t, dir, "HOME="+home, "FR="+c.slot)
		var feet []string
		for _, k := range c.keys {
			_, foot := press(k, "")
			feet = append(feet, foot)
		}
		left := holds(filepath.Dir(unsaved))
		if !slices.Equal(feet, c.feet) || left != c.left {
			t.Errorf("%q %t: %q, %q left; want %q, %q", c.slot,
				c.unsaved, feet, left, c.feet, c.left)
		}
	}
}

// q asks of what ed holds unsaved as y answers, not as q was pressed.
func TestQuitAnew(t *testing.T) {
	dir, home := made(t, "readings"), t.TempDir()
	press := fm(t, dir, "HOME="+home, "FR=fm")
	for _, c := range []struct{ edited, key, foot string }{
		{"readings", "q", "discard unsaved readings? "},
		{"syllabus", "y", "discard unsaved syllabus? "},
		{"", "y", ended},
	} {
		if c.edited != "" {
			put(kept(home, "unsaved"), text(c.edited))
		}
		if _, foot := press(c.key, ""); foot != c.foot {
			t.Errorf("%s, ed at %s: %q, want %q", c.key, c.edited,
				foot, c.foot)
		}
	}
}

// With no path fm goes to the row cur names, standing in the folder that
// holds it, and says its row unless cur names it. ' pins a row, and Tab
// goes to it, or, on it or with none pinned, to the row before. Given a
// folder, fm stays there.
func TestFollow(t *testing.T) {
	dir, home := made(t, "notes/readings", "notes/syllabus", "readings"),
		t.TempDir()
	os.Symlink("notes", filepath.Join(dir, "link"))
	cur := kept(home, "cur")
	say := func(row string) { put(cur, text(filepath.Join(dir, row))) }
	press, _ := started(t, []string{"-s"}, dir, false, "HOME="+home)
	// the cursor on notes and on readings, fm in dir, and on the
	// syllabus, fm in notes; line3 is a line of the syllabus, and pinned
	// what fm's foot says while the syllabus is pinned
	const onNotes = ". .. link >notes readings"
	const onReadings = ". .. link notes >readings"
	const onSyllabus = ". .. readings >syllabus"
	const line3, pinned = "notes/syllabus:3", "pin:syllabus"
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
		{line3, "c", onSyllabus, "notes/syllabus",
			"this: syllabus"},
	} {
		if c.said != "" {
			say(c.said)
		}
		rows, foot := press(c.key, "")
		now, want := read(cur), text(filepath.Join(dir, c.cur))
		if rows != c.rows || foot != c.foot || now != want {
			t.Errorf("%s %s: %q %q, cur %q; want %q %q, %q",
				c.said, c.key, rows, foot, now, c.rows, c.foot,
				want)
		}
	}
	say("notes/readings")
	rows, foot := fm(t, dir, "HOME="+home)("", "")
	if want := ". .. >link notes readings"; rows != want || foot != "" {
		t.Errorf("given a folder: %q %q, want %q", rows, foot, want)
	}
}

// What fm chose is a file of its window's, these, that any program reads, and
// one that writes it chooses too. A file gone is chosen no more. What fm
// copied or cut is its own.
func TestThese(t *testing.T) {
	dir, home := made(t, "notes/", "readings", "syllabus"), t.TempDir()
	at := kept(home, "these")
	list := func(names ...string) (s string) {
		for _, n := range names {
			s += text(filepath.Join(dir, n))
		}
		return s
	}
	press := fm(t, dir, "HOME="+home)
	for _, c := range []struct {
		do                    func()
		key, row, foot, these string
	}{
		{nil, " ", "readings", "[1]", list("readings")},
		{nil, " ", "", "[2]", list("readings", "syllabus")},
		{nil, "x", "", "cut:2", ""},
		{nil, "u", "", "", ""},
		{func() { put(at, list("readings", "gone")) }, "RESIZE", "",
			"[1]", list("readings", "gone")},
		{func() { os.Remove(filepath.Join(dir, "readings")) }, "u",
			"", "", ""},
		// what a search found is no row of fm's, and stays
		{func() { put(at, list("syllabus:2")) }, "u", "", "",
			list("syllabus:2")},
		{nil, " ", "syllabus", "[1]", list("syllabus")},
	} {
		if c.do != nil {
			c.do()
		}
		_, foot := press(c.key, c.row)
		if these := read(at); foot != c.foot || these != c.these {
			t.Errorf("%s: %q, these %q; want %q, %q", c.key, foot,
				these, c.foot, c.these)
		}
	}
}

// A drag chooses the rows from the one pressed to the pointer's, and lets go
// of any other, as one in ed selects; .. is none of the folder's. Where the
// first is gone, here hidden, it is the pointer's alone.
func TestDrag(t *testing.T) {
	dir, home := made(t, "notes/", "readings", "syllabus", ".draft"),
		t.TempDir()
	press := fm(t, dir, "HOME="+home)
	for _, c := range []struct {
		key, row string
		these    []string
	}{
		{"", "readings", nil},
		{tty.KDrag, "syllabus", []string{"readings", "syllabus"}},
		{tty.KDrag, "notes", []string{"notes", "readings"}},
		{tty.KDrag, "readings", []string{"readings"}},
		{tty.KDrag, dir + "/..", []string{"notes", "readings"}},
		{"", "syllabus", []string{"notes", "readings"}},
		{tty.KDrag, "readings", []string{"readings", "syllabus"}},
		{".", "", []string{"readings", "syllabus"}},
		{"", ".draft", []string{"readings", "syllabus"}},
		{".", "", []string{"readings", "syllabus"}},
		{tty.KDrag, "syllabus", []string{"syllabus"}},
	} {
		press(c.key, c.row)
		want := ""
		for _, n := range c.these {
			want += text(filepath.Join(dir, n))
		}
		if these := read(kept(home, "these")); these != want {
			t.Errorf("%s %s: these %q, want %q", c.key, c.row,
				these, want)
		}
	}
}

// ] and [ walk these from folder to folder, and what is chosen stays chosen,
// till esc chooses none.
func TestWalk(t *testing.T) {
	dir, home := made(t, "notes/syllabus", "readings"), t.TempDir()
	at, list := kept(home, "these"), ""
	for _, n := range []string{"notes/syllabus", "readings"} {
		list += text(filepath.Join(dir, n))
	}
	put(at, list)
	press, _ := started(t, []string{"-s"}, dir, false, "HOME="+home,
		words(t, nil))
	const inNotes, inDir = "- readings . .. >syllabus",
		"- syllabus . .. notes >readings"
	for _, c := range []struct{ key, rows, foot, these string }{
		{"]", ". .. >syllabus", "[2]", list}, // from nowhere
		{"]", inDir, "[2]", list},
		{"]", inDir, "that was the last of these  [2]", list},
		{"[", inNotes, "[2]", list},
		{"-", inDir, "[2]", list},
		{"-", inNotes, "[2]", list},
		{"ESC", inNotes, "", ""},
		{"]", inNotes, "these is empty", ""},
	} {
		rows, foot := press(c.key, "")
		if these := read(at); rows != c.rows || foot != c.foot ||
			these != c.these {
			t.Errorf("%s: %q %q, these %q; want %q %q, %q", c.key,
				rows, foot, these, c.rows, c.foot, c.these)
		}
	}
}

// A wake that changes nothing draws nothing: fm draws once a move.
func TestStill(t *testing.T) {
	dir, home := made(t, "readings"), t.TempDir()
	c := command(t, []string{"HOME=" + home}, "-s")
	c.Dir = dir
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
	enc := json.NewEncoder(in)
	type msg = map[string]any
	wide := msg{"size": msg{"w": 100, "h": 30}}
	readings := filepath.Join(dir, "readings")
	for _, c := range []struct {
		msg  msg
		was  string // what cur was, where a word has moved it since
		want int
	}{
		{msg{"key": outline.Key{Name: "FOCUS"}}, "", 1},
		{msg{"key": outline.Key{Node: readings}}, "", 1},
		{msg{"size": msg{"w": 80, "h": 24}}, "", 0}, // the size it has
		{wide, "", 1},
		{wide, readings + ":3", 1}, // its head says it
		{wide, readings + ":3", 0},
	} {
		if c.was != "" {
			put(kept(home, "prev"), text(c.was))
		}
		enc.Encode(c.msg)
		if n := draws(); n != c.want {
			t.Errorf("%v: %d draws, want %d", c.msg, n, c.want)
		}
	}
}
