package main

import (
	"fmt"
	"io"
	"net"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"sys/lib/state"
)

// panel is what the panel's tests drive and read: the frame on the folder the
// tests carry, its panel shown, some pixels taller than its last whole row,
// with the pointer on the panel's terminal at inside, which shows its prompt.
type panel struct {
	*host
	inside  f32.Point
	answers chan string // what fr says, run apart
	said    string      // what it said last
}

// The panel's terminals as drawn: one; two side by side, the eye on the
// left or the right; three, the eye on the middle; and two stacked.
const (
	one     = shellEye
	onLeft  = "fm view / >shell shell"
	onRight = "fm view / shell >shell"
	thirds  = "fm view / shell shell >shell"
	onMid   = "fm view / shell >shell shell"
	stacked = "fm view / shell / >shell"
)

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
	p.walk([]step{{"the pointer on the panel", p.send(move(p.inside)),
		p.seen, one}})
	return p
}

func (p *panel) term() *pane { return p.s.panes[p.s.panel] }

// shown is its screen, and last its last line.
func (p *panel) shown() string { return textOf(screen(p.term().term)) }

func (p *panel) last() string {
	ls := strings.Split(p.shown(), "\n")
	return ls[len(ls)-1]
}

// cell is the middle of cell x of line y of its terminal.
func (p *panel) cell(x, y int) f32.Point { return p.middle(p.term(), x, y) }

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
func (p *panel) on(b pointer.Buttons, word string) func() {
	return func() {
		p.r.Queue(click(b, chip(p.v, p.s.panel, word))...)
	}
}

// back is a step that goes to the terminal before: the prefix, then tab.
func (p *panel) back() {
	p.r.Queue(key.EditEvent{Text: "`"}, press(key.NameTab, 0))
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
			p.answers <- strings.TrimRight(string(out), "\n")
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

// fr read gives the rows gone off a terminal's top, then its screen;
// the wheel takes the view back, three rows a notch, which X says twice,
// and a key typed takes it live.
func TestRead(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	rows := []string{"$ seq 30"}
	for i := 1; i <= 30; i++ {
		rows = append(rows, fmt.Sprint(i))
	}
	made := lines(rows...)
	up := pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse,
		Position: p.inside, Scroll: f32.Pt(0, -1), Time: time.Second}
	back := func() string { return fmt.Sprint(p.term().term.Back()) }
	p.walk([]step{
		{"seq 30", p.entered("seq 30"), p.last, "$"},
		{"fr read shell", p.asks("read", "shell"), p.answered,
			lines(made, "$")},
		{"a notch up", p.send(up, up), back, "3"},
		{"a key", p.types("l"), back, "0"},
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
// cannot.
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
					"\n")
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
		{"return", p.hit(key.NameReturn, 0), p.shown,
			lines(listed+"  ls page", "$")},
		{"fr type shell echo hi and a line's end", p.asks("type",
			"shell", "echo", text("hi")), p.shown, echoed},
		{"fr read shell", p.asks("read", "shell"), p.answered, echoed},
		{"with no line's end it waits", p.asks("type", "shell", "ls"),
			p.last, "$ ls"},
		{"ctrl-u", p.hit("U", key.ModCtrl), p.last, "$"},
		{"fr read nowhere", p.asks("read", "nowhere"), p.answered,
			"no slot or tab nowhere"},
		{"fr type nothing hi", p.asks("type", "nothing", "hi"),
			p.answered, "no slot or tab nothing"},
		{"fr type fm hi", p.asks("type", "fm", "hi"), p.answered,
			"fm runs in fm"},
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
		{"ctrl-c", p.hit("C", key.ModCtrl), p.last, "$"},
	})
}

// The panel's tabs turn by its bar, by a word and by the prefix: + and ` c
// make one, named by a number no tab had before, which fr tab new
// says; a name and ` tab show one, × and ` x close it, as do its shell's
// end and a middle click on its name.
func TestTabs(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	// the last row, of which the window shows part
	bottom := p.send(click(left, f32.Pt(100, 803))...)
	p.walk([]step{
		{"its bar", nil, p.lit, ">1 +"},
		{"a click on the last row, part of one", bottom, p.tabs,
			">shell: $"},
		{"+", p.on(left, "new"), p.tabs, "shell >%2: $"},
		{"its bar", nil, p.lit, "1 >2 + ×"},
		{"o $(t %)", p.entered("o $(t %)"), p.tabs, "shell %2 >%3: $"},
		{"fr tab show diff, the eye still here", p.asks("tab",
			"show", "diff"), p.lens,
			"edit render >diff history inspect"},
		{"o %render", p.entered("o %render"), p.lens,
			"edit >render diff history inspect"},
		{"2", p.on(left, "2"), p.tabs, "shell >%2 %3: $"},
		{"fr tab show 1, the eye there already", p.asks("tab",
			"show", "shell"), p.tabs, ">shell %2 %3: $"},
		{"2 again", p.on(left, "2"), p.tabs, "shell >%2 %3: $"},
		{"×", p.on(left, "close"), p.tabs, "shell >%3: $"},
		{"sleep 30 & exit", p.entered("sleep 30 & exit"), p.tabs,
			">shell: $"},
		{"` c, a name not had before", p.types("`c"), p.tabs,
			"shell >%4: $"},
		{"` tab", p.back, p.tabs, ">shell %4: $"},
		{"` tab", p.back, p.tabs, "shell >%4: $"},
		{"` x", p.types("`x"), p.tabs, ">shell: $"},
		{"` tab, its terminal ended", p.back, p.tabs, ">shell: $"},
		{"fr tab new, which says its name", p.asks("tab",
			"new"), p.answered, "%5"},
		{"a middle click on 1, not shown", p.on(middle, "1"), p.tabs,
			">%5: $"},
	})
}

// ` % opens a terminal beside the one shown, reached by its name; f1
// shows the two alone; ` ! leaves the tab with the eye alone, and x
// brings the other back.
func TestSplit(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	two := func() string { // the terminal named %2, wherever it is
		return textOf(screen(p.s.paneOf("%2").term))
	}
	f1 := p.hit(key.NameF1, 0)
	// the pointer moves onto the left one from the right one, which
	// has the eye, for a move within a pane leaves the eye where it is
	fromRight := func() {
		p.r.Queue(move(p.cell(4, 4)),
			move(p.inside))
	}
	p.walk([]step{
		{"` %", p.types("`%"), p.seen, onRight},
		{"its tabs", nil, p.tabs, "shell >%2: $"},
		{"the pointer on the left one", fromRight, p.seen, onLeft},
		{"fr type %2 echo hi", p.asks("type", "%2", "echo",
			text("hi")), two, lines("$ echo hi", "hi", "$")},
		{"f1", f1, p.seen, ">shell shell"},
		{"f1", f1, p.seen, onLeft},
		{"` !", p.types("`!"), p.seen, one},
		{"its tabs", nil, p.tabs, ">shell %2: $"},
		{"x %2 %, the eye still here", p.entered("x %2 %"), p.seen,
			onLeft},
	})
}

// A pointer at rest takes no eye when the terminal under it ends and the one
// beside comes under it.
func TestRest(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	p.walk([]step{
		{"` %", p.types("`%"), p.seen, onRight},
		{"the pointer on it", p.onto(p.term(), 4, 4), p.seen, onRight},
		{"` o, the eye to fm", p.types("`o"), p.seen,
			">fm view / shell shell"},
		{"x %2 %, as another program", p.asks("tab", "close",
			"%2"), p.seen, fmEye},
		{"a move of a cell", p.onto(p.term(), 8, 4), p.seen, fmEye},
	})
}

// ` tab goes to the terminal before, side by side too, and the eye comes
// back to where it was when ` t hides the panel and shows it.
func TestBack(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	p.walk([]step{
		{"` %", p.types("`%"), p.seen, onRight},
		{"` tab", p.back, p.seen, onLeft},
		{"` tab", p.back, p.seen, onRight},
		{"` t", p.types("`t"), p.seen, hidden},
		{"` t", p.types("`t"), p.seen, onRight},
		{"` tab, the eye come back to where it was", p.back, p.seen,
			onLeft},
		{"` tab", p.back, p.seen, onRight},
	})
}

// x puts a tab beside the one shown, a lens view's too, and ` !
// takes the others away, a pane before the eye leaving.
func TestJoin(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	p.walk([]step{
		{"` %", p.types("`%"), p.seen, onRight},
		{"` !, the eye on the right one", p.types("`!"), p.tabs,
			"shell >%2: $"},
		{"o %render", p.entered("o %render"), p.lens,
			"edit >render diff history inspect"},
		{"` ;, the eye back", p.types("`;"), p.seen, one},
		{"x %edit %render, the eye still here", p.entered(
			"x %edit %render"), p.seen, "fm view view / >shell"},
		{"o %edit", p.entered("o %edit"), p.seen,
			"fm view >view / shell"},
		{"` !, a pane before the eye leaving", p.types("`!"),
			p.seen, viewEye},
		{"the pointer on the panel, from fm", p.send(
			move(f32.Pt(100, 100)), move(p.inside)), p.seen, one},
	})
}

// ` x closes the terminal with the eye, which goes to the one at its
// left.
func TestClose(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	p.walk([]step{
		{"` %", p.types("`%"), p.seen, onRight},
		{"` %", p.types("`%"), p.seen, thirds},
		{"` 2, the middle one", p.types("`2"), p.seen, onMid},
		{"` x, the eye to the one at its left", p.types("`x"),
			p.seen, onLeft},
		{"` %", p.types("`%"), p.seen, onMid},
		{"` 2, the last one", p.types("`2"), p.seen, thirds},
		{"` x, the eye to the one at its left", p.types("`x"),
			p.seen, onRight},
	})
}

// ` " stacks a terminal under the one shown, while ` % and the lens view's
// tabs still stand side by side; fr tab says where each tab is, and a
// tab that cannot start opens nothing.
func TestStack(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	// three is each pane where it stands, for the room the frame gives:
	// the hidden panel's to the slots above, and the panel's
	// fourteen rows to three terminals, each whole rows, the lens view's
	// two side by side
	three := "fm 35x22+0+1 view 56x22+36+1 view 56x22+93+1" +
		" shell 150x4+0+25 shell 150x5+0+29 >shell 150x5+0+34"
	p.walk([]step{
		{"` \"", p.types("`\""), p.seen, stacked},
		{"fr tab", p.asks("tab"), p.answered,
			lines("* fm fm fm", "* view edit ed",
				"- view render ol", "- view diff ol",
				"- view history ol", "- view inspect ol",
				"+ panel shell sh", "> panel %2 sh")},
		{"` %, those stacked side by side", p.types("`%"), p.seen,
			thirds},
		{"` !", p.types("`!"), p.tabs, "shell %2 >%3: $"},
		{"o %render", p.entered("o %render"), p.lens,
			"edit >render diff history inspect"},
		{"` tab, a lens tab turned since", p.back, p.tabs,
			"shell >%2 %3: $"},
		{"` %", p.types("`%"), p.seen, onRight},
		{"` o, round to the first", p.types("`o"), p.seen,
			">fm view / shell shell"},
		{"fr type, its place ending without the eye",
			p.asks("type", "%4", text("exit")), p.tabs,
			"shell >%2 %3: $"},
		{"` \"", p.types("`\""), p.seen, stacked},
		{"x %edit %render, the lens view's side by side yet",
			p.entered("x %edit %render"), p.seen,
			"fm view view / shell / >shell"},
		{"o %edit", p.entered("o %edit"), p.seen,
			"fm view >view / shell / shell"},
		{"` t", p.types("`t"), p.places,
			"fm 35x38+0+1 view 56x38+36+1 >view 56x38+93+1"},
		{"fr tab, the panel hidden", p.asks("tab"), p.answered,
			lines("* fm fm fm", "> view edit ed",
				"+ view render ol", "- view diff ol",
				"- view history ol", "- view inspect ol",
				"- panel shell sh", "- panel %2 sh",
				"- panel %3 sh", "_ panel %5 sh")},
		{"` \", a third under them", p.types("`\""), p.places, three},
		{"fr tab split nosuchprogram, which opens nothing",
			p.asks("tab", "split", "nosuchprogram",
				"messages"), p.answered,
			`a terminal: exec: "nosuchprogram": executable file` +
				" not found in $PATH"},
		{"the three stacked yet", nil, p.places, three},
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
		{"` esc", h.send(key.EditEvent{Text: "`"},
			press(key.NameEscape, 0)), shown, lines("ready", "`")},
		{"o", h.types("o"), shown, lines("ready", "`o")},
		{"ctrl-w", h.hit("W", key.ModCtrl), shown,
			lines("ready", "`o^W")},
	})
}
