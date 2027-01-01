package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	. "sys/lib/char"
)

// What fm does, in the order of its code: its rows, what it runs, and then its
// verbs (4-actions).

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

// What an ed holds unsaved fm neither removes nor moves, and says so, and nor
// a folder that it is in.
func TestHeld(t *testing.T) {
	dir, home := made(t, "notes/syllabus", "notes/01-lecture", "readings"),
		t.TempDir()
	hold(home, dir, "notes/syllabus", "readings")
	press := fm(t, dir, "HOME="+home, "FR=fm")
	const held = "ed holds it unsaved: readings"
	for _, c := range []struct{ key, row, foot string }{
		{"X", "notes", "ed holds it unsaved: syllabus"},
		{"X", "readings", held},
		{"x", "readings", "cut:1"},
		{"p", "notes", held + "  cut:1"},
	} {
		if _, foot := press(c.key, c.row); foot != c.foot {
			t.Errorf("%s: %q, want %q", c.key, foot, c.foot)
		}
	}
	if !strings.Contains(holds(dir), "readings") {
		t.Errorf("readings is gone: %q", holds(dir))
	}
}

// Given a console, what fm runs runs there, and fm draws once it is done,
// on what a finder picked, in its folder; right reads a file, and opens none.
func TestConsole(t *testing.T) {
	dir := made(t, "readings", "notes/syllabus")
	os.Chmod(filepath.Join(dir, "notes/syllabus"), 0o755)
	path := stand(t, map[string]string{
		"f": "echo notes/syllabus",
		"fzy": `list=$(cat); echo "fzy has $list" >/dev/tty; ` +
			`read pick </dev/tty; echo "$pick"`,
		"lint":  `echo "lint $*"`,
		"pause": "echo continue; read x",
		"r":     `echo "r $*"; read x`,
		"c":     `[ "$1" = -x ] && echo "c $*" && read x`,
		"d":     `echo "d ran"; read x`,
	})
	press, pty := started(t, []string{"-s", dir}, dir, true, path)
	all := reads(pty)
	// the console's bytes hold its echo; fm's draws come down a pipe
	const onSyllabus, enter = ". .. >syllabus", NL
	for _, c := range []struct {
		key   string
		shows []string // on the console, which then has typed
		typed string
		rows  string
	}{
		{"f", []string{"fzy has notes/syllabus"},
			text("notes/syllabus"), onSyllabus},
		{"F", []string{
			"lint -f " + filepath.Join(dir, "notes/syllabus"),
			"continue"}, enter, onSyllabus},
		{"RIGHT", []string{
			"r " + filepath.Join(dir, "notes/syllabus")}, enter,
			onSyllabus},
		{"d", []string{"d ran"}, enter, onSyllabus},
		{":run", []string{
			"c -x " + filepath.Join(dir, "notes/syllabus") + " !"},
			enter, onSyllabus},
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

// Backspace or left goes up, on the folder left; right goes in, as enter does.
// / has no row in a folder above, so fm is on its own . there. An empty folder
// has only the way out, and right does not take it.
func TestUp(t *testing.T) {
	dir := made(t, append(canon, "02-lab/01-lecture", "02-lab/notes/")...)
	walk(t, fm(t, filepath.Join(dir, "02-lab", "notes")), []step{
		{"BACKSPACE", "", ". .. 01-lecture >notes", ""},
		{"LEFT", "", ". .. 01-lecture >02-lab 03-exam" + tail, ""},
		{"RIGHT", "", ". .. 01-lecture >notes", ""},
		{"RIGHT", "", ". >..", ""},
		{"RIGHT", "", ". >..", "that is the way out: left"},
		{"LEFT", "", ". .. 01-lecture >notes", ""},
	})
	for _, c := range []struct{ key, row, want string }{
		{"LEFT", "", " >usr"},
		{"ENTER", "/", ">. .. "},
	} {
		rows, _ := fm(t, "/usr")(c.key, c.row)
		if !strings.Contains(rows, c.want) {
			t.Errorf("%s %s from /usr: %q, want %q in it", c.key,
				c.row, rows, c.want)
		}
	}
}

// What m keeps, the newest first, b reads as r marks does, though the folder
// has a file of that name.
func TestMarks(t *testing.T) {
	dir, home := made(t, "marks", "readings", "syllabus"), t.TempDir()
	press := fm(t, dir, "HOME="+home, words(t, map[string]string{
		"r": `cat "$1" >$HOME/opened`,
	}))
	names := func(file string) string {
		return strings.ReplaceAll(read(filepath.Join(home, file)),
			dir+"/", "")
	}
	marks := func() string { return names(".local/state/sys/marks") }
	both := text("syllabus", "readings")
	for _, c := range []struct{ key, row, foot, marks, opened string }{
		{"m", "readings", "marked readings", text("readings"), ""},
		{"m", "syllabus", "marked syllabus", both, ""},
		{"b", "", "", both, both},
	} {
		_, foot := press(c.key, c.row)
		// fm waits for no m
		until(func() bool { return marks() == c.marks })
		if opened := names("opened"); foot != c.foot ||
			marks() != c.marks || opened != c.opened {
			t.Errorf("%s: %q, marks %q, opened %q; want %q %q %q",
				c.key, foot, marks(), opened, c.foot, c.marks,
				c.opened)
		}
	}
}

// A row cut says so till the clip is dropped, and is still held when mv fails.
func TestCut(t *testing.T) {
	path := stand(t, map[string]string{"mv": "echo no room; exit 1"})
	walk(t, fm(t, made(t, "notes/", "readings"), path), []step{
		{"x", "readings", ". .. notes >readings:cut", "cut:1"},
		{"ENTER", "notes", ". >..", "cut:1"},
		{"p", "", ". >..", "mv failed: no room  cut:1"},
		{"BACKSPACE", "", ". .. >notes readings:cut", "cut:1"},
		{"u", "", ". .. >notes readings", ""},
	})
}

// A paste copies a file, a link and a folder with all it holds, and moves what
// was cut, once; a folder is not put in itself.
func TestPut(t *testing.T) {
	dir := made(t, "old/readings", "notes/")
	os.Symlink("old", filepath.Join(dir, "link"))
	press := fm(t, dir)
	// tree is what the folder holds, in find's words
	tree := func() string {
		c := exec.Command("sh", "-c", "find . -mindepth 1 | sort")
		c.Dir = dir
		out, _ := c.Output()
		return strings.Join(strings.Fields(string(out)), " ")
	}
	was := "./link ./notes ./old ./old/readings"
	for _, c := range []struct{ keys, row, foot, tree string }{
		{"y ENTER p", "old",
			"it cannot hold itself: old  cp:1", was},
		{"BACKSPACE y ENTER BACKSPACE", "link", "cp:1", was},
		{"ENTER p", "notes", "cp:1", "./link ./notes ./notes/link " +
			"./old ./old/readings"},
		{"BACKSPACE x", "old", "cut:1", "./link ./notes " +
			"./notes/link ./old ./old/readings"},
		{"ENTER p", "notes", "", "./link ./notes ./notes/link " +
			"./notes/old ./notes/old/readings"},
	} {
		foot, row := "", c.row
		for _, k := range strings.Fields(c.keys) {
			on := ""
			if k != "BACKSPACE" {
				on, row = row, ""
			}
			_, foot = press(k, on)
		}
		if got := tree(); foot != c.foot || got != c.tree {
			t.Errorf("%s on %s: %q, %s; want %q, %s", c.keys,
				c.row, foot, got, c.foot, c.tree)
		}
	}
}

// While a name is taken p asks for another, that one there to edit, so it
// writes over nothing, and a cut put where it stands is renamed. What gets no
// name is held still.
func TestName(t *testing.T) {
	dir := made(t, "notes/", "lab@")
	put(filepath.Join(dir, "readings"), "old")
	put(filepath.Join(dir, "notes/readings"), "new")
	press := fm(t, filepath.Join(dir, "notes"))
	press("y", "")
	press("BACKSPACE", "")
	const taken = " is here, name: "
	walk(t, press, []step{
		{"p", "", ". .. lab >notes readings",
			"readings" + taken + "readings"},
		{"=notes", "", ". .. lab >notes readings",
			"notes" + taken + "notes"},
		{"=lab", "", ". .. lab >notes readings",
			"lab" + taken + "lab"},
		{"=syllabus", "", ". .. lab notes readings >syllabus", "cp:1"},
		{"x", "", ". .. lab notes readings >syllabus:cut", "cut:1"},
		{"p", "", ". .. lab notes readings >syllabus:cut",
			"syllabus" + taken + "syllabus"},
		{"!exam", "", ". .. lab notes readings >syllabus:cut",
			"cut:1"},
		{"p", "", ". .. lab notes readings >syllabus:cut",
			"syllabus" + taken + "syllabus"},
		{"=exam", "", ". .. lab notes >exam readings", ""},
	})
	for name, want := range map[string]string{"readings": "old",
		"exam": "new"} {
		if got := read(filepath.Join(dir, name)); got != want {
			t.Errorf("%s holds %q, want %q", name, got, want)
		}
	}
}

// @ puts a link here to what is held, by the way there from where the folder
// is, though a link led to it. It asks for a name as p does, a link to a link
// leads to that link, and what is linked is held no more.
func TestLink(t *testing.T) {
	dir := made(t, "old/notes/", "readings")
	os.Symlink("old/notes", filepath.Join(dir, "exam"))
	walk(t, fm(t, dir), []step{
		{"y", "readings", ". .. exam old >readings", "cp:1"},
		{"ENTER", "exam", ". >..", "cp:1"},
		{"@", "", ". .. >readings", ""},
		{"y", "", ". .. >readings", "cp:1"},
		{"@", "", ". .. >readings",
			"readings is here, name: readings"},
		{"=syllabus", "", ". .. readings >syllabus", ""},
	})
	for name, want := range map[string]string{
		"readings": "../../readings", "syllabus": "readings"} {
		got, _ := os.Readlink(filepath.Join(dir, "old/notes", name))
		if got != want {
			t.Errorf("%s leads to %q, want %q", name, got, want)
		}
	}
}

// An act that could not says why, and changes nothing.
func TestWhy(t *testing.T) {
	dir := made(t, "lab@", "notes/", "readings")
	os.Chmod(filepath.Join(dir, "readings"), 0)
	const rows = ". .. lab >notes readings"
	walk(t, fm(t, dir, stand(t, map[string]string{"zoxide": "exit 1"})),
		[]step{
			{"e", "notes", rows, "no file: notes"},
			{"*", "", rows, "no file: notes"},
			{":run", "", rows, "no program: notes"},
			{"z", "", rows, "z: "},
			{"=exam", "", rows, "no folder for exam"},
			{":clone", "lab", ". .. >lab notes readings",
				"no clone of a link: lab"},
			{"Y", "readings", ". .. lab notes >readings",
				"error: open " + filepath.Join(dir,
					"readings") + ": permission denied"},
		})
	fi, _ := os.Stat(filepath.Join(dir, "notes"))
	if got := fi.Mode().Perm(); got != 0o755 {
		t.Errorf("notes is %o, want 755", got)
	}
}

// A verb said in a message does what its key does, on the row it names alone,
// whatever is chosen. Said with its text it asks for none, and remove asks
// whoever says it.
func TestVerbs(t *testing.T) {
	walk(t, fm(t, made(t, "notes", "readings")), []step{
		{" ", "notes", ". .. notes >readings", "[1]"},
		{":copy", "readings", ". .. notes >readings", "[1] cp:1"},
		{":cut", "readings", ". .. notes >readings:cut", "[1] cut:1"},
		{":put syllabus", "", ". .. notes >syllabus", "[1]"},
		{":remove", "syllabus", ". .. notes >syllabus",
			"remove syllabus? "},
		{"y", "", ". .. >notes", "gone: syllabus  [1]"},
		{":eat", "", ". .. >notes", "no verb eat  [1]"},
	})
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
	want := strings.Join(canon, " ")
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

// X asks first, naming the row, or all selected, and only y takes them, into
// gone: any other key is no, and does nothing else. It is the words' own take,
// so without it nothing goes.
func TestRemove(t *testing.T) {
	dir, home := made(t, canon...), t.TempDir()
	press := fm(t, dir, "HOME="+home, words(t, nil))
	gone := func() string { return holds(kept(home, "gone")) }
	six := ". .. 01-lecture 02-lab 03-exam notes "
	for _, c := range []struct{ key, row, rows, foot, gone string }{
		{"", "readings", six + ">readings syllabus", "", ""},
		{"X", "", six + ">readings syllabus", "remove readings? ", ""},
		{"x", "", six + ">readings syllabus", "", ""},
		{"X", "", six + ">readings syllabus", "remove readings? ", ""},
		{"y", "", six + ">syllabus", "gone: readings", "readings"},
		{" ", "notes", six + ">syllabus", "[1]", "readings"},
		{" ", "", six + ">syllabus", "[2]", "readings"},
		{"X", "", six + ">syllabus", "remove notes syllabus? ",
			"readings"},
		{"y", "", ". .. 01-lecture 02-lab >03-exam",
			"gone: notes syllabus", "notes/ syllabus"},
	} {
		rows, foot := press(c.key, c.row)
		if rows != c.rows || foot != c.foot || gone() != c.gone {
			t.Errorf("%q: %q %q, gone %q, want %q %q, gone %q",
				c.key, rows, foot, gone(), c.rows, c.foot,
				c.gone)
		}
	}
	press = fm(t, dir, stand(t, map[string]string{
		"take": "echo no; exit 1"}))
	press("", "01-lecture")
	press("X", "")
	rows, foot := press("y", "")
	if want := ". .. >01-lecture 02-lab 03-exam"; rows != want ||
		foot != "take failed: no" {
		t.Errorf("no take: %q %q, want %q", rows, foot, want)
	}
}
