// strhandle ends a string, st's strhandle, and ignores what it says: the
// title, the colours and the clipboard an OSC sets belong to the host's
// window, which no host here reads; st ignores a DCS, an APC and a PM too. But
// what a shell says of its commands, by OSC 133, is kept (Told).
func (t *Term) strhandle() {
	t.esc &^= escstrend | escstr
	if said, ok := strings.CutPrefix(string(t.str), "133;"); ok {
		t.told = append(t.told, said)
	}
}
