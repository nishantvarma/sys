package main

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	. "sys/lib/char"
	"sys/lib/desk"
	"sys/lib/look"
	"sys/lib/state"
	"sys/lib/win"
)

// A button that goes down on the desk, and on none of its programs, changes
// the text as it is let go. On an edge the left one sizes what stands at
// either side, on a tag it moves the group, and on the ground it sweeps one,
// as the right one does a terminal. Let go where it went down it is a click on
// the name there, and the middle one does nothing.
func TestHand(t *testing.T) {
	var (
		beside = text("= _ | _", "log  cat", "work  cat")
		grid   = text("= _ | _ / _ | _", "log  cat", "work  cat",
			"page  cat", "arch  cat")
		over  = beside + text("page  70,5 40x10  cat")
		apart = text("log  10,5 40x10  cat")
		names = text("work  = one", "  one  cat", "  two  echo hi")
		away  = text("log  10,5 40x10  = a", "  a  cat", "a  -  cat")
		deep  = apart + text("work  60,5 30x10", "  log", "    a  cat")
		alike = text("log  = log  cat", "  one  cat", "  log  cat")
		tabs  = text("= _ | _", "log  = one", "  one  cat",
			"  two  echo hi", "work", "  one  cat")
		two = text("log  10,5 40x10  = one", "  one  cat",
			"  two  echo hi")
		pair = two + text("work  60,5 40x10  cat")
	)
	for _, c := range []struct {
		what, was string
		button    int
		from, to  image.Point // in letters and rows
		want      string      // the lines that are new
	}{
		{"an edge", beside, left, image.Pt(82, 9), image.Pt(60, 9),
			"= _*57 | _*102"},
		{"an edge, by a letter", beside, left, image.Pt(82, 9),
			image.Pt(81, 9), "= _*78 | _*81"},
		{"the line beside it", beside, left, image.Pt(81, 9),
			image.Pt(59, 9), "= _*57 | _*102"},
		{"a letter of what is beside it", beside, left,
			image.Pt(84, 9), image.Pt(60, 9), ""},
		{"under a group by hand", over, left, image.Pt(82, 9),
			image.Pt(60, 9), ""},
		{"by the middle button", beside, middle, image.Pt(82, 9),
			image.Pt(60, 9), ""},
		{"along itself", beside, left, image.Pt(82, 9),
			image.Pt(82, 15), ""},
		{"the corner of one among four", grid, left,
			image.Pt(82, 19), image.Pt(60, 25),
			"= (_*57 | _*102)*24 / (_ | _)*12"},
		{"the corner of a group by hand", apart, left,
			image.Pt(50, 15), image.Pt(60, 20),
			"log  10,5 50x15  cat"},
		{"its left side, past the right", apart, left, image.Pt(9, 9),
			image.Pt(90, 9), "log  49,5 1x10  cat"},
		{"its tag", apart, left, image.Pt(30, 5), image.Pt(35, 8),
			"log  15,8 40x10  cat"},
		{"by a letter", apart, left, image.Pt(30, 5), image.Pt(31, 5),
			"log  11,5 40x10  cat"},
		{"its tag, past the room", apart, left, image.Pt(30, 5),
			image.Pt(0, 99), "log  2,28 40x10  cat"},
		{"a poured group's", beside, left, image.Pt(99, 1),
			image.Pt(89, 1), "work  74,1 80x37  cat"},
		{"that of a group in a group", deep, left, image.Pt(80, 6),
			image.Pt(70, 9), ""},
		{"a poured group's, by a letter", beside, left,
			image.Pt(99, 1), image.Pt(100, 1), ""},
		{"one's that has the room", "log  +  cat" + NL, left,
			image.Pt(30, 1), image.Pt(40, 9), ""},
		{"by a row", beside, left, image.Pt(99, 1), image.Pt(99, 2),
			"work  84,1 80x37  cat"},
		{"a tab's name", tabs, left, image.Pt(12, 1),
			image.Pt(60, 20), "two  59,20 40x18  echo hi"},
		{"by a letter, which is a click", tabs, left, image.Pt(12, 1),
			image.Pt(13, 1), "log  = two"},
		{"that of one by hand", two, left, image.Pt(22, 5),
			image.Pt(23, 5), "log  10,5 40x10  = two"},
		{"along the tag of its group", tabs, left, image.Pt(8, 1),
			image.Pt(30, 1), ""},
		{"to its body", names, left, image.Pt(9, 1), image.Pt(30, 9),
			"work  = _, one  29,9 81x18  cat"},
		{"to the tag of another", tabs, left, image.Pt(12, 1),
			image.Pt(100, 1), "work  = two"},
		{"the last one of a group, there", tabs, left,
			image.Pt(91, 1), image.Pt(30, 1), "log  = one.2, " +
				"one.2  cat"},
		{"a group's own name, there", pair, left, image.Pt(12, 5),
			image.Pt(70, 5), "work  60,5 40x10  = log, " +
				"work  cat, log  = one, one  cat, " +
				"two  echo hi"},
		{"by a blank, there", pair, left, image.Pt(30, 5),
			image.Pt(70, 5), "log  50,5 40x10  = one"},
		{"that of a poured one, elsewhere", beside, left,
			image.Pt(3, 1), image.Pt(13, 9),
			"log  12,1 79x37  cat"},
		{"that of one in a group", deep, left, image.Pt(62, 6),
			image.Pt(20, 30), "log.2  19,28 40x10, a  cat"},
		{"to the tag it is in", deep, left, image.Pt(62, 6),
			image.Pt(80, 5), ""},
		{"to the bottom row", tabs, left, image.Pt(12, 1),
			image.Pt(80, 39), "two  79,20 40x18  echo hi"},
		{"past the room", deep, left, image.Pt(68, 5),
			image.Pt(159, 38), "log.2  124,28 40x10, a  cat"},
		{"and on its own tag", deep, left, image.Pt(68, 5),
			image.Pt(80, 6), "log.2  79,6 40x10, a  cat"},
		{"one of a group in a group", deep, left, image.Pt(66, 6),
			image.Pt(20, 30), "a  19,28 40x10  cat"},
		{"a sign", tabs, left, image.Pt(77, 1), image.Pt(60, 20),
			"log  2,1 79x37  = one"},
		{"a tag, by the right button", beside, right, image.Pt(99, 1),
			image.Pt(99, 1), "work  84,1 80x37  cat"},
		{"a letter off", beside, right, image.Pt(99, 1),
			image.Pt(98, 1), "work  84,1 80x37  cat"},
		{"of one by hand", apart, right, image.Pt(12, 5),
			image.Pt(12, 5), "log  cat"},
		{"of one in a group", deep, right, image.Pt(80, 6),
			image.Pt(80, 6), ""},
		{"the bottom row", away, right, image.Pt(6, 39),
			image.Pt(6, 39), ""},
		{"the ground, by the right button", apart, right,
			image.Pt(90, 30), image.Pt(60, 20),
			"1  60,20 30x10  $SHELL"},
		{"past the room", apart, right, image.Pt(90, 30),
			image.Pt(170, 45), "1  84,23 80x15  $SHELL"},
		{"by the left one", apart, left, image.Pt(90, 30),
			image.Pt(60, 20), "a.md:3  60,20 30x10  /doc/a.md:3"},
		{"by the middle one", apart, middle, image.Pt(90, 30),
			image.Pt(60, 20), ""},
		{"a click on a name", names, left, image.Pt(14, 1),
			image.Pt(14, 1), "work  = two"},
		{"on the blank before it", names, left, image.Pt(13, 1),
			image.Pt(13, 1), "work  = two"},
		{"on that after it", names, left, image.Pt(17, 1),
			image.Pt(17, 1), "work  = two"},
		{"a blank further", names, left, image.Pt(18, 1),
			image.Pt(18, 1), ""},
		{"a middle click on one", names, middle, image.Pt(9, 1),
			image.Pt(9, 1), ""},
		{"a group's own, as a tab is called", alike, left,
			image.Pt(3, 1), image.Pt(3, 1), "log  cat"},
		{"by the middle button", alike, middle, image.Pt(3, 1),
			image.Pt(3, 1), ""},
		{"one in the bottom row", away, left, image.Pt(6, 39),
			image.Pt(6, 39), "a  cat"},
		{"by the middle button", away, middle, image.Pt(6, 39),
			image.Pt(6, 39), ""},
		{"one of the desk's kind", away, left, image.Pt(156, 39),
			image.Pt(156, 39), "keys  39,6 88x31  wm -k"},
	} {
		stand(t, nil)
		state.Write(state.Path("cur", "none"), "/doc/a.md:3")
		h := opened(t, t.TempDir(), c.was)
		// a letter's middle, and near the first pixel of its row
		on := func(p image.Point) image.Point {
			return at(image.Point{}, h.v.text.cell, p.X, p.Y).
				Sub(image.Pt(0, cellH/2-2))
		}
		h.came([]win.Event{mouse(0, on(c.from)),
			mouse(c.button, on(c.from)), mouse(c.button, on(c.to)),
			mouse(0, on(c.to))}...)
		h.until(func() bool { return true })
		var got []string
		for _, l := range strings.SplitAfter(h.text(), NL) {
			if !strings.Contains(NL+c.was, NL+l) {
				got = append(got, strings.TrimSpace(l))
			}
		}
		if got := strings.Join(got, ", "); got != c.want {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
	}
}

// While the button is down the screen follows it, and the text does not. The
// press gives its group the eye and lays it on top, whatever is in it, as a
// word does, and the sweep the one that it makes, which runs once it is let
// go. A group brought back to where it was is not moved, and no name on its
// tag is clicked. A group says its size while an edge is dragged.
func TestHeld(t *testing.T) {
	stand(t, nil)
	was := text("log  10,5 40x10  = one", "  one", "    a  cat",
		"  two  cat", "work  40,8 40x10  cat")
	h := opened(t, t.TempDir(), was)
	is := func() string { // what shows, where the top one is, what runs
		all := h.s.order(h.s.screen)
		top := all[len(all)-1].At
		s := fmt.Sprintf("%s, %s, %d run", h.seen(), top,
			len(h.s.programs))
		if h.text() != was {
			s += ", written"
		}
		return s
	}
	h.walk([]step{{"the desk", nil, is, ">a / work, 40,8 40x10, 2 run"}})
	log, two, cell := h.named("log", "log"), h.named("log", "two"),
		h.v.text.cell
	from, to := image.Pt(90*cell, 30*cellH), image.Pt(60*cell, 20*cellH)
	on := func(p image.Point) image.Point {
		return p.Add(image.Pt(5*cell, 2*cellH))
	}
	beside := two.Add(image.Pt(3*cell, 0))
	corner := image.Pt(50*cell+cell/2, 15*cellH)
	tag := func() string { return h.tag("log") + ", " + h.tag("work") }
	h.walk([]step{
		{"a press on log", h.send(mouse(0, log), mouse(left, log)), is,
			">a / work, 10,5 40x10, 2 run"},
		{"a drag", h.send(mouse(left, on(log))), is,
			">a work, 15,7 40x10, 2 run"},
		{"the tags", nil, tag, "log >one two – ⛶ ×, >work – ⛶ ×"},
		{"back, and let go", h.send(mouse(left, log), mouse(0, log)),
			is, ">a / work, 10,5 40x10, 2 run"},
		{"a press on two", h.send(mouse(left, two)), is,
			">a / work, 10,5 40x10, 2 run"},
		{"a drag", h.send(mouse(left, on(two))), is,
			">a / two / work, 25,7 40x10, 2 run"},
		{"on the tag of work", h.send(mouse(left, image.Pt(60*cell,
			8*cellH+9))), is, ">a / two, 10,5 40x10, 2 run"},
		{"the tags", nil, tag,
			"log >one – ⛶ ×, work work >two – ⛶ ×"},
		{"back, and let go", h.send(mouse(left, two), mouse(0, two)),
			is, ">a / work, 10,5 40x10, 2 run"},
		{"once more", h.send(mouse(left, two), mouse(left, on(two))),
			is, ">a / two / work, 25,7 40x10, 2 run"},
		{"on the tag it came from", h.send(mouse(left, beside),
			mouse(0, beside)), is, ">a / work, 10,5 40x10, 2 run"},
		{"a sweep", h.send(mouse(right, from), mouse(right, to)), is,
			">a / work / 1, 60,20 30x10, 2 run"},
		{"let go", h.send(mouse(0, to)), is,
			"a / work / >1, 60,20 30x10, 3 run, written"},
		{"fr show log", h.asks("show", "log"), is,
			"a / work / >1, 10,5 40x10, 3 run, written"},
		{"a drag of its corner", h.send(mouse(0, corner),
			mouse(left, corner), mouse(left, on(corner))), tag,
			"45x12 >one two – ⛶ ×, >work – ⛶ ×"},
		{"let go", h.send(mouse(0, on(corner))), tag,
			"log >one two – ⛶ ×, >work – ⛶ ×"},
		// on top, though it is called as one that was closed under log
		{"fr close 1", h.asks("close", "1"), is,
			">a / work, 10,5 45x12, 2 run, written"},
		{"a sweep", h.send(mouse(0, from), mouse(right, from),
			mouse(right, to), mouse(0, to)), is,
			"a / work / >1, 60,20 30x10, 3 run, written"},
		{"one that is poured, and has the eye", func() {
			h.writes(h.text() + text("page  cat"))()
			h.asks("go", "page")()
		}, is, ">page / a / work / 1, 60,20 30x10, 4 run, written"},
	})
}

// What a drag carries is seen as far as the hand went, to the pixel, in the
// room, and its place, in letters, is lit under it; the text has that place. A
// group that a tab goes into has its tag lit.
func TestLifted(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("log  10,5 40x10  = one",
		"  one  cat", "  two  cat", "work  60,5 40x10  cat"))
	from := h.named("work", "work").Add(image.Pt(120, 0)) // a blank
	// first is the first pixel of a colour
	first := func(c string) string {
		on := h.v.pic
		for y := range on.Rect.Dy() {
			for x := range on.Rect.Dx() {
				dot := c == look.Selection && y%2 == 0
				if !dot && color.NRGBA(on.RGBAAt(x, y)) ==
					hex(c) {
					return fmt.Sprint(image.Pt(x, y))
				}
			}
		}
		return ""
	}
	seen := func() string {
		return first(look.Focus) + " " + first(look.Selection)
	}
	lit := func() (names string) { // the groups whose tag is
		for _, name := range []string{"log", "work", ""} {
			at := h.v.band(h.group(name))
			mid := at.Min.Add(at.Size().Div(2))
			if color.NRGBA(h.v.pic.RGBAAt(mid.X, mid.Y)) ==
				hex(look.Selection) {
				names += name + "."
			}
		}
		return names
	}
	to := func(buttons, x, y int) func() {
		return h.send(mouse(buttons, from.Add(image.Pt(x, y))))
	}
	two := h.named("log", "two")
	h.walk([]step{
		{"held", to(left, 0, 0), seen, "(531,95) "},
		{"up and left", to(left, -50, -29), seen,
			"(481,66) (477,75)"},
		{"down and right", to(left, 40, 11), seen,
			"(571,106) (567,115)"},
		{"back", to(left, 1, 1), seen, "(531,95) "},
		{"past the corner of the room", to(left, -905, -407), seen,
			"(9,15) "},
		{"let go", to(0, 40, 11), seen, "(567,115) "},
		{"a tab on its tag", func() {
			h.came(mouse(left, two), mouse(left,
				h.named("work", "work")))
		}, lit, "work."},
		{"off it", h.send(mouse(left, two.Add(image.Pt(0, 200)))),
			lit, ""},
	})
}

// A tab goes to the group whose tag the pointer is on, as the desk is drawn
// then, and it stays there though that closes up under it.
func TestCarried(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("= _ | _ | _", "a", "  1  cat",
		"b  cat", "c  = _>50+", "  x  cat"))
	on := func(buttons, x, y int) win.Event { // in letters and rows
		cell := h.v.text.cell
		return mouse(buttons, image.Pt(x*cell+cell/2, y*cellH+2))
	}
	tag := func() string { return h.tag("b") + ", " + h.tag("c") }
	by := func() string { return fmt.Sprint(h.s.desk.By) }
	h.walk([]step{
		{"out", h.send(on(0, 6, 1), on(left, 6, 1), on(left, 80, 20)),
			h.seen, "b x / >1"},
		{"on c, where b was", h.send(on(left, 100, 1)), tag,
			">b – ⛶ ×, c x >1 – ⛶ ×"},
		{"out", h.send(on(left, 80, 20)), h.seen, "b x / >1"},
		{"back, and let go", h.send(on(left, 20, 1), on(0, 20, 1)),
			h.seen, ">1 b x"},
		{"and none is away", nil, by, "map[]"},
		{"on b", h.send(on(left, 6, 1), on(left, 100, 1)), tag,
			"b b >1 – ⛶ ×, c >x – ⛶ ×"},
		{"let go", h.send(on(0, 100, 1)), h.text, text("= _ | _ | _",
			"b  = 1", "  b  cat", "  1  cat", "c  = _>50+",
			"  x  cat")},
		{"b out, and back but for a letter", h.send(on(left, 60, 1),
			on(left, 70, 9), on(left, 61, 1), on(0, 61, 1)),
			h.text, text("= _ | _ | _", "b  3,1 79x37  = 1",
				"  b  cat", "  1  cat", "c  = _>50+",
				"  x  cat")},
	})
}

// A poured group in the hand leaves the others where they stand till it is let
// go, so it goes in at the tag of one below it, which would close up else.
func TestBelow(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("= _ / _", "log  cat", "work  cat"))
	on := func(buttons, x, y int) win.Event { // in letters and rows
		cell := h.v.text.cell
		return mouse(buttons, image.Pt(x*cell+cell/2, y*cellH+2))
	}
	row := h.group("work").At.Y
	stood := func() string { return fmt.Sprint(h.group("work").At) }
	was := stood()
	h.walk([]step{
		{"out", h.send(on(0, 3, 1), on(left, 3, 1), on(left, 30, 9)),
			stood, was},
		{"on the tag of work", h.send(on(left, 30, row)),
			func() string { return h.tag("work") },
			"work work >log – ⛶ ×"},
		{"a letter on", h.send(on(left, 31, row)),
			func() string { return h.tag("work") },
			"work work >log – ⛶ ×"},
		{"off it", h.send(on(left, 31, row+5)), stood, was},
		{"on it, and let go", h.send(on(left, 30, row),
			on(0, 30, row)), h.text, text("= _ / _", "work  = log",
			"  work  cat", "  log  cat")},
	})
}

// Others write the text too, so what the hand has may come to lie in the shape
// there, or leave it, and then the hand has nothing.
func TestLost(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("= _ | _", "log  cat",
		"work  60,5 40x10  cat"))
	from := h.named("work", "work")
	stands := func() string { return fmt.Sprint(h.group("work").At) }
	h.walk([]step{
		{"out", h.send(mouse(left, from),
			mouse(left, from.Add(image.Pt(45, 60)))), stands,
			"65,8 40x10"},
		{"in the shape", h.writes(text("= _ | _", "log  cat",
			"work  cat")), stands, "84,1 80x37"},
		{"out of the text", h.writes(text("log  cat")), h.seen,
			">log"},
	})
}

// What was let go outside goes in again by its name, a group as a tab does. It
// is there while the pointer is on that tag, and on no other, its own there
// neither. Where it finds no room it stays, and that is said.
func TestIn(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("log  10,5 40x10  = one",
		"  one  cat", "  two  cat", "work  60,5 40x2  cat",
		"page  60,20 40x10  cat"))
	on := func(buttons, x, y int) win.Event { // in letters and rows
		cell := h.v.text.cell
		return mouse(buttons, image.Pt(x*cell+cell/2, y*cellH+2))
	}
	is := func() string {
		if h.s.wrong != nil {
			return h.s.wrong.Error()
		}
		return h.tag("log") + ", " + h.tag("page")
	}
	const page = ">page – ⛶ ×"
	h.walk([]step{
		{"two out, and let go", h.send(on(0, 22, 5), on(left, 22, 5),
			on(left, 20, 25), on(0, 20, 25)), h.text, text(
			"log  10,5 40x10  = one", "  one  cat",
			"work  60,5 40x2  cat", "page  60,20 40x10  cat",
			"two  19,25 40x10  cat")},
		{"over the tag of log", h.send(on(left, 20, 25),
			on(left, 30, 5)), is, "log one >two – ⛶ ×, " + page},
		{"off it", h.send(on(left, 30, 9)), is,
			"log >one – ⛶ ×, " + page},
		{"on it, and let go", h.send(on(left, 30, 5), on(0, 30, 5)),
			h.text, text("log  10,5 40x10  = two", "  one  cat",
				"  two  cat", "work  60,5 40x2  cat",
				"page  60,20 40x10  cat")},
		{"log, over that of page", h.send(on(left, 12, 5),
			on(left, 70, 20)), func() string {
			return h.tag("page")
		}, "page page >log – ⛶ ×"},
		{"a row down, on its own", h.send(on(left, 70, 21)), is,
			"log one >two – ⛶ ×, " + page},
		{"over that of work", h.send(on(left, 70, 5)), is,
			"line 4: no room"},
		{"a letter on", h.send(on(left, 71, 5)), is,
			"line 4: no room"},
		{"let go", h.send(on(0, 71, 5)), is,
			"log one >two – ⛶ ×, " + page},
		{"two out again, and one has its place", h.send(
			on(left, 22, 5), on(left, 20, 25), on(0, 20, 25)),
			h.text, text("log  10,5 40x10  = one", "  one  cat",
				"work  60,5 40x2  cat",
				"page  60,20 40x10  cat",
				"two  19,25 40x10  cat")},
	})
}

// A press is a click till it is two letters off, or a row, but by the blank of
// a loose group's tag, where there is none, half a letter is a drag.
func TestSlip(t *testing.T) {
	for _, c := range []struct {
		what   string
		on     image.Point // in letters and rows
		dx, dy int         // in pixels
		is     bool        // a drag
	}{
		{"a tab", image.Pt(22, 5), 17, 0, false},
		{"a tab", image.Pt(22, 5), 18, 0, true},
		{"a tab", image.Pt(22, 5), -17, 0, false},
		{"a tab", image.Pt(22, 5), -18, 0, true},
		{"a tab", image.Pt(22, 5), 0, 19, false},
		{"a tab", image.Pt(22, 5), 0, 20, true},
		{"a tab", image.Pt(22, 5), 0, -19, false},
		{"a tab", image.Pt(22, 5), 0, -20, true},
		{"a loose group's name", image.Pt(12, 5), 17, 0, false},
		{"a loose group's name", image.Pt(12, 5), 18, 0, true},
		{"its blank", image.Pt(40, 5), 4, 0, false},
		{"its blank", image.Pt(40, 5), 5, 0, true},
		{"the blank of a poured one", image.Pt(99, 1), 17, 0, false},
		{"the blank of a poured one", image.Pt(99, 1), 18, 0, true},
	} {
		stand(t, nil)
		h := opened(t, t.TempDir(), text("log  10,5 40x10  = one",
			"  one  cat", "  two  cat", "work  cat"))
		on := at(image.Point{}, h.v.text.cell, c.on.X, c.on.Y)
		h.came(mouse(0, on), mouse(left, on),
			mouse(left, on.Add(image.Pt(c.dx, c.dy))))
		h.until(func() bool { return true })
		if is := h.v.hand.moved; is != c.is {
			t.Errorf("%s, by %d,%d: a drag %v, want %v", c.what,
				c.dx, c.dy, is, c.is)
		}
	}
}

// The pointer has the shape of what a left press would do there, and while a
// button is held of what it does.
func TestPointer(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("log  10,5 40x10  = one",
		"  one  cat", "  two  cat", "work  60,5 40x10", "  see",
		"    a  cat", "page  -  cat"))
	on := func(buttons, x, y int) win.Event { // in letters and rows
		cell := h.v.text.cell
		return mouse(buttons, image.Pt(x*cell+cell/2, y*cellH+2))
	}
	shape := func() string {
		return [...]string{"arrow", "hand", "move", "sweep", "wide",
			"high", "both"}[h.w.shape]
	}
	h.walk([]step{
		{"a program", h.send(on(0, 20, 9)), shape, "arrow"},
		{"a name", h.send(on(0, 12, 5)), shape, "hand"},
		{"the blank of a tag", h.send(on(0, 30, 5)), shape, "move"},
		{"of one in a group", h.send(on(0, 80, 6)), shape, "arrow"},
		{"the right side", h.send(on(0, 50, 9)), shape, "wide"},
		{"4 pixels off it", h.send(mouse(0, image.Pt(462, 190))),
			shape, "wide"},
		{"5 pixels", h.send(mouse(0, image.Pt(463, 190))), shape,
			"sweep"},
		{"the lower one", h.send(on(0, 30, 15)), shape, "high"},
		{"a corner", h.send(on(0, 50, 15)), shape, "both"},
		{"the ground", h.send(on(0, 90, 30)), shape, "sweep"},
		{"its corner", h.send(mouse(0, image.Point{})), shape,
			"sweep"}, // page has no place there, for it is away
		{"a name in the bottom row", h.send(on(0, 2, 39)), shape,
			"hand"},
		{"beside it", h.send(on(0, 60, 39)), shape, "sweep"},
		{"a tag, held over a program", h.send(on(0, 30, 5),
			on(left, 30, 5), on(left, 70, 9)), shape, "move"},
		{"let go where it was", h.send(on(left, 30, 5), on(0, 30, 5)),
			shape, "move"},
		{"a program, held over a tag", h.send(on(0, 20, 9),
			on(left, 20, 9), on(left, 30, 5)), shape, "arrow"},
		{"let go there", h.send(on(0, 30, 5)), shape, "move"},
		{"` n, on a program", h.send(on(0, 20, 9), letters("`n")),
			shape, "sweep"},
		{"a press, and let go", h.send(on(left, 20, 9), on(0, 20, 9)),
			shape, "arrow"},
	})
}

// Two presses on a tag, on the group's own name or on none, fit the group to
// what shows there, its corner where it was and no further than the room.
func TestFits(t *testing.T) {
	const slow = 500 * time.Millisecond
	for _, c := range []struct {
		what, group, name string
		apart             time.Duration
		want              string
	}{
		{"what has ended", "log  10,5 40x10  seq 2", "log", 0,
			"log  10,5 14x3  "},
		{"on the blank of its tag", "log  10,5 40x10  seq 1", "", 0,
			"log  10,5 14x2  "},
		{"wider than its tag", "log  10,5 40x10  seq -s ' ' 9", "", 0,
			"log  10,5 17x2  "},
		{"more than the room has", "log  10,5 40x10  seq 99", "log", 0,
			"log  10,5 14x33  "},
		{"one in the shape", "log  seq 99", "log", 0, "log  seq 99"},
		{"a terminal", "1  10,5 40x10  $SHELL", "1", 0,
			"1  10,5 15x2  "},
		{"one that says nothing", "log  10,5 40x10  cat", "log", 0,
			"log  10,5 40x10  "},
		{"one that nothing runs for", text("log  10,5 40x10",
			"  one  cat"), "log", 0, "log  10,5 40x10"},
		{"a view", "fm  10,5 60x20", "fm", 0, "fm  10,5 24x8"},
		{"of a folder with nothing in it", "fm  10,5 60x20  fm page",
			"fm", 0, "fm  10,5 13x5"},
		{"a text", "ed  10,5 60x20  ed arch.txt", "ed", 0,
			"ed  10,5 47x8  "},
		{"narrower than its tag", text("log  10,5 14x10  = one",
			"  one  seq 1", "  two  cat"), "log", 0,
			"log  10,5 24x2  = one"},
		{"one of two, its side", text("log  10,5 61x10  = one | two",
			"  one  seq 20", "  two  cat"), "log", 0,
			"log  10,5 34x21  = one | two"},
		{"another name", text("log  10,5 40x10  = one", "  one  cat",
			"  two  seq 9"), "two", 0, "log  10,5 40x10  = two"},
		{"one that has the room", "log  + 10,5 40x10  seq 99", "log",
			0, "log  + 10,5 40x10  "},
		{"two presses apart", "log  10,5 40x10  seq 99", "", slow,
			"log  10,5 40x10  "},
	} {
		stand(t, nil)
		h := opened(t, folder(t),
			text(strings.TrimSuffix(c.group, NL)))
		h.until(func() bool { return true })
		group, _, _ := strings.Cut(c.group, "  ")
		twice := func(from time.Duration) {
			on := h.v.frame(h.s.screen.Kids[0])
			at := image.Pt(on.Max.X-15*h.v.text.cell,
				on.Min.Y+cellH/2)
			if c.name != "" {
				at = h.named(group, c.name)
			}
			for i := range time.Duration(2) {
				for _, e := range click(left, at) {
					e.Mouse.Time = from + i*c.apart
					h.came(e)
					h.draw()
					h.s.follow() // the text is read anew
				}
				h.until(func() bool { return true })
			}
		}
		twice(0)
		if got, _, _ := strings.Cut(h.text(), NL); !strings.HasPrefix(
			got, c.want) {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
		// what fits already is drawn as it was
		p := h.s.programs[0]
		was := textOf(p.list())
		twice(time.Minute)
		if got := textOf(p.list()); got != was {
			t.Errorf("%s: %s, want %s", c.what, got, was)
		}
	}
}

// However often the pointer moves, a drag lays the desk once a picture.
func TestOnce(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("log  10,5 40x10  cat"))
	tag := image.Pt(30*h.v.text.cell, 5*cellH+cellH/2)
	h.came(mouse(0, tag), mouse(left, tag))
	h.draw()
	n, does := 0, h.v.hand.does
	h.v.hand.does = func(d *desk.Desk) (desk.Run, error) {
		n++
		return does(d)
	}
	for i := range 20 {
		h.came(mouse(left, tag.Add(image.Pt(i*9, 0))))
	}
	h.draw()
	if n != 1 {
		t.Errorf("20 moves in one picture: laid %d times", n)
	}
}
