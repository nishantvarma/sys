package tabs_test

import (
	"reflect"
	"strings"
	"testing"

	"sys/lib/tabs"
)

// ask is words said in a slot, and what they ask of every host, or why they
// ask nothing. A word that numbers a tab counts from 1, as a tab line does,
// and Act.Tab from 0.
type ask struct {
	at, words string
	want      tabs.Act
	why       string
}

// turn asks each of a frame whose shell, with 4 in its place and shell before
// it, is hidden or not.
func turn(t *testing.T, hidden bool, asks []ask) {
	t.Helper()
	frame := []tabs.Slot{
		{Name: "view", Tabs: []string{"edit", "render", "diff"},
			Last: -1},
		{Name: "fm", Tabs: []string{"fm"}, Last: -1},
		{Name: "shell", Tabs: []string{"shell", "3", "4"}, Shown: 2,
			Last: 0, Hidden: hidden},
	}
	for _, c := range asks {
		got, err := tabs.Turn(frame, c.at, strings.Fields(c.words))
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

// on is an act on a slot's tab.
func on(do tabs.Do, slot string, tab int) tabs.Act {
	return tabs.Act{Do: do, Slot: slot, Tab: tab}
}

// Each word asks one thing of every host.
func TestTurn(t *testing.T) {
	log := []string{"git", "log", "-p"} // a command a tab runs
	turn(t, false, []ask{
		{"", "", tabs.Act{Do: tabs.List}, ""},
		{"view", "next", on(tabs.Show, "view", 1), ""},
		{"view", "prev", on(tabs.Show, "view", 2), ""},
		{"shell", "next", on(tabs.Show, "shell", 0), ""},
		{"fm", "next", tabs.Act{}, ""},
		{"shell", "last", on(tabs.Show, "shell", 0), ""},
		{"view", "last", on(tabs.Show, "view", 1), ""},
		{"fm", "last", tabs.Act{}, ""},
		{"view", "3", on(tabs.Show, "view", 2), ""},
		{"shell", "2", on(tabs.Show, "shell", 1), ""},
		{"shell", "3", on(tabs.Show, "shell", 2), ""},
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
		{"shell", "join 2", on(tabs.Join, "shell", 1), ""},
		{"shell", "join render", on(tabs.Join, "view", 1), ""},
		{"shell", "break", on(tabs.Break, "shell", 2), ""},
		{"shell", "break render", on(tabs.Break, "view", 1), ""},
		{"fm", "break", tabs.Act{}, ""},
		{"shell", "show render", on(tabs.Bring, "view", 1), ""},
		{"shell", "render", on(tabs.Show, "view", 1), ""},
		{"", "fm", on(tabs.Show, "fm", 0), ""},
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
		{"shell", "join 9", tabs.Act{}, "no tab 9 of shell: it has 3"},
		{"view", "break 4", tabs.Act{}, "no tab 4 of view: it has 3"},
		{"view", "graph", tabs.Act{}, "no tab graph"},
		{"shell", "close next", tabs.Act{}, "no tab next"},
		{"shell", "join next", tabs.Act{}, "no tab next"},
		{"shell", "join", tabs.Act{}, "join: name the tab"},
		{"shell", "show", tabs.Act{}, "show: name the tab"},
		{"", "next", tabs.Act{},
			"not in a frame's slot: name the tab"},
		{"shell", "join 2 3", tabs.Act{}, "a word too many: 3"},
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
		{"shell", "next", on(tabs.Show, "shell", 2), ""},
		{"shell", "last", on(tabs.Show, "shell", 2), ""},
		{"shell", "close", on(tabs.Show, "shell", 2), ""},
		{"shell", "break", on(tabs.Show, "shell", 2), ""},
		{"shell", "1", on(tabs.Show, "shell", 0), ""},
		{"shell", "close 1", on(tabs.Close, "shell", 0), ""},
		{"shell", "join 1", on(tabs.Join, "shell", 0), ""},
	})
}
