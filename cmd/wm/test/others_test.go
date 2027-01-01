package main

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/desk"
	"sys/lib/state"
	"sys/lib/win"
)

// manages is a window manager on the desk of this text.
func manages(t *testing.T, text string) *rig {
	stand(t, nil)
	h := made(t, t.TempDir(), text)
	h.s.manages = true
	h.draw()
	return h
}

// comes is a window of a number that shows, or says another thing of itself,
// and goes one that does no more.
func comes(n int, o win.Other) win.Event {
	return win.Event{Filled: &win.Filled{Slot: n, Now: true, By: &o}}
}

func goes(n int) win.Event {
	return win.Event{Filled: &win.Filled{Slot: n}}
}

// stands is the lines of the desk that are other than these, a | between, and
// then what shows, who has the keys, and what the windows were asked.
func (h *rig) stands(but string) func() string {
	return func() string {
		var is []string
		for _, l := range strings.Split(h.text(), NL) {
			if l != "" && !strings.Contains(but, l+NL) {
				is = append(is, l)
			}
		}
		return fmt.Sprintf("%s, %s, %s, %s", strings.Join(is, " | "),
			h.seen(), h.w.keys, h.closed())
	}
}

// closed is what was asked to close.
func (h *rig) closed() string {
	return strings.Join(slices.DeleteFunc(slices.Clone(h.w.asked),
		func(s string) bool { return !strings.HasPrefix(s, "close") }),
		" ")
}

// A window that comes has a line, the last, by its class and its number, but
// not where a line's program made it, unless you typed a return there. Your
// keys stay, but for a new one of the program that has them, and the tab that
// has them is not put away. What goes takes its line along; and one that goes
// and comes at once has its tab.
func TestComes(t *testing.T) {
	desk := text("= _ | _ | _", "log  cat", "web  cat")
	h := manages(t, desk+"old  0x9"+NL)
	pid := func(name string) int { return h.on(name).cmd.Process.Pid }
	is := h.stands(desk)
	web := func() {
		h.came(comes(32, win.Other{Class: "Web", Process: pid("web")}))
	}
	h.walk([]step{
		{"at first the line of none goes", nil, is, ", >log web, 0, "},
		{"one comes", h.send(comes(16, win.Other{Class: "My Zed"})),
			is, "my-zed  0x10, >log web my-zed, 0, "},
		{"one with no class", h.send(comes(17, win.Other{})), is,
			"my-zed  -  0x10 | window  0x11, " +
				">log web window, 0, "},
		{"which goes", h.send(goes(17)), is,
			"my-zed  0x10, >log web my-zed, 0, "},
		{"one iconified, called as what runs", h.send(comes(18,
			win.Other{Class: "cat", Away: true})), is,
			"my-zed  0x10 | cat.2  -  0x12, >log web my-zed, 0, "},
		{"all go", h.send(goes(18), goes(16)), is,
			", >log web, 0, "},
		{"web's own", web, is, ", >log web, 0, "},
		{"fr go web", h.asks("go", "web"), is, ", log >web, 32, "},
		{"its second", func() {
			h.came(comes(33, win.Other{Class: "Web",
				Process: pid("web")}))
		}, is, "web.2  0x21, log web >web.2, 33, "},
		{"which goes", h.send(goes(33)), is, ", log >web, 32, "},
		{"two of others, in one place", h.send(
			comes(34, win.Other{Class: "a", Process: 1}),
			comes(35, win.Other{Class: "b", Process: 1})), is,
			"a  -  0x22 | b  0x23, log >web b, 32, "},
		{"its number is another's at once", h.send(goes(35),
			comes(35, win.Other{Class: "c"})), is,
			"a  -  0x22 | c  0x23, log >web c, 32, "},
		{"and go", h.send(goes(34), goes(35)), is,
			", log >web, 32, "},
		{"web's hides and shows at once", func() {
			h.came(goes(32))
			web()
		}, is, ", log >web, 32, "},
		{"it goes", h.send(goes(32)), is, ", log >web, 0, "},
		{"a return there, and it comes", func() {
			h.entered("x")()
			h.until(func() bool { return h.on("web").entered })
			web()
		}, is, "web.2  0x20, log >web web.2, 0, "},
	})
}

// A window has its tab's place, over its terminal, and none out of sight. What
// is typed is not that terminal's, and nor is what goes to the last one; only
// the prefix and a key are ours. A line that you take out is there again, and
// one that you write twice is not.
func TestStands(t *testing.T) {
	desk := text("= _ | _", "log  cat", "web  cat")
	h := manages(t, desk)
	web := h.on("web").cmd.Process
	at := func() string {
		return fmt.Sprint(h.w.slots[32], h.w.slots[h.on("web").slot])
	}
	has := image.Rect(756, 40, 1476, 760)
	is := h.stands(desk)
	reads := func() string {
		return h.on("log").read() + ", " + h.on("web").read()
	}
	h.walk([]step{
		{"web's", func() {
			h.came(comes(32, win.Other{Class: "W",
				Process: web.Pid}))
		}, at, fmt.Sprint(win.Slot{At: has}, win.Slot{})},
		{"away", h.asks("away", "web"), at,
			fmt.Sprint(win.Slot{}, win.Slot{})},
		{"back", h.asks("go", "web"), is, ", log >web, 32, "},
		{"typed", h.types("a"), reads, ", "},
		{"handed", h.asks("hand", "echo b"), reads,
			"echo b\necho b, "},
		{"` n has every key", h.types("`n"), is,
			", log >web, 32 all, "},
		{"till one", h.types("a"), is, ", log >web, 32, "},
		{"its line out", h.writes(text("= _ | _", "log  cat")), is,
			", >log web, 0, "},
		{"another", h.send(comes(48, win.Other{Class: "z"})), is,
			"web  -  cat | z  0x30, >log z, 0, "},
		{"its line twice", h.writes(desk + text("z  0x30", "y  0x30")),
			is, "z  0x30, >log web, 0, "},
		{"and its program runs on", nil, func() string {
			p := h.on("web")
			return fmt.Sprint(p.cmd.Process == web, p.gone)
		}, "true false"},
	})
}

// A word that closes asks the windows there, and ends nothing: the line goes
// as its window does. One that cannot be asked is said, with its process. fr
// what says what a window is, and fr read that one which no line started has
// no terminal.
func TestCloses(t *testing.T) {
	desk := text("= _ | _", "log  cat", "web  $SHELL")
	h := manages(t, desk)
	is := h.stands(desk)
	h.walk([]step{
		{"web's, and one of its own", func() {
			h.came(comes(32, win.Other{Class: "W", Closes: true,
				Process: h.on("web").cmd.Process.Pid}),
				comes(48, win.Other{Title: "a b", Class: "z",
					Process: 7}))
		}, is, "web  -  $SHELL | z  0x30, >log z, 0, "},
		{"close web", h.asks("close", "web"), is,
			"web  -  $SHELL | z  0x30, >log z, 0, close 32"},
		{"its terminal ends", func() {
			h.on("web").cmd.Process.Kill()
		}, func() string {
			return fmt.Sprint(h.on("web").gone, " ", is())
		}, "true web  -  $SHELL | z  0x30, >log z, 0, close 32"},
		{"it goes, and its line", h.send(goes(32)), is,
			"z  0x30, >log z, 0, close 32"},
		{"close z", h.asks("close", "z"), h.answered,
			"fr: %z cannot be asked to close; kill 7 ends it, " +
				"with all it holds"},
		{"nor is it", nil, is, "z  0x30, >log z, 0, close 32"},
		{"what z", h.asks("what", "z"), h.answered, text(
			"title    a b", "class    z", "window   0x30") +
			"process  7"},
		{"what log", h.asks("what", "log"), h.answered, ""},
		{"read z", h.asks("read", "z"), h.answered, "fr: %z " +
			"has no terminal, for no line started it"},
	})
}

// The desk ends as fm does, if that ended well and each window has gone, which
// is asked; and as its program has, for that may still write.
func TestQuits(t *testing.T) {
	h := manages(t, text("= _ | _", "fm", "log  cat"))
	writes := h.on("log").cmd.Process.Pid
	is := func() string {
		return fmt.Sprint(h.on("fm").gone, h.v.done, " ", h.closed())
	}
	h.walk([]step{
		{"one comes", h.send(comes(48, win.Other{Class: "z",
			Process: writes, Closes: true})), h.seen, ">fm log"},
		{"fm is killed", func() {
			h.on("fm").cmd.Process.Kill()
		}, is, "true false "},
		{"and is there again", h.asks("press", "fm"), func() string {
			return fmt.Sprint(h.on("fm").gone)
		}, "false"},
		{"it has drawn", nil, func() string {
			return fmt.Sprint(h.row() != "")
		}, "true"},
		{"a splash, which stays", h.send(comes(64, win.Other{
			Splash: true})), is, "false false "},
		{"q there", h.types("q"), is, "true false close 48"},
		{"the window goes", h.send(goes(48)), is,
			"true false close 48"},
		{"its program ends", func() {
			h.on("log").cmd.Process.Kill()
		}, is, "true true close 48"},
	})
}

// While the desk's text cannot be read or written a person still has a
// terminal, and a window a tab, and words do what they say; and the text that
// is there stays, till it can be, or another hand mends it.
func TestUnread(t *testing.T) {
	h := manages(t, "=work"+NL)
	dir := filepath.Dir(filepath.Dir(state.Path("desk", "none")))
	t.Cleanup(func() { os.Chmod(dir, 0o755) })
	is := h.stands("")
	wrong := func() string {
		if h.s.wrong == nil {
			return "fine"
		}
		return h.s.wrong.Error()[:6]
	}
	began := text("= _ | _", "log  cat")
	h.walk([]step{
		{"unread", nil, h.seen, ">fm read / 1"},
		{"and said", nil, wrong, "line 1"},
		{"one comes", h.send(comes(48, win.Other{Class: "z"})),
			h.seen, ">fm read / z"},
		{"go 1", h.asks("go", "1"), h.seen, "fm read / >1"},
		{"the text stays", nil, h.text, "=work" + NL},
		{"mended", h.writes(began), is,
			"= _ | _ | log  cat | z  0x30, >log z, 0, "},
		{"fine", nil, wrong, "fine"},
		{"no room to write, and one comes", func() {
			os.Chmod(dir, 0o555)
			h.came(comes(49, win.Other{Class: "y"}))
		}, is, "= _ | _ | log  cat | z  0x30, >log y, 0, "},
		{"go z", h.asks("go", "z"), is,
			"= _ | _ | log  cat | z  0x30, log >z, 48, "},
		{"room, and the next word writes all", func() {
			os.Chmod(dir, 0o755)
			h.asks("go", "log")()
		}, is, "= _ | _ | log  cat | z  0x30 | y  0x31, >log z, 0, "},
		{"fine again", nil, wrong, "fine"},
	})
}

// Where sys's own files cannot be read at login either, a terminal is there.
func TestBroken(t *testing.T) {
	tree := desk.Tree
	t.Cleanup(func() { desk.Tree = tree })
	stand(t, nil)
	desk.Tree = t.TempDir()
	h := made(t, t.TempDir(), "")
	h.s.manages = true
	h.draw()
	h.walk([]step{
		{"a terminal", nil, h.seen, ">shell"},
		{"one comes", h.send(comes(48, win.Other{Class: "z"})),
			h.seen, ">shell"},
		{"go z", h.asks("go", "z"), h.seen, ">z"},
	})
}

// A dialog lies over the tab of its window, in the middle and whole, with no
// line; it has the keys, and the window where you press that. A splash lies so
// too, or where its program has no tab on the screen, and has none.
func TestOver(t *testing.T) {
	desk := text("= _ | _", "log  cat", "web  cat")
	h := manages(t, desk)
	is := h.stands(desk)
	web := win.Other{Process: h.on("web").cmd.Process.Pid}
	size := image.Pt(100, 60)
	at := func(n int) func() string {
		return func() string { return fmt.Sprint(h.w.slots[n].At) }
	}
	splash, dialog := win.Other{Splash: true, Size: size}, win.Other{
		For: 32, Size: size}
	ours := splash
	ours.Process = web.Process
	h.walk([]step{
		{"a splash of web's", h.send(comes(30, ours)), at(30),
			"(1066,370)-(1166,430)"},
		{"one of none", h.send(comes(31, splash)), at(31),
			"(700,370)-(800,430)"},
		{"and no keys", h.asks("go", "web"), is, ", log >web, 0, "},
		{"its window", h.send(goes(30), goes(31), comes(32, web)), is,
			", log >web, 32, "},
		{"a dialog", h.send(comes(33, dialog)), is,
			", log >web, 33, "},
		{"its place", nil, at(33), "(1066,370)-(1166,430)"},
		{"a press beside it", h.send(click(1,
			image.Pt(800, 100))...), is, ", log >web, 32, "},
		{"and on it", h.send(click(1, image.Pt(1100, 400))...), is,
			", log >web, 33, "},
		{"a larger one", func() {
			dialog.Size = image.Pt(900, 9000)
			h.came(comes(33, dialog))
		}, at(33), "(600,0)-(1500,780)"},
		{"away", h.asks("away", "web"), at(33), "(0,0)-(0,0)"},
		{"and its window goes", func() {
			h.asks("go", "web")()
			h.until(func() bool { return h.seen() == "log >web" })
			h.came(goes(32))
		}, is, "window  -  0x21, log >web, 0, "},
	})
}

// A tab has the whole screen as its program asks, or by ` f11, till that asks
// again, you go elsewhere, or its window goes.
func TestWhole(t *testing.T) {
	h := manages(t, text("= _ | _", "log  cat", "web  cat"))
	asks := func(what win.Ask) func() {
		return h.send(win.Event{Asked: &win.Asked{Slot: 32,
			What: what}})
	}
	is := func() string {
		log := h.w.slots[h.on("log").slot]
		return fmt.Sprint(h.w.slots[32].At, h.on("log").cols, log.At)
	}
	in := "(756,40)-(1476,760) 79 (18,40)-(729,760)"
	web := comes(32, win.Other{Process: h.on("web").cmd.Process.Pid})
	all := "(0,0)-(1500,800) 79 (18,40)-(729,760)"
	h.walk([]step{
		{"asked with no keys", func() {
			h.came(web)
			asks(win.Full)()
		}, is, in},
		{"with them", func() {
			h.asks("go", "web")()
			h.until(func() bool { return h.seen() == "log >web" })
			asks(win.Full)()
		}, is, all},
		{"back", asks(win.Turn), is, in},
		{"` f11", h.send(letters("`"), press("F11")), is, all},
		{"elsewhere", h.asks("go", "log"), is, in},
		{"and its window goes", func() {
			h.asks("go", "web")()
			h.until(func() bool { return h.seen() == "log >web" })
			asks(win.Full)()
			h.until(func() bool { return is() == all })
			h.came(goes(32))
		}, func() string {
			return fmt.Sprint(h.w.slots[h.on("web").slot].At)
		}, "(756,40)-(1476,760)"},
	})
}

// What rings is marked till you go there: a bell, a window that asks for a
// look, or one that came where there was no room.
func TestRings(t *testing.T) {
	h := manages(t, text("= _", "log  cat", "web  -  cat"))
	h.came(comes(32, win.Other{Process: h.on("log").cmd.Process.Pid}))
	look := func(n int) func() {
		return h.send(win.Event{Asked: &win.Asked{Slot: n,
			What: win.Look}})
	}
	names := func() string {
		var all []string
		for _, l := range strings.Split(h.s.names(), NL) {
			if strings.HasSuffix(l, " rings") {
				all = append(all, strings.Split(l, ":")[0])
			}
		}
		return strings.Join(all, " ")
	}
	h.walk([]step{
		{"no room", h.send(comes(48, win.Other{Class: "z"})), names,
			"%z"},
		{"you go there", h.asks("go", "z"), names, ""},
		{"log asks", look(32), names, "%log"},
		{"z does, where you are", look(48), names, "%log"},
		{"and log's bell", func() {
			h.asks("go", "log")()
			h.until(func() bool { return names() == "" })
			h.asks("go", "z")()
			h.until(func() bool { return h.seen() == ">z" })
			h.asks("type", "-y", "log", "\a\n")()
		}, names, "%log"},
	})
}

// As wm starts over, a window there that asks for a look keeps its line, for
// all that it is heard of before the text is laid.
func TestAgain(t *testing.T) {
	stand(t, nil)
	desk := text("= _ | _", "log  cat", "z  0x30")
	h := made(t, t.TempDir(), desk)
	h.s.manages = true
	h.v.take(comes(48, win.Other{Class: "z"}))
	h.v.take(win.Event{Asked: &win.Asked{Slot: 48, What: win.Look}})
	h.draw()
	h.walk([]step{{"its own", nil, h.stands(desk), ", >log z, 0, "}})
}

// What is to close waits two seconds for its windows. Only those that were
// there are asked, each once and a dialog first; and not the question that a
// program then opens. A tab with a window that cannot be asked ends nothing.
func TestEndings(t *testing.T) {
	desk := text("= _ | _", "fm", "web  cat")
	h := manages(t, desk)
	is := h.stands(desk)
	web := win.Other{Closes: true, Process: h.on("web").cmd.Process.Pid}
	dialog := win.Other{For: 32, Closes: true, Size: image.Pt(9, 9)}
	mute := dialog
	mute.Closes = false
	stays := fmt.Sprintf("%%web is still there; kill -9 %d ends it, with "+
		"all it holds", web.Process)
	notice := func() string { return h.s.notice }
	h.walk([]step{
		{"a dialog that cannot be asked", func() {
			h.came(comes(32, web), comes(33, mute))
			h.until(func() bool { return len(h.s.others) == 2 })
			h.asks("close", "web")()
		}, h.answered, "fr: %web cannot be asked to close"},
		{"nor is its window", nil, is, ", >fm web, 0, "},
		{"one that can", func() {
			h.came(goes(33), comes(34, dialog))
			h.until(func() bool {
				return h.s.others[1].Slot == 34
			})
			h.asks("close", "web")()
		}, is, ", >fm web, 0, close 34"},
		{"its window after it, which asks you", h.send(goes(34),
			comes(35, dialog)), is,
			", >fm web, 0, close 34 close 32"},
		{"two seconds", nil, h.answered, "fr: " + stays},
		{"by q the same", func() {
			h.came(goes(35))
			h.types("q")()
			h.until(func() bool {
				return strings.Count(h.closed(),
					"close 32") == 2
			})
			h.came(comes(36, dialog))
		}, notice, stays},
		{"and no more is asked", nil, is,
			", >fm web, 0, close 34 close 32 close 32"},
		{"a key", h.send(win.Event{Key: &win.Key{
			Name: "F5", Time: 1}}), notice, ""},
	})
	if h.v.done {
		t.Error("the desk ended")
	}
}

// The program of a closed window runs on, for it may have another.
func TestTwins(t *testing.T) {
	desk := text("= _ | _ | _", "log  cat", "web  cat")
	h := manages(t, desk)
	web := h.on("web")
	two := win.Other{Class: "w", Closes: true,
		Process: web.cmd.Process.Pid}
	h.walk([]step{
		{"two", h.send(comes(32, two), comes(33, two)), h.seen,
			">log web w"},
		{"one closed", func() {
			h.asks("close", "web")()
			h.until(func() bool { return h.closed() != "" })
			h.came(goes(32))
		}, h.stands(desk), "w  0x21, >log w, 0, close 32"},
		{"and there", nil, func() string {
			return fmt.Sprint(web.gone)
		}, "false"},
	})
}
