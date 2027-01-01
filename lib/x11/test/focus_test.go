package x11_test

import (
	"fmt"
	"image"
	"os/exec"
	"strings"
	"testing"
	"time"

	"sys/lib/win"
)

// X's focus is where Keys says: in the window in a slot, if that takes keys,
// or else on ours. It is taken back from a program that grabs it, and goes
// along as the window there comes or goes, or says late that it has keys. Of
// a key for that window ` is heard first, and every one where all is set, and
// a press is too. What comes after waits for Heard, which passes one on or
// not, and then nothing is held; nor is it where no answer comes, for X goes
// on by itself, as all had not been set, and gives a press to its program.
func TestFocus(t *testing.T) {
	red, blue, green := newClient(t), newClient(t), newClient(t)
	green.silent = true
	xdo("mousemove 319 199")()
	at := image.Rect(0, 0, 100, 50)
	one, two := w.Slot(at.Max), w.Slot(at.Max)
	w.Draw(shows(), map[int]win.Slot{one: {At: at},
		two: {At: at.Add(image.Pt(100, 0))}})
	names := map[string]string{fmt.Sprint(red.w): "red",
		fmt.Sprint(blue.w): "blue", fmt.Sprint(green.w): "green"}
	focus := func() string {
		out, _ := exec.Command("xdotool", "getwindowfocus", "-f").
			Output()
		if is := names[strings.TrimSpace(string(out))]; is != "" {
			return is
		}
		return "ours"
	}
	keys := func(slot int, all bool) func() {
		return func() { w.Keys(slot, all) }
	}
	hears := func(pass bool) func() {
		return func() { w.Heard(last, pass) }
	}
	for heard("") != "" {
	}
	for _, c := range []struct {
		name             string
		do               func()
		said, focus, got string // got is what came to red
	}{
		{"red made", red.makes(one, 0), "filled", "ours", ""},
		{"blue made", blue.makes(two, 0), "filled", "ours", ""},
		{"a", xdo("key a"), "a", "ours", ""},
		{"red's slot has the keys", keys(one, false), "", "red", ""},
		{"a", xdo("key a"), "", "red", "key 38"},
		{"blue grabs the focus", xdo("windowfocus %d", blue.w), "",
			"red", ""},
		{"the slot is given it", xdo("windowfocus %d", one), "", "red",
			""},
		{"`, and a", xdo("key --delay 0 grave a"), "`", "red", ""},
		{"` is not passed", hears(false), "", "red", "key 38"},
		{"` again, and a", xdo("key --delay 0 grave a"), "`", "red",
			""},
		{"` is passed", hears(true), "", "red", "key 49 key 38"},
		{"caps, and `", xdo("key Caps_Lock grave"), "`", "red",
			"key 66"},
		{"caps off", func() { hears(false)(); xdo("key Caps_Lock")() },
			"", "red", "key 66"},
		{"all", keys(one, true), "", "red", ""},
		{"é of two, and shift, which hold nothing",
			xdo("key dead_acute e"), "é", "red", ""},
		{"a", func() { hears(false)(); xdo("key shift+a")() }, "S-A",
			"red", ""},
		{"not all", func() { keys(one, false)(); hears(false)() }, "",
			"red", ""},
		{"a", xdo("key a"), "", "red", "key 38"},
		{"a press", xdo("mousemove 50 25 click 1"),
			"0@50,25 1@50,25", "red", ""},
		{"an older one is answered again, and it is passed", func() {
			w.Heard(last-time.Millisecond, false)
			hears(true)()
		}, "", "red", "press 1"},
		{"all, and a and a, and no answer", func() {
			keys(one, true)()
			xdo("key --delay 0 a a sleep .7")()
		}, "a", "red", "key 38"},
		{"a press, and none", xdo("click 1 sleep .7"), "1@50,25",
			"red", "press 1"},
		{"red gone", xdo("windowclose %d", red.w), "empty", "ours",
			""},
		{"blue put there", xdo("windowreparent %d %d", blue.w, one),
			"empty filled", "blue", ""},
		{"green made there, which asks for none", green.makes(one, 0),
			"filled", "blue", ""},
		{"and says that it is to be there", command("xprop",
			fmt.Sprintf("-id %d -f _XEMBED_INFO 32c "+
				"-set _XEMBED_INFO 1", green.w)), "",
			"green", ""},
		{"ours have them", keys(0, false), "", "ours", ""},
		{"none named", func() { w.Draw(shows(), nil) }, "", "ours",
			""},
	} {
		c.do()
		got := [3]string{heard(c.said) + heard(""), focus(),
			red.gets()}
		if want := [3]string{c.said, c.focus, c.got}; got != want {
			t.Errorf("%s: %q, want %q", c.name, got, want)
		}
	}
}
