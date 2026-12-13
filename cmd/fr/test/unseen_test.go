package test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestUnseen: fr says which tabs are out of sight as they turn, each by the
// process it started with, and a slot's program is told the window by which
// that is kept.
func TestUnseen(t *testing.T) {
	h := hosted(t)
	h.open()
	// unseen is the tabs said, by name, and the window each was told
	unseen := func() string {
		said, _ := os.ReadFile(filepath.Join(h.home,
			".local/state/sys/unseen", h.window))
		var tabs []string
		for _, pid := range strings.Fields(string(said)) {
			tab := h.tm("list-panes", "-a", "-f",
				"#{==:#{pane_pid},"+pid+"}", "-F", "#{@tab}")
			env, _ := os.ReadFile("/proc/" + pid + "/environ")
			if strings.Contains(string(env),
				"FR_WINDOW="+h.window) {
				tab += " told"
			}
			tabs = append(tabs, tab)
		}
		slices.Sort(tabs)
		return strings.Join(tabs, ", ")
	}
	verb := func(args ...string) func() {
		return func() {
			h.fr(h.shown("fm"), args...)
		}
	}
	walk(t, unseen, []step{
		{func() {}, "render told"},
		{verb("tab", "render"), "edit told"},
		{verb("panel", "hide"), "%2, edit told"},
		{verb("tab", "only", "render", "edit"), "%2"},
		{verb("panel", "show"), ""},
	})
}
