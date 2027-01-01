package test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
)

// TestEnd: the end of the first group ends the desk, and what is out of sight
// with it, but for unsaved work, or a terminal where a program runs, which
// stays in a window of its own.
func TestEnd(t *testing.T) {
	h := hosted(t)
	keys := func(name string, keys ...string) func() {
		return func() { h.keys(h.pane(name), keys...) }
	}
	desk := func() { h.open(work) }
	held := func() {
		unsaved(t, h.home, h.window, map[string]string{
			"/note": text("typed")})
	}
	// there is what runs in every other window, and how many files are
	// kept of the desk
	there := func() string {
		kept, _ := filepath.Glob(filepath.Join(h.home,
			".local/state/sys/*", h.window))
		// a desk's window is in two sessions
		all := strings.Split(h.tm("list-panes", "-a", "-f",
			"#{!=:#{window_id},"+h.window+"}", "-F",
			"#{pane_id} #{pane_current_command}"), NL)
		slices.Sort(all)
		run := []string{}
		for _, p := range slices.Compact(all) {
			_, name, _ := strings.Cut(p, " ")
			run = append(run, name)
		}
		slices.Sort(run)
		return h.held() + text(strings.Join(run, " "),
			fmt.Sprint(len(kept), " kept"))
	}
	edit := "* " + view("edit")
	walk(t, there, []step{
		{func() { // its last group goes
			h.open("log  cat\n")
			h.from("log", "close")
		}, text("sleep", "0 kept")},
		{desk, laid + text("sleep", "3 kept")},
		{func() { h.from("fm", "show", "read") }, text("> "+fmCard,
			"* "+view("read"), "* "+shell, "- view/edit",
			"sh sleep", "3 kept")},
		{keys("fm", "C-d"), text("sleep", "0 kept")},
		{desk, laid + text("sleep", "3 kept")},
		{keys("shell/1", "exit", "Enter"), text("> "+fmCard, edit,
			"sleep", "3 kept")},
		// the desk stays, and is there still as another opens
		{func() { held(); keys("fm", "C-d")() }, text("> "+fmCard+
			" ended", edit, "sleep", "4 kept")},
		{desk, laid + text("sh sh sleep", "3 kept")},
		{keys("shell/1", "sleep 100", "Enter"), text("> "+fmCard,
			edit, "* "+shell+" runs sleep", "sh sh sleep",
			"3 kept")},
		{keys("fm", "C-d"), text("sh sh sleep sleep", "0 kept")},
		// and so does one that is alone in sight
		{desk, laid + text("sh sh sleep sleep", "3 kept")},
		{func() {
			keys("shell/1", "sleep 100", "Enter")()
			h.from("fm", "away", "view")
			h.from("fm", "away")
		}, text("> "+shell+" runs sleep", "- fm", "- view/edit",
			"sh sh sh sh sleep sleep", "3 kept")},
		{keys("fm", "C-d"), text("sh sh sleep sleep sleep", "0 kept")},
	})
}

// TestHungUp: what a sentence runs ends as its line goes, and as the desk
// does, though it never reads its terminal.
func TestHungUp(t *testing.T) {
	needs(t, "rc")
	h := hosted(t)
	file := filepath.Join(h.home, "said")
	os.WriteFile(filepath.Join(h.bin, "waits"), []byte(text("#!/bin/sh",
		"trap 'echo $1 ends >>"+file+"; exit' HUP",
		"echo $1 runs >>"+file, "while :; do sleep .1; done")), 0o755)
	said := func() string {
		b, _ := os.ReadFile(file)
		return string(b)
	}
	walk(t, said, []step{
		{func() { h.open(text("= _ | _", "fm", "log  waits log")) },
			text("log runs")},
		{func() { h.from("fm", "close", "log") },
			text("log runs", "log ends")},
		{func() { h.from("fm", "add", "waits work") },
			text("log runs", "log ends", "work runs")},
		{func() { h.keys(h.pane("fm"), "C-d") }, text("log runs",
			"log ends", "work runs", "work ends")},
	})
}
