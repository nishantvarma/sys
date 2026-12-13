package tabs_test

import (
	"reflect"
	"strings"
	"testing"

	"sys/lib/tabs"
)

// Each word, said in a slot of the frame, asks one thing of every host.
func TestTurn(t *testing.T) {
	frame := func(hidden bool) []tabs.Slot {
		return []tabs.Slot{
			{Name: "view", Tabs: []string{"source", "render",
				"diff"}, Last: -1},
			{Name: "fm", Tabs: []string{"fm"}, Last: -1},
			{Name: "shell", Tabs: []string{"shell", "3", "4"},
				Shown: 2, Last: 0, Hidden: hidden},
		}
	}
	show := func(slot string, tab int) tabs.Act {
		return tabs.Act{Do: tabs.Show, Slot: slot, Tab: tab}
	}
	log := []string{"git", "log", "-p"} // a command a tab runs
	for _, c := range []struct {
		hidden    bool
		at, words string
		want      tabs.Act
		err       string
	}{
		{false, "view", "next", show("view", 1), ""},
		{false, "view", "prev", show("view", 2), ""},
		{false, "shell", "next", show("shell", 0), ""},
		{false, "fm", "next", tabs.Act{}, ""},
		{false, "shell", "last", show("shell", 0), ""},
		{false, "view", "last", show("view", 1), ""},
		{false, "fm", "last", tabs.Act{}, ""},
		{false, "view", "3", show("view", 2), ""},
		{false, "shell", "2", show("shell", 1), ""},
		{false, "shell", "3", show("shell", 2), ""},
		{false, "view", "0", tabs.Act{}, "no tab 0 of view: it has 3"},
		{false, "view", "9", tabs.Act{}, "no tab 9 of view: it has 3"},
		{false, "view", "close",
			tabs.Act{Do: tabs.Close, Slot: "view"}, ""},
		{false, "fm", "close", tabs.Act{},
			"fm keeps its last tab: it is the slot"},
		{false, "view", "new", tabs.Act{Do: tabs.New}, ""},
		{false, "view", "new git log -p",
			tabs.Act{Do: tabs.New, Run: log}, ""},
		{false, "view", "split", tabs.Act{Do: tabs.Split}, ""},
		{false, "view", "split git log -p",
			tabs.Act{Do: tabs.Split, Run: log}, ""},
		{false, "view", "stack", tabs.Act{Do: tabs.Stack}, ""},
		{false, "view", "stack git log -p",
			tabs.Act{Do: tabs.Stack, Run: log}, ""},
		{false, "shell", "join 2",
			tabs.Act{Do: tabs.Join, Slot: "shell", Tab: 1}, ""},
		{false, "shell", "join render",
			tabs.Act{Do: tabs.Join, Slot: "view", Tab: 1}, ""},
		{false, "shell", "join 9", tabs.Act{},
			"no tab 9 of shell: it has 3"},
		{false, "shell", "join next", tabs.Act{}, "no tab next"},
		{false, "shell", "join", tabs.Act{}, "join: name the tab"},
		{false, "shell", "join 2 3", tabs.Act{}, "a word too many: 3"},
		{false, "view", "next 2", tabs.Act{}, "a word too many: 2"},
		{false, "shell", "break",
			tabs.Act{Do: tabs.Break, Slot: "shell"}, ""},
		{false, "fm", "break", tabs.Act{}, ""},
		{false, "shell", "render", show("view", 1), ""},
		{false, "", "fm", show("fm", 0), ""},
		{false, "view", "graph", tabs.Act{}, "no tab graph"},
		{false, "", "next", tabs.Act{},
			"not in a frame's slot: name the tab"},
		{false, "", "", tabs.Act{Do: tabs.List}, ""},
		{true, "shell", "next", show("shell", 2), ""},
		{true, "shell", "last", show("shell", 2), ""},
		{true, "shell", "close", show("shell", 2), ""},
		{true, "shell", "1", show("shell", 0), ""},
		{true, "shell", "break", show("shell", 2), ""},
		{true, "shell", "join 1",
			tabs.Act{Do: tabs.Join, Slot: "shell"}, ""},
	} {
		words := strings.Fields(c.words)
		got, err := tabs.Turn(frame(c.hidden), c.at, words)
		if len(got.Run) == 0 {
			got.Run = nil // nil or empty, either runs a shell
		}
		said := ""
		if err != nil {
			said = err.Error()
		}
		if !reflect.DeepEqual(got, c.want) || said != c.err {
			t.Errorf("%q in %s, hidden %v: %+v %q, want %+v %q",
				c.words, c.at, c.hidden, got, said, c.want,
				c.err)
		}
	}
}
