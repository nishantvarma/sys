package test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "sys/lib/char"
)

// TestPlaces: a pane stands where the text has its group, in a window of 200
// by 50, with its tag in the border over it. A group by hand is there as any
// other, one that shows two shows the first, and a + has each place that fits.
func TestPlaces(t *testing.T) {
	h := hosted(t)
	for _, c := range []struct{ desk, want string }{
		{"= _\nfm", "fm 0,1 200x49"},
		{"= _ | _\na  cat\nb  cat", lines("a 0,1 99x49",
			"b 100,1 100x49")},
		{"= _ / _\na  cat\nb  cat", lines("a 0,1 200x24",
			"b 0,26 200x24")},
		{"= fm:20 | (_ / shell:9)\nfm\nview  cat\nshell  cat",
			lines("fm 0,1 20x49", "view 21,1 179x40",
				"shell 21,42 179x8")},
		{"= _ | _\na  = x / y\n  x  cat\n  y  cat\nb  cat",
			lines("a/x 0,1 99x49", "b 100,1 100x49")},
		{"= _ / _\na  cat\nb  5,5 20x9  cat", lines(
			"a 0,1 200x24", "b 0,26 200x24")},
		{"= (_ | _) | _\na  cat\nb  cat\nc  cat", lines(
			"a 0,1 49x49", "b 50,1 49x49", "c 100,1 100x49")},
		{"= _:60 | _>60+\na  cat\nb  cat\nc  cat", lines(
			"a 0,1 60x49", "b 61,1 69x49", "c 131,1 69x49")},
		{"= _:20 / _>10+\na  cat\nb  cat\nc  cat\nd  -  cat",
			lines("a 0,1 200x19", "b 0,21 200x14",
				"c 0,36 200x14")},
	} {
		h.open(c.desk + NL)
		at, _ := h.ask("list-panes", "-t", h.window, "-F",
			"#{@name} #{pane_left},#{pane_top} "+
				"#{pane_width}x#{pane_height}")
		same(t, c.desk, at, c.want)
	}
}

// TestTag: the border over a pane has the tag of its group: its name, the
// names on it, with the one that shows lit, and at the right end the signs.
// Each sign takes a press by a number of its own, and so do the first five
// others, but for the name of a group that runs nothing itself.
func TestTag(t *testing.T) {
	h := hosted(t)
	h.open("= log:30 | keys:70 | _\nlog  cat\n  old  cat\nkeys  = e\n" +
		"  a  cat\n  b#  cat\n  c  cat\n  d  cat\n  e\n    x  cat\n" +
		"  f  cat\nfm\n")
	on := func(n int, name string) string {
		return fmt.Sprintf("#[range=control|%d]%s#[norange]", n, name)
	}
	const lit, not = "#[bold,bg=#262626]", "#[nobold,bg=default]"
	gap := func(n int) string { return strings.Repeat(" ", n) }
	signs := on(0, " – ") + on(8, " ⛶ ") + on(1, " × ")
	tags, _ := h.panes("#{@tag}")
	same(t, "the tags", lines(tags...), lines(
		on(2, lit+" log "+not)+on(3, " old ")+gap(7)+signs,
		" keys "+on(2, " a ")+on(3, " b## ")+on(4, " c ")+
			on(5, " d ")+on(6, lit+" e "+not)+" f "+gap(32)+signs,
		on(2, lit+" fm "+not)+gap(81)+signs))
}

// TestYours: a border that you dragged stays as names take turns. So does a
// pane that you split off, and while it is there the layout is yours, also
// where you killed the last pane of the desk. Then the text says it again.
func TestYours(t *testing.T) {
	h := hosted(t)
	h.open("= fm:20 | _\nfm\nview  = edit\n  edit  cat\n  read  cat\n")
	said := ""
	at := func() string {
		return said + h.tm("list-panes", "-t", h.window, "-F",
			"#{@name} #{pane_width}x#{pane_height}")
	}
	from := func(name string, words ...string) func() {
		return func() { said = h.from(name, words...) }
	}
	mine := ""
	walk(t, at, []step{
		{func() {}, lines("fm 20x49", "view/edit 179x49")},
		{func() {
			h.tm("resize-pane", "-t", h.pane("fm"), "-x", "60")
		}, lines("fm 60x49", "view/edit 139x49")},
		{from("fm", "go", "read"), lines("fm 60x49",
			"view/read 139x49")},
		{func() {
			mine = h.tm("split-window", "-d", "-P", "-F",
				"#{pane_id}", "-l", "9", "-t", h.pane("fm"),
				"cat")
		}, lines("fm 60x39", " 60x9", "view/read 139x49")},
		{from("fm", "go", "edit"), lines("fm 60x39", " 60x9",
			"view/edit 139x49")},
		{from("fm", "away"), lines("view/edit 200x39", " 200x9")},
		{func() { h.tm("kill-pane", "-t", h.pane("view/edit")) },
			"200x49"},
		{func() { h.fr(mine, "show", "read") }, lines("200x24",
			"view/read 200x24")},
		{func() { h.tm("kill-pane", "-t", mine) },
			"view/read 200x49"},
		{from("view/read", "go", "fm"), lines("fm 20x49",
			"view/read 179x49")},
	})
}

// TestWords: a word of fr changes the text, and the panes are those that it
// says then: the names of a group take turns in its place, and of two that
// show it is the one there. A program runs on while it is out of sight.
func TestWords(t *testing.T) {
	h := hosted(t)
	h.open(work)
	here := filepath.Join(h.dir, "here")
	os.Mkdir(here, 0o755)
	said := ""
	from := func(name string, words ...string) func() {
		return func() { said = h.from(name, words...) }
	}
	typed := func(name, line string) func() {
		return func() {
			said = ""
			h.keys(h.pane(name), line, "Enter")
		}
	}
	const (
		tag = " [shell 1 2 + – ⛶ ×]"
		one = "shell/1" + tag
		two = "shell/2" + tag + ` in here "told %2 shell/2."`
		out = "- view/read"
		// as edit goes to another group, and as it is back
		left  = `* view/read [view read – ⛶ ×] "in view/read"`
		there = `> view/edit [view read edit – ⛶ ×] "in view/edit"`
	)
	fm, edit := "* "+fmCard, "* "+view("edit")
	now := func() string { return said + h.held() }
	walk(t, now, []step{
		{func() {}, laid},
		{from("fm", "go", "read"), text(fm, "> "+view("read"),
			"* "+shell, "- view/edit")},
		{from("view/read", "show", "-"), text(fm, "> "+view("edit"),
			"* "+shell, out)},
		{from("view/edit", "go", "-"), text("> "+fmCard, edit,
			"* "+shell, out)},
		{from("view/edit", "full"), text(fm, "> "+strings.Replace(
			view("edit"), `"`, `zoomed "`, 1), "* "+shell, out)},
		{from("view/edit", "full"), text(fm, "> "+view("edit"),
			"* "+shell, out)},
		{typed("shell/1", "cd here; "+fr+" add 'echo told $card "+
			"$FR.; exec cat'; cd .."), text(fm, "> "+view("edit"),
			"* "+one, "- shell/2", out)},
		{from("fm", "go", "2"), text(fm, edit, "> "+two,
			"- shell/1", out)},
		{from("shell/2", "show", "read | edit"), text(fm, edit,
			"> "+two, "- shell/1", out)},
		{from("view/edit", "show", "edit"), text(fm, edit, "> "+two,
			"- shell/1", out)},
		{from("fm", "close", "2"), text(fm, edit, "> "+shell, out)},
		{from("fm", "away", "shell"), text(fm, "> "+view("edit"),
			"- shell/1", out)},
		{from("fm", "away", "shell"), text(fm, edit, "> "+shell, out)},
		{from("fm", "loose", "*"), text("%shell", fm, edit,
			"> "+shell, out)},
		{from("fm", "move", "edit", "shell"), text("%edit", fm, left,
			`> shell/edit [shell 1 edit + – ⛶ ×] "in view/edit"`,
			"- shell/1")},
		{from("fm", "loose", "edit"), text("%edit", fm, left,
			`> edit [edit – ⛶ ×] "in view/edit"`, "- shell/1")},
		{from("fm", "move", "%edit", "view"), text("%edit", fm, there,
			"* "+shell, out)},
		{func() { said = h.fr(h.pane("fm"), "go", "-t") }, text(
			"fr: -t names nothing", "exit status 1", fm, there,
			"* "+shell, out)},
	})
	b, _ := os.ReadFile(filepath.Join(h.home, ".local/state/sys/desk",
		h.window))
	same(t, "the text, with a place for each", string(b), text("= work",
		"fm  0,0 39x50", "view  40,0 160x33  = edit",
		"  read  ol read", "  edit  ed", "shell  40,33 160x17",
		"  1  $SHELL"))
}

// TestBefore: fr show - shows what the group showed before, or what it is
// itself, and says where there is none, or none any more, as where the group
// itself does not show, or has the place of another.
func TestBefore(t *testing.T) {
	h := hosted(t)
	h.open("= _ | _\nlog  cat\nwork  cat\n  one  cat\n  two  cat\n")
	said := ""
	from := func(name string, words ...string) func() {
		return func() { said = h.from(name, words...) }
	}
	now := func() string {
		return said + h.tm("list-panes", "-t", h.window, "-F",
			"#{?pane_active,>,}#{@name}")
	}
	none := text("fr: there is none before")
	walk(t, now, []step{
		{from("work", "show", "-"), none + lines(">log", "work")},
		{from("log", "go", "one"), lines("log", ">work/one")},
		{from("work/one", "show", "-"), lines("log", ">work")},
		{from("work", "show", "-"), lines("log", ">work/one")},
		{func() { said = ""; h.written(NL+"work", NL+"job") },
			lines("log", ">job/one")},
		{from("job/one", "show", "-"), lines("log", ">job")},
		{from("job", "show", "-"), lines("log", ">job/one")},
		{func() { h.written(NL+"job", NL+"work") },
			lines("log", ">work/one")},
		{from("work/one", "go", "log"), lines(">log", "work/one")},
		{from("log", "close", "one"), lines(">log", "work/two")},
		{from("work/two", "show", "-"), none + lines(">log",
			"work/two")},
		{from("log", "away", "work"), ">log"},
		{func() {
			said = h.told([]string{"TMUX=" + h.server,
				"FR=work/two", "FR_WINDOW=" + h.window},
				[]string{"show", "-"})
		}, none + text("exit status 1") + ">log"},
		{func() {
			h.writes("= _ | _", "= _")
			h.from("log", "go", "work")
			said = h.from("work", "go", "log")
		}, ">log"},
		{from("log", "show", "-"), none + ">log"},
	})
}

// TestMany: a + on the desk has as many groups as fit. Where one more is to
// show the one goes that had the eye longest ago.
func TestMany(t *testing.T) {
	h := hosted(t)
	h.open("= _>60+\na  cat\nb  cat\nc  cat\nd  -  cat\n")
	from := func(name string, words ...string) func() {
		return func() { h.from(name, words...) }
	}
	walk(t, func() string {
		return h.tm("list-panes", "-t", h.window, "-F",
			"#{?pane_active,>,}#{@name}")
	}, []step{
		{func() {}, lines(">a", "b", "c")},
		{from("a", "go", "c"), lines("a", "b", ">c")},
		{from("c", "go", "b"), lines("a", ">b", "c")},
		{from("b", "go", "d"), lines("b", "c", ">d")},
	})
}

// TestPress: a press on a name, by its number on the border, runs its text out
// of sight, and shows it where that says something: a program that runs still
// as it is, and one that ended anew. The eye goes to the group pressed. A sign
// does what it says at once. A group's own name is its own, whatever a tab of
// it is called.
func TestPress(t *testing.T) {
	h := hosted(t)
	h.open("= _ | _ | _" + `
fm
b      echo b >>b; wc -l <b
  4    true
  b    false
a      cat
  says  echo a >>says; echo ` + "`{wc -l <says}" + ` $card $FR; exec cat
  ends  echo a >>ends; wc -l <ends
  mute  echo ran >mute
`)
	press := func(name string, n int) func() {
		return func() {
			if s := h.from(name, "press", fmt.Sprint(n)); s != "" {
				t.Fatalf("a press on %d says %s", n, s)
			}
		}
	}
	// by presses a name, as it is said on the group of another
	by := func(from, name string) func() {
		return func() { h.fr(h.pane(from), "press", name) }
	}
	const (
		b    = "b [b 4 b – ⛶ ×] "
		tag  = " [a says ends mute – ⛶ ×] "
		a    = "a" + tag + `""`
		says = "a/says" + tag + `"1 %a a/says"`
		ends = "a/ends" + tag
	)
	one := "* " + b + `"1" ended`
	fm := lines("* "+fmCard, one)
	walk(t, h.held, []step{
		{func() {}, text("> "+fmCard, one, "* "+a)},
		{press("a", 3), text(fm, "> "+says, "- a")},
		{press("a/says", 4), text(fm, "> "+ends+`"1" ended`, "- a",
			"- a/says")},
		{press("a/ends", 3), text(fm, "> "+says, "- a", "- a/ends")},
		{press("a/says", 4), text(fm, "> "+ends+`"2" ended`, "- a",
			"- a/says")},
		{press("a/ends", 5), text(fm, "> "+ends+`"2" ended`, "- a",
			"- a/says")},
		{press("a/ends", 2), text(fm, "> "+a, "- a/ends", "- a/says")},
		// said by name, from another group
		{by("a", "4"), text("* "+fmCard, "> "+b+`"1" ended`, "* "+a,
			"- a/ends", "- a/says")},
		{by("fm", "ends"), text(fm, "> "+ends+`"3" ended`, "- a",
			"- a/says")},
		{press("b", 2), text("* "+fmCard, "> "+b+`"2" ended`,
			"* "+ends+`"3" ended`, "- a", "- a/says")},
	})
	mute, _ := os.ReadFile(filepath.Join(h.dir, "mute"))
	same(t, "what mute did", string(mute), text("ran"))
}

// TestLate: what a name says once it shows, one of two that are to, changes
// nothing; and it is no error once its line is gone.
func TestLate(t *testing.T) {
	h := hosted(t)
	h.open("= _ | _\nfm\na  cat\n  late  cat\n")
	h.from("a", "press", "3")
	pane := h.pane("a/late")
	said := func() string {
		return h.told([]string{"TMUX=" + h.server,
			"FR_WINDOW=" + h.window}, []string{"said", pane}) +
			h.held()
	}
	const tag = ` [a late – ⛶ ×] ""`
	fm := "* " + fmCard
	h.from("a", "go", "late")
	h.from("fm", "show", "a | late")
	same(t, "one of two", said(), text(fm, "> a/late"+tag, "- a"))
	h.writes("  = a | late  cat\n  late  cat\n", "  cat\n")
	same(t, "gone", said(), text(fm, "> a/late"+tag, "- a"))
}

// TestThere: what a press starts is in the folder of the pane pressed, and
// that one has the eye till it shows.
func TestThere(t *testing.T) {
	h := hosted(t)
	os.Mkdir(filepath.Join(h.dir, "here"), 0o755)
	h.open("log\n  one  $SHELL\n  two  $SHELL\n  mute  true\n  in  pwd\n")
	eye := func() string {
		name, id, _ := strings.Cut(h.tm("display", "-p", "-t",
			h.window, "#{@name} #{pane_id}"), " ")
		if name == "log/in" {
			name += " " + filepath.Base(h.screen(id))
		}
		return name
	}
	press := func(n string) func() {
		return func() { h.from("log/one", "press", n) }
	}
	h.keys(h.pane("log/one"), "cd here", "Enter")
	walk(t, eye, []step{
		{func() {}, "log/one"},
		{press("4"), "log/one"},
		{press("5"), "log/in here"},
	})
}

// TestQuick: a program may end as it is started, true say, and fr says its
// name all the same. Out of sight nothing stays of it but its line, and in
// sight it is there as it ended.
func TestQuick(t *testing.T) {
	h := hosted(t)
	h.open(work)
	said := ""
	from := func(name string, words ...string) func() {
		return func() { said = h.from(name, words...) }
	}
	const tag = " [shell 1 2 + – ⛶ ×]"
	fm, edit := "* "+fmCard, "* "+view("edit")
	steps := []step{{from("fm", "go", "1"), text(fm, edit, "> "+shell)}}
	for _, run := range []string{"true", "sleep 0.01", "sleep 0.02"} {
		steps = append(steps, []step{
			{from("shell/1", "add", run), text("%2", fm, edit,
				"> shell/1"+tag)},
			{from("shell/1", "go", "2"), text(fm, edit,
				"> shell/2"+tag+` "" ended`, "- shell/1")},
			{from("shell/2", "close", "2"), text(fm, edit,
				"> "+shell)},
		}...)
	}
	walk(t, func() string { return said + h.held() }, steps)
}

// TestNew: a terminal that is added is a tab where one is, and once it shows
// is in the place of that. As it ends the first that is left shows, by
// whatever name, and has the eye too. The terminals are put away as one, and
// come back as one.
func TestNew(t *testing.T) {
	h := hosted(t)
	h.open(work)
	from := func(name string, words ...string) func() {
		return func() { h.from(name, words...) }
	}
	const tag = " [shell 1 2 + – ⛶ ×]"
	fm, edit := "* "+fmCard, "* "+view("edit")
	walk(t, h.held, []step{
		{from("shell/1", "go", "1"), text(fm, edit, "> "+shell)},
		{from("shell/1", "add"), text(fm, edit, "> shell/1"+tag,
			"- shell/2")},
		{from("shell/1", "go", "2"), text(fm, edit, "> shell/2"+tag,
			"- shell/1")},
		{from("shell/2", "away", "$SHELL*"), text("> "+fmCard, edit,
			"- shell/1", "- shell/2")},
		{from("fm", "away", "$SHELL*"), text(fm, edit,
			"> shell/2"+tag, "- shell/1")},
		{func() { h.written(NL+"shell", NL+"sh") }, text(fm, edit,
			"> sh/2 [sh 1 2 + – ⛶ ×]", "- sh/1")},
		{func() { // 2 is 1 on the border, and the group shell again
			h.writes(NL+"sh"+NL, NL+"shell"+NL)
			h.from("sh/2", "press", "2")
		}, text(fm, edit, "> shell/1"+tag, "- shell/2")},
		{func() { h.keys(h.pane("shell/1"), "exit", "Enter") }, text(
			fm, edit, "> shell/2 [shell 2 + – ⛶ ×]")},
	})
}

// TestBack: a group that shows in the place of another gives it that again as
// it ends, by whatever name, and the eye too; but one that was put away by
// itself does not come back as another ends.
func TestBack(t *testing.T) {
	h := hosted(t)
	h.open("= _ | _\nfm\none  $SHELL\ntwo  -  $SHELL\n")
	from := func(name string, words ...string) func() {
		return func() { h.from(name, words...) }
	}
	written := func(was, is string) func() {
		return func() { h.written(was, is) }
	}
	const uno, two = "uno [uno + – ⛶ ×]", "two [two + – ⛶ ×]"
	fm := "* " + fmCard
	ends := func() { h.keys(h.pane("two"), "exit", "Enter") }
	walk(t, h.held, []step{
		{from("fm", "go", "two"), text(fm, "> "+two, "- one")},
		{written("one ", "uno "), text(fm, "> "+two, "- uno")},
		{ends, text(fm, "> "+uno)},
		{written("uno", "two  -  $SHELL"+NL+"uno"), text(fm,
			"> "+uno)},
		{from("uno", "away"), text("> "+fmCard, "- uno")},
		{from("fm", "go", "two"), text(fm, "> "+two, "- uno")},
		{ends, text("> "+fmCard, "- uno")},
	})
}

// TestPoured: the text of the desk is a file, and what is written there the
// next word of fr shows. A line called another is the same program, one that
// went takes its own along, and one that came starts. As two change places the
// eye stays with its own. A text that cannot be read changes nothing.
func TestPoured(t *testing.T) {
	h := hosted(t)
	h.open(work)
	said := ""
	written := func(was, is string) func() {
		return func() { said = h.written(was, is) }
	}
	now := func() string { return said + h.held() }
	const (
		ed   = `* view/as [view as read – ⛶ ×] "in view/edit"`
		more = `* more [more – ⛶ ×] "more %more"`
		last = "* " + shell
		new  = `* new [new – ⛶ ×] "hi"`
	)
	fm, names := "> "+fmCard, []string{"%fm: fm fm keys",
		"%as: ed view shown", "%1: bash shell shown"}
	walk(t, now, []step{
		{func() { said = h.from("fm", "names") }, text(
			"%fm: fm fm keys", "%edit: ed view shown",
			"%1: bash shell shown") + laid},
		{written("= edit\n  edit  ", "= as\n  as    "), text(append(
			names, fm, ed, last)...)},
		{written("  as ", "  no "), text(
			"fr: line 3: as names nothing", fm, ed, last)},
		{written("  no ", "  as "), text(append(names, fm, ed,
			last)...)},
		{written("shell\n", "more  echo more $card; exec cat\n"+
			"shell\n"),
			text("%fm: fm fm keys", "%as: ed view shown",
				"%more: echo more shown",
				"%1: bash shell before", fm,
				ed, more, "- shell/1")},
		{written("shell\n  1     $SHELL\n", ""), text(
			"%fm: fm fm keys", "%as: ed view shown",
			"%more: echo more shown", fm, ed, more)},
		// a word was cut short before it kept the text that it showed
		{func() {
			plant(t, filepath.Join(h.home,
				".local/state/sys/shown"),
				map[string]string{h.window: "fm\n"})
			said = h.from("fm", "names")
		}, text("%fm: fm fm keys", "%as: ed view shown",
			"%more: echo more shown", fm, ed, more)},
		{func() {
			h.writes("more ", "new  cat\nmore ")
			said = h.from("fm", "type", "new", "hi")
		}, text(fm, ed, new, "- more")},
		{written("= work", "= view:25 | (fm / _:12)"), text(
			"%fm: fm fm keys", "%as: ed view shown",
			"%new: cat new shown", "%more: echo more before",
			strings.Replace(ed, " read", "", 1), fm, new,
			"- more")},
	})
	// and with such a text none opens
	plant(t, h.dir, map[string]string{"no.desk": "= fm | no\nfm\n"})
	windows := h.tm("list-windows", "-a")
	same(t, "fr no.desk", h.fr(h.pane("fm"), "no.desk"), text(
		"fr: line 1: no names nothing", "exit status 1"))
	same(t, "the windows", h.tm("list-windows", "-a"), windows)
}

// TestUnder: a name that says nothing leaves the terminal of its group in
// sight, and is told by $card which that is: this one runs your last line
// there once more.
func TestUnder(t *testing.T) {
	needs(t, "9")
	h := hosted(t)
	scripts(t, h.bin, "c", "choice", "each", "nouns", "p", "running",
		"take", "unsaved", "written")
	h.open(work + "  again   echo !! | p $card >/dev/null" + NL)
	shell := h.pane("shell/1")
	now := func() string {
		_, at, _ := strings.Cut(h.held(), "shell/")
		return h.screen(shell) + NL + at
	}
	const at = "1 [shell 1 again + – ⛶ ×]" + NL
	walk(t, now, []step{
		// what is typed before the prompt is there shows twice
		{func() { h.keys(shell, "PS1='$ '; clear", "Enter") },
			text("$") + at},
		{func() { h.keys(shell, "echo hi", "Enter") }, text(
			"$ echo hi", "hi", "$") + at},
		{func() { h.from("shell/1", "press", "3") }, text("$ echo hi",
			"hi", "$ !!", "echo hi", "hi", "$") + at},
	})
}
