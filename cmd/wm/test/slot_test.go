package main

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"sys/lib/tty"
	"sys/lib/win"
)

// fills is a step in which another program shows a window in a slot, or none
// does any more.
func (h *rig) fills(slot int, now bool) func() {
	return h.send(win.Event{Filled: &win.Filled{Slot: slot, Now: now}})
}

// Each terminal has a slot, and a view none. It is made as big as the tab, for
// what starts there may ask at once. It has the tab's place, and goes with the
// hand, to the pixel, for as long as the tab is in that. Over it lies its
// terminal, until another program fills it, and what is drawn after it: a
// group, where that is and where it is to be, and the desk's tag. Out of sight
// it has no place, and it ends with its line.
func TestSlot(t *testing.T) {
	stand(t, nil)
	desk := func(video string) string {
		return text("= _ | _", "fm", video+"  cat",
			"note  90,5 40x10  cat")
	}
	h := opened(t, t.TempDir(), desk("video"))
	slot := h.on("video").slot
	is := func() string {
		s, named := h.w.slots[slot]
		if !named {
			return "ended"
		}
		return fmt.Sprint(s)
	}
	at := func(r image.Rectangle, over ...image.Rectangle) string {
		return fmt.Sprint(win.Slot{At: r, Over: over})
	}
	tab, note := image.Rect(756, 40, 1476, 760),
		image.Rect(801, 95, 1179, 305)
	bottom := image.Rect(0, 780, 1500, 800)
	by := image.Pt(40, 31)
	lit := note.Add(image.Pt(36, 40)) // that, in letters
	drags := func(name string) func() {
		from := h.named(name, name)
		return h.send(mouse(left, from), mouse(left, from.Add(by)))
	}
	back := func(name string) func() {
		return h.send(mouse(0, h.named(name, name)))
	}
	made := func() string { return fmt.Sprint(h.w.made[slot-1]) }
	all := func() string { return fmt.Sprint(len(h.w.slots)) }
	h.walk([]step{
		{"one for video, and one for note", nil, all, "2"},
		{"as it is made", nil, made, fmt.Sprint(tab.Size())},
		{"the desk", nil, is, at(tab, tab, note)},
		{"filled", h.fills(slot, true), is, at(tab, note)},
		{"note dragged", drags("note"), is,
			at(tab, lit, note.Add(by))},
		{"and back", back("note"), is, at(tab, note)},
		{"video dragged", drags("video"), is, at(tab.Add(by), bottom)},
		{"and called film", h.writes(desk("film")), is,
			at(tab, note)},
		{"and back", back("video"), is, at(tab, note)},
		{"filled no more", h.fills(slot, false), is,
			at(tab, tab, note)},
		{"away", h.asks("away", "film"), is, at(image.Rectangle{})},
		{"closed", h.asks("close", "film"), is, "ended"},
	})
}

// A tab that another program fills is as one that says something: a name that
// was clicked shows then. A click there that the program does not take does
// nothing to the terminal behind, but gives the tab the eye. One that comes
// under the pointer does not have it, as no tab does. Where the pointer goes
// on it is not heard, so an eye that leaves takes that along.
func TestFilled(t *testing.T) {
	stand(t, nil)
	desk := func(columns, tab string) string {
		return text("= "+columns, "log  cat", "work  = "+tab,
			"  one  echo word; cat", "  video  cat", "  page  cat")
	}
	h := opened(t, t.TempDir(), desk("_ | _", "one"))
	word := h.middle(h.on("one"), 1, 0)
	twice := slices.Concat([]win.Event{mouse(0, word)}, click(left, word),
		click(left, word))
	video := h.clickAt(left, "work", "video")
	page := h.clickAt(left, "work", "page")
	// the slot of the one that began before the last is filled
	before := func() { h.fills(len(h.w.made)-1, true)() }
	rests := h.onto(h.on("log"), 70, 8)
	is := func() string { // and what was copied, and where the pointer put
		return strings.Join(slices.Concat([]string{h.seen()},
			h.w.copied[tty.Primary], h.w.asked), ", ")
	}
	ended := func() string { return fmt.Sprint(h.on("video").gone) }
	h.walk([]step{
		{"one filled", h.fills(h.on("one").slot, true), is,
			">log one"},
		{"two clicks on a word of it", h.send(twice...), is,
			"log >one"},
		{"fr go video", h.asks("go", "video"), is, "log >video"},
		{"it ends", h.send(press("C-d")), ended, "true"},
		{"clicked again, and page, which say nothing",
			func() { video(); page() }, ended, "true"},
		{"video is filled", before, ended, "false"},
		{"the pointer on log", rests, is, ">log video"},
		{"video wider, and so under it", h.writes(desk("_ | _*3",
			"video")), is, ">log video"},
		{"a move there", rests, is, ">log video"},
		{"a press", func() {
			h.send(mouse(left, h.middle(h.on("video"), 9, 8)))()
		}, is, "log >video"},
		{"fr go page, in its place", h.asks("go", "page"), is,
			"log >page"},
		{"fr go video", h.asks("go", "video"), is, "log >video"},
		{"as it was", h.writes(desk("_ | _", "video")), is,
			"log >video"},
		{"fr go log", h.asks("go", "log"), is,
			">log video, point (31,70)"},
		{"filled no more", func() {
			h.fills(h.on("video").slot, false)()
		}, is, ">log video, point (31,70)"},
		{"fr go video", h.asks("go", "video"), is,
			"log >video, point (31,70), point (769,70)"},
	})
}

// A tab that another program fills gives it your keys while it has the eye,
// and of those only ` is the window's, with the key after it, which may be one
// that needs no prefix elsewhere. The second of two is the program's, or where
// that takes no keys, and so it comes back, the terminal's. All keys are the
// window's while the bottom row asks. A press in the program gives it the eye,
// and is then its own. What X holds goes on after each, and for the prefix at
// once.
func TestGiven(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("= _ | _", "log  cat", "video  cat"))
	slot, now := h.on("video").slot, time.Duration(0)
	key := func(k win.Key) func() {
		return func() {
			now++
			k.Time = now
			h.send(win.Event{Key: &k})()
		}
	}
	tick := key(win.Key{Text: "`"})
	then := func(do func()) func() { // and a move at once, in log
		return func() {
			do()
			m := mouse(0, h.middle(h.on("log"), 4, 3))
			m.Mouse.Time = now + 1
			h.send(m)()
		}
	}
	pressed := func(name string) func() {
		return func() {
			m := mouse(left, h.middle(h.on(name), 3, 3))
			now++
			m.Mouse.Time = now
			h.send(m)()
		}
	}
	is := func() string { // the eye, the keys, and what was heard last
		said := append([]string{""}, h.w.heard...)
		return fmt.Sprintf("%s, %s, %s", h.seen(), h.w.keys,
			said[len(said)-1])
	}
	on, all := fmt.Sprint(slot), fmt.Sprint(slot, " all")
	h.walk([]step{
		{"filled, the eye on log", h.fills(slot, true), is,
			">log video, 0, 0"},
		{"the eye on it", h.asks("go", "video"), is,
			"log >video, " + on + ", 0"},
		{"`", tick, is, "log >video, " + all + ", 1"},
		{"and `", tick, is, "log >video, " + on + ", 2+"},
		{"which comes back", func() { now--; tick() }, is,
			"log >video, " + on + ", 2+"},
		{"and is typed", nil, h.on("video").read, "`"},
		{"`", tick, is, "log >video, " + all + ", 3"},
		{"and f11", key(win.Key{Name: "F11"}), is,
			"log >video, " + on + ", 4"},
		{"is full screen", nil, func() string {
			return h.w.asked[len(h.w.asked)-1]
		}, "full"},
		{"`", tick, is, "log >video, " + all + ", 5"},
		{"and , asks a line", key(win.Key{Text: ","}), is,
			"log >video, " + all + ", 6"},
		{"esc", key(win.Key{Name: tty.KEsc}), is,
			"log >video, " + on + ", 7"},
		{"`", tick, is, "log >video, " + all + ", 8"},
		{"and o", key(win.Key{Text: "o"}), is, ">log video, 0, 9"},
		{"a press in it", pressed("video"), is,
			"log >video, " + on + ", 10+"},
		{"and in log", pressed("log"), is, ">log video, 0, 11"},
		{"`, and the mouse moves", then(tick), is,
			">log video, 0 all, 12"},
		{"and o, and it moves", then(key(win.Key{Text: "o"})), is,
			"log >video, " + on + ", 13"},
	})
}
