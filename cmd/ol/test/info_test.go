package test

import "testing"

// The info lens, in the order of its code: what it shows, then what enter
// does.

// The object is the thing by its name and kind, then the verbs of that
// kind, each with its key, and a * where it asks first, and last a row to
// type one. A url is itself, and a commit is its repository and its hash.
func TestObject(t *testing.T) {
	stubs(t)
	top := sys(t)
	const commit = "sys:c5cc061506fb11dbe0a775c3d722bd21c3fd812c"
	for _, c := range []struct{ thing, want string }{
		{"note:4", text(
			"note:4",
			"  line note:4 [line]   note:4 ◂",
			"  item open [o]   info#o",
			"  item edit [e]   info#e",
			"  item read [r]   info#r",
			"  item diff [d]   info#d",
			"  item hist [h]   info#h",
			"  item mark [m]   info#m",
			"  item its name [p]   info#p",
			"  item its address [y]   info#y",
			"  item move [x]   info#x",
			"  item remove [X *]   info#X",
			"  item type a verb   info#verb",
			"info 12: its verbs, as c says them")},
		{"https://example.org", text(
			"https://example.org",
			"  url https://example.org [url]"+
				"   https://example.org ◂",
			"  item open [o]   info#o",
			"  item mark [m]   info#m",
			"  item its name [p]   info#p",
			"  item its address [y]   info#y",
			"  item type a verb   info#verb",
			"info 6: its verbs, as c says them")},
		{"HEAD", text(
			commit,
			"  commit c5cc061 [commit]   "+commit+" ◂",
			"  item open [o]   info#o",
			"  item diff [d]   info#d",
			"  item hist [h]   info#h",
			"  item mark [m]   info#m",
			"  item its name [p]   info#p",
			"  item its address [y]   info#y",
			"  item checkout [k *]   info#k",
			"  item cherry-pick [g *]   info#g",
			"  item type a verb   info#verb",
			"info 10: its verbs, as c says them")},
		{"nowhere", text(
			"nowhere",
			"  waits c knows no kind of it   info#1",
			"info: its verbs, as c says them")},
	} {
		l := open(t, top, "", "info", c.thing)
		same(t, c.thing, l.tree(), c.want)
	}
}

// Enter on a verb that is a lens turns to it, off a desk.
func TestTurn(t *testing.T) {
	stubs(t)
	top := sys(t)
	for _, c := range []struct{ row, want string }{
		{"info#r", text("read 5: a note, by its parts")},
		{"info#d", text("diff: the repository's changes" +
			", as git says them")},
		{"info#h", text("hist 1: the commits that touched it" +
			", as git says them")},
	} {
		l := open(t, top, "note", "info")
		walk(t, l.says, []step{{c.row, l.on(c.row, "ENTER"), c.want}})
	}
}

// A verb with a * asks first, and runs on y; any other key is no.
func TestAsk(t *testing.T) {
	stubs(t, "c")
	l := open(t, sys(t), "note:4", "info")
	walk(t, all(l.ran, l.says), []step{
		{"enter asks", l.on("info#X", "ENTER"), text(
			"- info 12: its verbs, as c says them",
			"+ info 12: remove note:4? ")},
		{"enter again is no", l.press("ENTER"), text(
			"- info 12: remove note:4? ",
			"+ info 12: its verbs, as c says them")},
		{"y runs it", l.press("ENTER", "y"), text(
			"c -x note:4 X",
			"info 12: its verbs, as c says them")},
	})
}

// Enter on any other verb runs it on the object, by its key, as right does,
// and the last row asks for one in a terminal. The object itself is looked at,
// as on a right click.
func TestPick(t *testing.T) {
	stubs(t, "c", "click", "spawn", "typed", "pause")
	l := open(t, sys(t), "note:4", "info")
	walk(t, l.ran, []step{
		{"the object", l.press("ENTER"), text("click note:4")},
		{"edit", l.on("info#e", "ENTER"), text(
			"  click note:4",
			"+ c -x note:4 e")},
		{"mark, by right", l.on("info#m", "RIGHT"), text(
			"  c -x note:4 e",
			"+ c -x note:4 m")},
		{"move, by its letter", l.press("x"), text(
			"  c -x note:4 m",
			"+ c -x note:4 x")},
		{"a verb typed", l.on("info#verb", "ENTER"), text(
			"  c -x note:4 x",
			"+ typed note",
			"+ pause")},
	})
}

// The verb typed runs on the thing as c alone prints it: a path without its
// line, a commit's hash, a url.
func TestTyped(t *testing.T) {
	top := sys(t)
	for _, c := range []struct{ thing, want string }{
		{"note:4", "typed note"},
		{"HEAD", "typed c5cc061506fb11dbe0a775c3d722bd21c3fd812c"},
		{"https://example.org", "typed https://example.org"},
	} {
		stubs(t, "spawn", "typed", "pause")
		l := open(t, top, "", "info", c.thing)
		walk(t, l.ran, []step{{c.thing, l.on("info#verb", "ENTER"),
			text(c.want, "pause")}})
	}
}

// The letter of a verb the thing has not runs none, and says so.
func TestNoRow(t *testing.T) {
	stubs(t, "c")
	l := open(t, sys(t), "", "info", "https://example.org")
	walk(t, all(l.ran, l.says), []step{{"X, of a url", l.press("X"), text(
		"- info 6: its verbs, as c says them",
		"+ info 6: it has no X")}})
}
