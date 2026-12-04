// sys's windows in gio: an extension beside the terminal, and the proof
// that sys's programs need none: fm, ed and the lens run here as they are,
// and a shell in a terminal of the window's own (4-term).
// With no argument it is `window`, the view at the other end of a
// program's pipe, as fm -w starts it. -studio dir lays studio/frame out, as
// `studio slots` says it, each slot's program at the end of a pipe. -icon
// writes its icon, a PNG, for the desktop entry gio/build makes. Only
// 9-window knows gio, but for the window's X11 side (8-x11).
package main

/*
#cgo pkg-config: freetype2 fontconfig x11
#include <stdlib.h>
#include <string.h>
#include <ft2build.h>
#include FT_FREETYPE_H
#include FT_LCD_FILTER_H
#include <fontconfig/fontconfig.h>
#include <X11/Xlib.h>
#include <X11/Xatom.h>

// FT_HAS and the load flags are macros, which cgo cannot call
static int glyph(FT_Face f, FT_ULong c) {
	if (FT_Load_Char(f, c, FT_LOAD_TARGET_LIGHT)) return 1;
	return FT_Render_Glyph(f->glyph, FT_RENDER_MODE_LCD);
}

// holder is the file of the font that holds c, as fontconfig finds it, and
// index its place in a file of several; NULL when no font does. One with
// outlines and no colour is asked for, which glyph can render
static char *holder(FT_ULong c, int bold, int *index) {
	char *file = NULL;
	FcChar8 *name;
	FcResult r, match = FcResultMatch;
	FcCharSet *has, *want = FcCharSetCreate();
	FcPattern *found, *p = FcPatternCreate();
	FcCharSetAddChar(want, c);
	FcPatternAddCharSet(p, FC_CHARSET, want);
	FcPatternAddString(p, FC_FAMILY, (FcChar8 *)"monospace");
	FcPatternAddBool(p, FC_SCALABLE, FcTrue);
	FcPatternAddBool(p, FC_COLOR, FcFalse);
	FcPatternAddInteger(p, FC_WEIGHT,
		bold ? FC_WEIGHT_BOLD : FC_WEIGHT_REGULAR);
	FcConfigSubstitute(NULL, p, FcMatchPattern);
	FcDefaultSubstitute(p);
	found = FcFontMatch(NULL, p, &r);
	// the nearest font is found whether or not it holds c
	if (found &&
		FcPatternGetCharSet(found, FC_CHARSET, 0, &has) == match &&
		FcCharSetHasChar(has, c) &&
		FcPatternGetString(found, FC_FILE, 0, &name) == match &&
		FcPatternGetInteger(found, FC_INDEX, 0, index) == match)
		file = strdup((char *)name);
	if (found) FcPatternDestroy(found);
	FcPatternDestroy(p);
	FcCharSetDestroy(want);
	return file;
}

// seticon puts an icon, n cardinals as _NET_WM_ICON holds them, on
// window w, by the window's own connection, which gio made safe to share
// among threads (XInitThreads)
static void seticon(Display *d, Window w, long *icon, int n) {
	Atom a = XInternAtom(d, "_NET_WM_ICON", False);
	XChangeProperty(d, w, a, XA_CARDINAL, 32, PropModeReplace,
		(unsigned char *)icon, n);
	XFlush(d);
}
*/
import "C"

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unsafe"

	gioapp "gioui.org/app"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"sys/outline"
	"sys/palette"
	"sys/state"
	"sys/tabs"
	"sys/tty"
	"sys/view"
	"sys/vt"
	"sys/watch"
)

func main() {
	frame := flag.Bool(
		"studio",
		false,
		"lay studio's frame out on the folder given",
	)
	asicon := flag.Bool(
		"icon",
		false,
		"write the window's icon, a PNG, to stdout",
	)
	flag.Parse()
	if *asicon {
		if err := writeicon(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	var s *studio
	title, wide, high := "window", unit.Dp(760), unit.Dp(560)
	if *frame {
		dir := flag.Arg(0)
		if dir == "" {
			dir = "."
		}
		dir, err := filepath.Abs(dir)
		if err != nil {
			log.Fatal(err)
		}
		if s, err = start(dir); err != nil {
			log.Fatal(err)
		}
		title, wide, high = "studio (gio)", 1500, 800
	} else {
		s = piped(os.Stdin, os.Stdout)
	}
	v, err := newWindow(s, *frame)
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		w := new(gioapp.Window)
		w.Option(gioapp.Title(title), gioapp.Size(wide, high))
		if err := v.run(w); err != nil {
			fmt.Fprintln(os.Stderr, "window:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	gioapp.Main()
}

<<others>>
