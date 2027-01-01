package view

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sys/lib/lang"
	"sys/lib/tree"
	"sys/lib/tty"
)

// TestBurst: a move moves the view's own cursor, so j j is two rows on; the
// program's tree is never written.
func TestBurst(t *testing.T) {
	n := list(0)
	if got := pressed(drawn(n, 20, 8), "jj"); got != "/sys/fm" {
		t.Errorf("j j: %q, want /sys/fm", got)
	}
	if !n.Kids[0].Cur || n.Kids[2].Cur {
		t.Error("a move wrote the cursor into the program's tree")
	}
}

// TestVi: j k l are the arrows, and h is a letter: j and k move the view's
// cursor and hand the program where it landed, and rows have no left or right,
// so the program hears l as →; any other key is the program's, t too.
func TestVi(t *testing.T) {
	v := drawn(list(0), 40, 12)
	for _, c := range []struct{ key, heard string }{
		{"j", "/sys/ed"},
		{"k", "/sys/design"},
		{"h", "h"},
		{"l", tty.KRight},
		{"2", "2"},
		{"t", "t"},
	} {
		if got := pressed(v, c.key); got != c.heard {
			t.Errorf("%s: heard %q, want %q", c.key, got, c.heard)
		}
	}
}

// TestRead: the keys every view reads alike, on the folder: g and G go to
// the first row and the last; / to the first row after the cursor's that
// holds what it is given, as typed, and the foot says it; n on to the
// next, round, and N back. A search that finds nothing stays.
func TestRead(t *testing.T) {
	v := drawn(list(1), 40, 12)
	for _, c := range []struct {
		key   tty.Key
		heard string // the row the program hears, "" for none
		foot  string
	}{
		{tty.Key{Name: "G"}, "/sys/README", "6/6"},
		{tty.Key{Name: "g"}, "/sys/design", "1/6"},
		{tty.Key{Name: "/", Text: "e"}, "/sys/ed", "/e  2/6"},
		{tty.Key{Name: "n"}, "/sys/view", "/e  5/6"},
		{tty.Key{Name: "n"}, "/sys/design", "/e  1/6"},
		{tty.Key{Name: "N"}, "/sys/view", "/e  5/6"},
		{tty.Key{Name: "/", Text: "E"}, "/sys/README", "/E  6/6"},
		{tty.Key{Name: "/", Text: "lens"}, "", "/lens  6/6"},
	} {
		ev, said := v.Handle(c.key)
		lines := shown(v)
		foot := strings.TrimLeft(lines[len(lines)-1], " hi")
		if ev.Node != c.heard || said != (c.heard != "") ||
			foot != c.foot {
			t.Errorf("%s %s: heard %q %v, foot %q; want %q, %q",
				c.key.Name, c.key.Text, ev.Node, said, foot,
				c.heard, c.foot)
		}
	}
}

// TestFold: ← and → show one part less and more, a leaf too, H and L all of
// them, from the start, every part whole. ← goes out of a leaf at once, and
// leaves the part it goes to as it is. ← on a top part that shows no less, and
// → on a leaf that shows all it has, are the program's.
func TestFold(t *testing.T) {
	const end = " 19 ▾20 21 23 25 26 27" // the rows no case changes
	for _, c := range []struct {
		at    int // the cursor's line
		keys  string
		heard string // of the last key
		rows  string
	}{
		{10, "", "", "1 3 ▾5 6 7 ▾8 9 ▌10 ▾11 12 14" + end},
		{3, "", "", "1 ▌3 ▾5 6 7 ▾8 9 10 ▾11 12 14" + end},
		{5, "←", "", "1 3 ▌▾5 7 ▾8 9 10 ▾11 12 14" + end},
		{5, "←→", "", "1 3 ▌▾5 6 7 ▾8 9 10 ▾11 12 14" + end},
		{5, "→", "6", "1 3 ▾5 ▌6 7 ▾8 9 10 ▾11 12 14" + end},
		{5, "←←", "", "1 3 ▌▸5 ▾8 9 10 ▾11 12 14" + end},
		{5, "←←←", tty.KLeft, "1 3 ▌▸5 ▾8 9 10 ▾11 12 14" + end},
		{7, "←", "5", "1 3 ▌▾5 6 7 ▾8 9 10 ▾11 12 14" + end},
		{7, "←←", "", "1 3 ▌▾5 7 ▾8 9 10 ▾11 12 14" + end},
		{7, "→", tty.KRight, "1 3 ▾5 6 ▌7 ▾8 9 10 ▾11 12 14" + end},
		{21, "←←←", tty.KLeft, "1 3 ▾5 6 7 ▾8 9 10 ▾11 12 14 19" +
			" ▌▸20 23 25 26 27"},
		{11, "←", "", "1 3 ▾5 6 7 ▾8 9 10 ▌▸11 14" + end},
		{11, "→", "12", "1 3 ▾5 6 7 ▾8 9 10 ▾11 ▌12 14" + end},
		{7, "H", "5", "1 ▌▸5 ▸8 ▸11 14 19 ▸20 23"},
		{7, "HL", "", "1 3 ▌▾5 6 7 ▾8 9 10 ▾11 12 14" + end},
		{12, "H", "11", "1 ▸5 ▸8 ▌▸11 14 19 ▸20 23"},
		{3, "←", tty.KLeft, "1 ▌3 ▾5 6 7 ▾8 9 10 ▾11 12 14" + end},
		{12, "←", "11", "1 3 ▾5 6 7 ▾8 9 10 ▌▾11 12 14" + end},
		{0, "", "", "▌1 3 ▾5 6 7 ▾8 9 10 ▾11 12 14" + end},
		{26, "", "", "1 3 ▾5 6 7 ▾8 9 10 ▾11 12 14 19 ▾20 21" +
			" ▌23 ▌25 ▌26 ▌27"},
	} {
		v := drawn(read(t, note, c.at), 36, 50)
		heard := pressed(v, c.keys)
		if got := rows(v); heard != c.heard || got != c.rows {
			t.Errorf("%d %q: heard %q, rows %q; want %q, %q", c.at,
				c.keys, heard, got, c.heard, c.rows)
		}
	}
}

// TestSameAddress: a func and its comment are one place, so down goes past the
// comment and up comes back to the func, and right goes in to what the func
// holds beside it, or is the program's.
func TestSameAddress(t *testing.T) {
	code, _ := lang.Go(strings.NewReader(text("package term", "",
		"// Term is a view.", "type Term struct{}", "",
		"func New() {}", "", "// Draw shows it.",
		"func (t *Term) Draw() {}")), "/n")
	for _, c := range []struct{ keys, heard string }{
		{"↓", "3"},
		{"↓↓", "8"},
		{"↓↓↓", "6"},
		{"↓↓↓↑↑", "3"},
		{"↓→", "8"},
		{"↓→→", tty.KRight},
	} {
		v := drawn(&tree.Node{ID: "/n", Kind: "outline", Kids: code},
			60, 40)
		if got := pressed(v, c.keys); got != c.heard {
			t.Errorf("%s: heard %q, want %q", c.keys, got, c.heard)
		}
		// a func with no comment is a part too
		if head := shown(v)[0]; c.heard == "6" &&
			head != " /n : func New()" {
			t.Errorf("%s: head %q", c.keys, head)
		}
	}
}

// TestFoldBehind: a fold made while the program is behind stays through its
// late draw, the cursor on the part folded.
func TestFoldBehind(t *testing.T) {
	v := drawn(read(t, note, 9), 60, 23)
	pressed(v, "↓←←") // to line 10, then up to line 8, folded
	v.Draw(read(t, note, 10), "hi", nil)
	if got := rows(v); got != "3 ▾5 6 7 ▌▸8 ▾11 12 14" {
		t.Errorf("got %q", got)
	}
}

// TestHeading: } goes to the next part that folds among the rows shown, and {
// to the one before, from a part's row to its own head; past the first or the
// last the cursor stays, and the program hears nothing.
func TestHeading(t *testing.T) {
	for _, c := range []struct {
		at          int
		keys, heard string // heard: the last key's row
	}{
		{3, "}", "5"},
		{3, "}}", "8"},
		{7, "{", "5"},
		{12, "{", "11"},
		{5, "{", ""},
		{20, "}", ""},
		{7, "H}", "8"},
	} {
		v := drawn(read(t, note, c.at), 60, 40)
		if got := pressed(v, c.keys); got != c.heard {
			t.Errorf("%d %q: heard %q, want %q", c.at, c.keys, got,
				c.heard)
		}
	}
}

// TestAskKey: the key that answers a prompt is the program's, though it be the
// view's own, and the next one is the view's again.
func TestAskKey(t *testing.T) {
	v := drawn(list(0), 40, 12)
	for _, c := range []struct {
		asked      bool
		key, heard string
	}{
		{true, "y", "y"},
		{true, "G", "G"},
		{false, "G", "/sys/README"},
	} {
		if c.asked {
			v.AskKey("delete design?")
		}
		if got := pressed(v, c.key); got != c.heard {
			t.Errorf("%s, asked %v: heard %q, want %q", c.key,
				c.asked, got, c.heard)
		}
	}
}

// TestMouse: a left press names what it falls on, and says c of a part of the
// head's path; a second soon after on its cell is enter, as a right press is,
// and a third a first; a word beside the path is its key, once for the two; a
// middle press hands it to the shell; the wheel moves; a press on nothing says
// nothing; a drag is told as it comes on another row, and is none on the head,
// nor from there; a press after it is a first.
func TestMouse(t *testing.T) {
	t.Setenv("PATH", "") // no click to send anything with
	sys := list(0)
	sys.Tags = []string{"- view:3"}
	v := drawn(sys, 40, 12)
	for _, c := range []struct {
		button    int
		on, heard string
	}{
		{tty.MLeft, "ed/", "/sys/ed"},
		{tty.MLeft, "ed/", tty.KEnter + "/sys/ed"},
		{tty.MRight, "design/", tty.KEnter + "/sys/design"},
		{tty.MRight, "sys", tty.KEnter + "/sys"},
		{tty.MLeft, "design ", "c/sys/design"}, // the last part
		{tty.MLeft, "sys", "c/sys"},
		{tty.MLeft, "sys", tty.KEnter + "/sys"},
		{tty.MLeft, "sys", "c/sys"},
		{tty.MLeft, "sys", tty.KEnter + "/sys"},
		{tty.MLeft, "- view:3", "-"},
		{tty.MLeft, "- view:3", ""},
		{tty.MRight, "- view:3", "-"},
		{tty.MMiddle, "- view:3", ""},
		{tty.MMiddle, "ed/", ""},
		{tty.MWheelDown, "", "/sys/ed"},
		{tty.MLeft, "", ""}, // a blank row
		{tty.MLeft, "ed/", "/sys/ed"},
		{tty.MDrag, "ed/", ""},
		{tty.MDrag, "design/", tty.KDrag + "/sys/design"},
		{tty.MDrag, "design/", ""},
		{tty.MDrag, "sys", ""},
		{tty.MDrag, "ed/", tty.KDrag + "/sys/ed"},
		{tty.MLeft, "ed/", "/sys/ed"},
		{tty.MLeft, "sys", "c/sys"},
		{tty.MDrag, "ed/", ""},
	} {
		x, y := place(t, v, c.on)
		if got := clicked(v, c.button, x, y); got != c.heard {
			t.Errorf("%d on %q: heard %q, want %q", c.button,
				c.on, got, c.heard)
		}
	}
}

// TestMiddle: a middle press puts the word under it at the prompt, the whole
// path where it names a file beside the text, or the row where there is none.
func TestMiddle(t *testing.T) {
	dir := t.TempDir()
	said := filepath.Join(dir, "said")
	os.WriteFile(filepath.Join(dir, "click"), []byte(text("#!/bin/sh",
		`echo "$*" >`+said+".new; mv "+said+".new "+said)), 0o755)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	parts, _ := lang.Parts(strings.NewReader(text("view", "",
		"As click:4 has it, or ls.")), dir+"/note")
	v := drawn(&tree.Node{ID: dir + "/note", Kind: "outline",
		Kids: parts}, 60, 12)
	for _, c := range []struct{ on, want string }{
		{"click:4", dir + "/click:4"},
		{"has it", "has"},
		{" has it", dir + "/note:3"},
	} {
		os.Remove(said)
		x, y := place(t, v, c.on)
		clicked(v, tty.MMiddle, x, y)
		got := ""
		for range 100 {
			if b, err := os.ReadFile(said); err == nil {
				got = strings.TrimSpace(string(b))
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if got != "-a "+c.want {
			t.Errorf("%q: click %q, want -a %s", c.on, got, c.want)
		}
	}
}

// TestDouble: the second press opens what the first named, … the folder above
// the first shown, though a draw between them puts another part under it, or a
// part where a word beside the path was.
func TestDouble(t *testing.T) {
	view := &tree.Node{ID: "/sys/design/view", Tags: []string{"- ed:3"}}
	for _, c := range []struct{ on, under, second string }{
		{"…", "/sys", tty.KEnter + "/sys"},
		{"design", "/sys", tty.KEnter + "/sys/design"},
		{"- ed:3", "/sys/design", ""},
	} {
		v := drawn(view, 30, 12)
		x, y := place(t, v, c.on)
		clicked(v, tty.MLeft, x, y)
		v.Draw(list(0), "hi", nil)
		v.Lines() // as its host draws it
		under := v.At(x, y)
		second := clicked(v, tty.MLeft, x, y)
		if under != c.under || second != c.second {
			t.Errorf("%s: on %q heard %q, want %q, %q", c.on,
				under, second, c.under, c.second)
		}
	}
}
