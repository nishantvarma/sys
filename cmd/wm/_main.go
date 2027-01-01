// wm shows a desk (`lib/desk/_desk.go`) in a desktop window, beside the
// terminal: its groups where the text has them, each with a tag over its tabs.
// fm, ed and the lens run here as they are, and what else a name says runs in
// a terminal of the window's own (4-term).
//
// wm dir opens it on folder dir, as fr -w does, or with none where you are,
// and wm -k prints its keys. wm -m is the window manager of its screen: the
// desk has all of that, and the windows of other programs are tabs there
// (5-host/14-others). What it shows follows the desk's text, which every hand,
// key and word of fr changes, and so may you (5-host/10-follow). It paints in
// memory, and all it knows of the desktop is lib/win, which x11 opens.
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
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"log"
	"math"
	"math/bits"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/unix"

	. "sys/lib/char"
	"sys/lib/desk"
	"sys/lib/look"
	"sys/lib/prompt"
	"sys/lib/state"
	"sys/lib/tree"
	"sys/lib/tty"
	"sys/lib/view"
	"sys/lib/vt"
	"sys/lib/watch"
	"sys/lib/win"
	"sys/lib/x11"
)

func main() {
	args := append(os.Args[1:], ".") // alone it is the folder you are in
	if args[0] == "-k" {
		fmt.Println(strings.Join(keyRows(), NL))
		return
	}
	var w win.Window
	var err error
	manages := args[0] == "-m"
	if manages { // first, for where another does nothing has changed
		w, err = x11.Manage("wm")
		check(err)
		args = args[1:]
		// the screen stands still meanwhile, and hold loses nothing
		desk.Patience = time.Second
	}
	s, err := newHost(args[0])
	check(err)
	if s.manages = manages; manages {
		s.env = append(s.env, "FR_MANAGES=1") // for sh/spawn
	} else {
		w, err = x11.Open("sys", image.Pt(1500, 800))
		check(err)
	}
	v, err := newWindow(s, w)
	check(err)
	v.run()
}

// check ends wm on an error, and says what is wrong.
func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "wm:", err)
		os.Exit(1)
	}
}

<<others>>
