// strhandle ends a string, st's strhandle, and ignores what it says: the
// title, the colours and the clipboard an OSC sets belong to the host's
// window, which no host here reads; st ignores a DCS, an APC and a PM too.
func (t *Term) strhandle() {
	t.esc &^= escstrend | escstr
}
