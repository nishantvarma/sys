package main

import (
	"image"
	"os/exec"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
)

// The panel's terminals take keys and show the shell; the bar turns them.
func TestTerminal(t *testing.T) {
	dir := folder(t)
	stand(t, nil)
	s, v := framed(t, dir)
	const high = 805 // five pixels past the last whole row
	r, until, _ := drive(v, image.Pt(1500, high))
	panel := func() *pane { return s.panes[s.panel] }
	shown := func() string { return screen(panel().term) }
	last := func() string {
		ls := strings.Split(shown(), "\n")
		return ls[len(ls)-1]
	}
	tabs := func() string { // the panel's, the one shown marked >
		var names []string
		for _, p := range s.tabs[s.panel] {
			if p == panel() {
				names = append(names, ">"+p.tab)
			} else {
				names = append(names, p.tab)
			}
		}
		return strings.Join(names, " ") + ": " + last()
	}
	seen := func() string { return panes(v) }
	lit := func() string { return bar(v, s.panel) }
	lens := func() string { return bar(v, "view") }
	on := func(word string) func() { // a click on it, on the panel's bar
		return func() {
			r.Queue(click(pointer.ButtonPrimary,
				chip(v, s.panel, word))...)
		}
	}
	hand := func() {
		c := exec.Command("studio", "hand", "ls", "page")
		c.Env = s.env
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("studio hand: %v: %s", err, out)
		}
	}
	if !until(func() bool { return shown() == "$" }) {
		t.Fatalf("the panel shows %q, want its prompt", shown())
	}
	inside := at(corner(v, panel()), v.text.cell, 4, 4)
	bottom := send(r, click(pointer.ButtonPrimary, f32.Pt(100, high-2))...)
	listed := "$ ls\narch.txt  messages  page\n$"
	for _, c := range []struct {
		what string
		do   func()
		got  func() string
		want string
	}{
		{"the pointer on the panel", send(r, move(inside)), seen,
			"fm 56x24+0+0 view 92x23+57+1 >shell 150x15+0+25"},
		{"ls", entered(r, "ls"), shown, listed},
		{"studio hand ls page", hand, shown, listed + "  ls page"},
		{"return", send(r, press(key.NameReturn, 0)), shown,
			listed + "  ls page\n$"},
		{"its bar", nil, lit, ">1  +"},
		{"a click on the last row, part of one", bottom, tabs,
			">shell: $"},
		{"+", on("new"), tabs, "shell >2: $"},
		{"its bar", nil, lit, "1 >2  +  ×"},
		{"l new", entered(r, "l new"), tabs, "shell 2 >3: $"},
		{"l outline", entered(r, "l outline"), lens,
			"source >outline  render  diff"},
		{"2", on("2"), tabs, "shell >2 3: $"},
		{"×", on("close"), tabs, "shell >3: $"},
		{"+", on("new"), tabs, "shell 3 >4: $"},
		{"2", on("2"), tabs, "shell >3 4: $"},
		{"sleep 30 & exit", entered(r, "sleep 30 & exit"), tabs,
			"shell >4: $"},
		{"×", on("close"), tabs, ">shell: $"},
		{"yes", entered(r, "yes"), last, "y"},
		{"ctrl-c", send(r, press("C", key.ModCtrl)), last, "$"},
	} {
		if c.do != nil {
			c.do()
		}
		if !until(func() bool { return c.got() == c.want }) {
			t.Fatalf("%s: %q, want %q", c.what, c.got(), c.want)
		}
	}
}
