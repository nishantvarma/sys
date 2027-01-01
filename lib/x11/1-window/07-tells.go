// tells says on the root what we do as the window manager, no more, and by the
// window that it names there that one runs (EWMH).
func (x *window) tells() {
	x.set(x.root, "_NET_SUPPORTING_WM_CHECK", C.XA_WINDOW, C.long(x.w))
	x.set(x.w, "_NET_SUPPORTING_WM_CHECK", C.XA_WINDOW, C.long(x.w))
	C.XChangeProperty(x.d, x.w, x.atom("_NET_WM_NAME"),
		x.atom("UTF8_STRING"), 8, C.PropModeReplace,
		(*C.uchar)(unsafe.Pointer(&[]byte("wm")[0])), 2)
	var does []C.long
	for _, name := range []string{"_NET_ACTIVE_WINDOW", "_NET_CLIENT_LIST",
		"_NET_SUPPORTED", "_NET_SUPPORTING_WM_CHECK", "_NET_WM_NAME",
		"_NET_WM_STATE", "_NET_WM_STATE_FULLSCREEN",
		"_NET_WM_WINDOW_TYPE", "_NET_WM_WINDOW_TYPE_SPLASH"} {
		does = append(does, C.long(x.atom(name)))
	}
	x.set(x.root, "_NET_SUPPORTED", C.XA_ATOM, does...)
	x.set(x.root, "_NET_CLIENT_LIST", C.XA_WINDOW)
}
