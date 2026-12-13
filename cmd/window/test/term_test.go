package main

import (
	"fmt"
	"image"
	"io"
	"net"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/state"
)

// panel is what the panel's tests drive and read: the frame on the folder the
// tests carry, its panel shown, some pixels taller than its last whole row,
// with the pointer on the panel's terminal at inside, which shows its prompt.
type panel struct {
	*host
	inside  image.Point
	answers chan string // what fr says, run apart
	said    string      // what it said last
}

// listed is the panel's terminal once ls has run there, and both the two files
// of its line.
var listed = lines("$ ls", both+"  page", "$")

const both = "arch.txt  messages"

// onPanel is the panel of a frame started on the tests' folder, sh its shell.
func onPanel(t *testing.T) *panel {
	h := framed(t, folder(t))
	h.size.Y += 5
	p := &panel{host: h, answers: make(chan string, 4)}
	p.walk([]step{{"the panel drawn", nil, p.shown, "$"}})
	p.inside = p.cell(4, 4)
	p.walk([]step{{"the pointer on the panel", p.send(mouse(0, p.inside)),
		p.seen, shellEye}})
	return p
}

func (p *panel) term() *pane { return p.s.panes[p.s.panel] }

// rowsBack is how many rows its view is back, and marked what is marked on it.
func (p *panel) rowsBack() string { return fmt.Sprint(p.term().term.Back()) }

func (p *panel) marked() string {
	return marks(p.term().term, p.term().mark)
}

// shown is its screen, and last its last line.
func (p *panel) shown() string { return textOf(screen(p.term().term)) }

func (p *panel) last() string {
	ls := strings.Split(p.shown(), NL)
	return ls[len(ls)-1]
}

// cell is the middle of cell x of line y of its terminal.
func (p *panel) cell(x, y int) image.Point { return p.middle(p.term(), x, y) }

// tabs is the panel's tabs, the one shown marked >, and its last line.
func (p *panel) tabs() string {
	var names []string
	for _, t := range p.s.tabs[p.s.panel] {
		if t == p.term() {
			names = append(names, ">"+t.tab)
		} else {
			names = append(names, t.tab)
		}
	}
	return strings.Join(names, " ") + ": " + p.last()
}

// lit is the panel's bar.
func (p *panel) lit() string { return bar(p.v, p.s.panel) }

// on is a step that clicks word on the panel's bar with button b.
func (p *panel) on(b int, word string) func() {
	return func() {
		p.came(click(b, chip(p.v, p.s.panel, word))...)
	}
}

// prints is a step in which a program prints n lines, no key pressed.
func (p *panel) prints(n int) func() {
	return func() {
		out := []byte(strings.Repeat("a line"+CRLF, n))
		p.s.events <- news{p: p.term(), out: out}
	}
}

// back is a step that goes to the terminal before: the prefix, then tab.
func (p *panel) back() {
	p.came(letters("`"), press("TAB"))
}

// asks is a step that runs fr with args, as a program in the window does, and
// asksIn the same with env added at the end of its environment. fr waits on
// the window, which answers as its frames go on, so it runs apart, and what it
// says is kept (answered).
func (p *panel) asks(args ...string) func() { return p.asksIn(nil, args...) }

func (p *panel) asksIn(env []string, args ...string) func() {
	return func() {
		go func() {
			c := exec.Command("fr", args...)
			c.Env = append(slices.Clip(p.s.env), env...)
			out, _ := c.CombinedOutput()
			p.answers <- strings.TrimRight(string(out), NL)
		}()
	}
}

func (p *panel) answered() string {
	select {
	case p.said = <-p.answers:
	default:
	}
	return p.said
}

// listed is what fr tab said of the panel's tabs, a line each.
func (p *panel) listed() string {
	var its []string
	for _, l := range strings.Split(p.answered(), NL) {
		if strings.Contains(l, " panel ") {
			its = append(its, l)
		}
	}
	return lines(its...)
}

// The panel's terminal takes keys and shows the shell, a left click on a
// word there makes it cur, and ` k clears it but the prompt.
func TestTerminal(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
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

// A program in the panel has no terminal for ` k to clear, and stays.
func TestPanelProgram(t *testing.T) {
	stand(t, nil)
	dir := folder(t)
	s, err := start(dir, strings.NewReader(`[{"name":"shell",`+
		`"weight":100,"panel":true,"tabs":[{"name":"shell"},`+
		`{"name":"fm","run":"fm"}]}]`))
	if err != nil {
		t.Fatal(err)
	}
	h := hosted(t, dir, s, frame)
	fm := h.s.tabs["shell"][1]
	where := func() string {
		if h.s.panes["shell"] != fm {
			return ""
		}
		return cursor(&fm.app)
	}
	h.walk([]step{
		{"the shell drawn", nil, h.seen, ">shell"},
		{"to fm", func() { h.v.turned("shell", "fm") }, where, "page"},
		{"` k, and j", h.types("`kj"), where, "arch.txt"},
	})
}

// fr read gives the rows gone off a terminal's top, then its screen;
// the wheel takes the view back, three rows a notch, which X says twice,
// and so does shift with page up or home, and a key typed takes it live.
func TestRead(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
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

// ` [ opens in ed, at its last line, all that the terminal said, and again as
// it is then, though it be as many lines.
func TestSaid(t *testing.T) {
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9, for sys's rc scripts")
	}
	stand(t, nil)
	p := onPanel(t)
	line := func() string { return cursor(&p.s.tabs["view"][0].app) }
	p.walk([]step{
		{"arch.txt said", p.entered("clear; echo arch.txt"), p.shown,
			lines("arch.txt", "$")},
		{"` [", p.types("`["), p.edits, "normal arch.txt"},
		{"its last line", nil, line, "$"},
		{"the eye there", nil, p.seen, viewEye},
		{"` ;, the eye back", p.types("`;"), p.seen, shellEye},
		{"messages said", p.entered("clear; echo messages"), p.shown,
			lines("messages", "$")},
		{"` [", p.types("`["), p.edits, "normal messages"},
	})
}

// A program that t % started runs what it is handed, unasked.
func TestTalk(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	p.walk([]step{
		{"t % cat", p.asks("tab", "start", "cat"), p.answered, "%2"},
		{"r %2", p.asks("tab", "show", "%2"), p.shown, ""},
		{"enter in ed on sum(a)", p.asks("hand", "sum(a)"), p.shown,
			lines("sum(a)", "sum(a)")},
	})
}

// fr hand, type and read reach a terminal by the window's socket,
// asked by fr or by a client that is not, and say why where they
// cannot. What is typed to a view is one of its verbs.
func TestVerbs(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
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
	const none = `a terminal: exec: "nil": ` +
		"executable file not found in $PATH"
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
			"no slot or tab nowhere"},
		{"fr type nothing hi", p.asks("type", "nothing", "hi"),
			p.answered, "no slot or tab nothing"},
		{"fr tab split nil page", p.asks("tab", "split", "nil",
			"page"), p.answered, none},
		{"and no tab", nil, p.tabs, ">%1: $"},
		{"fr type fm out", p.asks("type", "fm", "out"), p.row,
			filepath.Base(p.dir)},
		{"fr read shell, asked from a tmux pane", outside("read",
			"shell"), p.answered, echoed},
		{"a verb the window has not", raw(`{"verb":"dance"}`),
			p.answered, `{"err":"no verb dance"}`},
		{"a word panel does not take", raw(`{"verb":"panel",` +
			`"words":["sideways"]}`), p.answered,
			`{"err":"panel: hide, show, or no word"}`},
		{"an ask of type, its fr gone", gone(`{"verb":"type",` +
			`"slot":"shell","words":["echo late\\n"]}`), p.shown,
			echoed},
		{"fr read nowhere, asked after it", p.asks("read",
			"nowhere"), p.answered, "no slot or tab nowhere"},
		{"nothing sent", nil, p.shown, echoed},
		{"yes", p.entered("yes"), p.last, "y"},
		{"fr hand ls, no shell at its prompt", p.asks("hand", "ls"),
			p.answered, "no shell at its prompt"},
		{"ctrl-c", p.hit("C-c"), p.last, "$"},
	})
}

// The panel's tabs turn by its bar, by a word and by the prefix: + and ` c
// make one, its name and its place the first number free, which fr tab new and
// its own $FR_TAB say; a name and ` tab show one, × and ` x close it, as do
// its shell's end and a middle click on its name.
func TestTabs(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	// the last row, of which the window shows part
	bottom := p.send(click(left, image.Pt(100, 803))...)
	p.walk([]step{
		{"its bar", nil, p.lit, ">1 +"},
		{"a click on the last row, part of one", bottom, p.tabs,
			">%1: $"},
		{"+", p.on(left, "new"), p.tabs, "%1 >%2: $"},
		{"its bar", nil, p.lit, "1 >2 + ×"},
		{"its own name", p.entered("echo $FR_TAB"), p.shown,
			lines("$ echo $FR_TAB", "%2", "$")},
		{"o $(t %)", p.entered("o $(t %)"), p.tabs, "%1 %2 >%3: $"},
		{"fr tab show diff, the eye still here", p.asks("tab",
			"show", "diff"), p.lens,
			"edit render >diff history inspect"},
		{"o %render", p.entered("o %render"), p.lens,
			"edit >render diff history inspect"},
		{"%2", p.on(left, "%2"), p.tabs, "%1 >%2 %3: $"},
		{"fr tab show 1, the eye there already", p.asks("tab",
			"show", "%1"), p.tabs, ">%1 %2 %3: $"},
		{"%2 again", p.on(left, "%2"), p.tabs, "%1 >%2 %3: $"},
		{"×", p.on(left, "close"), p.tabs, "%1 >%3: $"},
		{"` c, in the gap", p.types("`c"), p.tabs, "%1 >%2 %3: $"},
		{"` tab", p.back, p.tabs, "%1 %2 >%3: $"},
		{"` tab", p.back, p.tabs, "%1 >%2 %3: $"},
		{"` x", p.types("`x"), p.tabs, "%1 >%3: $"},
		{"` tab, its terminal ended", p.back, p.tabs, "%1 >%3: $"},
		{"sleep 30 & exit", p.entered("sleep 30 & exit"), p.tabs,
			">%1: $"},
		{"fr tab new, which says its name", p.asks("tab",
			"new"), p.answered, "%2"},
		{"a middle click on %1, not shown", p.on(middle, "%1"),
			p.tabs, ">%2: $"},
		{"+, before it", p.on(left, "new"), p.tabs, ">%1 %2: $"},
		{"×", p.on(left, "close"), p.tabs, ">%2: $"},
		{"exit, of the last", p.entered("exit"), p.tabs,
			">%2: $ exit"},
		{"+, in its place", p.on(left, "new"), p.tabs, ">%1: $"},
	})
}

// ` % puts a terminal beside those shown, ` " puts one under them, and ` !
// leaves the one with the eye alone. The view's tabs stand side by side either
// way.
func TestSplit(t *testing.T) {
	stand(t, nil)
	onPanel(t).strokes([]stroke{
		{"`%", "fm edit / %1 >%2"},
		{"`\"", "fm edit / %1 / %2 / >%3"},
		{"`%", "fm edit / %1 %2 %3 >%4"},
		{"`!", "fm edit / >%4"},
		{"`\"", "fm edit / %4 / >%5"},
		{"x %edit %render" + NL, "fm edit render / %4 / >%5"},
		{"o %render" + NL, "fm edit >render / %4 / %5"},
		{"`!", "fm >render / %4 / %5"},
	})
}

// x shows just the tabs it names, as the bar has them. The eye stays, or goes
// to the first named when its own is left out. o moves it to a tab in sight,
// and shows one out of sight alone; r shows one beside the tab it is typed in.
func TestOnly(t *testing.T) {
	stand(t, nil)
	onPanel(t).strokes([]stroke{
		{"`c`c", "fm edit / >%3"},
		{"x %3 %1" + NL, "fm edit / %1 >%3"},
		{"o %1" + NL, "fm edit / >%1 %3"},
		{"o %2" + NL, "fm edit / >%2"},
		{"x %3 %1" + NL, "fm edit / %1 >%3"},
		{"r %2" + NL, "fm edit / %2 >%3"},
	})
}

// ` tab goes to the terminal before. ` t hides the panel, and shows it again
// with the eye where it was; a digit shows it too, with the eye on that one.
func TestBack(t *testing.T) {
	stand(t, nil)
	onPanel(t).strokes([]stroke{
		{"`%", "fm edit / %1 >%2"},
		{"`" + TAB, "fm edit / >%1 %2"},
		{"`t", ">fm edit"},
		{"`t", "fm edit / >%1 %2"},
		{"`" + TAB, "fm edit / %1 >%2"},
		{"`t", ">fm edit"},
		{"`1", "fm edit / >%1 %2"},
	})
}

// ` x closes the terminal with the eye, which goes to the one at its left, and
// ` % takes the first number free.
func TestClose(t *testing.T) {
	stand(t, nil)
	onPanel(t).strokes([]stroke{
		{"`%`%", "fm edit / %1 %2 >%3"},
		{"`x", "fm edit / %1 >%2"},
		{"`%`2", "fm edit / %1 >%2 %3"},
		{"`x", "fm edit / >%1 %3"},
		{"`%", "fm edit / %1 >%2 %3"},
	})
}

// A pointer at rest takes no eye when the terminal under it ends and the one
// beside comes under it.
func TestRest(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	p.strokes([]stroke{{"`%", "fm edit / %1 >%2"}})
	p.walk([]step{
		{"the pointer on %2", p.onto(p.term(), 4, 4), p.seen,
			"fm edit / %1 >%2"},
		{"` o", p.types("`o"), p.seen, ">fm edit / %1 %2"},
		{"%2 closed", p.asks("tab", "close", "%2"), p.seen, fmEye},
		{"the pointer a cell on", p.onto(p.term(), 8, 4), p.seen,
			fmEye},
	})
}

// fr tab says where each tab stands (`lib/tabs/2-list/02-mark.go`): > has the
// eye, < is the one before, and _ comes back when the hidden panel does.
func TestListed(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	p.strokes([]stroke{{"`c`c", "fm edit / >%3"}})
	p.walk([]step{
		{"fr tab", p.asks("tab"), p.listed, lines(
			"- panel %1 sh",
			"< panel %2 sh",
			"> panel %3 sh")},
		{"` t", p.types("`t"), p.seen, hidden},
		{"fr tab", p.asks("tab"), p.listed, lines(
			"- panel %1 sh",
			"- panel %2 sh",
			"_ panel %3 sh")},
	})
}

// The panes share the window, 150 columns by 40 rows with a row and a half for
// each bar, in whole rows. A hidden panel's go to those above.
func TestShare(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	p.size = image.Pt(150*p.v.text.cell, 40*cellH)
	size := func() string {
		var each []string
		for _, x := range p.v.hits {
			each = append(each, fmt.Sprintf("%s %dx%d", x.p.tab,
				x.area.Dx()/p.v.text.cell, x.area.Dy()/cellH))
		}
		return strings.Join(each, ", ")
	}
	const above = "fm 29x22, edit 119x22, "
	p.walk([]step{
		{"` t", p.types("`t"), size, "fm 29x38, edit 119x38"},
		{"` t", p.types("`t"), size, above + "%1 150x14"},
		{"` %", p.types("`%"), size, above + "%1 75x14, %2 74x14"},
		{"` \"", p.types("`\""), size,
			above + "%1 150x4, %2 150x5, %3 150x5"},
	})
}

// On a terminal, ` ` types a backtick, ` then esc types nothing, and the
// other keys, ctrl-w too, go to the shell.
func TestChord(t *testing.T) {
	stand(t, map[string]string{ // a shell shows each key it is given
		"shell": lines("stty -echo -icanon -iexten -isig",
			"echo ready", "exec cat -v")})
	t.Setenv("SHELL", "shell")
	h := framed(t, folder(t))
	sh := h.pane("shell")
	shown := func() string { return textOf(screen(sh.term)) }
	h.walk([]step{
		{"the panel drawn", nil, shown, "ready"},
		{"the pointer on the panel", h.onto(sh, 4, 4), shown, "ready"},
		{"` `", h.types("``"), shown, lines("ready", "`")},
		{"` esc", h.send(letters("`"),
			press("ESC")), shown, lines("ready", "`")},
		{"o", h.types("o"), shown, lines("ready", "`o")},
		{"ctrl-w", h.hit("C-w"), shown,
			lines("ready", "`o^W")},
	})
}
