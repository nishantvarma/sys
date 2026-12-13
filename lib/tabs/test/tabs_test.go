package tabs_test

import (
	"reflect"
	"strings"
	"testing"

	"sys/lib/tabs"
)

// ask is words said in a slot, and what they ask of every host, or why they
// ask nothing. A word that numbers a tab counts from 1, as a tab line does,
// and Act.Tabs from 0.
type ask struct {
	at, words string
	want      tabs.Act
	why       string
}

// frame is a frame whose shell, with 4 in its place and shell before it, is
// hidden or not, and 3 labelled. The eye is on edit.
func frame(hidden bool) []tabs.Slot {
	return []tabs.Slot{
		{Name: "view", Tabs: []tabs.Tab{
			{Name: "edit", Run: "ed", Sight: true, Eye: true},
			{Name: "render", Run: "ol"}, {Name: "diff"}},
			Last: -1},
		{Name: "fm", Tabs: []tabs.Tab{
			{Name: "fm", Run: "fm", Sight: true}}, Last: -1},
		{Name: "shell", Tabs: []tabs.Tab{{Name: "shell", Run: "sh"},
			{Name: "3", Label: "the log", Run: "git", Talks: true,
				Sight: !hidden},
			{Name: "4", Run: "sh", Sight: !hidden}}, Shown: 2,
			Panel: true, Hidden: hidden},
	}
}

// turn asks each of the frame.
func turn(t *testing.T, hidden bool, asks []ask) {
	t.Helper()
	for _, c := range asks {
		got, err := tabs.Turn(frame(hidden), c.at,
			strings.Fields(c.words))
		if len(got.Run) == 0 {
			got.Run = nil // nil or empty, either runs a shell
		}
		why := ""
		if err != nil {
			why = err.Error()
		}
		if !reflect.DeepEqual(got, c.want) || why != c.why {
			t.Errorf("%q in %q: %+v %q, want %+v %q", c.words,
				c.at, got, why, c.want, c.why)
		}
	}
}

// on is an act on a slot's tabs.
func on(do tabs.Do, slot string, at ...int) tabs.Act {
	return tabs.Act{Do: do, Slot: slot, Tabs: at}
}

// Each word asks one thing of every host.
func TestTurn(t *testing.T) {
	log := []string{"git", "log", "-p"} // a command a tab runs
	turn(t, false, []ask{
		{"", "", tabs.Act{Do: tabs.List}, ""},
		{"view", "next", on(tabs.Go, "view", 1), ""},
		{"view", "prev", on(tabs.Go, "view", 2), ""},
		{"shell", "next", on(tabs.Go, "shell", 0), ""},
		{"fm", "next", tabs.Act{}, ""},
		{"shell", "last", on(tabs.Go, "shell", 0), ""},
		{"view", "last", on(tabs.Go, "view", 1), ""},
		{"fm", "last", tabs.Act{}, ""},
		{"view", "3", on(tabs.Go, "view", 2), ""},
		{"shell", "2", on(tabs.Go, "shell", 1), ""},
		{"shell", "3", on(tabs.Go, "shell", 2), ""},
		{"view", "close", on(tabs.Close, "view", 0), ""},
		{"shell", "close", on(tabs.Close, "shell", 2), ""},
		{"shell", "close 2", on(tabs.Close, "shell", 1), ""},
		{"shell", "close render", on(tabs.Close, "view", 1), ""},
		{"view", "new", tabs.Act{Do: tabs.New}, ""},
		{"view", "new git log -p",
			tabs.Act{Do: tabs.New, Run: log}, ""},
		{"view", "start git log -p",
			tabs.Act{Do: tabs.Start, Run: log}, ""},
		{"view", "split", tabs.Act{Do: tabs.Split}, ""},
		{"view", "split git log -p",
			tabs.Act{Do: tabs.Split, Run: log}, ""},
		{"view", "stack", tabs.Act{Do: tabs.Stack}, ""},
		{"view", "stack git log -p",
			tabs.Act{Do: tabs.Stack, Run: log}, ""},
		{"shell", "only", on(tabs.Only, "shell", 2), ""},
		{"shell", "only render", on(tabs.Only, "view", 1), ""},
		{"shell", "only 3 1", on(tabs.Only, "shell", 2, 0), ""},
		{"shell", "only edit diff render",
			on(tabs.Only, "view", 0, 2, 1), ""},
		{"fm", "only", tabs.Act{}, ""},
		{"shell", "show render", on(tabs.Show, "view", 1), ""},
		{"shell", "render", on(tabs.Go, "view", 1), ""},
		{"", "fm", on(tabs.Go, "fm", 0), ""},
	})
}

// A word that names no tab, or leaves one unnamed, that says more than it
// takes, or that closes a slot's last tab, is refused, and says why.
func TestRefused(t *testing.T) {
	turn(t, false, []ask{
		{"view", "0", tabs.Act{}, "no tab 0 of view: it has 3"},
		{"view", "9", tabs.Act{}, "no tab 9 of view: it has 3"},
		{"shell", "close 9", tabs.Act{},
			"no tab 9 of shell: it has 3"},
		{"view", "only 4", tabs.Act{}, "no tab 4 of view: it has 3"},
		{"shell", "only 2 9", tabs.Act{},
			"no tab 9 of shell: it has 3"},
		{"shell", "only 2 render", tabs.Act{},
			"2 and render are in two slots"},
		{"view", "graph", tabs.Act{}, "no tab graph"},
		{"shell", "close next", tabs.Act{}, "no tab next"},
		{"shell", "only next", tabs.Act{}, "no tab next"},
		{"shell", "show", tabs.Act{}, "show: name the tab"},
		{"", "next", tabs.Act{},
			"not in a frame's slot: name the tab"},
		{"shell", "show 2 3", tabs.Act{}, "a word too many: 3"},
		{"view", "next 2", tabs.Act{}, "a word too many: 2"},
		{"fm", "close", tabs.Act{},
			"fm keeps its last tab: it is the slot"},
		{"shell", "close fm", tabs.Act{},
			"fm keeps its last tab: it is the slot"},
	})
}

// A hidden slot shows again the tab it hid, whatever turns it, but a word that
// names a tab does as it says.
func TestHidden(t *testing.T) {
	turn(t, true, []ask{
		{"shell", "next", on(tabs.Go, "shell", 2), ""},
		{"shell", "last", on(tabs.Go, "shell", 2), ""},
		{"shell", "close", on(tabs.Go, "shell", 2), ""},
		{"shell", "only", on(tabs.Go, "shell", 2), ""},
		{"shell", "1", on(tabs.Go, "shell", 0), ""},
		{"shell", "close 1", on(tabs.Close, "shell", 0), ""},
		{"shell", "only 1", on(tabs.Only, "shell", 0), ""},
	})
}

// The tabs are said a line each, by where each stands.
func TestListed(t *testing.T) {
	for _, c := range []struct {
		hidden bool
		want   string
	}{
		{false, `> view edit ed
- view render ol
- view diff -
* fm fm fm
< panel shell sh
+ panel 3 git talks # the log
* panel 4 sh`},
		{true, `> view edit ed
- view render ol
- view diff -
* fm fm fm
- panel shell sh
- panel 3 git talks # the log
_ panel 4 sh`},
	} {
		if got := tabs.Listed(frame(c.hidden)); got != c.want {
			t.Errorf("hidden %t: got\n%s\nwant\n%s", c.hidden, got,
				c.want)
		}
	}
}
