package x11_test

import (
	"fmt"
	"image"
	"os"
	"os/exec"
	"strings"
	"testing"

	"sys/lib/win"
	"sys/lib/x11"
)

// As the window manager the window has the whole screen. Each window that asks
// to show, and each that did, is news by its number and is shown where the
// picture has it, with all of that place, whatever size it asks for. It has
// the keys by that number, and is asked to close by its program. One that no
// picture has is out of sight and not ended, and one that hides and shows at
// once is there, for a picture is made before that is heard; but not one that
// hides before we answer. What it asks for besides is news. A menu shows by
// itself. Where a manager runs nothing is done.
func TestManage(t *testing.T) {
	if _, err := x11.Manage("wm"); err == nil ||
		err.Error() != "another window manager runs" {
		t.Errorf("under bspwm: %v", err)
	}
	was, display := w, os.Getenv("DISPLAY")
	defer func() {
		w = was
		os.Setenv("DISPLAY", display)
	}()
	serve(t.TempDir()) // to the end, for Xlib ends us with it
	xdo("mousemove 319 199")()
	red, blue, menu := newClient(t), newClient(t), newClient(t)
	red.makes(int(red.root), 0)()
	menu.menu = true
	menu.makes(int(menu.root), 0)()
	xdo("windowmap --sync %d windowmap --sync %d", red.w, menu.w)()
	var err error
	if w, err = x11.Manage("wm"); err != nil {
		t.Fatal(err)
	}
	blue.makes(int(blue.root), 0)()
	at := image.Rect(10, 20, 110, 70)
	draw := func(on ...*client) func() {
		return func() {
			slots := map[int]win.Slot{}
			for _, c := range on {
				slots[int(c.w)] = win.Slot{At: at}
			}
			w.Draw(image.NewRGBA(image.Rect(0, 0, 320, 200)),
				slots)
		}
	}
	// where a window is, how big, and whether it is in sight
	is := func(c *client) string {
		out, _ := exec.Command("xwininfo", "-id", fmt.Sprint(c.w)).
			Output()
		var got []string
		for _, l := range strings.Split(string(out), "\n") {
			for _, k := range []string{"Absolute", "Width:",
				"Height:"} {
				if strings.Contains(l, k) {
					f := strings.Fields(l)
					got = append(got, f[len(f)-1])
				}
			}
		}
		tree, _ := exec.Command("xprop", "-id", fmt.Sprint(c.w),
			"WM_STATE").Output()
		for _, s := range []string{"Normal", "Iconic", "Withdrawn"} {
			if strings.Contains(string(tree), s) {
				got = append(got, s)
			}
		}
		return strings.Join(got, " ")
	}
	focus := func() string {
		out, _ := exec.Command("xdotool", "getwindowfocus", "-f").
			Output()
		return strings.TrimSpace(string(out))
	}
	in := "10 20 100 50 Normal"
	for _, c := range []struct {
		name string
		do   func()
		said string
		got  func() string
		want string
	}{
		{"red was there", func() {},
			came(red) + " 320x200 BLUR FOCUS", nil, ""},
		{"blue has the size it asks for, before it shows",
			xdo("windowsize %d 30 20", blue.w), "",
			func() string { return is(blue) }, "0 0 30 20"},
		{"blue asks", xdo("windowmap %d", blue.w), came(blue),
			nil, ""},
		{"drawn", draw(red), "", func() string { return is(red) }, in},
		{"blue is out of sight", func() {}, "",
			func() string { return is(blue)[len("0 0 30 20 "):] },
			"Iconic"},
		{"red asks for a size", xdo("windowsize %d 300 30", red.w), "",
			func() string { return is(red) }, in},
		{"the keys", func() { w.Keys(int(red.w), false) }, "", focus,
			fmt.Sprint(red.w)},
		{"red is in no picture", draw(blue), "",
			func() string { return is(blue) }, in},
		{"and in one again", draw(red, blue), "",
			func() string { return is(red) }, in},
		{"red hides and shows at once", func() {
			xdo("windowunmap %d windowmap %d", red.w, red.w)()
		}, "empty " + came(red), nil, ""},
		{"drawn as it was", draw(red), "",
			func() string { return is(red) }, in},
		{"and has the keys", func() {}, "", focus, fmt.Sprint(red.w)},
		{"the menu is as it was", func() {}, "",
			func() string { return is(menu) }, "0 0 9 9"},
		{"red is asked", func() { w.Close(int(red.w)) }, "",
			red.gets, "told"},
		{"blue is a dialog of red", blue.of(red.w), came(blue) +
			fmt.Sprintf(" over %d (30,20)", red.w), nil, ""},
		{"and asks for a size", xdo("windowsize %d 44 33", blue.w),
			came(blue) + fmt.Sprintf(" over %d (44,33)", red.w),
			nil, ""},
		{"red asks for the screen", command("wmctrl", fmt.Sprintf(
			"-i -r %d -b toggle,fullscreen", red.w)),
			fmt.Sprint(red.w, " asks 2"), nil, ""},
		{"and for a look", command("wmctrl", fmt.Sprintf("-i -a %d",
			red.w)), fmt.Sprint(red.w, " asks 3"), nil, ""},
		{"it has the screen", func() {
			at = image.Rect(0, 0, 320, 200)
			draw(red)()
		}, "", func() string {
			out, _ := exec.Command("xprop", "-id",
				fmt.Sprint(red.w), "_NET_WM_STATE").Output()
			return strings.TrimSpace(string(out))
		}, "_NET_WM_STATE(ATOM) = _NET_WM_STATE_FULLSCREEN"},
		{"one that hides as it asks", func() {
			c := newClient(t)
			c.makes(int(c.root), 0)()
			c.flashes()
		}, "", nil, ""},
		{"blue ends", func() { blue.Close() }, "empty", nil, ""},
	} {
		c.do()
		if got := heard(c.said); got != c.said {
			t.Errorf("%s: %q, want %q", c.name, got, c.said)
		}
		if c.got != nil && !till(func() bool {
			return c.got() == c.want
		}) {
			t.Errorf("%s: %q, want %q", c.name, c.got(), c.want)
		}
	}
}

func came(c *client) string { return fmt.Sprint("filled by ", c.w) }
