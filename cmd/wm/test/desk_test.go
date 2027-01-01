package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unicode/utf8"

	. "sys/lib/char"
	"sys/lib/state"
)

// The first group that is fm, ed or ol itself ends the desk as it ends, unless
// ed holds work. Any other leaves it there.
func TestEnds(t *testing.T) {
	for _, c := range []struct{ ends, unsaved, want string }{
		{"log", "", "the desk stays"},
		{"1", "", "the desk stays"},
		{"notes", "", "the desk stays"},
		{"fm", "arch.txt", "the desk stays"},
		{"fm", "", "the desk ended"},
	} {
		stand(t, nil)
		h := opened(t, folder(t), text("= _ | _ | _ | _", "log  cat",
			"fm", "notes  ed arch.txt", "shell", "  1  $SHELL"))
		h.walk([]step{{"fm drawn", nil, h.row, "page"}})
		if c.unsaved != "" {
			state.Write(state.Text("none", c.unsaved), "typed")
		}
		_, done := h.s.handle(news{p: h.on(c.ends), ended: true})
		got := "the desk stays"
		if done {
			got = "the desk ended"
		}
		if got != c.want {
			t.Errorf("%s ends, %q unsaved: %s, want %s", c.ends,
				c.unsaved, got, c.want)
		}
	}
}

// A click on a name runs it out of sight, and it shows with the first thing
// that it says. Its group has the eye then, unless that went elsewhere. One
// that runs shows at once. One that has ended runs again, and stays beside
// another if it was. One that says nothing leaves its group as it is.
func TestPress(t *testing.T) {
	file, told := said(t)
	stand(t, map[string]string{"ran": teller(file)})
	h := opened(t, t.TempDir(), text("= _ | _", "log  ran log",
		"work  = one", "  one  ran one; cat", "  not  ran not",
		// it waits for what to say, and runs till that is gone
		"  two  ran two; while(! test -s go) sleep .1; cat go; "+
			"while(test -s go) sleep .1"))
	from := filepath.Join(h.dir, "go")
	says := func(what string) func() {
		return func() { state.Write(from, what) }
	}
	ends := func() { os.Remove(from) }
	click := func(name string) func() {
		return h.clickAt(left, "work", name)
	}
	on := func() { h.onto(h.on("log"), 8, 8)() }
	is := func() string {
		return fmt.Sprintf("%s, %d runs", h.seen(),
			len(strings.Fields(told())))
	}
	two := func() string { // and what it says
		switch p := h.on("two"); {
		case p == nil:
			return "nothing yet"
		case p.gone:
			return h.seen() + ", ended"
		default:
			return h.seen() + ", " + p.read()
		}
	}
	h.walk([]step{
		{"the desk", nil, is, ">log one, 2 runs"},
		{"two, which says nothing yet", click("two"), is,
			"log >one, 3 runs"},
		{"two again", click("two"), is, "log >one, 3 runs"},
		{"not, which never does", click("not"), is,
			"log >one, 4 runs"},
		{"not again", click("not"), is, "log >one, 5 runs"},
		{"the pointer on log", on, h.seen, ">log one"},
		{"two says a", says("a"), two, ">log two, a"},
		{"one, which runs", click("one"), is, "log >one, 5 runs"},
		{"two ends", ends, two, "log >one, ended"},
		{"two again", click("two"), is, "log >one, 6 runs"},
		{"two says b", says("b"), two, "log >two, b"},
		{"beside one", h.asks("show", "one | two"), two,
			"log one >two, b"},
		{"two ends", ends, two, "log one >two, ended"},
		{"two again", click("two"), is, "log one >two, 7 runs"},
		{"two says c", says("c"), two, "log one >two, c"},
		{"two ends", ends, two, "log one >two, ended"},
		{"two again", click("two"), is, "log one >two, 8 runs"},
		{"the pointer on log", on, h.seen, ">log one two"},
		{"two says d", says("d"), two, ">log one two, d"},
		{"fr press not", h.asks("press", "not"), is,
			"log one >two, 9 runs"},
		{"log, a group's own name", h.clickAt(left, "log", "log"), is,
			">log one two, 10 runs"},
		{"fm, of the desk's kind", h.clickAt(left, "", "fm"), h.seen,
			">fm log"},
	})
}

// A name at the right end of the bottom row is there while the desk has no
// group called so, and none moves as another goes. One whose group is away,
// with no room for its name at the left, is there too.
func TestRight(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("log  cat", "work  -  cat"))
	on := h.named("", "term")
	tag := func() string {
		if h.named("", "term") != on {
			return "term moved"
		}
		return h.tag("")
	}
	wide := strings.Repeat("log", 50) + "  -  cat"
	fm := h.named("", "fm")
	h.walk([]step{
		{"none is open", nil, tag, ">log work term fm keys desk"},
		{"a press on fm", h.send(mouse(0, fm), mouse(left, fm)), tag,
			">log work term fm keys desk"},
		{"let go", h.send(mouse(0, fm)), tag,
			">fm log work term keys desk"},
		{"away", h.asks("away", "fm"), tag,
			"fm >log work term keys desk"},
		{"no room for it", h.writes(text("log  cat", wide, "fm  -")),
			tag, ">log term fm keys desk"},
		{"closed", h.writes(text("log  cat")), tag,
			">log term fm keys desk"},
	})
}

// A program begins at the size that it has, or in a group that shows another
// would have, or else at 80x24, and hears of each that it gets. $card tells
// one that shows its own name, also where another shows beside it.
func TestSized(t *testing.T) {
	stand(t, map[string]string{
		"sizes": "while :; do stty size; sleep .1; done",
	})
	h := opened(t, t.TempDir(), text("work  = one", "  one  sizes",
		"  two  sizes"))
	begins := func(name string) func() string {
		return func() string { return shows(h.on(name))[0] }
	}
	first := begins("work")
	last := func() string {
		rows := shows(h.on("work"))
		return rows[len(rows)-1]
	}
	under := func() string {
		return append(strings.Split(h.answered(), NL), "")[1]
	}
	h.walk([]step{
		{"one", nil, first, "36 162"},
		{"a group beside it", h.writes(text("= _:20 | _", "log  cat",
			"work  = one", "  one  sizes", "  two  sizes")), last,
			"36 139"},
		{"two", h.clickAt(left, "work", "two"), h.seen, "log >two"},
		{"as it began", nil, first, "36 139"},
		{"a view in a group out of sight", h.asks("add", "ol read"),
			h.answered, "%1"},
		{"its line under what it is of", h.asks("read", "1"), under,
			strings.Repeat("─", 80)},
		{"another beside one", h.writes(text("work  = _ | _",
			"  one  sizes", "  six  echo $card")), h.seen,
			">one six"},
		{"which is told its own name", nil, begins("six"), "%six"},
	})
}

// A program that asks is told as it gets the eye, and as it loses it.
func TestTold(t *testing.T) {
	stand(t, map[string]string{
		"asks": `stty -echo -icanon; printf '\033[?1004hasks'; ` +
			"exec /bin/cat -v",
	})
	h := opened(t, t.TempDir(), text("= _ | _", "log  asks", "work  cat"))
	is := func() string { return h.seen() + ", " + h.on("log").read() }
	h.walk([]step{
		{"the desk", nil, is, ">log work, asks"},
		{"fr go work", h.asks("go", "work"), is,
			"log >work, asks^[[O"},
		{"fr go log", h.asks("go", "log"), is,
			">log work, asks^[[O^[[I"},
	})
}

// A view that ends before it draws shows what it said, and leaves the desk
// there. Once the last group is gone the desk is bare, and what fr add puts
// there runs once, and shows as one goes to it.
func TestBare(t *testing.T) {
	file, told := said(t)
	stand(t, map[string]string{
		"fm": "echo no folder >&2", "ran": teller(file),
	})
	h := opened(t, t.TempDir(), text("= _ | _", "log  cat", "fm"))
	fm := func() string {
		if h.v.done {
			return "the desk ended"
		}
		return h.on("fm").read()
	}
	h.walk([]step{
		{"the desk", nil, fm, "no folder"},
		{"fr close fm", h.asks("close", "fm"), h.seen, ">log"},
		{"fr close log", h.asks("close", "log"), h.seen, ""},
		{"` o", h.types("`o"), h.seen, ""},
		{"fr add ran a", h.asks("add", "ran", "a"), told, "a"},
		{"which does not show", nil, h.seen, ""},
		{"fr go 1", h.asks("go", "1"), h.seen, ">1"},
		{"it ran once", nil, told, "a"},
	})
}

// A program goes on for its line, by whatever name that has now, also one that
// ends before the window hears of the name. As its line goes what leads it is
// hung up on, and the rest as that ends, so that none is told twice; and as
// the window goes, for that closes its terminal.
func TestKept(t *testing.T) {
	file, told := said(t)
	stand(t, map[string]string{
		"waits": lines(`trap 'echo "$1 hung up" >>`+file+`; exit' HUP`,
			`echo "$1 runs" >>`+file,
			"while :; do sleep .1; done"),
	})
	called := func(group, name string) string {
		return text("= _ | _", group+"  waits log", "shell",
			"  "+name+"  $SHELL", "  2  $SHELL")
	}
	h := opened(t, t.TempDir(), called("log", "1"))
	is := func() string { return h.seen() + ", " + told() }
	leads := h.on("log").cmd.Process
	h.walk([]step{
		{"the desk", nil, is, ">log 1, log runs"},
		{"log called work", h.writes(called("work", "1")), is,
			">work 1, log runs"},
		{"the eye on 1", h.asks("go", "1"), is, "work >1, log runs"},
		{"1 called sh, unheard, and ended", func() {
			state.Put(state.Path("desk", "none"),
				[]byte(called("work", "sh")))
			h.entered("exit")()
		}, is, "work >2, log runs"},
		{"another in its place, and what leads log held", func() {
			leads.Signal(syscall.SIGSTOP)
			h.writes(text("page  waits page"))()
		}, is, ">page, " + lines("log runs", "page runs")},
		{"that let go", func() { leads.Signal(syscall.SIGCONT) }, told,
			lines("log runs", "page runs", "log hung up")},
		{"the window's end", func() { h.s.eye.pty.Close() }, told,
			lines("log runs", "page runs", "log hung up",
				"page hung up")},
	})
}

// fr show - shows what the group showed before, the one with the eye where it
// showed more, or what it is itself, which runs on, whatever the group is
// called by now, and says where there is none. fr go - goes to the group
// before.
func TestBefore(t *testing.T) {
	file, told := said(t)
	stand(t, map[string]string{"ran": teller(file)})
	h := opened(t, t.TempDir(), text("= _ | _", "log  cat",
		"work  ran work; cat", "  one  cat", "  two  cat"))
	work := func(words ...string) func() { // fr, asked from the group work
		return h.asksIn([]string{"FR=work"}, words...)
	}
	h.walk([]step{
		{"the desk", nil, h.seen, ">log work"},
		{"fr show -", work("show", "-"), h.answered,
			"fr: there is none before"},
		{"fr go one", work("go", "one"), h.seen, "log >one"},
		{"fr show -", work("show", "-"), h.seen, "log >work"},
		{"fr show -", work("show", "-"), h.seen, "log >one"},
		{"both", work("show", "two | one"), h.seen, "log two >one"},
		{"fr press work", work("press", "work"), h.seen, "log >work"},
		{"fr show -", work("show", "-"), h.seen, "log >one"},
		{"fr go -", work("go", "-"), h.seen, ">log one"},
		{"fr show -", work("show", "-"), h.seen, ">log work"},
		{"fr show -", work("show", "-"), h.seen, ">log one"},
		{"fr go -", work("go", "-"), h.seen, "log >one"},
		{"work ran once", nil, told, "work"},
		{"work called job", func() {
			h.writes(strings.Replace(h.text(), "work", "job", 1))()
		}, h.seen, "log >one"},
		{"fr show -", h.asksIn([]string{"FR=job"}, "show", "-"),
			h.seen, "log >job"},
		{"fr show -", h.asksIn([]string{"FR=job"}, "show", "-"),
			h.seen, "log >one"},
		{"job called work", func() {
			h.writes(strings.Replace(h.text(), "job", "work", 1))()
		}, h.seen, "log >one"},
		{"fr close one", work("close", "one"), h.seen, "log >two"},
		{"fr show -", work("show", "-"), h.answered,
			"fr: there is none before"},
	})
}

// A word of no name that is said from nowhere asks which, but - is of the tab
// with the eye. A name is found from there as fr names has it, wherever the
// eye is, and away, full and loose, there and back, leave the eye there.
func TestNowhere(t *testing.T) {
	stand(t, nil)
	log, tabs := text("log", "  1  cat"), text("  1  cat", "  2  cat")
	h := opened(t, t.TempDir(), text("= _ | _")+log+text("work")+tabs)
	h.walk([]step{
		{"fr go 2", h.asks("go", "2"), h.seen, "1 >2"},
		{"fr loose work", h.asks("loose", "work"), h.text,
			text("= _ | _") + log +
				text("work  84,1 80x37  = 2") + tabs},
		{"what moved", nil, h.answered, "%work"},
		{"fr loose work", h.asks("loose", "work"), h.text,
			text("= _ | _") + log + text("work  = 2") + tabs},
		{"fr full log", h.asks("full", "log"), h.seen, ">1"},
		{"and again", h.asks("full", "log"), h.seen, "1 >2"},
		{"fr away log", h.asks("away", "log"), h.seen, ">2"},
		{"and again", h.asks("away", "log"), h.seen, "1 >2"},
		{"fr away work", h.asks("away", "work"), h.seen, ">1"},
		{"and again", h.asks("away", "work"), h.seen, "1 >2"},
		{"fr away", h.asks("away"), h.answered, "fr: which name?"},
		{"fr full", h.asks("full"), h.answered, "fr: which name?"},
		{"fr loose", h.asks("loose"), h.answered, "fr: which name?"},
		{"fr close", h.asks("close"), h.answered, "fr: which name?"},
		{"fr show -", h.asks("show", "-"), h.seen, "1 >1"},
	})
}

// A group shows the first of its tabs, as many as fit. Where one that is to
// show would not, the last of those there that never had the eye goes, or else
// the one that had it longest ago.
func TestMany(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("= _ | _", "log  cat",
		"work  = _>24+", "  new  -  cat", "  one  cat", "  two  cat",
		"  six  cat", "  ten  -  echo a; cat", "  end  -  cat"))
	click := func(name string) func() {
		return h.clickAt(left, "work", name)
	}
	h.walk([]step{
		{"the desk", nil, h.seen, ">log one two six"},
		{"fr show new", h.asks("show", "new"), h.seen,
			">log new one two"},
		{"fr show six", h.asks("show", "six"), h.seen,
			">log new one six"},
		// a press gives the group's first the eye, which is one here
		{"a click on two", click("two"), h.seen, "log new one >two"},
		{"on ten, which says something", click("ten"), h.seen,
			"log one two >ten"},
		{"fr show end", h.asks("show", "end"), h.seen,
			"log two >ten end"},
	})
}

// A group that fr show brings has the place of another, and the eye where that
// had it. It gives the place back as it closes.
func TestPlace(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("= _ | work", "log  cat",
		"page  -  cat", "work  cat"))
	h.walk([]step{
		{"fr go work", h.asks("go", "work"), h.seen, "log >work"},
		{"fr go log", h.asks("go", "log"), h.seen, ">log work"},
		{"fr show page", h.asks("show", "page"), h.seen, ">page work"},
		{"fr close page", h.asks("close", "page"), h.seen,
			">log work"},
	})
}

// The eye goes to the program that a key or the pointer gives it: ` o the
// next, ` tab the one before, an arrow the one that way, of two the one that
// had it last; a move within its own, or a drag out of it, leaves it where it
// is.
func TestEye(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), work)
	fm, ed, sh := h.on("fm"), h.on("view"), h.on("shell")
	way := func(arrow string) func() { // the prefix, then an arrow
		return h.send(letters("`"), press(arrow))
	}
	over := func() {
		h.came(mouse(left, h.middle(ed, 8, 8)),
			mouse(left, h.middle(fm, 8, 8)))
	}
	h.walk([]step{
		{"fm drawn", nil, h.row, "page"},
		{"the pointer on fm", h.onto(fm, 8, 8), h.seen, fmEye},
		{"` o", h.types("`o"), h.seen, viewEye},
		{"` tab", way("TAB"), h.seen, fmEye},
		{"` tab", way("TAB"), h.seen, viewEye},
		{"` left", way("LEFT"), h.seen, fmEye},
		{"` left, none that way", way("LEFT"), h.seen, fmEye},
		{"` right", way("RIGHT"), h.seen, viewEye},
		{"` down", way("DOWN"), h.seen, shellEye},
		{"` down, none that way", way("DOWN"), h.seen, shellEye},
		{"` left", way("LEFT"), h.seen, fmEye},
		{"` right, back to where it came from", way("RIGHT"), h.seen,
			shellEye},
		{"` up", way("UP"), h.seen, viewEye},
		{"the pointer on the view", h.onto(ed, 8, 8), h.seen, viewEye},
		{"the pointer on fm", h.onto(fm, 8, 8), h.seen, fmEye},
		{"` tab", way("TAB"), h.seen, viewEye},
		{"the pointer moves within the view", h.onto(ed, 9, 8), h.seen,
			viewEye},
		{"the pointer on the shell", h.onto(sh, 4, 2), h.seen,
			shellEye},
		{"a drag from the view over fm", over, h.seen, viewEye},
	})
}

// ` t, f12 and fr away shell put the terminals away and bring them back, as a
// click on their group's name in the bottom row does, the eye leaving them for
// the one that had it before, and coming back.
func TestShell(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), away)
	f12 := h.hit("F12")
	h.walk([]step{
		{"the desk, as it starts", nil, h.seen, fmAlone},
		{"` t", h.types("`t"), h.seen, shellEye},
		{"the pointer on the view", h.onto(h.on("view"), 8, 8),
			h.seen, viewEye},
		{"` t", h.types("`t"), h.seen, viewAlone},
		{"` t", h.types("`t"), h.seen, shellEye},
		{"fr away shell", h.asks("away", "shell"), h.seen, viewAlone},
		{"and again", h.asks("away", "shell"), h.seen, shellEye},
		{"away once more", h.asks("away", "shell"), h.seen, viewAlone},
		{"a click in the bottom row", h.clickAt(left, "", "shell"),
			h.seen, shellEye},
		{"f12", f12, h.seen, viewAlone},
		{"f12", f12, h.seen, shellEye},
		{"a middle click in the bottom row", h.clickAt(middle, "",
			"shell"), h.text, work},
	})
}

// fm shows a file as it comes into its folder, with no key pressed.
func TestFolder(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), away)
	rows := func() string {
		var names []string
		if fm := h.on("fm"); fm.tree != nil {
			for _, k := range fm.tree.Kids {
				names = append(names, k.Text)
			}
		}
		return strings.Join(names, " ")
	}
	h.walk([]step{
		{"fm drawn", nil, rows, ". .. page arch.txt messages"},
		{"notes written", func() {
			os.WriteFile(filepath.Join(h.dir, "notes"), nil, 0o644)
		}, rows, ". .. page arch.txt messages notes"},
	})
}

// fm's cursor, moved by a key or a click, takes ed with it.
func TestFollow(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), away)
	h.walk([]step{
		{"the desk drawn", nil, h.follows, "page"},
		{"j", h.types("j"), h.follows, "arch.txt arch.txt"},
		{"j", h.types("j"), h.follows, "messages messages"},
		{"a click on arch.txt", h.clickOn(h.on("fm"),
			left, 8, 6), h.follows,
			"arch.txt arch.txt"},
	})
}

// A click on ed's mode, on its status line, turns it: normal to insert,
// and back.
func TestMode(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), away)
	ed := h.on("view")
	h.walk([]step{
		{"the desk drawn", nil, h.follows, "page"},
		{"j", h.types("j"), h.follows, "arch.txt arch.txt"},
	})
	// ed's mode, on its status line, its last row by now
	mode := h.clickOn(ed, left, 1, ed.high-1)
	h.walk([]step{
		{"the pointer on the view", h.onto(ed, 1, ed.high-1),
			h.seen, viewAlone},
		{"i all", h.types("iall "), h.edits,
			"insert all work  on one tree"},
		{"a click on the mode", mode, h.edits,
			"normal all work  on one tree"},
		{"a click on the mode", mode, h.edits,
			"insert all work  on one tree"},
		{"esc", h.hit("ESC"), h.edits,
			"normal all work  on one tree"},
	})
}

// The way in and back: right on a file in fm reads it, though fm had the whole
// room, e edits it, q comes back to fm, and d and esc go to the diff and back;
// left too, on read's top row folded. A click on the folder in read's head has
// read show it, and a right one opens it, in fm.
func TestInOut(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), away)
	// the group with the eye, what the view shows, and whether one group
	// has the room
	at := func() string {
		full := ""
		if len(h.s.screen.Shown()) == 1 {
			full = " full"
		}
		return h.s.eye.run.Group + " " + h.on("view").run.Name + full
	}
	// on clicks b on the folder in the view's head, and shown is at, and
	// what the view shows
	name := " " + filepath.Base(h.dir) + " "
	on := func(b int) func() {
		return func() {
			v := h.on("view")
			before, _, _ := strings.Cut(shows(v)[0], name)
			x := utf8.RuneCountInString(before) + 1
			h.clickOn(v, b, x, 0)()
		}
	}
	shown := func() string {
		return at() + " " + head(&h.on("view").app, h.dir)
	}
	esc := h.hit("ESC")
	h.walk([]step{
		{"the desk drawn", nil, h.row, "page"},
		{"j", h.types("j"), h.row, "arch.txt"},
		{"f1", h.hit("F1"), at, "fm edit full"},
		{"right", h.hit("RIGHT"), at, "view read"},
		{"e", h.types("e"), at, "view edit"},
		{"q", h.types("q"), at, "fm edit"},
		{"d", h.types("d"), at, "view diff"},
		{"esc", esc, at, "fm diff"},
		{"esc, once too many", esc, at, "fm diff"},
		{"right", h.hit("RIGHT"), at, "view read"},
		{"H, left", h.send(letters("gH"), press("LEFT")), at,
			"fm read"},
		{"right", h.hit("RIGHT"), shown, "view read arch.txt"},
		{"a click on the folder", on(left), shown, "view read ."},
		{"a right click on it", on(right), at, "fm read"},
		{"fm's row", nil, h.row, filepath.Base(h.dir)},
	})
}

// ` , asks the line of the tab with the eye in the bottom row, or where that
// has none its group's, and ` g that of a new group, called as the folder that
// the eye is in. One that is wrong is asked again. ` space puts all groups
// back, or has them loose.
func TestAsks(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), work)
	row := func() string {
		if h.v.bottom == nil || h.v.keys(h.s.eye) {
			return h.seen()
		}
		return bracketed(h.v.bottom.asked())
	}
	enter := press("ENTER")
	called := strings.NewReplacer("= edit", "= page", "  edit", "  page")
	h.walk([]step{
		{"the pointer on the view", h.onto(h.on("view"), 8, 8), row,
			viewEye},
		{"` ,", h.types("`,"), row, " edit  ed[ ]"},
		{"esc", h.hit("ESC"), row, viewEye},
		{"one that is wrong", h.send(letters("`,"), press("HOME"),
			press("C-DELETE"), letters("read  "), enter), row,
			" the text would say line 5: a second read: " +
				"read  ed[ ]"},
		{"mended", h.send(press("HOME"), press("C-DELETE"),
			letters("page  "), enter), row, "fm >page / 1"},
		{"` g", h.types("`g"), row,
			" " + filepath.Base(h.dir) + "[ ]"},
		{"and no answer", h.send(press("C-BACKSPACE"), enter), row,
			"fm >page / 1"},
		{"` g and a place", h.send(letters("`g"),
			press("C-BACKSPACE"), letters("log  9,9 40x9"),
			enter), row, "fm page / >1 / 1"},
		{"the text", nil, h.text, called.Replace(work) +
			text("log  9,9 40x9", "  1  $SHELL")},
		{"` space", h.types("` "), h.text, called.Replace(work) +
			text("log", "  1  $SHELL")},
		{"and again", h.types("` "), h.text, text(
			"= _:25 | (_ / _:15)", "fm  2,1 25x37",
			"view  30,1 134x21  = page", "  page  ed",
			"  read  ol read", "  diff  ol diff",
			"  hist  ol hist", "  info  ol info",
			"shell  30,23 134x15", "  1  $SHELL", "log",
			"  1  $SHELL")},
	})
}

// f1 gives the group with the eye the whole room, or takes it back, and so
// does a click on its ⛶; a middle one is nothing.
func TestFull(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), work)
	on := func(b int, group string) func() { // a click of b on its ⛶
		return func() { h.clickAt(b, group, "⛶")() }
	}
	f1 := h.hit("F1")
	h.walk([]step{
		{"the pointer on fm", h.onto(h.on("fm"), 8, 8), h.seen, fmEye},
		{"f1", f1, h.seen, ">fm"},
		{"a middle click on ⛶", on(middle, "fm"), h.seen, ">fm"},
		{"a click on it", on(left, "fm"), h.seen, fmEye},
		{"on the shell's", on(left, "shell"), h.seen, ">1"},
		{"f1", f1, h.seen, shellEye},
		{"on the view", h.onto(h.on("view"), 8, 8), h.seen, viewEye},
		{"f1", f1, h.seen, ">edit"},
	})
}

// q in fm asks first while ed holds work, which stays on its file as fm moves;
// y ends the desk, the work let go.
func TestQuit(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), away)
	fm, ed := h.on("fm"), h.on("view")
	quit := func() string {
		switch {
		case h.v.done:
			return "the desk ended"
		case fm.gone || ed.gone:
			return "a program ended"
		case fm.one:
			return fm.prompt
		}
		return "nothing asked"
	}
	file := func() string {
		b, _ := os.ReadFile(filepath.Join(h.dir, "arch.txt"))
		return string(b)
	}
	h.walk([]step{
		{"the desk drawn", nil, h.follows, "page"},
		{"j", h.types("j"), h.follows, "arch.txt arch.txt"},
		{"the pointer on the view", h.onto(ed, 8, 8), h.seen,
			viewAlone},
		{"i all esc", h.send(letters("iall "),
			press("ESC")), h.edits,
			"normal all work  on one tree"},
		{"the pointer on fm", h.onto(fm, 8, 8), h.seen, fmAlone},
		{"j", h.types("j"), h.follows, "messages arch.txt"},
		{"q", h.types("q"), quit, "discard unsaved arch.…? "},
		{"y", h.types("y"), quit, "the desk ended"},
		{"arch.txt, after", nil, file, arch},
	})
}

// ` ? goes to a group of the window's keys, which it makes as large as they
// are where the desk has none; × takes it off.
func TestKeys(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), away)
	line := func() string { // its line, and whether it says them all
		for _, l := range strings.Split(h.text(), NL) {
			p := h.on("keys")
			if strings.HasPrefix(l, "keys") && p != nil {
				return fmt.Sprint(l, " ", p.term.Above(),
					" off it, ", p.read() ==
						strings.Join(keyRows(), NL))
			}
		}
		return ""
	}
	made := "keys  39,6 88x31  wm -k 0 off it, true"
	h.walk([]step{
		{"fm drawn", nil, h.row, "page"},
		{"` ?", h.types("`?"), line, made},
		{"what shows", nil, h.seen, "fm edit / >keys"},
		{"`tab", h.send(letters("`"), press("TAB")), h.seen,
			">fm edit / keys"},
		{"` ? again", h.types("`?"), h.seen, "fm edit / >keys"},
		{"still one", nil, line, made},
		{"its ×", h.clickAt(left, "keys", "×"), h.text, away},
	})
}
