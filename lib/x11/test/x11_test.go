// The window here is on an X server with no screen, Xvfb, never the person's,
// under a window manager, bspwm. It is driven as a person drives it, by
// xdotool, and read as other programs read it.
package x11_test

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	. "sys/lib/char"
	"sys/lib/tty"
	"sys/lib/win"
	"sys/lib/x11"
)

var (
	w      win.Window    // the one window, all of the screen
	shown  string        // the file that has what the screen shows
	server *exec.Cmd     // the X server
	last   time.Duration // of the key or the press heard last (said)
)

func TestMain(m *testing.M) { os.Exit(run(m)) }

func run(m *testing.M) int {
	for _, p := range []string{"Xvfb", "bspwm", "xclip", "xdotool"} {
		if _, err := exec.LookPath(p); err != nil {
			fmt.Println("skipped:", err)
			return 0
		}
	}
	dir, _ := os.MkdirTemp("", "x11")
	defer os.RemoveAll(dir)
	shown = filepath.Join(dir, "Xvfb_screen0")
	os.Setenv("HOME", dir) // the window manager takes no rules from there
	server = serve(dir)
	macros := filepath.Join(dir, "compose") // one too long for a letter
	os.WriteFile(macros, []byte(`include "%L"
<Multi_key> <F1> : "`+strings.Repeat("l", 65)+`"
`), 0o644)
	os.Setenv("XCOMPOSEFILE", macros)
	manager := exec.Command("bspwm")
	manager.SysProcAttr = ends
	manager.Start()
	till(func() bool {
		return exec.Command("bspc", "config", "border_width", "0").
			Run() == nil
	})
	wm("config window_gap 0")()
	var err error
	if w, err = x11.Open("fr", image.Pt(100, 100)); err != nil {
		fmt.Println(err)
		return 1
	}
	return m.Run()
}

// ends has a program end when this does, however it does.
var ends = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}

// serve starts an X server, which has its screen in dir, and is on it.
func serve(dir string) *exec.Cmd {
	from, to, _ := os.Pipe()
	x := exec.Command("Xvfb", "-displayfd", "3", "-fbdir", dir,
		"-screen", "0", "320x200x24")
	x.ExtraFiles, x.SysProcAttr = []*os.File{to}, ends
	x.Start()
	n, _ := bufio.NewReader(from).ReadString('\n')
	os.Setenv("DISPLAY", ":"+strings.TrimSpace(n))
	return x
}

// till waits until ok, five seconds at most, and says whether it is.
func till(ok func() bool) bool {
	for late := time.Now().Add(5 * time.Second); !ok(); {
		if time.Now().After(late) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	return true
}

// xdo is a line of xdotool's, and wm one of the window manager's.
func xdo(line string, of ...any) func() {
	return command("xdotool", fmt.Sprintf(line, of...))
}
func wm(line string) func() { return command("bspc", line) }

func command(name, line string) func() {
	return func() { exec.Command(name, strings.Fields(line)...).Run() }
}

// step is something done, and all that comes of it, a word an event (said).
type step struct {
	name string
	do   func()
	want string
}

func walk(t *testing.T, steps []step) {
	t.Helper()
	for heard("") != "" {
	}
	for _, s := range append(steps, step{"no more", func() {}, ""}) {
		s.do()
		if got := heard(s.want); got != s.want {
			t.Errorf("%s: %.99q, want %.99q", s.name, got, s.want)
		}
	}
}

// heard is what comes, till it is what is wanted, or nothing has for a while.
func heard(want string) string {
	got, wait := "", 5*time.Second
	if want == "" {
		wait = 100 * time.Millisecond
	}
	for got == "" || got != want {
		select {
		case e, open := <-w.Events():
			if !open {
				return got + "closed"
			}
			got = strings.TrimSpace(got + " " + said(e))
		case <-time.After(wait):
			return got
		}
	}
	return got
}

// said is an event in a word: S-UP a key with a name, C-c or é one with text,
// 1@10,20 a button at a point, 0@ none, and 320x200 a size.
func said(e win.Event) string {
	var h win.Held
	var what string
	switch {
	case e.Key != nil:
		h, what = e.Key.Held, e.Key.Name+e.Key.Text
		last = e.Key.Time
	case e.Mouse != nil:
		m := e.Mouse
		last = m.Time
		h, what = m.Held, fmt.Sprintf("%d@%d,%d", m.Buttons, m.At.X,
			m.At.Y)
	case e.Filled != nil && e.Filled.By != nil:
		what = fmt.Sprint("filled by ", e.Filled.Slot)
		if o := e.Filled.By; o.Splash || o.For != 0 {
			what += fmt.Sprint(" over ", o.For, " ", o.Size)
		}
	case e.Asked != nil:
		what = fmt.Sprintf("%d asks %d", e.Asked.Slot, e.Asked.What)
	case e.Filled != nil && e.Filled.Now:
		what = "filled"
	case e.Filled != nil:
		what = "empty"
	default:
		what = fmt.Sprintf("%dx%d", e.Size.X, e.Size.Y)
	}
	if h.Shift {
		what = "S-" + what
	}
	if h.Alt {
		what = "M-" + what
	}
	if h.Ctrl {
		what = "C-" + what
	}
	return what
}

// A window is as big as the window manager has it, and one that only moved
// says nothing. Full screen is all of the screen, and then as it was.
func TestSize(t *testing.T) {
	walk(t, []step{
		{"narrower", wm("config right_padding 100"), "220x200"},
		{"moved", xdo("search --name ^fr$ windowmove 5 5"), ""},
		{"full screen", func() { w.Full() }, "320x200"},
		{"and back", func() { w.Full() }, "220x200"},
		{"as it was", wm("config right_padding 0"), "320x200"},
	})
}

// A picture is on the screen point for point, and so is each change to it, and
// it is there again once the window is back in sight.
func TestDraw(t *testing.T) {
	xdo("mousemove 319 199")() // out of the picture
	wm("monitor -a other")()
	defer wm("desktop other -r")()
	pic := image.NewRGBA(image.Rect(0, 0, 320, 200))
	for i := range pic.Pix {
		pic.Pix[i] = byte(i * 7 / 4)
	}
	for _, c := range []struct {
		name string
		rows []int // that change
	}{
		{"whole", nil}, {"the first row", []int{0}},
		{"two, apart", []int{40, 90}}, {"none", nil}, {"back", nil},
	} {
		for _, y := range c.rows {
			pic.Pix[pic.PixOffset(30, y)] ^= 0xff
		}
		if c.name == "back" {
			wm("desktop -f other")()
			wm("desktop -f prev")()
		}
		w.Draw(pic, nil)
		if n := differs(pic); n > 0 {
			t.Errorf("%s: %d bytes differ, want 0", c.name, n)
		}
	}
}

// differs is how many bytes of the screen are not as in a picture, but for the
// last rows, where the pointer is, once there was time for them to be.
func differs(pic *image.RGBA) (n int) {
	till(func() bool {
		n = 0
		for i, b := range screen()[:180*pic.Stride] {
			if i%4 < 3 && b != pic.Pix[i] {
				n++
			}
		}
		return n == 0
	})
	return n
}

// screen is what the screen shows, red first: a header that says how long it
// is, 12 bytes for each colour of a table, then the points, blue first.
func screen() []byte {
	b, _ := os.ReadFile(shown)
	field := func(i int) int {
		return int(binary.BigEndian.Uint32(b[4*i:]))
	}
	b = b[field(0)+12*field(19):]
	for i := 0; i+3 < len(b); i += 4 {
		b[i], b[i+2] = b[i+2], b[i]
	}
	return b
}

// The pointer looks as the window has it, each shape as no other.
func TestShapes(t *testing.T) {
	walk(t, []step{{"over it", xdo("mousemove 160 100"), "0@160,100"}})
	w.Shape(win.Arrow)
	time.Sleep(100 * time.Millisecond)
	seen := map[string]win.Shape{}
	for s := win.Arrow; s <= win.Both; s++ {
		w.Shape(s)
		if !till(func() bool {
			_, has := seen[string(screen())]
			return !has
		}) {
			t.Errorf("shape %d looks as another", s)
		}
		seen[string(screen())] = s
	}
	w.Shape(win.Arrow)
	if !till(func() bool {
		return seen[string(screen())] == win.Arrow && len(seen) == 7
	}) {
		t.Errorf("%d shapes, or the arrow is another now", len(seen))
	}
}

// A key comes by its name or by its text, and one that has neither, or is the
// desktop's, does not.
func TestKeys(t *testing.T) {
	var steps []step
	for _, c := range []struct{ press, want string }{
		{"a", "a"},
		{"shift+a", "S-A"},
		{"ctrl+c", "C-c"},
		{"ctrl+shift+c", "C-S-C"},
		{"alt+v", "M-v"},
		{"Caps_Lock a Caps_Lock", "A"},
		{"grave ctrl+grave", "` C-`"},
		{"dead_acute e", "é"},
		{"Multi_key equal r", "₹"},
		{"Multi_key F1", ""}, // too long a text
		{"U20B9", "₹"},       // on no key of the layout
		{"U200D", "\u200d"},
		{"shift+Up ctrl+Left alt+Right", "S-UP C-LEFT M-RIGHT"},
		{"Up Down Left Right", "UP DOWN LEFT RIGHT"},
		{"Home End Prior Next Delete", "HOME END PGUP PGDN DELETE"},
		{"KP_Up KP_Down KP_Left KP_Right", "UP DOWN LEFT RIGHT"},
		{"KP_Home KP_End KP_Prior KP_Next KP_Delete",
			"HOME END PGUP PGDN DELETE"},
		{"Return KP_Enter KP_7", "ENTER ENTER 7"},
		{"Escape BackSpace Tab shift+Tab", "ESC BACKSPACE TAB S-TAB"},
		{"F1 F2 F3 F4 F5 F6", "F1 F2 F3 F4 F5 F6"},
		{"F7 F8 F9 F10 F11 F12", "F7 F8 F9 F10 F11 F12"},
		{"shift ctrl alt super+a Pause Insert z", "z"},
	} {
		steps = append(steps, step{c.press, xdo("key " + c.press),
			c.want})
	}
	walk(t, steps)
}

// The mouse says where it is and what is down, the wheel's notches too, and
// when, so a double click can be told.
func TestMouse(t *testing.T) {
	walk(t, []step{
		{"moved", xdo("mousemove 10 20"), "0@10,20"},
		{"a click", xdo("click 1"), "1@10,20 0@10,20"},
		{"a drag", xdo("mousedown 1 mousemove 30 20 mouseup 1"),
			"1@10,20 1@30,20 0@30,20"},
		{"a slow one, which nobody answers", xdo("mousedown 1 " +
			"sleep .7 mousemove 30 21 mousemove 30 20 mouseup 1"),
			"1@30,20 1@30,21 1@30,20 0@30,20"},
		{"two", xdo("mousedown 1 mousedown 3 mouseup 1 mouseup 3"),
			"1@30,20 5@30,20 4@30,20 0@30,20"},
		{"the wheel", xdo("click 4 click 5"),
			"8@30,20 0@30,20 16@30,20 0@30,20"},
		{"a wheel tilted", xdo("click 6"), "0@30,20 0@30,20"},
		{"ctrl held", xdo("keydown ctrl click 1 keyup ctrl"),
			"C-1@30,20 C-0@30,20"},
		{"moved by us", func() { w.Point(image.Pt(40, 50)) },
			"0@40,50"},
	})
	xdo("click 1 sleep .3 click 1")()
	var when []time.Duration
	for range 4 {
		when = append(when, (<-w.Events()).Mouse.Time)
	}
	const least = 300 * time.Millisecond
	if d := when[2] - when[0]; d < least || d > time.Second {
		t.Errorf("a click after %v: %v later", least, d)
	}
}

// What is copied is there for any program, on each selection its own.
func TestCopy(t *testing.T) {
	w.Copy(tty.Clipboard, "é ₹"+NL)
	w.Copy(tty.Primary, "p")
	for _, c := range []struct{ sel, as, want string }{
		{"clipboard", "UTF8_STRING", "é ₹" + NL},
		{"clipboard", "STRING", "é ₹" + NL},
		{"clipboard", "TARGETS", "UTF8_STRING" + NL},
		{"clipboard", "image/png",
			"Error: target image/png not available" + NL},
		{"primary", "UTF8_STRING", "p"},
	} {
		got, _ := exec.Command("timeout", "2", "xclip", "-o", "-t",
			c.as, "-selection", c.sel).CombinedOutput()
		if string(got) != c.want {
			t.Errorf("%s as %s: %q, want %q", c.sel, c.as, got,
				c.want)
		}
	}
}

// A paste is a key with the text, however long, and none where there is none.
func TestPaste(t *testing.T) {
	long := strings.Repeat("a line of a long text"+NL, 150000) // in parts
	paste := func(sel, text string) func() {
		return func() {
			c := exec.Command("xclip", "-i", "-selection", sel)
			c.Stdin = strings.NewReader(text)
			c.Run()
			// xclip ends before its child has the selection
			till(func() bool {
				b, _ := exec.Command("xclip", "-o",
					"-selection", sel).Output()
				return string(b) == text
			})
			w.Paste(sel)
		}
	}
	walk(t, []step{
		{"a word", paste("clipboard", "é ₹"), "PASTEé ₹"},
		{"of primary", paste("primary", "p"), "PASTEp"},
		{"a long text", paste("clipboard", long+"."),
			"PASTE" + long + "."},
		{"a word again", paste("clipboard", "w"), "PASTEw"},
		{"its own", func() {
			w.Copy(tty.Clipboard, "own")
			w.Paste(tty.Clipboard)
		}, "PASTEown"},
		{"none", func() { w.Paste("secondary") }, ""},
	})
}

// With another desktop shown the keys are gone, and it may ask for a look.
func TestAway(t *testing.T) {
	asks := func() bool {
		b, _ := exec.Command("bspc", "query", "-N", "-n",
			".urgent").Output()
		return len(b) > 0
	}
	keys := func(to, want string) { // the last of what is said, on or off
		wm("desktop -f " + to)()
		if got := heard(""); !strings.HasSuffix(got, want) {
			t.Errorf("%s: %q, want %q", to, got, want)
		}
	}
	wm("monitor -a other")()
	defer wm("desktop other -r")()
	keys("other", "BLUR")
	if asks() {
		t.Error("it asks for a look before it did")
	}
	w.Alert()
	w.Alert() // a second bell
	if heard(""); !till(asks) {
		t.Error("it asked for a look, and does not")
	}
	keys("prev", "FOCUS")
}

// The window manager closes it, and that is the end of what it says.
func TestClose(t *testing.T) {
	wm("node -c")()
	if got := heard("closed"); got != "closed" {
		t.Errorf("closed: %q", got)
	}
}
