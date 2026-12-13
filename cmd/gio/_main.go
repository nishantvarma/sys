// window draws sys's views with gio in a desktop window, beside the terminal.
// fm, ed and the lens run here as they are, and a shell runs in a terminal of
// the window's own (4-term).
//
// With no flag, window is the view at the other end of a program's pipe, as
// fm -w starts it. window -studio dir reads a frame on its input, as studio
// slots prints it, and lays it out on folder dir, each slot's program at the
// end of a pipe; studio -w hands it the slots of `cmd/studio/frame`. Only
// 9-window uses gio, but for the window's X11 side (8-x11).
package main

/*
#cgo pkg-config: freetype2 fontconfig
#include <stdbool.h>
#include <stdlib.h>
#include <string.h>
#include <ft2build.h>
#include FT_FREETYPE_H
#include FT_LCD_FILTER_H
#include <fontconfig/fontconfig.h>

// the load flags are macros, which cgo cannot use. A colour font's glyph is
// loaded in its own colours, premultiplied BGRA, and any other as ink
static int glyph(FT_Face f, FT_ULong c) {
	if (FT_HAS_COLOR(f) &&
		!FT_Load_Char(f, c, FT_LOAD_COLOR | FT_LOAD_RENDER) &&
		f->glyph->bitmap.pixel_mode == FT_PIXEL_MODE_BGRA)
		return 0;
	if (FT_Load_Char(f, c, FT_LOAD_TARGET_LIGHT)) return 1;
	return FT_Render_Glyph(f->glyph, FT_RENDER_MODE_LCD);
}

// strike sets f, a colour font of fixed sizes, to its smallest size of px or
// more, else its largest, for glyph to shrink
static int strike(FT_Face f, int px) {
	FT_Bitmap_Size *s = f->available_sizes;
	FT_Pos want = (FT_Pos)px << 6, have, size;
	int i, best = 0;
	if (!FT_HAS_COLOR(f) || f->num_fixed_sizes == 0) return 1;
	for (i = 1; i < f->num_fixed_sizes; i++) {
		have = s[best].y_ppem, size = s[i].y_ppem;
		if (have < want ? size > have : size >= want && size < have)
			best = i;
	}
	return FT_Select_Size(f, best);
}

// holder is the file of the font that holds c, as fontconfig finds it, and
// index its place in a file of several; NULL when none does. A colour font is
// asked for first when colour is set, then one of outlines.
static char *holder(FT_ULong c, int bold, bool colour, int *index) {
	char *file = NULL;
	FcChar8 *name;
	FcResult r, match = FcResultMatch;
	FcCharSet *has, *want = FcCharSetCreate();
	FcPattern *found, *p = FcPatternCreate();
	FcCharSetAddChar(want, c);
	FcPatternAddCharSet(p, FC_CHARSET, want);
	FcPatternAddString(p, FC_FAMILY, (FcChar8 *)"monospace");
	FcPatternAddBool(p, FC_SCALABLE, FcTrue);
	FcPatternAddBool(p, FC_COLOR, colour);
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
	if (!file && colour) return holder(c, bold, false, index);
	return file;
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
	"image/draw"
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

	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/state"
	"sys/lib/tabs"
	"sys/lib/tty"
	"sys/lib/view"
	"sys/lib/vt"
	"sys/lib/watch"
)

func main() {
	frame := flag.Bool(
		"studio",
		false,
		"lay the frame on stdin out on the folder given",
	)
	flag.Parse()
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
		if s, err = start(dir, os.Stdin); err != nil {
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
