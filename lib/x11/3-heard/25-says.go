// says is what a window that came by itself says of itself, by property p that
// changed, or None as it comes: how it takes the keys (gives), and, as news
// where that is another than it said last, what it is. It is false of a window
// that did not come so. One that is urgent asks for a look.
func (x *window) says(w C.Window, p C.Atom) bool {
	was, came := x.said[w]
	if !came || !slices.Contains([]C.Atom{C.None, C.XA_WM_CLASS,
		C.XA_WM_HINTS, C.XA_WM_NAME, C.XA_WM_TRANSIENT_FOR,
		x.atom("_NET_WM_NAME"), x.atom("WM_PROTOCOLS")}, p) {
		return came
	}
	has := func(name, what string) bool {
		return slices.Contains(read[C.long](x, w, name, 32),
			C.long(x.atom(what)))
	}
	is := was
	is.Closes = has("WM_PROTOCOLS", "WM_DELETE_WINDOW")
	is.Splash = has("_NET_WM_WINDOW_TYPE", "_NET_WM_WINDOW_TYPE_SPLASH")
	var of C.Window
	C.XGetTransientForHint(x.d, w, &of)
	is.For = int(of)
	title := x.text(w, "_NET_WM_NAME")
	if len(title) == 0 {
		title = x.text(w, "WM_NAME")
	}
	is.Title = strings.Join(title, " ")
	if class := x.text(w, "WM_CLASS"); len(class) > 0 {
		is.Class = class[len(class)-1] // after the instance's
	}
	// its flags, and whether it takes the keys, as one does that is silent
	hints, to := append(read[C.long](x, w, "WM_HINTS", 32), 0, 0), w
	if hints[0]&C.InputHint != 0 && hints[1] == 0 {
		to = C.None
	}
	x.keys.Lock()
	x.frames[w] = frame{w: x.frames[w].w,
		told: has("WM_PROTOCOLS", "WM_TAKE_FOCUS")}
	x.keys.Unlock()
	x.gives(w, to)
	if x.said[w] = is; is != was || p == C.None {
		x.events <- win.Event{Filled: &win.Filled{Slot: int(w),
			Now: true, By: &is}}
	}
	if (p == C.None || p == C.XA_WM_HINTS) &&
		hints[0]&C.XUrgencyHint != 0 {
		x.events <- win.Event{Asked: &win.Asked{Slot: int(w),
			What: win.Look}}
	}
	return true
}
