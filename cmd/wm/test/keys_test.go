package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/desk"
	"sys/lib/tty"
	"sys/lib/win"
)

// A key goes to a program by the name a terminal gives it: with ctrl and
// shift on a key that moves or on delete, with ctrl on backspace, and with
// neither on any other key.
func TestKeyName(t *testing.T) {
	shift, ctrl := win.Held{Shift: true}, win.Held{Ctrl: true}
	for _, c := range []struct {
		k    win.Key
		want string
	}{
		{win.Key{Name: tty.KLeft, Held: shift}, "S-LEFT"},
		{win.Key{Name: tty.KHome, Held: win.Held{Shift: true,
			Ctrl: true}}, "C-S-HOME"},
		{win.Key{Name: tty.KDel}, "DELETE"},
		{win.Key{Name: tty.KBack, Held: ctrl}, "C-BACKSPACE"},
		{win.Key{Name: tty.KEnter, Held: shift}, "ENTER"},
		{win.Key{Text: "x", Held: ctrl}, "C-x"},
	} {
		if got := keyName(c.k); got != c.want {
			t.Errorf("%+v: %q, want %q", c.k, got, c.want)
		}
	}
}

// The guide has each key of the window's, those of the prefix in one table,
// and no other; and it shows the desk that a window begins as, as the note on
// the desk does.
func TestGuide(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(desk.Tree, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	guide, quote := read("doc/usage.md"), "```"+NL
	for _, name := range []string{"doc/usage.md", "lib/desk/README.md"} {
		if !strings.Contains(read(name),
			NL+quote+read("cmd/fr/desk")+quote) {
			t.Errorf("%s: no desk as cmd/fr/desk is", name)
		}
	}
	_, table, _ := strings.Cut(guide, "key         in the window")
	table, _, _ = strings.Cut(table, quote)
	table = strings.Replace(table, "` arrow   ",
		"` down  ` left  ` right  ` up   ", 1)
	var told []string
	for _, l := range strings.Split(table, NL)[1:] {
		keys, does, _ := strings.Cut(l, "   ")
		if keys != "" && // and it is more than tmux's
			!strings.HasPrefix(strings.TrimSpace(does), "- ") {
			told = append(told, strings.Split(keys, "  ")...)
		}
	}
	for _, b := range windowKeys() {
		at := slices.Index(told, b.key)
		switch {
		case at >= 0:
			told = slices.Delete(told, at, at+1)
		case b.key[0] == '`' || !strings.Contains(guide, b.key):
			t.Errorf("doc/usage.md: no %s", b.key)
		}
	}
	if len(told) > 0 {
		t.Errorf("doc/usage.md: no key of the window: %q", told)
	}
}

// fm, at the other end of the window's pipe, takes its keys from it:
// the view's, a move and a search, whose line the window asks, and fm's
// own, enter and w, which asks for one key, though it be the view's own.
func TestPiped(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), alone("fm ."))
	p := h.on("one")
	where := func() string { // fm's folder and its row, and a prompt
		s := head(&p.app, h.dir) + "/" + cursor(&p.app)
		if p.asking || p.one {
			drawn := shows(p)
			s += " asks" + drawn[len(drawn)-1]
		}
		return s
	}
	h.walk([]step{
		{"fm drawn", nil, where, "./page"},
		{"j", h.types("j"), where, "./arch.txt"},
		{"up", h.hit("UP"), where, "./page"},
		{"/", h.types("/"), where, "./page asks /"},
		{"mess, return", h.entered("mess"), where, "./messages"},
		{"/", h.types("/"), where, "./messages asks /"},
		{"esc", h.hit("ESC"), where, "./messages"},
		{"w", h.types("w"), where, "./messages asks wipe?"},
		{"/, which is no", h.types("/"), where, "./messages"},
		{"w", h.types("w"), where, "./messages asks wipe?"},
		{"a notch, a down, so no", h.send(click(down,
			h.middle(p, 9, 4))...), where, "./messages"},
		{"up, up", h.send(press("UP"),
			press("UP")), where, "./page"},
		{"return", h.hit("ENTER"), where, "page/.."},
	})
}

// The window's prompt edits its line by a plain editor's keys, as the
// terminal's does, and ctrl-c gives it up. The caret is a beam on the
// cell it stands before, shown here in brackets, and takes no cell of
// its own, so the text stays where it is as the caret moves.
func TestPrompt(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), alone("ed arch.txt"))
	p := h.on("one")
	asked := func() string {
		if !p.asking {
			return "no prompt"
		}
		return bracketed(p.asked())
	}
	h.walk([]step{
		{"ed drawn", nil, asked, "no prompt"},
		{"/", h.types("/"), asked, " /[ ]"},
		{"tree", h.types("tree"), asked, " /tree[ ]"},
		{"left", h.hit("LEFT"), asked, " /tre[e]"},
		{"home", h.hit("HOME"), asked, " /[t]ree"},
		{"ctrl and right", h.hit("C-RIGHT"), asked, " /tree[ ]"},
		{"ctrl and backspace", h.hit("C-BACKSPACE"), asked, " /[ ]"},
		{"ctrl-c", h.hit("C-c"), asked, "no prompt"},
	})
}

// bracketed is a strip as text, without the blanks at its end and the cell
// a beam stands before in brackets.
func bracketed(k *strip) string {
	s := ""
	for _, r := range k.runs {
		if c := []rune(r.text); r.cur == beam {
			r.text = "[" + string(c[:1]) + "]" + string(c[1:])
		}
		s += r.text
	}
	return strings.TrimRight(s, " ")
}
