package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestUnseen: fr says which names are out of sight as they turn, the one that
// went last before the others, and one that is new after them. Each is there
// by the process it started with, but no pane that you split off, and a
// program is told the window by which that is kept.
func TestUnseen(t *testing.T) {
	h := hosted(t)
	h.open(work)
	// unseen is the names said, and the window that each was told
	unseen := func() string {
		said, _ := os.ReadFile(filepath.Join(h.home,
			".local/state/sys/unseen", h.window))
		var names []string
		for _, pid := range strings.Fields(string(said)) {
			name := h.tm("list-panes", "-a", "-f",
				"#{==:#{pane_pid},"+pid+"}", "-F", "#{@name}")
			env, _ := os.ReadFile("/proc/" + pid + "/environ")
			if strings.Contains(string(env),
				"FR_WINDOW="+h.window) {
				name += " told"
			}
			names = append(names, name)
		}
		return strings.Join(names, ", ")
	}
	say := func(words ...string) func() {
		return func() { h.from("fm", words...) }
	}
	walk(t, unseen, []step{
		{func() {}, ""},
		{say("go", "read"), "view/edit told"},
		{say("away", "shell"), "shell/1 told, view/edit told"},
		{say("show", "edit"), "view/read told, shell/1 told"},
		{say("away", "shell"), "view/read told"},
		{say("add"), "view/read told, shell/2 told"},
		{func() {
			h.tm("split-window", "-d", "-t", h.pane("fm"), "cat")
			say("away", "shell")()
		}, "shell/1 told, view/read told, shell/2 told"},
		{say("close", "shell/2"), "shell/1 told, view/read told"},
	})
}
