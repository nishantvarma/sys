// Package x11 opens lib/win's window on X, by Xlib, as one among others or as
// the window manager. What is asked of it goes to X from the caller's
// goroutine (2-asked), and what X says comes from one of its own (3-heard), as
// an event.
package x11

/*
#cgo pkg-config: x11 xext xrandr xres
#include <locale.h>
#include <stdint.h>
#include <stdlib.h>
#include <X11/Xatom.h>
#include <X11/XKBlib.h>
#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <X11/cursorfont.h>
#include <X11/keysym.h>
#include <X11/extensions/shape.h>
#include <X11/extensions/XRes.h>
#include <X11/extensions/Xrandr.h>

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
// first as X does, in to. They go to the pixmap that has the picture, for Xlib
// sends many in pieces, and X shows them from there at once. That pixmap is
// the window's background, set again each time as X may have a copy of it
static void put(Display *d, Window w, Pixmap p, uint32_t *pix, uint32_t *to,
	int top, int wide, int high) {
	int i, n = wide * high, s = DefaultScreen(d);
	XImage *m = XCreateImage(d, DefaultVisual(d, s), 24, ZPixmap, 0,
		(char *)to, wide, high, 32, 0);
	for (i = 0; i < n; i++)
		to[i] = pix[i] >> 16 & 0xff | pix[i] & 0xff00 |
			(pix[i] & 0xff) << 16;
	XPutImage(d, p, DefaultGC(d, s), m, 0, 0, 0, top, wide, high);
	XSetWindowBackgroundPixmap(d, w, p);
	XClearArea(d, w, 0, top, wide, high, False);
	m->data = NULL; // to is the caller's
	XDestroyImage(m);
}

// a request that fails, for a program that asked and has ended say, is no
// reason to end, as it is by Xlib's own handler
static int ignore(Display *d, XErrorEvent *e) { return 0; }
static void forgive(void) { XSetErrorHandler(ignore); }

// primary is where the primary monitor is, or the first, or else the screen
static XRectangle primary(Display *d) {
	int i, n = 0, s = DefaultScreen(d);
	XRectangle r = {0, 0, DisplayWidth(d, s), DisplayHeight(d, s)};
	XRRMonitorInfo *m = XRRGetMonitors(d, RootWindow(d, s), True, &n);
	for (i = 0; i < n; i++)
		if (i == 0 || m[i].primary)
			r = (XRectangle){m[i].x, m[i].y, m[i].width,
				m[i].height};
	if (m) XRRFreeMonitors(m);
	return r;
}

// process is the number of the program that made a window, as X knows it from
// the other end of its connection, or 0. What a program says itself is its own
// count inside a sandbox
static long process(Display *d, Window w) {
	XResClientIdSpec of = {w, XRES_CLIENT_ID_PID_MASK};
	XResClientIdValue *is = NULL;
	long i, n = 0, pid = 0;
	XResQueryClientIds(d, 1, &of, &n, &is);
	for (i = 0; i < n; i++)
		if (XResGetClientIdType(&is[i]) == XRES_CLIENT_ID_PID)
			pid = XResGetClientPid(&is[i]);
	if (is) XResClientIdsDestroy(n, is);
	return pid > 0 ? pid : 0;
}

// withdrawn is whether the program of a window has said by now, as ICCCM has
// it, that it hid that, and takes that out of what is still to be heard
static Bool hid(Display *d, XEvent *e, XPointer w) {
	return e->type == UnmapNotify && e->xunmap.send_event &&
		e->xunmap.window == *(Window *)w;
}
static Bool withdrawn(Display *d, Window w) {
	XEvent e;
	XSync(d, False);
	return XCheckIfEvent(d, &e, hid, (XPointer)&w);
}
*/
import "C"

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unsafe"

	"sys/lib/tty"
	"sys/lib/win"
)

<<others>>
