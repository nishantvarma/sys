package tabs

import (
	"reflect"
	"strings"
	"testing"
)

// Each word, said in a slot of the frame, asks one thing of every host.
func TestTurn(t *testing.T) {
	frame := func(hidden bool) []Slot {
		return []Slot{
			{Name: "view", Tabs: []string{"source", "outline",
				"render", "diff"}},
			{Name: "fm", Tabs: []string{"fm"}},
			{Name: "shell", Tabs: []string{"shell", "3", "4"},
				Shown: 2, Hidden: hidden},
		}
	}
	show := func(slot string, tab int) Act {
		return Act{Do: Show, Slot: slot, Tab: tab}
	}
	for _, c := range []struct {
		hidden    bool
		at, words string
		want      Act
		err       string
	}{
		{false, "view", "next", show("view", 1), ""},
		{false, "view", "prev", show("view", 3), ""},
		{false, "shell", "next", show("shell", 0), ""},
		{false, "fm", "next", Act{}, ""},
		{false, "view", "3", show("view", 2), ""},
		{false, "shell", "2", show("shell", 1), ""},
		{false, "shell", "3", show("shell", 2), ""},
		{false, "view", "0", Act{}, "no tab 0 of view: it has 4"},
		{false, "view", "9", Act{}, "no tab 9 of view: it has 4"},
		{false, "view", "close", Act{Do: Close, Slot: "view"}, ""},
		{false, "fm", "close", Act{},
			"fm keeps its last tab: it is the slot"},
		{false, "view", "new", Act{Do: New}, ""},
		{false, "view", "new git log -p",
			Act{Do: New, Run: []string{"git", "log", "-p"}}, ""},
		{false, "shell", "outline", show("view", 1), ""},
		{false, "", "fm", show("fm", 0), ""},
		{false, "view", "graph", Act{}, "no tab graph"},
		{false, "", "next", Act{},
			"not in a frame's slot: name the tab"},
		{false, "view", "", Act{}, "no word"},
		{true, "shell", "next", show("shell", 2), ""},
		{true, "shell", "close", show("shell", 2), ""},
		{true, "shell", "1", show("shell", 0), ""},
	} {
		words := strings.Fields(c.words)
		got, err := Turn(frame(c.hidden), c.at, words)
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
