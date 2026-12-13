// Package x11 opens lib/win's window on X, by Xlib. What is asked of it goes
// to X from the caller's goroutine (2-asked), and what X says comes from one
// of its own (3-heard), as an event.
package x11

/*
#cgo pkg-config: x11
#include <locale.h>
#include <stdint.h>
#include <stdlib.h>
#include <X11/Xatom.h>
#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <X11/cursorfont.h>
#include <X11/keysym.h>

// letters is what makes text of keys: a letter of two, ´ and e, by Xlib's own
// tables, with no other program to wait on. The locale is one that Xlib has,
// whatever the shell's is, for in another it opens none
static XIC letters(Display *d, Window w) {
	setlocale(LC_CTYPE, "en_US.UTF-8");
	return XCreateIC(XOpenIM(d, NULL, NULL, NULL), XNInputStyle,
		XIMPreeditNothing | XIMStatusNothing, XNClientWindow, w,
		NULL);
}

// put shows the rows of a picture from top, red first as Go has them, blue
// first as X does
static void put(Display *d, Window w, uint32_t *pix, int top, int wide,
	int high) {
	int i, n = wide * high, s = DefaultScreen(d);
	uint32_t *to = malloc(4 * n);
	XImage *m = XCreateImage(d, DefaultVisual(d, s), 24, ZPixmap, 0,
		(char *)to, wide, high, 32, 0);
	for (i = 0; i < n; i++)
		to[i] = pix[i] >> 16 & 0xff | pix[i] & 0xff00 |
			(pix[i] & 0xff) << 16;
	XPutImage(d, w, DefaultGC(d, s), m, 0, 0, 0, top, wide, high);
	XDestroyImage(m); // and to
}

// a request that fails, for a program that asked and has ended say, is no
// reason to end, as it is by Xlib's own handler
static int ignore(Display *d, XErrorEvent *e) { return 0; }
static void forgive(void) { XSetErrorHandler(ignore); }
*/
import "C"

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"sys/lib/tty"
	"sys/lib/win"
)

<<others>>
