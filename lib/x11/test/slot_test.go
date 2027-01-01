package x11_test

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"sys/lib/win"
)

// client is another program, whose window is in a slot from the first and is
// not shown by it, as an XEmbed client's is not. No tool at hand does that, so
// it asks X itself, in words of four bytes: the first says what is asked, and
// how many words that takes. xdotool does the rest to its window.
type client struct {
	net.Conn
	w      uint32 // the window
	silent bool
	root   uint32 // the screen's
	menu   bool   // it asks no window manager
}

func newClient(t *testing.T) *client {
	x, err := net.Dial("unix", "/tmp/.X11-unix/X"+os.Getenv("DISPLAY")[1:])
	if err != nil {
		t.Fatal(err)
	}
	order := binary.LittleEndian
	binary.Write(x, order, []uint32{'l' | 11<<16, 0, 0}) // X11
	var head [4]uint16
	binary.Read(x, order, &head)
	said := make([]uint32, head[3])
	binary.Read(x, order, said)
	// after these come the maker's name, two words a format, and the root
	root := said[8+(said[4]&0xffff+3)/4+said[5]>>8&0xff*2]
	return &client{Conn: x, w: said[1], root: root}
}

// makes makes the window, 9 points each way and of one colour. It takes the
// keys and the mouse, so that we do not, but a silent one asks for no keys.
func (c *client) makes(slot int, colour uint32) func() {
	return func() {
		asks := uint32(1<<0 | 1<<2 | 1<<3 | 1<<6)
		if c.silent {
			asks &^= 1 << 0
		}
		own := uint32(0)
		if c.menu {
			own = 1
		}
		binary.Write(c, binary.LittleEndian, []uint32{1 | 11<<16, c.w,
			uint32(slot), 0, 9 | 9<<16, 0, 0, 1<<1 | 1<<9 | 1<<11,
			colour, own, asks})
	}
}

// of has its window be of another, as a dialog is, in property 68, whose kind
// is a window, 33.
func (c *client) of(w uint32) func() {
	return func() {
		binary.Write(c, binary.LittleEndian, []uint32{18 | 7<<16, c.w,
			68, 33, 32, 1, w})
	}
}

// flashes has it ask to show, and hide before anyone can have answered, which
// it says to the root as ICCCM has it, for X has nothing to hide then.
func (c *client) flashes() {
	binary.Write(c, binary.LittleEndian, []uint32{8 | 2<<16, c.w,
		10 | 2<<16, c.w,
		25 | 11<<16, c.root, 1<<19 | 1<<20, 18, c.root, c.w, 0, 0, 0,
		0, 0})
}

// gets is the keys and the presses that came to it, by their numbers: 49 is `
// and 38 a; and what another program told it.
func (c *client) gets() (got string) {
	c.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	for e := make([]byte, 32); ; {
		if _, err := io.ReadFull(c, e); err != nil {
			return strings.TrimSpace(got)
		}
		switch e[0] {
		case 2:
			got += fmt.Sprint(" key ", e[1])
		case 4:
			got += fmt.Sprint(" press ", e[1])
		case 33 | 1<<7:
			got += " told"
		}
	}
}

const red, blue, black, white = 0xff0000, 0x0000ff, 0, 0xffffff

// patch is a part of the screen that has one colour.
type patch struct {
	colour uint32
	at     image.Rectangle
}

// shows is a picture of all the window, white but for the patches on it.
func shows(on ...patch) *image.RGBA {
	pic := image.NewRGBA(image.Rect(0, 0, 320, 200))
	for _, p := range append([]patch{{white, pic.Rect}}, on...) {
		c := color.RGBA{byte(p.colour >> 16), byte(p.colour >> 8),
			byte(p.colour), 255}
		draw.Draw(pic, p.at, image.NewUniform(c), image.Point{},
			draw.Src)
	}
	return pic
}

// No call waits for X, though the server stands still, and the same picture
// with the same slots sends it nothing.
func TestStill(t *testing.T) {
	sent := func() string { // how many bytes this process wrote
		b, _ := os.ReadFile("/proc/self/io")
		return strings.Fields(string(b))[3]
	}
	server.Process.Signal(syscall.SIGSTOP)
	defer server.Process.Signal(syscall.SIGCONT)
	did := make(chan [2]string)
	go func() {
		at := image.Rect(0, 0, 9, 9)
		pic := image.NewRGBA(at)
		w.Slot(at.Max) // not named, so it ends
		slots := map[int]win.Slot{w.Slot(at.Max): {At: at,
			Over: []image.Rectangle{at}}}
		w.Draw(pic, slots)
		was := sent()
		w.Draw(pic, slots)
		did <- [2]string{was, sent()}
	}()
	select {
	case n := <-did:
		if n[0] != n[1] {
			t.Errorf("drawn again: %s bytes, want %s", n[1], n[0])
		}
	case <-time.After(5 * time.Second):
		t.Error("a call waits")
	}
}

// A slot has its size as it is made, which is a point each way at the least. A
// window that another program makes there, or puts there, is shown, as big as
// the slot is, whatever size it asks for, and the last one lies on top. The
// slot is where the picture has it, but for what lies over it there, and only
// we move it; what it leaves is the picture's again. The pointer come onto a
// slot is heard, as a move, but not a slot come under the pointer; and a
// button that went down there, and is the program's, is none of ours. A slot
// that is not named ends, with the windows in it.
func TestSlot(t *testing.T) {
	one, two := newClient(t), newClient(t)
	xdo("mousemove 319 199")()
	for heard("") != "" {
	}
	corner := image.Rect(0, 0, 100, 50)
	slot, other := w.Slot(corner.Max), w.Slot(image.Pt(0, -3))
	size := func(slot int) string {
		out, _ := exec.Command("xdotool", "getwindowgeometry",
			fmt.Sprint(slot)).Output()
		_, size, _ := strings.Cut(string(out), "Geometry: ")
		return strings.TrimSpace(size)
	}
	if got := size(slot) + " " + size(other); got != "100x50 1x1" {
		t.Errorf("as they are made: %q, want 100x50 1x1", got)
	}
	pic := shows()
	put := func(at image.Rectangle, over ...image.Rectangle) func() {
		return func() {
			w.Draw(pic, map[int]win.Slot{other: {},
				slot: {At: at, Over: over}})
		}
	}
	at, wide := image.Rect(20, 30, 120, 80), image.Rect(20, 30, 220, 80)
	over := image.Rect(100, 30, 140, 40)
	for _, c := range []struct {
		name string
		do   func()
		said string
		want []patch
	}{
		{"in the corner", put(corner), "", []patch{{black, corner}}},
		{"red, made there", one.makes(slot, red), "filled",
			[]patch{{red, corner}}},
		{"put", put(at), "", []patch{{red, at}}},
		{"of another size", xdo("windowsize %d 9 9", one.w), "",
			[]patch{{red, at}}},
		{"out of sight", put(image.Rectangle{}), "", nil},
		{"wider", put(wide), "", []patch{{red, wide}}},
		{"blue, made in the other", two.makes(other, blue), "filled",
			[]patch{{red, wide}}},
		{"blue put in the first",
			xdo("windowreparent %d %d", two.w, slot),
			"empty filled", []patch{{blue, wide}}},
		{"blue gone", xdo("windowclose %d", two.w), "filled",
			[]patch{{red, wide}}},
		{"something over it", put(wide, over), "",
			[]patch{{red, wide}, {white, over}}},
		{"moved by another", xdo("windowmove %d 0 0", slot), "",
			[]patch{{red, wide}, {white, over}}},
		{"the pointer onto it", xdo("mousemove 50 50"), "0@50,50",
			[]patch{{red, wide}, {white, over}}},
		{"out of sight, and back under it", func() {
			put(image.Rectangle{})()
			put(wide, over)()
		}, "", []patch{{red, wide}, {white, over}}},
		{"a button held there", xdo("mousedown 3"), "4@50,50",
			[]patch{{red, wide}, {white, over}}},
		{"and red gone", func() {
			w.Heard(last, true)
			xdo("windowclose %d", one.w)()
		}, "empty", []patch{{black, wide}, {white, over}}},
		{"and moved", xdo("mousemove 50 51"), "0@50,51",
			[]patch{{black, wide}, {white, over}}},
		{"not named", func() { w.Draw(pic, nil) }, "", nil},
	} {
		c.do()
		if got := heard(c.said) + heard(""); got != c.said {
			t.Errorf("%s: says %q, want %q", c.name, got, c.said)
		}
		if n := differs(shows(c.want...)); n > 0 {
			t.Errorf("%s: %d bytes differ from %v", c.name, n,
				c.want)
		}
	}
	xdo("mouseup 3")()
}
