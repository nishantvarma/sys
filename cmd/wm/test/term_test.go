package main

import (
	"fmt"
	"image"
	"io"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/desk"
	"sys/lib/state"
	"sys/lib/vt"
)

// shell is what the terminals' tests drive and read: the desk on the folder
// the tests carry, some pixels taller than its last whole row, with the
// pointer on its terminal at inside, which shows its prompt.
type shell struct {
	*rig
	inside image.Point
}

// listed is the terminal once ls has run there, and both the two files of its
// line.
var listed = lines("$ ls", both+"  page", "$")

const both = "arch.txt  messages"

// onShell is the terminal of a desk opened on the tests' folder.
func onShell(t *testing.T) *shell {
	h := opened(t, folder(t), work)
	h.size.Y += 5
	p := &shell{rig: h}
	p.walk([]step{{"the terminal drawn", nil, p.shown, "$"}})
	p.inside = p.cell(4, 4)
	p.walk([]step{{"the pointer there", p.send(mouse(0, p.inside)),
		p.seen, shellEye}})
	return p
}

// one is the terminal that shows, the first where more do.
func (p *shell) one() *program { return p.rig.on("shell") }

// rowsBack is how many rows its view is back, and marked what is marked on it.
func (p *shell) rowsBack() string { return fmt.Sprint(p.one().term.Back()) }

func (p *shell) marked() string { return marks(p.one().term, p.one().mark) }

// shown is its screen, and last its last line.
func (p *shell) shown() string { return p.one().read() }

func (p *shell) last() string {
	ls := strings.Split(p.shown(), NL)
	return ls[len(ls)-1]
}

// cell is the middle of cell x of line y of its terminal.
func (p *shell) cell(x, y int) image.Point { return p.middle(p.one(), x, y) }

// more is the desk with three terminals in one group.
const more = work + `  2  $SHELL
  3  $SHELL
`

// names is the terminals, those that show marked >, and the last line.
func (p *shell) names() string {
	var names []string
	for _, r := range p.s.desk.Runs() {
		switch {
		case !desk.Terminal(r.Text):
		case p.s.spot(r) != nil:
			names = append(names, ">"+r.Name)
		default:
			names = append(names, r.Name)
		}
	}
	return strings.Join(names, " ") + ": " + p.last()
}

// prints is a step in which a program prints n lines, no key pressed.
func (p *shell) prints(n int) func() {
	return func() {
		out := []byte(strings.Repeat("a line"+CRLF, n))
		p.s.events <- news{p: p.one(), out: out}
	}
}

// A terminal takes keys and shows the shell, a left click on a word there
// makes it cur, and ` k clears it but the prompt.
func TestTerminal(t *testing.T) {
	stand(t, nil)
	p := onShell(t)
	// the m of messages, in ls's line
	onWord := p.send(click(left, p.cell(10, 1))...)
	cur := func() string {
		return state.Read(state.Path("cur", "none"))
	}
	p.walk([]step{
		{"ls", p.entered("ls"), p.shown, listed},
		{"a click on messages", onWord, cur,
			filepath.Join(p.dir, "messages")},
		{"` k", p.types("`k"), p.shown, "$"},
	})
}

// A view has no terminal for ` k to clear, and stays.
func TestView(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), alone("fm ."))
	where := func() string { return cursor(&h.on("one").app) }
	h.walk([]step{
		{"fm drawn", nil, where, "page"},
		{"` k, and j", h.types("`kj"), where, "arch.txt"},
	})
}

// fr read gives the rows gone off a terminal's top, then its screen;
// the wheel takes the view back, three rows a notch, which X says twice,
// and so does shift with page up or home, and a key typed takes it live.
func TestRead(t *testing.T) {
	stand(t, nil)
	p := onShell(t)
	p.walk([]step{
		{"seq 30", p.entered("seq 30"), p.last, "$"},
		{"fr read shell", p.asks("read", "shell"), p.answered,
			lines("$ seq 30", seq(1, 30), "$")},
		{"a notch up", p.send(click(up, p.inside)...), p.rowsBack,
			"3"},
		{"a key", p.types("l"), p.rowsBack, "0"},
		{"shift and page up", p.hit("S-PGUP"),
			p.rowsBack, "13"},
		{"shift and home", p.hit("S-HOME"),
			p.rowsBack, "18"},
		{"home, the shell's", p.hit("HOME"), p.rowsBack,
			"0"},
	})
}

// ` e opens in ed, at its last line, all that the terminal said, and again as
// it is then, though it be as many lines.
func TestSaid(t *testing.T) {
	stand(t, nil)
	p := onShell(t)
	line := func() string { return cursor(&p.rig.on("edit").app) }
	p.walk([]step{
		{"arch.txt said", p.entered("clear; echo arch.txt"), p.shown,
			lines("arch.txt", "$")},
		{"` e", p.types("`e"), p.edits, "normal arch.txt"},
		{"its last line", nil, line, "$"},
		{"the eye there", nil, p.seen, viewEye},
		{"` tab, the eye back", p.send(letters("`"), press("TAB")),
			p.seen, shellEye},
		{"messages said", p.entered("clear; echo messages"), p.shown,
			lines("messages", "$")},
		{"` e", p.types("`e"), p.edits, "normal messages"},
	})
}

// A program that a sentence started runs what it is handed, unasked.
func TestTalk(t *testing.T) {
	stand(t, nil)
	p := onShell(t)
	p.walk([]step{
		{"t % cat", p.asks("add", "cat"), p.answered, "%2"},
		{"r %2", p.asks("show", "%2"), p.seen, "fm edit / >2"},
		{"enter in ed on sum(a)", p.asks("hand", "sum(a)"),
			func() string { return p.rig.on("2").read() },
			lines("sum(a)", "sum(a)")},
	})
}

// fr hand, type and read reach a terminal by the window's socket,
// asked by fr or by a client that is not, and say why where they
// cannot. What is typed to a view is one of its verbs.
func TestWords(t *testing.T) {
	stand(t, nil)
	p := onShell(t)
	// outside is asks run in a tmux pane, told the window by its name
	outside := func(args ...string) func() {
		return p.asksIn([]string{"TMUX_PANE=%1"}, args...)
	}
	// raw puts a line to the window's socket as it is, as a client
	// that is not fr would, and keeps the line it answers; gone
	// is a client that goes before its answer
	raw := func(line string) func() {
		return func() {
			go func() {
				c, err := net.Dial("unix", state.Socket())
				if err != nil {
					p.answers <- err.Error()
					return
				}
				defer c.Close()
				fmt.Fprintln(c, line)
				out, _ := io.ReadAll(c)
				p.answers <- strings.TrimRight(string(out),
					NL)
			}()
		}
	}
	gone := func(line string) func() {
		return func() {
			c, err := net.Dial("unix", state.Socket())
			if err == nil {
				fmt.Fprintln(c, line)
				c.Close()
			}
		}
	}
	echoed := lines(listed+"  ls page", "$ echo hi", "hi", "$")
	p.walk([]step{
		{"ls", p.entered("ls"), p.shown, listed},
		{"fr hand ls page", p.asks("hand", "ls", "page"), p.shown,
			listed + "  ls page"},
		{"return", p.hit("ENTER"), p.shown,
			lines(listed+"  ls page", "$")},
		{"fr type shell echo hi and a line's end", p.asks("type",
			"shell", "echo", text("hi")), p.shown, echoed},
		{"fr read shell", p.asks("read", "shell"), p.answered, echoed},
		{"with no line's end it waits", p.asks("type", "shell", "ls"),
			p.last, "$ ls"},
		{"ctrl-u", p.hit("C-u"), p.last, "$"},
		{"fr read nowhere", p.asks("read", "nowhere"), p.answered,
			"fr: nowhere names nothing"},
		{"fr read read, by which running knows it", p.asks("read",
			"read"), p.answered,
			"fr: view/read has not run yet"},
		{"fr type fm out", p.asks("type", "fm", "out"), p.row,
			filepath.Base(p.dir)},
		{"fr read shell, asked from a tmux pane", outside("read",
			"shell"), p.answered, echoed},
		{"a word the window has not", raw(`{"word":"dance"}`),
			p.answered, `{"err":"no word dance"}`},
		{"an ask of type, its fr gone", gone(`{"word":"type",` +
			`"args":["shell","echo late\\n"]}`), p.shown,
			echoed},
		{"fr read nowhere, asked after it", p.asks("read",
			"nowhere"), p.answered, "fr: nowhere names nothing"},
		{"nothing sent", nil, p.shown, echoed},
		{"yes", p.entered("yes"), p.last, "y"},
		{"fr hand ls, no shell at its prompt", p.asks("hand", "ls"),
			p.answered, "fr: no shell at its prompt"},
		{"fr type shell ls", p.asks("type", "shell", "ls"),
			p.answered, "fr: yes runs in shell"},
		{"ctrl-c", p.hit("C-c"), p.last, "$"},
	})
}

// A terminal that is added is a tab of the group that has one, its name the
// first number free there, or else of a new group. ` c shows it, and fr add
// says its name and shows it not. It goes with its shell, by ` x and by ×, and
// the one that it was shown in the place of is back.
func TestNew(t *testing.T) {
	stand(t, nil)
	p := onShell(t)
	tag := func() string { return p.tag("shell") }
	p.walk([]step{
		{"` c", p.types("`c"), p.seen, "fm edit / >2"},
		{"fr add, which says its name", p.asks("add"), p.answered,
			"%3"},
		{"and does not show it", nil, tag, "shell 1 >2 3 + – ⛶ ×"},
		{"3", p.clickAt(left, "shell", "3"), p.seen, "fm edit / >3"},
		{"` x", p.types("`x"), p.seen, "fm edit / >2"},
		{"sleep 30 & exit", p.entered("sleep 30 & exit"), p.seen,
			shellEye},
		{"+", p.clickAt(left, "shell", "+"), p.seen, "fm edit / >2"},
		{"×", p.clickAt(left, "shell", "×"), p.seen, shellEye},
		{"exit, of the last", p.entered("exit"), p.seen, fmAlone},
		{"` c", p.types("`c"), p.seen, shellEye},
		{"a group again", nil, tag, "shell >1 + – ⛶ ×"},
		{"fr add, told a name", p.asks("add", "%build", "cat"),
			p.answered, "%build"},
		{"its text", p.asks("type", "build", "hi"), func() string {
			return p.on("build").read()
		}, lines("hi", "hi")},
		{"another name", p.asks("move", "build", "%tests"), p.answered,
			"%tests"},
		{"you go with it, and it runs on", nil, func() string {
			return tag() + ": " + p.on("tests").read()
		}, "shell 1 >tests + – ⛶ ×: " + lines("hi", "hi")},
		{"a name that is there", p.asks("move", "tests", "%1"),
			p.answered, "fr: 1 is no group for tests"},
		{"` ,", p.types("`,"), func() string {
			if p.v.bottom == nil {
				return ""
			}
			return bracketed(p.v.bottom.asked())
		}, " tests  cat[ ]"},
		{"another name there", p.send(press("HOME"), press("DELETE"),
			letters("b"), press("ENTER")), tag,
			"shell 1 >bests + – ⛶ ×"},
		{"and it runs on", nil, func() string {
			return p.on("bests").read()
		}, lines("hi", "hi")},
	})
}

// A group's names turn by its tag, by a word and by the prefix: a name and ` 1
// show one, ` ] and ` [ the next and the one before, round, and ` x closes it;
// a middle click on its name does nothing. The group goes with the last.
func TestNames(t *testing.T) {
	stand(t, nil)
	p := onShell(t)
	// the last row, of which the window shows part
	bottom := p.send(click(left, image.Pt(100, 803))...)
	on := func(b int, name string) func() {
		return p.clickAt(b, "shell", name)
	}
	p.walk([]step{
		{"its tag", p.writes(more), func() string {
			return p.tag("shell")
		}, "shell >1 2 3 + – ⛶ ×"},
		{"a click on the last row, part of one", bottom, p.names,
			">1 2 3: $"},
		{"2", on(left, "2"), p.names, "1 >2 3: $"},
		{"its own name, and its slot", p.entered(
			"echo $card $WINDOWID"), p.shown,
			lines("$ echo $card $WINDOWID", "%2 2", "$")},
		{"fr go 1", p.asks("go", "1"), p.names, ">1 2 3: $"},
		{"` 3", p.types("`3"), p.names, "1 2 >3: $"},
		{"` ], round", p.types("`]"), p.names, ">1 2 3: $"},
		{"` ]", p.types("`]"), p.names, "1 >2 3: $"},
		{"` [", p.types("`["), p.names, ">1 2 3: $"},
		{"` [, round", p.types("`["), p.names, "1 2 >3: $"},
		{"fr show -", p.entered("fr show -"), p.names, ">1 2 3: $"},
		{"` x", p.types("`x"), p.names, "2 >3: $"},
		{"a middle click on 2", on(middle, "2"), p.names, "2 >3: $"},
		{"` x", p.types("`x"), p.names, ">2: $"},
		{"exit, of the last", p.entered("exit"), p.seen, fmAlone},
	})
}

// What is handed over goes to the terminal that had the eye last of those that
// still run.
func TestHanded(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("= _ | _", "shell", "  1  $SHELL",
		"log  true"))
	ended := func() string {
		if !h.on("log").gone {
			return "log runs"
		}
		return h.seen()
	}
	h.walk([]step{
		{"fr go log, which has ended", h.asks("go", "log"), ended,
			"1 >log"},
		{"fr hand ls", h.asks("hand", "ls"), func() string {
			return h.on("1").read()
		}, "$  ls"},
	})
}

// ` % puts a terminal beside those shown, ` " puts one under them, and ` !
// leaves the one with the eye alone. fr show has any names of a group stand as
// a shape says.
func TestSplit(t *testing.T) {
	stand(t, nil)
	onShell(t).strokes([]stroke{
		{"`%", "fm edit / 1 >2"},
		{"`\"", "fm edit / 1 / 2 / >3"},
		{"`%", "fm edit / 1 2 3 >4"},
		{"`!", "fm edit / >4"},
		{"`\"", "fm edit / 4 / >5"},
		{"fr show 'edit | read'" + NL, "fm edit read / 4 / >5"},
		{"fr go read" + NL, "fm edit >read / 4 / 5"},
		{"`!", "fm >read / 4 / 5"},
	})
}

// A group that is a terminal itself takes another beside it, and is a group of
// those left as that ends, or it.
func TestItself(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("1  $SHELL"))
	h.strokes([]stroke{
		{"`%", "1 >2"},
		{"exit" + NL, ">1"},
		{"`%", "1 >2"},
		{"`o", ">1 2"},
		{"exit" + NL, ">2"},
		{"`%", "2 >3"},
	})
}

// fr show shows just the names it is told, as its shape has them. The eye
// stays, or goes to the one of them that had it last when its own is left out.
// fr go moves it to a name in sight, and shows one out of sight alone.
func TestOnly(t *testing.T) {
	stand(t, nil)
	onShell(t).strokes([]stroke{
		{"`%`%", "fm edit / 1 2 >3"},
		{"fr show '3 | 1'" + NL, "fm edit / >3 1"},
		{"fr go 1" + NL, "fm edit / 3 >1"},
		{"fr go 2" + NL, "fm edit / >2"},
		{"fr show '1 | 3'" + NL, "fm edit / >1 3"},
	})
}

// ` tab goes to the group before, and ` o to the next name. ` t puts the
// terminals away, and brings them back with the eye on the one that had it; a
// digit brings them back too, with the eye on that one.
func TestBack(t *testing.T) {
	stand(t, nil)
	onShell(t).strokes([]stroke{
		{"`%", "fm edit / 1 >2"},
		{"`" + TAB, ">fm edit / 1 2"},
		{"`" + TAB, "fm edit / 1 >2"},
		{"`t", fmAlone},
		{"`t", "fm edit / 1 >2"},
		{"`o`o`o", "fm edit / >1 2"},
		{"`t", viewAlone},
		{"`2", "fm edit / 1 >2"},
		{"`c", "fm edit / >3"},
		{"`1", shellEye},
		{"`t", viewAlone},
		{"`t", shellEye},
	})
}

// A digit is a tab of the group with the eye, before what else is called so.
func TestDigit(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("= _ | _ | _", "1  $SHELL", "fm",
		"log  = 2", "  1  $SHELL", "  2  $SHELL"))
	h.strokes([]stroke{
		{"`2", "1 fm >2"},
		{"`1", "1 fm >1"},
		{"`o`o`1", ">1 fm 1"},
	})
}

// ` x closes the terminal with the eye, which goes to another of its group,
// and ` % takes the first number free.
func TestClose(t *testing.T) {
	stand(t, nil)
	onShell(t).strokes([]stroke{
		{"`%`%", "fm edit / 1 2 >3"},
		{"`x", "fm edit / 1 >2"},
		{"`%`2", "fm edit / 1 >2 3"},
		{"`x", "fm edit / 1 >3"},
		{"`%", "fm edit / 1 3 >2"},
	})
}

// A pointer at rest gives no eye to a program that comes under it, nor does it
// as it moves on in that.
func TestRest(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), work)
	narrow := h.writes(strings.Replace(work, "_:25", "_:9", 1))
	wide := func() string {
		return fmt.Sprint(h.s.spot(h.on("fm").run).At.W)
	}
	h.walk([]step{
		{"the pointer on fm", h.onto(h.on("fm"), 20, 4), h.seen,
			fmEye},
		{"fm narrower, the view under it", narrow, wide, "9"},
		{"the pointer a cell on", h.onto(h.on("view"), 12, 4), h.seen,
			fmEye},
		{"and on the shell", h.onto(h.on("shell"), 12, 4), h.seen,
			shellEye},
	})
}

// fr names says how each that runs is seen: that it has the keys, or is shown,
// or what its group showed before, or as it was put away.
func TestSeen(t *testing.T) {
	stand(t, nil)
	p := onShell(t)
	p.writes(more)()
	p.strokes([]stroke{{"`2`3", "fm edit / >3"}})
	p.walk([]step{
		{"fr names", p.asks("names"), p.answered, lines(
			"%fm: fm fm shown", "%edit: ed view shown",
			"%1: sh shell", "%2: sh shell before",
			"%3: sh shell keys")},
		{"` t", p.types("`t"), p.seen, fmAlone},
		{"fr names", p.asks("names"), p.answered, lines(
			"%fm: fm fm keys", "%edit: ed view shown",
			"%1: sh shell", "%2: sh shell",
			"%3: sh shell before")},
		{"another edit, in a group log", func() {
			p.writes(p.text() + text("log  = edit",
				"  edit  cat -"))()
		}, p.seen, ">fm edit / edit"},
		{"fr names", p.asks("names"), p.answered, lines(
			"%fm: fm fm keys", "%edit: ed view shown",
			"%1: sh shell", "%2: sh shell",
			"%3: sh shell before", "%log/edit: cat log shown")},
	})
}

// On a terminal, ` ` types a backtick, ` then esc types nothing, and the
// other keys, ctrl-w too, go to the shell.
func TestChord(t *testing.T) {
	stand(t, map[string]string{ // a shell shows each key it is given
		"shell": lines("stty -echo -icanon -iexten -isig",
			"echo ready", "exec cat -v")})
	t.Setenv("SHELL", "shell")
	h := opened(t, folder(t), work)
	sh := h.on("shell")
	h.walk([]step{
		{"the terminal drawn", nil, sh.read, "ready"},
		{"the pointer there", h.onto(sh, 4, 4), sh.read, "ready"},
		{"` `", h.types("``"), sh.read, lines("ready", "`")},
		{"` esc", h.send(letters("`"),
			press("ESC")), sh.read, lines("ready", "`")},
		{"o", h.types("o"), sh.read, lines("ready", "`o")},
		{"ctrl-w", h.hit("C-w"), sh.read,
			lines("ready", "`o^W")},
	})
}

// What a program said fills its rows once it has ended: where the last is the
// blank one that its cursor was on, the row that went off the top for that is
// back.
func TestSettle(t *testing.T) {
	for _, c := range []struct {
		out   string
		above int
		want  []string
	}{
		{"1\r\n2\r\n", 0, []string{"1", "2", ""}},
		{"1\r\n2\r\n3\r\n", 0, []string{"1", "2", "3"}},
		{"1\r\n2\r\n3\r\n4\r\n", 1, []string{"2", "3", "4"}},
		{"1\r\n2\r\n3", 0, []string{"1", "2", "3"}},
		{"1\r\n2\r\n3\r", 0, []string{"1", "2", "3"}},
	} {
		tm := vt.New(8, 3, io.Discard)
		tm.Write([]byte(c.out))
		settle(tm)
		var got []string
		for y := range 3 {
			got = append(got, textOf([]*strip{
				row(tm.Line(y), false, 0, 0)}))
		}
		if !slices.Equal(got, c.want) || tm.Above() != c.above ||
			!tm.Hidden() {
			t.Errorf("%q: %q, %d above; want %q, %d", c.out, got,
				tm.Above(), c.want, c.above)
		}
	}
}
