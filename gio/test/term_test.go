package main

import (
	"fmt"
	"image"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"sys/state"
)

// panel is the frame on the folder its tests carry, its panel shown, drawn
// 1500 by 805, some pixels past the last whole row; the pointer on the
// panel's terminal, at inside, which shows its prompt: what the panel's
// tests drive, and what they read of it
type panel struct {
	dir     string
	s       *studio
	v       *window
	r       *input.Router
	until   func(ok func() bool) bool
	inside  f32.Point
	answers chan string // what studio says, run apart
	said    string      // what it said last
}

// the panel's terminals as drawn: one, two side by side, the eye on the
// left or the right, three, the eye on the middle, and two stacked
const (
	one     = shellEye
	left    = "fm view / >shell shell"
	right   = "fm view / shell >shell"
	thirds  = "fm view / shell shell >shell"
	middle  = "fm view / shell >shell shell"
	stacked = "fm view / shell / >shell"
)

// listed is the panel's terminal once ls has run there
const listed = "$ ls\narch.txt  messages  page\n$"

// onPanel is a panel, the frame started on the folder
func onPanel(t *testing.T) *panel {
	dir := folder(t)
	stand(t, nil)
	s, v := framed(t, dir)
	r, until, _ := drive(v, image.Pt(1500, 805))
	p := &panel{dir: dir, s: s, v: v, r: r, until: until,
		answers: make(chan string, 4)}
	walk(t, until, []step{{"the panel drawn", nil, p.shown, "$"}})
	p.inside = at(corner(v, p.term()), v.text.cell, 4, 4)
	walk(t, until, []step{{"the pointer on the panel",
		send(r, move(p.inside)), p.seen, one}})
	return p
}

// term is the terminal the panel shows
func (p *panel) term() *pane { return p.s.panes[p.s.panel] }

// shown is its screen; last its last line
func (p *panel) shown() string { return textOf(screen(p.term().term)) }

func (p *panel) last() string {
	ls := strings.Split(p.shown(), "\n")
	return ls[len(ls)-1]
}

// tabs is the panel's tabs, the one shown marked >, and its last line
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

// seen is the frame's panes; lit the panel's bar; lens the lens view's
func (p *panel) seen() string { return panes(p.v) }
func (p *panel) lit() string  { return bar(p.v, p.s.panel) }
func (p *panel) lens() string { return bar(p.v, "view") }

// on is a step that clicks word on the panel's bar
func (p *panel) on(word string) func() {
	return func() {
		p.r.Queue(click(pointer.ButtonPrimary,
			chip(p.v, p.s.panel, word))...)
	}
}

// back is a step that goes to the terminal before: the prefix, then tab
func (p *panel) back() {
	p.r.Queue(key.EditEvent{Text: "`"}, press(key.NameTab, 0))
}

// asks is a step that runs studio's words, as a program in the window
// does, env the last of its environment: it waits on the window, which
// answers as its frames go on, so it is run apart, and what it says is
// kept (answered)
func (p *panel) asks(env []string, args ...string) func() {
	return func() {
		go func() {
			c := exec.Command("studio", args...)
			c.Env = append(slices.Clip(p.s.env), env...)
			out, _ := c.CombinedOutput()
			p.answers <- strings.TrimRight(string(out), "\n")
		}()
	}
}

// answered is what studio said last
func (p *panel) answered() string {
	select {
	case p.said = <-p.answers:
	default:
	}
	return p.said
}

// The panel's terminal takes keys and shows the shell, and a left click
// on a word there makes it cur.
func TestTerminal(t *testing.T) {
	p := onPanel(t)
	// the m of messages, in ls's line
	onWord := func() {
		c, f := corner(p.v, p.term()), p.v.text
		p.r.Queue(click(pointer.ButtonPrimary, f32.Pt(
			float32(c.X+10*f.cell+f.cell/2),
			float32(c.Y+f.high+f.high/2)))...)
	}
	cur := func() string {
		return state.Read(state.Path("cur", "none"))
	}
	walk(t, p.until, []step{
		{"ls", entered(p.r, "ls"), p.shown, listed},
		{"a click on messages", onWord, cur,
			filepath.Join(p.dir, "messages")},
	})
}

// studio hand, send and read reach a terminal by the window's socket,
// asked by studio or by a client that is not, and say why where they
// cannot.
func TestVerbs(t *testing.T) {
	p := onPanel(t)
	asks := func(args ...string) func() { return p.asks(nil, args...) }
	// outside is asks from a tmux pane, told the window by its name
	outside := func(args ...string) func() {
		return p.asks([]string{"TMUX_PANE=%1"}, args...)
	}
	// raw is a line put to the window's socket as it is, by a client
	// that is not studio, and the line it answers; gone is one whose
	// client went before its answer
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
	echoed := listed + "  ls page\n$ echo hi\nhi\n$"
	walk(t, p.until, []step{
		{"ls", entered(p.r, "ls"), p.shown, listed},
		{"studio hand ls page", asks("hand", "ls", "page"), p.shown,
			listed + "  ls page"},
		{"return", send(p.r, press(key.NameReturn, 0)), p.shown,
			listed + "  ls page\n$"},
		{"studio send shell echo hi", asks("send", "shell", "echo",
			"hi"), p.shown, echoed},
		{"studio read shell", asks("read", "shell"), p.answered,
			echoed},
		{"studio read nowhere", asks("read", "nowhere"), p.answered,
			"no slot or tab nowhere"},
		{"studio send nothing hi", asks("send", "nothing", "hi"),
			p.answered, "no slot or tab nothing"},
		{"studio send fm hi", asks("send", "fm", "hi"), p.answered,
			"fm takes no text"},
		{"studio read shell, asked from a tmux pane", outside("read",
			"shell"), p.answered, echoed},
		{"a verb the window has not", raw(`{"verb":"dance"}`),
			p.answered, `{"err":"no verb dance"}`},
		{"a word panel does not take", raw(`{"verb":"panel",` +
			`"words":["sideways"]}`), p.answered,
			`{"err":"panel: hide, show, or no word"}`},
		{"an ask of send, its studio gone", gone(`{"verb":"send",` +
			`"slot":"shell","words":["echo late"]}`), p.shown,
			echoed},
		{"studio read nowhere, asked after it", asks("read",
			"nowhere"), p.answered, "no slot or tab nowhere"},
		{"nothing sent", nil, p.shown, echoed},
		{"yes", entered(p.r, "yes"), p.last, "y"},
		{"studio hand ls, no shell at its prompt", asks("hand", "ls"),
			p.answered, "no shell at its prompt"},
		{"ctrl-c", send(p.r, press("C", key.ModCtrl)), p.last, "$"},
	})
}

// studio read gives the rows gone off a terminal's top, then its screen;
// the wheel takes the view back, three rows a notch, which X says twice,
// and a key typed takes it live.
func TestRead(t *testing.T) {
	p := onPanel(t)
	made := "$ seq 30"
	for i := 1; i <= 30; i++ {
		made += fmt.Sprintf("\n%d", i)
	}
	up := pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse,
		Position: p.inside, Scroll: f32.Pt(0, -1), Time: time.Second}
	back := func() string { return fmt.Sprint(p.term().term.Back()) }
	walk(t, p.until, []step{
		{"seq 30", entered(p.r, "seq 30"), p.last, "$"},
		{"studio read shell", p.asks(nil, "read", "shell"), p.answered,
			made + "\n$"},
		{"a notch up", send(p.r, up, up), back, "3"},
		{"a key", types(p.r, "x"), back, "0"},
	})
}

// The panel's tabs turn by its bar, by l and by the prefix: + and ` c
// make one, named by a number no tab had before, which studio tab new
// says; a name and ` tab show one, × and ` x close it, as does its
// shell's end.
func TestTabs(t *testing.T) {
	p := onPanel(t)
	// the last row, of which the window shows part
	bottom := send(p.r, click(pointer.ButtonPrimary, f32.Pt(100, 803))...)
	walk(t, p.until, []step{
		{"its bar", nil, p.lit, ">1 +"},
		{"a click on the last row, part of one", bottom, p.tabs,
			">shell: $"},
		{"+", p.on("new"), p.tabs, "shell >%2: $"},
		{"its bar", nil, p.lit, "1 >2 + ×"},
		{"l new", entered(p.r, "l new"), p.tabs, "shell %2 >%3: $"},
		{"l render", entered(p.r, "l render"), p.lens,
			"source >render diff"},
		{"2", p.on("2"), p.tabs, "shell >%2 %3: $"},
		{"×", p.on("close"), p.tabs, "shell >%3: $"},
		{"sleep 30 & exit", entered(p.r, "sleep 30 & exit"), p.tabs,
			">shell: $"},
		{"` c, a name not had before", types(p.r, "`c"), p.tabs,
			"shell >%4: $"},
		{"` tab", p.back, p.tabs, ">shell %4: $"},
		{"` tab", p.back, p.tabs, "shell >%4: $"},
		{"` x", types(p.r, "`x"), p.tabs, ">shell: $"},
		{"` tab, its terminal ended", p.back, p.tabs, ">shell: $"},
		{"studio tab new, which says its name", p.asks(nil, "tab",
			"new"), p.answered, "%5"},
	})
}

// ` % opens a terminal beside the one shown, reached by its name; f1
// shows the two alone; ` ! leaves the tab with the eye alone, l join
// brings the other back, and ` x closes one.
func TestSplit(t *testing.T) {
	p := onPanel(t)
	two := func() string { // the terminal named 2, wherever it is
		return textOf(screen(p.s.paneOf("%2").term))
	}
	f1 := send(p.r, press(key.NameF1, 0))
	// the pointer onto the left one from the right one, the eye's: a
	// move within a pane leaves the eye where it is
	fromRight := func() {
		p.r.Queue(move(at(corner(p.v, p.term()), p.v.text.cell, 4, 4)),
			move(p.inside))
	}
	walk(t, p.until, []step{
		{"` %", types(p.r, "`%"), p.seen, right},
		{"its tabs", nil, p.tabs, "shell >%2: $"},
		{"the pointer on the left one", fromRight, p.seen, left},
		{"studio send %2 echo hi", p.asks(nil, "send", "%2", "echo",
			"hi"), two, "$ echo hi\nhi\n$"},
		{"f1", f1, p.seen, ">shell shell"},
		{"f1", f1, p.seen, left},
		{"` !", types(p.r, "`!"), p.seen, one},
		{"its tabs", nil, p.tabs, ">shell %2: $"},
		{"l join 2", entered(p.r, "l join 2"), p.seen, right},
		{"` 1", types(p.r, "`1"), p.seen, left},
		{"` x", types(p.r, "`x"), p.seen, one},
		{"its tabs", nil, p.tabs, ">%2: $"},
	})
}

// ` tab goes to the terminal before, side by side too, and the eye comes
// back to where it was when ` t hides the panel and shows it.
func TestBack(t *testing.T) {
	p := onPanel(t)
	walk(t, p.until, []step{
		{"` %", types(p.r, "`%"), p.seen, right},
		{"` tab", p.back, p.seen, left},
		{"` tab", p.back, p.seen, right},
		{"` t", types(p.r, "`t"), p.seen, hidden},
		{"` t", types(p.r, "`t"), p.seen, right},
		{"` tab, the eye come back to where it was", p.back, p.seen,
			left},
		{"` tab", p.back, p.seen, right},
	})
}

// l join puts a tab beside the one shown, a lens view's too, and ` !
// takes the others away, a pane before the eye leaving.
func TestJoin(t *testing.T) {
	p := onPanel(t)
	walk(t, p.until, []step{
		{"` %", types(p.r, "`%"), p.seen, right},
		{"` !, the eye on the right one", types(p.r, "`!"), p.tabs,
			"shell >%2: $"},
		{"l render", entered(p.r, "l render"), p.lens,
			"source >render diff"},
		{"` ;, the eye back", types(p.r, "`;"), p.seen, one},
		{"l join source", entered(p.r, "l join source"), p.lens,
			">source render diff"},
		{"the eye on it", nil, p.seen, "fm view >view / shell"},
		{"` !, a pane before the eye leaving", types(p.r, "`!"),
			p.seen, viewEye},
		{"the pointer on the panel", send(p.r, move(p.inside)), p.seen,
			one},
	})
}

// ` x closes the terminal with the eye, which goes to the one at its
// left.
func TestClose(t *testing.T) {
	p := onPanel(t)
	walk(t, p.until, []step{
		{"` %", types(p.r, "`%"), p.seen, right},
		{"` %", types(p.r, "`%"), p.seen, thirds},
		{"` 2, the middle one", types(p.r, "`2"), p.seen, middle},
		{"` x, the eye to the one at its left", types(p.r, "`x"),
			p.seen, left},
		{"` %", types(p.r, "`%"), p.seen, middle},
		{"` 2, the last one", types(p.r, "`2"), p.seen, thirds},
		{"` x, the eye to the one at its left", types(p.r, "`x"),
			p.seen, right},
	})
}

// ` " stacks a terminal under the one shown, beside which ` % and the
// lens view's tabs stand; studio tab says where each tab is, and a tab
// that cannot start opens nothing.
func TestStack(t *testing.T) {
	p := onPanel(t)
	asks := func(args ...string) func() { return p.asks(nil, args...) }
	// placed is each pane where it stands, for the room the frame gives:
	// the panel's, hidden, to the slots above, and its fourteen rows to
	// three, each whole rows, the lens view's two side by side
	placed := func() string { return places(p.v) }
	three := "fm 35x22+0+1 view 56x22+36+1 view 56x22+93+1" +
		" shell 150x4+0+25 shell 150x5+0+29 >shell 150x5+0+34"
	walk(t, p.until, []step{
		{"` \"", types(p.r, "`\""), p.seen, stacked},
		{"studio tab", asks("tab"), p.answered,
			"* fm fm fm\n* view source ed\n" +
				"- view render studio\n- view diff studio\n" +
				"+ shell shell sh\n> shell %2 sh"},
		{"` %, those stacked side by side", types(p.r, "`%"), p.seen,
			thirds},
		{"` !", types(p.r, "`!"), p.tabs, "shell %2 >%3: $"},
		{"l render", entered(p.r, "l render"), p.lens,
			"source >render diff"},
		{"` tab, a lens tab turned since", p.back, p.tabs,
			"shell >%2 %3: $"},
		{"` %", types(p.r, "`%"), p.seen, right},
		{"` o, round to the first", types(p.r, "`o"), p.seen,
			">fm view / shell shell"},
		{"studio send, its place ending without the eye",
			asks("send", "%4", "exit"), p.tabs, "shell >%2 %3: $"},
		{"` \"", types(p.r, "`\""), p.seen, stacked},
		{"l join source, the lens view's side by side yet",
			entered(p.r, "l join source"), p.seen,
			"fm view >view / shell / shell"},
		{"` t", types(p.r, "`t"), placed,
			"fm 35x38+0+1 view 56x38+36+1 >view 56x38+93+1"},
		{"studio tab, the panel hidden", asks("tab"), p.answered,
			"* fm fm fm\n+ view render studio\n" +
				"> view source ed\n" +
				"- view diff studio\n- shell %2 sh\n" +
				"- shell %5 sh\n- shell shell sh\n" +
				"- shell %3 sh"},
		{"` \", a third under them", types(p.r, "`\""), placed, three},
		{"studio tab split nosuchprogram, which opens nothing",
			asks("tab", "split", "nosuchprogram", "x"), p.answered,
			`a terminal: exec: "nosuchprogram": executable file` +
				" not found in $PATH"},
		{"the three stacked yet", nil, placed, three},
	})
}

func TestChord(t *testing.T) {
	stand(t, nil)
	// a shell that shows each key it is given, as cat -v says it
	shell := filepath.Join(t.TempDir(), "shell")
	os.WriteFile(shell, []byte("#!/bin/sh\n"+
		"stty -echo -icanon -iexten -isig\necho ready\nexec cat -v\n"),
		0o755)
	t.Setenv("SHELL", shell)
	s, v := framed(t, folder(t))
	r, until, _ := drive(v, image.Pt(1500, 805))
	shown := func() string {
		return textOf(screen(s.panes[s.panel].term))
	}
	walk(t, until, []step{{"the panel drawn", nil, shown, "ready"}})
	inside := at(corner(v, s.panes[s.panel]), v.text.cell, 4, 4)
	walk(t, until, []step{
		{"the pointer on the panel", send(r, move(inside)), shown,
			"ready"},
		{"` `", types(r, "``"), shown, "ready\n`"},
		{"` esc", send(r, key.EditEvent{Text: "`"},
			press(key.NameEscape, 0)), shown, "ready\n`"},
		{"o", types(r, "o"), shown, "ready\n`o"},
		{"ctrl-w", send(r, press("W", key.ModCtrl)), shown,
			"ready\n`o^W"},
	})
}
